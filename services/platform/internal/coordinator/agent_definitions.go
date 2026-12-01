package coordinator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

// AgentDefinitions keeps each Project's recorded Agent revisions in step with the definition
// files in its active clone's working tree (ADR-0074 §3–§4). A valid changed file becomes one new
// revision with one agent.changed Event; unchanged content records nothing; a removed file
// records a tombstone; an invalid file records nothing, keeps the last valid revision
// authoritative and is reported once per distinct content. One Project is reconciled at a time.
type AgentDefinitions struct {
	store   ports.AgentStore
	files   ports.AgentFiles
	clones  ports.ProjectCloneStore
	now     func() time.Time
	invalid func(project domain.ProjectKey, id string)

	mu       sync.Mutex
	locks    map[domain.ProjectKey]*sync.Mutex
	reported map[agentKey]string // content hash of the invalid file last reported
}

type agentKey struct {
	project domain.ProjectKey
	id      string
}

// NewAgentDefinitions wires trusted composition dependencies. invalid receives only the Project
// and Agent id of a newly invalid definition: never its content, path or parse error, which may
// quote the file.
func NewAgentDefinitions(store ports.AgentStore, files ports.AgentFiles, clones ports.ProjectCloneStore, now func() time.Time, invalid func(domain.ProjectKey, string)) (*AgentDefinitions, error) {
	if store == nil || files == nil || clones == nil || now == nil || invalid == nil {
		return nil, fmt.Errorf("%w: Agent definitions need a store, files, clones, a clock and a reporter", domain.ErrInvalid)
	}
	return &AgentDefinitions{store: store, files: files, clones: clones, now: now, invalid: invalid,
		locks: map[domain.ProjectKey]*sync.Mutex{}, reported: map[agentKey]string{}}, nil
}

// lock serializes every reconciliation and write of one Project's Agents in this process.
func (d *AgentDefinitions) lock(project domain.ProjectKey) func() {
	d.mu.Lock()
	l := d.locks[project]
	if l == nil {
		l = &sync.Mutex{}
		d.locks[project] = l
	}
	d.mu.Unlock()
	l.Lock()
	return l.Unlock
}

// RescanAll reconciles every attached Project with an active clone. One Project's failure does
// not stop the others; the joined error names none of their paths.
func (d *AgentDefinitions) RescanAll(ctx context.Context) error {
	projects, err := d.clones.List(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, p := range projects {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := d.Rescan(ctx, p.Key); err != nil && !errors.Is(err, domain.ErrNotFound) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Rescan reconciles one Project and returns how many revisions it recorded. A Project without
// an active clone is ErrNotFound. A failure to list the files records nothing.
func (d *AgentDefinitions) Rescan(ctx context.Context, project domain.ProjectKey) (int, error) {
	defer d.lock(project)()
	clone, err := d.clones.ActiveClone(ctx, project)
	if err != nil {
		return 0, err
	}
	return d.rescan(ctx, project, clone.Root)
}

func (d *AgentDefinitions) rescan(ctx context.Context, project domain.ProjectKey, root string) (int, error) {
	files, err := d.files.ReadAgents(ctx, root)
	if err != nil {
		// An unlistable clone is unavailable, as for Project reads: a conflict, never a deletion.
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		return 0, fmt.Errorf("%w: Agent definitions of the active clone are unavailable", domain.ErrConflict)
	}
	heads, err := d.store.AgentHeads(ctx, project)
	if err != nil {
		return 0, err
	}
	present := map[string]bool{}
	recorded := 0
	for _, f := range files {
		present[f.ID] = true
		ok, err := d.reconcile(ctx, project, f.ID, &f)
		if err != nil {
			return recorded, err
		}
		if ok {
			recorded++
		}
	}
	for _, h := range heads {
		if present[h.Definition.ID] || h.Deleted {
			continue
		}
		ok, err := d.reconcile(ctx, project, h.Definition.ID, nil)
		if err != nil {
			return recorded, err
		}
		if ok {
			recorded++
		}
	}
	return recorded, nil
}

// reconcile records the change one file entry (nil when absent) makes to its Agent's history.
// A concurrent writer that wins the revision is not an error: the next rescan sees its result.
func (d *AgentDefinitions) reconcile(ctx context.Context, project domain.ProjectKey, id string, f *ports.AgentFile) (bool, error) {
	key := agentKey{project, id}
	if f != nil && f.Err != nil {
		d.mu.Lock()
		fresh := d.reported[key] != f.Hash
		d.reported[key] = f.Hash
		d.mu.Unlock()
		if fresh {
			d.invalid(project, id)
		}
		return false, nil
	}
	d.mu.Lock()
	delete(d.reported, key)
	d.mu.Unlock()

	now := d.now().UTC()
	versions, err := d.store.AgentHistory(ctx, project, id)
	var next domain.AgentVersion
	switch {
	case errors.Is(err, domain.ErrNotFound):
		if f == nil {
			return false, nil
		}
		h, err := domain.NewAgentHistory(f.Agent, now)
		if err != nil {
			return false, err
		}
		next = h.Head()
	case err != nil:
		return false, err
	default:
		h, err := domain.RestoreAgentHistory(versions)
		if err != nil {
			return false, err
		}
		head := h.Head()
		switch {
		case f == nil && head.Deleted:
			return false, nil
		case f == nil:
			if err := h.Delete(head.Revision, now); err != nil {
				return false, err
			}
			next = h.Head()
		case head.Deleted:
			if next, err = h.Recreate(head.Revision, f.Agent, now); err != nil {
				return false, err
			}
		default:
			v, changed, err := h.Replace(head.Revision, f.Agent, now)
			if err != nil || !changed {
				return false, err
			}
			next = v
		}
	}
	err = d.store.AppendAgent(ctx, project, next, agentChange(id, "", now))
	if errors.Is(err, domain.ErrConflict) {
		return false, nil
	}
	return err == nil, err
}

// agentChange is the agent.changed Event of one Agent (ADR-0074 §2): ids only, clients refetch.
func agentChange(id, correlation string, at time.Time) domain.ChangeEvent {
	data, _ := json.Marshal(struct {
		IDs []string `json:"ids"`
	}{[]string{id}})
	return domain.ChangeEvent{Type: domain.ChangeAgent, ResourceType: "agent", ResourceID: id, CorrelationID: correlation, At: at, Data: data}
}
