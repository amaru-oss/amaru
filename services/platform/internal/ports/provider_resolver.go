package ports

import (
	"context"
	"errors"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

// ErrProviderUnavailable: no agent Provider the Agent accepts is available here. The Step is
// refused with ReasonProviderUnavailable.
var ErrProviderUnavailable = errors.New("no agent provider is available")

// ReasonProviderUnavailable is the refusal reason recorded on a Step when no Provider resolves.
const ReasonProviderUnavailable = "provider.unavailable"

// ProviderChoice is the agent Provider a Step runs with and how it was chosen.
type ProviderChoice struct {
	ID         string
	Resolution domain.Resolution
	Isolation  domain.ToolIsolation
	Limits     AgentLimits
}

// ProviderResolver chooses the agent Provider of a Step when it is submitted (ADR-0082 decision
// 2). The Coordinator records the choice on the Step's Agent snapshot. Preference and fallback
// rules beyond the first available preferred Provider are FEAT-AGT-002 (#112).
type ProviderResolver interface {
	// Resolve returns the Provider for an Agent's ordered preference; an empty preference means
	// any available Provider. It returns ErrProviderUnavailable when none fits.
	Resolve(ctx context.Context, preference []string) (ProviderChoice, error)
}
