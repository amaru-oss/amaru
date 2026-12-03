package ports

import (
	"context"
	"fmt"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

// ContextStore keeps the context assembled for each Step: the Evidence of what an Agent was told
// (FEAT-SKL-002). A record is written once and never changes.
type ContextStore interface {
	// Record stores c. Recording the same Step again with the same document is a no-op that
	// returns the stored record; another document returns domain.ErrConflict, so the Evidence of a
	// Step never changes. An invalid record returns domain.ErrInvalid.
	Record(ctx context.Context, c domain.StepContext) (domain.StepContext, error)
	// Get returns the context of the Step, or domain.ErrNotFound.
	Get(ctx context.Context, executionID, stepID string) (domain.StepContext, error)
}

// ValidStepContexts checks the contexts ExecutionStore.CreateOnce records with a new Execution:
// each valid, of that Execution, of one of its Steps (steps), and at most one per Step.
func ValidStepContexts(executionID string, steps map[string]bool, contexts []domain.StepContext) error {
	seen := map[string]bool{}
	for _, c := range contexts {
		if err := c.Validate(); err != nil {
			return err
		}
		if c.ExecutionID != executionID || !steps[c.StepID] || seen[c.StepID] {
			return fmt.Errorf("%w: context of step %q does not belong to execution %s", domain.ErrInvalid, c.StepID, executionID)
		}
		seen[c.StepID] = true
	}
	return nil
}
