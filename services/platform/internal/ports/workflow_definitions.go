package ports

import (
	"context"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

// WorkflowStore keeps the Platform-recorded revision history of each Project Workflow
// (ADR-0074 §3), with the same contract as AgentStore.
type WorkflowStore interface {
	// WorkflowHistory returns every recorded revision of one Workflow, oldest first, or ErrNotFound.
	WorkflowHistory(ctx context.Context, project domain.ProjectKey, id string) ([]domain.WorkflowVersion, error)
	// WorkflowHeads returns the latest revision of every Workflow recorded in the Project,
	// tombstones included, ordered by id.
	WorkflowHeads(ctx context.Context, project domain.ProjectKey) ([]domain.WorkflowVersion, error)
	// AppendWorkflow records v as the next revision with its workflow.changed Event, in one
	// transaction. v.Revision must be exactly one past the recorded head, otherwise ErrConflict
	// and nothing is written. An invalid version or change is ErrInvalid.
	AppendWorkflow(ctx context.Context, project domain.ProjectKey, v domain.WorkflowVersion, change domain.ChangeEvent) error
}

// ValidWorkflowAppend checks the shape every WorkflowStore requires, before any write.
func ValidWorkflowAppend(project domain.ProjectKey, v domain.WorkflowVersion, change domain.ChangeEvent) error {
	if !project.Valid() || v.Revision < 1 || v.RecordedAt.IsZero() || v.CreatedAt.IsZero() || v.Hash != domain.HashWorkflow(v.Definition) {
		return domain.ErrInvalid
	}
	if err := v.Definition.Validate(); err != nil {
		return err
	}
	if err := change.Validate(); err != nil {
		return err
	}
	if change.Type != domain.ChangeWorkflow || change.ResourceType != "workflow" || change.ResourceID != v.Definition.ID {
		return domain.ErrInvalid
	}
	return nil
}

// WorkflowFile is one .amaru/workflows/<id>.yaml entry, with the same reporting rules as
// AgentFile. Source holds the file's bytes when it could be read.
type WorkflowFile struct {
	ID       string
	Workflow domain.Workflow
	Source   []byte
	Hash     string
	Err      error
}

// WorkflowFiles reads and writes Workflow definition files under a canonical clone root, with
// the same rules as AgentFiles.
type WorkflowFiles interface {
	ReadWorkflows(ctx context.Context, root string) ([]WorkflowFile, error)
	ReadWorkflow(ctx context.Context, root, id string) (WorkflowFile, bool, error)
	WriteWorkflow(ctx context.Context, root string, w domain.Workflow) error
	RemoveWorkflow(ctx context.Context, root, id string) error
}
