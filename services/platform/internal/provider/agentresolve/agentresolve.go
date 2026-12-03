// Package agentresolve chooses the agent Provider of a Step from the Providers a Platform
// registers (ADR-0082 decision 2). It implements ports.ProviderResolver.
//
// Implemented: the first registered Provider in the Agent's preference order (resolution
// "preference"); with no preference, the first registered Provider (resolution "default", the
// Agent contract's "empty means any available"). Not implemented: fallback when every preferred
// Provider is missing, and availability beyond registration (health, executable present). Both
// are FEAT-AGT-002 (#112) and FEAT-CAP-005 (#131); until then an unmet preference is refused.
package agentresolve

import (
	"context"
	"fmt"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

// Resolver chooses among registered agent Providers.
type Resolver struct {
	order []ports.AgentProvider
	byID  map[string]ports.AgentProvider
}

// New registers providers; their order is the default order. A duplicate name is an error.
func New(providers ...ports.AgentProvider) (*Resolver, error) {
	r := &Resolver{byID: map[string]ports.AgentProvider{}}
	for _, p := range providers {
		if _, dup := r.byID[p.Name()]; dup {
			return nil, fmt.Errorf("%w: agent provider %q registered twice", domain.ErrInvalid, p.Name())
		}
		r.byID[p.Name()] = p
		r.order = append(r.order, p)
	}
	return r, nil
}

// Resolve implements ports.ProviderResolver.
func (r *Resolver) Resolve(_ context.Context, preference []string) (ports.ProviderChoice, error) {
	if len(preference) == 0 {
		if len(r.order) == 0 {
			return ports.ProviderChoice{}, ports.ErrProviderUnavailable
		}
		return choice(r.order[0], domain.ResolutionDefault), nil
	}
	for _, id := range preference {
		if p, ok := r.byID[id]; ok {
			return choice(p, domain.ResolutionPreference), nil
		}
	}
	return ports.ProviderChoice{}, fmt.Errorf("%w: none of %v is registered", ports.ErrProviderUnavailable, preference)
}

func choice(p ports.AgentProvider, res domain.Resolution) ports.ProviderChoice {
	return ports.ProviderChoice{ID: p.Name(), Resolution: res, Isolation: p.Isolation(), Limits: p.Limits()}
}
