package ports

import (
	"context"
	"fmt"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

// ExecutionChange is one atomic write: every listed row is changed and every event appended, or
// nothing is. The Version of each Execution and Step is the version it was read at; the store
// refuses the whole change when any of them is stale.
type ExecutionChange struct {
	Capture *domain.ResultCapture // result receipt + reports + pending publication references, atomic with Steps/Events
	// CheckSteps validates read-only Step versions in the same transaction as the write.
	// It neither changes those rows nor advances their versions.
	CheckSteps []domain.StepExecution
	Execution  *domain.Execution       // optional
	Steps      []domain.StepExecution  // optional
	Events     []domain.ExecutionEvent // appended in order; Seq and ExecutionID are set by the store
	// Command, when set, is stored in the same write. A record with the same Name and Key makes
	// the whole write fail with domain.ErrDuplicateCommand.
	Command *domain.CommandRecord
	// Approvals are Approvals of this Execution that change in the same write, each at the
	// version it was read at (an Approval is created by CreateOnce, never here). The store
	// records the audit event of each change in the same write.
	Approvals []domain.Approval
}

// ExecutionStore keeps Executions, their Steps and their event log in the Platform store
// (ADR-0042). A write returns only after it is durable, so a caller that acknowledges after a
// successful write never acknowledges a transition a crash can lose.
type ExecutionStore interface {
	// Create stores a new Execution with its Steps, all at version 1, in one write. It returns
	// domain.ErrExists when the Execution id is stored, domain.ErrInvalid when a Step does not
	// belong to the Execution.
	Create(ctx context.Context, e domain.Execution, steps []domain.StepExecution) (domain.Execution, []domain.StepExecution, error)
	// CreateOnce is Create plus the command record, in one write. It returns
	// domain.ErrDuplicateCommand, and writes nothing, when the record's Name and Key are stored.
	//
	// contexts are the assembled contexts of Steps in steps (ADR-0082 decision 2), recorded in the
	// same write so a Step is never queued without the context it will run with; each must be
	// valid (domain.StepContext.Validate) and name a Step in steps at most once. The ContextStore
	// of the same backend reads them.
	//
	// approvals are stored with the Execution, at version 1, each with its `approval.requested`
	// audit event in the same write; each must be requested and gate a Step in steps.
	CreateOnce(ctx context.Context, rec domain.CommandRecord, e domain.Execution, steps []domain.StepExecution, contexts []domain.StepContext, approvals ...domain.Approval) (domain.Execution, []domain.StepExecution, error)
	CommandReader

	// Commit applies the change and returns the stored rows with their new versions (the
	// Execution, if any, then the Steps in the order given) and the appended events with their Seq.
	// It returns domain.ErrConflict when any version is stale and domain.ErrNotFound when a row
	// does not exist; in both cases nothing was written.
	Commit(ctx context.Context, c ExecutionChange) (ExecutionChange, error)
	// Get returns the Execution and its Steps in creation order, or domain.ErrNotFound.
	Get(ctx context.Context, id string) (domain.Execution, []domain.StepExecution, error)
	// ProjectExecutions returns the ids of the Project's Executions, newest first (created time,
	// then id, both descending). An unknown Project has none.
	ProjectExecutions(ctx context.Context, projectID string) ([]string, error)
	// Open returns the id of every Execution that is not in a terminal state, ordered by id.
	Open(ctx context.Context) ([]string, error)
	// Events returns the Execution's log in Seq order.
	Events(ctx context.Context, id string) ([]domain.ExecutionEvent, error)
	// Approval returns the Approval, or domain.ErrNotFound.
	Approval(ctx context.Context, id string) (domain.Approval, error)
	// Approvals returns the Execution's Approvals in request order, or domain.ErrNotFound for an
	// Execution that does not exist.
	Approvals(ctx context.Context, executionID string) ([]domain.Approval, error)
	// ProjectApprovals returns the Project's Approvals in the given state, newest request first
	// (requested time, then id, both descending). An unknown Project has none.
	ProjectApprovals(ctx context.Context, projectID string, state domain.ApprovalState) ([]domain.Approval, error)
	// AuditLog is the log that records every Approval change made through this store.
	AuditLog
	ExecutionQueue
	// ResultCapture returns the committed receipt, including an empty report list.
	ResultCapture(ctx context.Context, attemptID string) (domain.ResultCapture, error)
	// UsageCaptures returns receipts in Step creation order, then capture order.
	UsageCaptures(ctx context.Context, executionID string) ([]domain.ResultCapture, error)
}

// ExecutionID is the one Execution the change and its read-only checks belong to.
// It returns domain.ErrInvalid when the change is empty or spans Executions, because one write
// must keep one Execution's rows and log consistent.
func (c ExecutionChange) ExecutionID() (string, error) {
	id := ""
	if c.Execution != nil {
		id = c.Execution.ID
	}
	for _, st := range append(append([]domain.StepExecution{}, c.Steps...), c.CheckSteps...) {
		if id == "" {
			id = st.ExecutionID
		}
		if st.ExecutionID != id {
			return "", fmt.Errorf("%w: change spans executions %s and %s", domain.ErrInvalid, id, st.ExecutionID)
		}
	}
	if id == "" {
		return "", fmt.Errorf("%w: change names no execution", domain.ErrInvalid)
	}
	return id, nil
}

// StepRef names a Step and its Execution.
// ProjectID and EnvironmentID are the Execution's scopes; they are set by Queued and Active only.
type StepRef struct{ ExecutionID, StepID, ProjectID, EnvironmentID string }

// ExecutionQueue is the part of the store the coordinator uses to hand out work and to find the
// Step a Worker message is about.
type ExecutionQueue interface {
	// Queued returns the Steps in state queued whose Execution is not finished, oldest Execution
	// first, then in Step order, at most limit of them.
	Queued(ctx context.Context, limit int) ([]StepRef, error)
	// Active returns the Steps that hold a slot: state leased or running, in an Execution that is
	// not finished.
	Active(ctx context.Context) ([]StepRef, error)
	// ByAttempt returns the Step that was leased as attemptID, even after its Lease ended, or
	// domain.ErrNotFound.
	ByAttempt(ctx context.Context, attemptID string) (StepRef, error)
}

// CommandReader reads durable outcomes in the authoritative store's (name, key) namespace.
type CommandReader interface {
	Command(ctx context.Context, name, key string) (domain.CommandRecord, error)
}

// ValidateCapture refuses standalone/late enrichment writes: the receipt must
// accompany exactly one accepted Step completion Event and its Step transition. Events of the
// Execution itself (no StepID), such as its own completion committed in the same write, may
// follow it.
func (c ExecutionChange) ValidateCapture(e domain.Execution) error {
	if c.Capture == nil {
		return nil
	}
	if err := c.Capture.Validate(e, c.Steps); err != nil {
		return err
	}
	if len(c.Events) == 0 || c.Events[0].StepID != c.Capture.StepID || !c.Events[0].At.Equal(c.Capture.CapturedAt) {
		return fmt.Errorf("%w: capture needs completion event", domain.ErrInvalid)
	}
	for _, ev := range c.Events[1:] {
		if ev.StepID != "" {
			return fmt.Errorf("%w: capture allows one Step event", domain.ErrInvalid)
		}
	}
	kind := c.Events[0].Kind
	expected := map[domain.StepState]string{domain.StepSucceeded: domain.EventStepSucceeded, domain.StepFailed: domain.EventStepFailed, domain.StepCancelled: domain.EventStepCancelled, domain.StepTimedOut: domain.EventStepTimedOut}
	if expected[c.Steps[0].State] != kind {
		return fmt.Errorf("%w: capture event/state mismatch", domain.ErrInvalid)
	}
	if kind != domain.EventStepSucceeded && kind != domain.EventStepFailed && kind != domain.EventStepCancelled && kind != domain.EventStepTimedOut {
		return fmt.Errorf("%w: capture needs accepted result", domain.ErrInvalid)
	}
	return nil
}
