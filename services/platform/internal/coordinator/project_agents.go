package coordinator

import (
	"context"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

// agentCall authorizes the Project, runs fn and authorizes again: a committed write stays
// committed if authority is lost before its response, but the response is withheld.
// defs is a trusted composition dependency, never supplied by a client.
func agentCall[T any](ctx context.Context, a *ProjectAccess, project domain.ProjectKey, defs *AgentDefinitions, fn func() (T, error)) (T, error) {
	var zero T
	by, err := a.authorize(ctx, project)
	if err != nil {
		return zero, err
	}
	if defs == nil {
		return zero, domain.ErrInvalid
	}
	out, err := fn()
	if err != nil {
		return zero, err
	}
	current, err := a.authorize(ctx, project)
	if err != nil {
		return zero, err
	}
	if current.ID != by.ID {
		return zero, domain.ErrNotPermitted
	}
	return out, nil
}

func (a *ProjectAccess) Agents(ctx context.Context, project domain.ProjectKey, defs *AgentDefinitions) ([]domain.AgentVersion, error) {
	return agentCall(ctx, a, project, defs, func() ([]domain.AgentVersion, error) { return defs.ListAgents(ctx, project) })
}

func (a *ProjectAccess) Agent(ctx context.Context, project domain.ProjectKey, id string, defs *AgentDefinitions) (domain.AgentVersion, error) {
	return agentCall(ctx, a, project, defs, func() (domain.AgentVersion, error) { return defs.GetAgent(ctx, project, id) })
}

func (a *ProjectAccess) CreateAgent(ctx context.Context, project domain.ProjectKey, agent domain.Agent, defs *AgentDefinitions) (domain.AgentVersion, error) {
	return agentCall(ctx, a, project, defs, func() (domain.AgentVersion, error) { return defs.CreateAgent(ctx, project, agent) })
}

func (a *ProjectAccess) UpdateAgent(ctx context.Context, project domain.ProjectKey, id string, expected int, patch domain.AgentPatch, defs *AgentDefinitions) (domain.AgentVersion, error) {
	return agentCall(ctx, a, project, defs, func() (domain.AgentVersion, error) { return defs.UpdateAgent(ctx, project, id, expected, patch) })
}

func (a *ProjectAccess) DeleteAgent(ctx context.Context, project domain.ProjectKey, id string, expected int, defs *AgentDefinitions) error {
	_, err := agentCall(ctx, a, project, defs, func() (struct{}, error) { return struct{}{}, defs.DeleteAgent(ctx, project, id, expected) })
	return err
}
