package coordinator

import (
	"context"
	"errors"
	"fmt"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

// The API operations below run under the Project's Agent lock, after a rescan, so a client
// always acts on the current files (ADR-0074 §3–§4). They do not authorize: ProjectAccess does.
// An API edit is a conflict, with nothing written and no Event, when its expected revision is
// not the recorded head or when the file on disk no longer holds that head (an unrecorded or
// invalid edit on disk). A write renames the file before it records the revision: a crash in
// between leaves a changed file that the next rescan records once.

// withAgents runs fn under the Project lock with the active clone root, after a rescan.
func (d *AgentDefinitions) withAgents(ctx context.Context, project domain.ProjectKey, fn func(root string) error) error {
	defer d.lock(project)()
	clone, err := d.clones.ActiveClone(ctx, project)
	if err != nil {
		return err
	}
	if _, err := d.rescan(ctx, project, clone.Root); err != nil {
		return err
	}
	return fn(clone.Root)
}

// ListAgents returns the live head of every Agent, ordered by id.
func (d *AgentDefinitions) ListAgents(ctx context.Context, project domain.ProjectKey) ([]domain.AgentVersion, error) {
	var out []domain.AgentVersion
	err := d.withAgents(ctx, project, func(string) error {
		heads, err := d.store.AgentHeads(ctx, project)
		if err != nil {
			return err
		}
		out = []domain.AgentVersion{}
		for _, h := range heads {
			if !h.Deleted {
				out = append(out, h)
			}
		}
		return nil
	})
	return out, err
}

// GetAgent returns the live head of one Agent; a deleted or unknown Agent is ErrNotFound.
func (d *AgentDefinitions) GetAgent(ctx context.Context, project domain.ProjectKey, id string) (domain.AgentVersion, error) {
	var out domain.AgentVersion
	err := d.withAgents(ctx, project, func(string) error {
		h, err := d.history(ctx, project, id)
		if err != nil {
			return err
		}
		if out = h.Head(); out.Deleted {
			return domain.ErrNotFound
		}
		return nil
	})
	return out, err
}

func (d *AgentDefinitions) history(ctx context.Context, project domain.ProjectKey, id string) (*domain.AgentHistory, error) {
	if !domain.ValidAgentID(id) {
		return nil, domain.ErrNotFound
	}
	versions, err := d.store.AgentHistory(ctx, project, id)
	if err != nil {
		return nil, err
	}
	return domain.RestoreAgentHistory(versions)
}

// CreateAgent records a new Agent, or brings a deleted one back under its id. An id in use, or
// a present file the Platform has not recorded (for example an invalid one), is ErrExists.
func (d *AgentDefinitions) CreateAgent(ctx context.Context, project domain.ProjectKey, a domain.Agent) (domain.AgentVersion, error) {
	if a.ID == "" {
		a.ID = domain.SlugFromName(a.Name)
	}
	if a.Status == "" {
		a.Status = domain.AgentActive
	}
	if err := a.Validate(); err != nil {
		return domain.AgentVersion{}, err
	}
	var out domain.AgentVersion
	err := d.withAgents(ctx, project, func(root string) error {
		if _, present, err := d.files.ReadAgent(ctx, root, a.ID); err != nil {
			return err
		} else if present {
			return fmt.Errorf("%w: agent %s", domain.ErrExists, a.ID)
		}
		now := d.now().UTC()
		h, err := d.history(ctx, project, a.ID)
		switch {
		case errors.Is(err, domain.ErrNotFound):
			if h, err = domain.NewAgentHistory(a, now); err != nil {
				return err
			}
			out = h.Head()
		case err != nil:
			return err
		default:
			head := h.Head()
			if !head.Deleted {
				return fmt.Errorf("%w: agent %s", domain.ErrExists, a.ID)
			}
			if out, err = h.Recreate(head.Revision, a, now); err != nil {
				return err
			}
		}
		return d.commit(ctx, project, root, out)
	})
	return out, err
}

// UpdateAgent applies a patch made against revision expected. A patch that changes nothing
// returns the head unchanged, with no write and no Event.
func (d *AgentDefinitions) UpdateAgent(ctx context.Context, project domain.ProjectKey, id string, expected int, patch domain.AgentPatch) (domain.AgentVersion, error) {
	var out domain.AgentVersion
	err := d.withAgents(ctx, project, func(root string) error {
		h, err := d.editable(ctx, project, root, id)
		if err != nil {
			return err
		}
		v, changed, err := h.Update(expected, patch, d.now().UTC())
		if err != nil || !changed {
			out = v
			return err
		}
		out = v
		return d.commit(ctx, project, root, v)
	})
	return out, err
}

// DeleteAgent removes the file and records a tombstone, made against revision expected. An
// Agent that a valid Workflow still names is a conflict: disable it instead.
func (d *AgentDefinitions) DeleteAgent(ctx context.Context, project domain.ProjectKey, id string, expected int) error {
	return d.withAgents(ctx, project, func(root string) error {
		h, err := d.editable(ctx, project, root, id)
		if err != nil {
			return err
		}
		if head := h.Head(); head.Revision != expected {
			return fmt.Errorf("%w: agent %s is at revision %d", domain.ErrConflict, id, head.Revision)
		}
		refs, err := d.files.AgentReferences(ctx, root, id)
		if err != nil {
			return err
		}
		if len(refs) > 0 {
			return fmt.Errorf("%w: agent %s is used by a Workflow", domain.ErrConflict, id)
		}
		if err := h.Delete(expected, d.now().UTC()); err != nil {
			return err
		}
		return d.commit(ctx, project, root, h.Head())
	})
}

// editable returns a live Agent's history whose file still holds its recorded head.
func (d *AgentDefinitions) editable(ctx context.Context, project domain.ProjectKey, root, id string) (*domain.AgentHistory, error) {
	h, err := d.history(ctx, project, id)
	if err != nil {
		return nil, err
	}
	head := h.Head()
	if head.Deleted {
		return nil, fmt.Errorf("%w: agent %s", domain.ErrDeleted, id)
	}
	f, present, err := d.files.ReadAgent(ctx, root, id)
	if err != nil {
		return nil, err
	}
	if !present || f.Err != nil || domain.HashAgent(f.Agent) != head.Hash {
		return nil, fmt.Errorf("%w: agent %s has an unrecorded edit on disk", domain.ErrConflict, id)
	}
	return h, nil
}

// commit writes or removes the file, then records the revision and its Event.
func (d *AgentDefinitions) commit(ctx context.Context, project domain.ProjectKey, root string, v domain.AgentVersion) error {
	var err error
	if v.Deleted {
		err = d.files.RemoveAgent(ctx, root, v.Definition.ID)
	} else {
		err = d.files.WriteAgent(ctx, root, v.Definition)
	}
	if err != nil {
		return err
	}
	return d.store.AppendAgent(ctx, project, v, agentChange(v.Definition.ID, "", v.RecordedAt))
}
