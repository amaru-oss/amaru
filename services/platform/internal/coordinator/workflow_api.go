package coordinator

import (
	"context"
	"errors"
	"fmt"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

// The Workflow API follows the Agent API rules (agent_api.go): every call runs under the Project's
// Workflow lock after a rescan; a stale revision, an edit of a deleted Workflow or a file that no
// longer holds the recorded head is a conflict with nothing written and no Event. Runs are
// unaffected: RunWorkflow pins committed definitions (owner decision 2026-11-30).

func (d *WorkflowDefinitions) withWorkflows(ctx context.Context, project domain.ProjectKey, fn func(root string) error) error {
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

func (d *WorkflowDefinitions) history(ctx context.Context, project domain.ProjectKey, id string) (*domain.WorkflowHistory, error) {
	if !domain.ValidWorkflowID(id) {
		return nil, domain.ErrNotFound
	}
	versions, err := d.store.WorkflowHistory(ctx, project, id)
	if err != nil {
		return nil, err
	}
	return domain.RestoreWorkflowHistory(versions)
}

// ListWorkflows returns the live head of every Workflow, ordered by id.
func (d *WorkflowDefinitions) ListWorkflows(ctx context.Context, project domain.ProjectKey) ([]domain.WorkflowVersion, error) {
	var out []domain.WorkflowVersion
	err := d.withWorkflows(ctx, project, func(string) error {
		heads, err := d.store.WorkflowHeads(ctx, project)
		if err != nil {
			return err
		}
		out = []domain.WorkflowVersion{}
		for _, h := range heads {
			if !h.Deleted {
				out = append(out, h)
			}
		}
		return nil
	})
	return out, err
}

// GetWorkflow returns the live head of one Workflow; a deleted or unknown one is ErrNotFound.
func (d *WorkflowDefinitions) GetWorkflow(ctx context.Context, project domain.ProjectKey, id string) (domain.WorkflowVersion, error) {
	var out domain.WorkflowVersion
	err := d.withWorkflows(ctx, project, func(string) error {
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

// WorkflowSource returns the file's bytes as stored, valid or not, so an invalid edit can be
// seen and fixed. An absent or unreadable file is ErrNotFound.
func (d *WorkflowDefinitions) WorkflowSource(ctx context.Context, project domain.ProjectKey, id string) ([]byte, error) {
	if !domain.ValidWorkflowID(id) {
		return nil, domain.ErrNotFound
	}
	var out []byte
	err := d.withWorkflows(ctx, project, func(root string) error {
		f, present, err := d.files.ReadWorkflow(ctx, root, id)
		if err != nil {
			return err
		}
		if !present || f.Source == nil {
			return domain.ErrNotFound
		}
		out = f.Source
		return nil
	})
	return out, err
}

// CreateWorkflow records a new Workflow, or brings a deleted one back under its id. An id in use,
// or a present file the Platform has not recorded, is ErrExists.
func (d *WorkflowDefinitions) CreateWorkflow(ctx context.Context, project domain.ProjectKey, w domain.Workflow) (domain.WorkflowVersion, error) {
	if w.ID == "" {
		w.ID = domain.SlugFromName(w.Name)
	}
	if w.Status == "" {
		w.Status = domain.WorkflowActive
	}
	if w.Type == "" {
		w.Type = domain.WorkflowPipeline
	}
	if err := w.Validate(); err != nil {
		return domain.WorkflowVersion{}, err
	}
	var out domain.WorkflowVersion
	err := d.withWorkflows(ctx, project, func(root string) error {
		if _, present, err := d.files.ReadWorkflow(ctx, root, w.ID); err != nil {
			return err
		} else if present {
			return fmt.Errorf("%w: workflow %s", domain.ErrExists, w.ID)
		}
		now := d.now().UTC()
		h, err := d.history(ctx, project, w.ID)
		switch {
		case errors.Is(err, domain.ErrNotFound):
			if h, err = domain.NewWorkflowHistory(w, now); err != nil {
				return err
			}
			out = h.Head()
		case err != nil:
			return err
		default:
			head := h.Head()
			if !head.Deleted {
				return fmt.Errorf("%w: workflow %s", domain.ErrExists, w.ID)
			}
			if out, err = h.Recreate(head.Revision, w, now); err != nil {
				return err
			}
		}
		return d.commit(ctx, project, root, out)
	})
	return out, err
}

// UpdateWorkflow applies a patch made against revision expected; a patch that changes nothing
// returns the head with no write and no Event.
func (d *WorkflowDefinitions) UpdateWorkflow(ctx context.Context, project domain.ProjectKey, id string, expected int, patch domain.WorkflowPatch) (domain.WorkflowVersion, error) {
	var out domain.WorkflowVersion
	err := d.withWorkflows(ctx, project, func(root string) error {
		h, err := d.editable(ctx, project, root, id)
		if err != nil {
			return err
		}
		v, changed, err := h.Update(expected, patch, d.now().UTC())
		out = v
		if err != nil || !changed {
			return err
		}
		return d.commit(ctx, project, root, v)
	})
	return out, err
}

// DeleteWorkflow removes the file and records a tombstone made against revision expected.
// Executions keep their pinned snapshots.
func (d *WorkflowDefinitions) DeleteWorkflow(ctx context.Context, project domain.ProjectKey, id string, expected int) error {
	return d.withWorkflows(ctx, project, func(root string) error {
		h, err := d.editable(ctx, project, root, id)
		if err != nil {
			return err
		}
		if err := h.Delete(expected, d.now().UTC()); err != nil {
			return err
		}
		return d.commit(ctx, project, root, h.Head())
	})
}

func (d *WorkflowDefinitions) editable(ctx context.Context, project domain.ProjectKey, root, id string) (*domain.WorkflowHistory, error) {
	h, err := d.history(ctx, project, id)
	if err != nil {
		return nil, err
	}
	head := h.Head()
	if head.Deleted {
		return nil, fmt.Errorf("%w: workflow %s", domain.ErrDeleted, id)
	}
	f, present, err := d.files.ReadWorkflow(ctx, root, id)
	if err != nil {
		return nil, err
	}
	if !present || f.Err != nil || domain.HashWorkflow(f.Workflow) != head.Hash {
		return nil, fmt.Errorf("%w: workflow %s has an unrecorded edit on disk", domain.ErrConflict, id)
	}
	return h, nil
}

func (d *WorkflowDefinitions) commit(ctx context.Context, project domain.ProjectKey, root string, v domain.WorkflowVersion) error {
	var err error
	if v.Deleted {
		err = d.files.RemoveWorkflow(ctx, root, v.Definition.ID)
	} else {
		err = d.files.WriteWorkflow(ctx, root, v.Definition)
	}
	if err != nil {
		return err
	}
	return d.store.AppendWorkflow(ctx, project, v, workflowChange(v.Definition.ID, "", v.RecordedAt))
}
