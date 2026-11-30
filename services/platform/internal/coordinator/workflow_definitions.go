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

// WorkflowDefinitions keeps each Project's recorded Workflow revisions in step with the files
// under .amaru/workflows in its active clone's working tree (ADR-0074 §3–§4), with the rules of
// AgentDefinitions. Runs are unaffected: RunWorkflow still pins committed definitions (owner
// decision 2026-11-30).
type WorkflowDefinitions struct {
	store   ports.WorkflowStore
	files   ports.WorkflowFiles
	clones  ports.ProjectCloneStore
	now     func() time.Time
	invalid func(project domain.ProjectKey, id string)

	mu       sync.Mutex
	locks    map[domain.ProjectKey]*sync.Mutex
	reported map[agentKey]string
}

// NewWorkflowDefinitions wires trusted composition dependencies; invalid receives only the
// Project and Workflow id of a newly invalid definition.
func NewWorkflowDefinitions(store ports.WorkflowStore, files ports.WorkflowFiles, clones ports.ProjectCloneStore, now func() time.Time, invalid func(domain.ProjectKey, string)) (*WorkflowDefinitions, error) {
	if store == nil || files == nil || clones == nil || now == nil || invalid == nil {
		return nil, fmt.Errorf("%w: Workflow definitions need a store, files, clones, a clock and a reporter", domain.ErrInvalid)
	}
	return &WorkflowDefinitions{store: store, files: files, clones: clones, now: now, invalid: invalid,
		locks: map[domain.ProjectKey]*sync.Mutex{}, reported: map[agentKey]string{}}, nil
}

func (d *WorkflowDefinitions) lock(project domain.ProjectKey) func() {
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

// RescanAll reconciles every attached Project with an active clone; one failure does not stop
// the others.
func (d *WorkflowDefinitions) RescanAll(ctx context.Context) error {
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

// Rescan reconciles one Project and returns how many revisions it recorded.
func (d *WorkflowDefinitions) Rescan(ctx context.Context, project domain.ProjectKey) (int, error) {
	defer d.lock(project)()
	clone, err := d.clones.ActiveClone(ctx, project)
	if err != nil {
		return 0, err
	}
	return d.rescan(ctx, project, clone.Root)
}

func (d *WorkflowDefinitions) rescan(ctx context.Context, project domain.ProjectKey, root string) (int, error) {
	files, err := d.files.ReadWorkflows(ctx, root)
	if err != nil {
		// An unlistable clone is unavailable, as for Project reads: a conflict, never a deletion.
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		return 0, fmt.Errorf("%w: Workflow definitions of the active clone are unavailable", domain.ErrConflict)
	}
	heads, err := d.store.WorkflowHeads(ctx, project)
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

func (d *WorkflowDefinitions) reconcile(ctx context.Context, project domain.ProjectKey, id string, f *ports.WorkflowFile) (bool, error) {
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
	versions, err := d.store.WorkflowHistory(ctx, project, id)
	var next domain.WorkflowVersion
	switch {
	case errors.Is(err, domain.ErrNotFound):
		if f == nil {
			return false, nil
		}
		h, err := domain.NewWorkflowHistory(f.Workflow, now)
		if err != nil {
			return false, err
		}
		next = h.Head()
	case err != nil:
		return false, err
	default:
		h, err := domain.RestoreWorkflowHistory(versions)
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
			if next, err = h.Recreate(head.Revision, f.Workflow, now); err != nil {
				return false, err
			}
		default:
			v, changed, err := h.Replace(head.Revision, f.Workflow, now)
			if err != nil || !changed {
				return false, err
			}
			next = v
		}
	}
	err = d.store.AppendWorkflow(ctx, project, next, workflowChange(id, "", now))
	if errors.Is(err, domain.ErrConflict) {
		return false, nil
	}
	return err == nil, err
}

// workflowChange is the workflow.changed Event of one Workflow (ADR-0074 §2).
func workflowChange(id, correlation string, at time.Time) domain.ChangeEvent {
	data, _ := json.Marshal(struct {
		IDs []string `json:"ids"`
	}{[]string{id}})
	return domain.ChangeEvent{Type: domain.ChangeWorkflow, ResourceType: "workflow", ResourceID: id, CorrelationID: correlation, At: at, Data: data}
}
