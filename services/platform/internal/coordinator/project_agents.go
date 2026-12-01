package coordinator

import (
	"context"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

// definitionCall authorizes the Project, runs fn and authorizes again: a committed write stays
// committed if authority is lost before its response, but the response is withheld. The
// definitions service is a trusted composition dependency, never supplied by a client; ready is
// false when it is missing.
func definitionCall[T any](ctx context.Context, a *ProjectAccess, project domain.ProjectKey, ready bool, fn func() (T, error)) (T, error) {
	var zero T
	by, err := a.authorize(ctx, project)
	if err != nil {
		return zero, err
	}
	if !ready {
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
	return definitionCall(ctx, a, project, defs != nil, func() ([]domain.AgentVersion, error) { return defs.ListAgents(ctx, project) })
}

func (a *ProjectAccess) Agent(ctx context.Context, project domain.ProjectKey, id string, defs *AgentDefinitions) (domain.AgentVersion, error) {
	return definitionCall(ctx, a, project, defs != nil, func() (domain.AgentVersion, error) { return defs.GetAgent(ctx, project, id) })
}

func (a *ProjectAccess) CreateAgent(ctx context.Context, project domain.ProjectKey, agent domain.Agent, defs *AgentDefinitions) (domain.AgentVersion, error) {
	return definitionCall(ctx, a, project, defs != nil, func() (domain.AgentVersion, error) { return defs.CreateAgent(ctx, project, agent) })
}

func (a *ProjectAccess) UpdateAgent(ctx context.Context, project domain.ProjectKey, id string, expected int, patch domain.AgentPatch, defs *AgentDefinitions) (domain.AgentVersion, error) {
	return definitionCall(ctx, a, project, defs != nil, func() (domain.AgentVersion, error) { return defs.UpdateAgent(ctx, project, id, expected, patch) })
}

func (a *ProjectAccess) DeleteAgent(ctx context.Context, project domain.ProjectKey, id string, expected int, defs *AgentDefinitions) error {
	_, err := definitionCall(ctx, a, project, defs != nil, func() (struct{}, error) { return struct{}{}, defs.DeleteAgent(ctx, project, id, expected) })
	return err
}

func (a *ProjectAccess) Workflows(ctx context.Context, project domain.ProjectKey, defs *WorkflowDefinitions) ([]domain.WorkflowVersion, error) {
	return definitionCall(ctx, a, project, defs != nil, func() ([]domain.WorkflowVersion, error) { return defs.ListWorkflows(ctx, project) })
}

// WorkflowDefinition is the working-tree definition the Workflow API serves; Workflow reads a
// committed definition for runs.
func (a *ProjectAccess) WorkflowDefinition(ctx context.Context, project domain.ProjectKey, id string, defs *WorkflowDefinitions) (domain.WorkflowVersion, error) {
	return definitionCall(ctx, a, project, defs != nil, func() (domain.WorkflowVersion, error) { return defs.GetWorkflow(ctx, project, id) })
}

func (a *ProjectAccess) WorkflowSource(ctx context.Context, project domain.ProjectKey, id string, defs *WorkflowDefinitions) ([]byte, error) {
	return definitionCall(ctx, a, project, defs != nil, func() ([]byte, error) { return defs.WorkflowSource(ctx, project, id) })
}

func (a *ProjectAccess) CreateWorkflow(ctx context.Context, project domain.ProjectKey, w domain.Workflow, defs *WorkflowDefinitions) (domain.WorkflowVersion, error) {
	return definitionCall(ctx, a, project, defs != nil, func() (domain.WorkflowVersion, error) { return defs.CreateWorkflow(ctx, project, w) })
}

func (a *ProjectAccess) UpdateWorkflow(ctx context.Context, project domain.ProjectKey, id string, expected int, patch domain.WorkflowPatch, defs *WorkflowDefinitions) (domain.WorkflowVersion, error) {
	return definitionCall(ctx, a, project, defs != nil, func() (domain.WorkflowVersion, error) { return defs.UpdateWorkflow(ctx, project, id, expected, patch) })
}

func (a *ProjectAccess) DeleteWorkflow(ctx context.Context, project domain.ProjectKey, id string, expected int, defs *WorkflowDefinitions) error {
	_, err := definitionCall(ctx, a, project, defs != nil, func() (struct{}, error) { return struct{}{}, defs.DeleteWorkflow(ctx, project, id, expected) })
	return err
}
