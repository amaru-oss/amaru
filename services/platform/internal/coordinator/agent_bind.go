package coordinator

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

// Agent Steps (ADR-0082 decisions 1, 2 and 6). An agent Workflow step becomes a Step with the
// agent.run Capability and its prompt as the "prompt" input. At Submit, before Policy, the
// Coordinator resolves the step's Agent to its latest recorded revision, chooses the agent
// Provider through the ProviderResolver, checks the Agent's scope against what that Provider can
// enforce, records the Agent snapshot on the Step and assembles its context, which CreateOnce
// stores with the Step. Anything that cannot be met ends the Step refused, with a reason that
// starts with a stable code, before it is queued.
// Binding comes before Policy, so a Step that Policy then refuses or holds for an Approval keeps
// its snapshot and context: the record of what would have run.
//
// Not implemented: Teams (no Team exists on the Platform, so a Team step is refused), Provider
// fallback and availability checks (#112, #131), the Work Item intent in the context (the
// Execution records its WorkItemID, but no Work Item text is read), and an Event for a refused
// Step (#190). The Lease grant hands a bound Step to a Worker (agent_lease.go); amaru serve does
// not compose a Worker that runs agent.run yet (ADR-0082 slice 3), so there a queued agent Step
// waits for one.

// Refusal codes of agent Steps, recorded at the start of the Step's reason.
const (
	ReasonAgentUnavailable = "agent.unavailable"
	ReasonTeamUnsupported  = "team.unsupported"
)

// AgentSpec names the Agent of an agent.run Step: an Agent id, or a Team and Role.
type AgentSpec struct {
	AgentID string `json:"agentId,omitempty"`
	TeamID  string `json:"teamId,omitempty"`
	Role    string `json:"role,omitempty"`
}

// WithAgents sets where Agent revisions are read. Without it no Agent exists, so every agent
// Step is refused.
func WithAgents(s ports.AgentStore) Option { return func(c *Coordinator) { c.agents = s } }

// WithProviderResolver sets how agent Providers are chosen. Without it no Provider is available,
// so every agent Step is refused.
func WithProviderResolver(r ports.ProviderResolver) Option {
	return func(c *Coordinator) { c.providers = r }
}

// refused is a refusal of a Step: a code and the text after it.
type refused struct{ code, detail string }

func (r refused) reason() string { return r.code + ": " + r.detail }

// bindAgent binds the Agent snapshot of a pending agent.run Step and returns its context, or the
// refusal of the Step, or an error that fails the Submit (a store failure).
func (c *Coordinator) bindAgent(ctx context.Context, projectID string, st *domain.StepExecution, a AgentSpec, skills []domain.ContextSkill, now time.Time) (*domain.StepContext, *refused, error) {
	if a.TeamID != "" {
		return nil, &refused{ReasonTeamUnsupported, fmt.Sprintf("team %s role %s: Teams do not exist yet", a.TeamID, a.Role)}, nil
	}
	if c.agents == nil {
		return nil, &refused{ReasonAgentUnavailable, fmt.Sprintf("agent %s: no agents are configured", a.AgentID)}, nil
	}
	versions, err := c.agents.AgentHistory(ctx, domain.ProjectKey(projectID), a.AgentID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, &refused{ReasonAgentUnavailable, fmt.Sprintf("agent %s is not recorded in the project", a.AgentID)}, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("agent %s: %w", a.AgentID, err)
	}
	h, err := domain.RestoreAgentHistory(versions)
	if err != nil {
		return nil, nil, fmt.Errorf("agent %s: %w", a.AgentID, err)
	}
	head := h.Head()
	switch {
	case head.Deleted:
		return nil, &refused{ReasonAgentUnavailable, fmt.Sprintf("agent %s is deleted", a.AgentID)}, nil
	case head.Definition.Status != domain.AgentActive:
		return nil, &refused{ReasonAgentUnavailable, fmt.Sprintf("agent %s is %s", a.AgentID, head.Definition.Status)}, nil
	}
	if c.providers == nil {
		return nil, &refused{ports.ReasonProviderUnavailable, "no agent providers are configured"}, nil
	}
	choice, err := c.providers.Resolve(ctx, head.Definition.ProviderPreference)
	if errors.Is(err, ports.ErrProviderUnavailable) {
		return nil, &refused{ports.ReasonProviderUnavailable, fmt.Sprintf("agent %s: %v", a.AgentID, err)}, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("agent %s: %w", a.AgentID, err)
	}
	// MCP servers are never passed to agent Steps yet (ADR-0082 decision 7).
	if code := choice.Limits.Refusal(head.Definition.WorktreeWrite, len(head.Definition.WorktreeCommands), 0); code != "" {
		return nil, &refused{code, fmt.Sprintf("agent %s: provider %s cannot enforce what the agent asks for", a.AgentID, choice.ID)}, nil
	}
	uses := make([]domain.SkillUse, len(skills))
	for i, s := range skills {
		uses[i] = s.Use
	}
	snap, err := head.Resolve(choice.ID, choice.Resolution, choice.Isolation, uses)
	if err != nil {
		return nil, nil, fmt.Errorf("agent %s: %w", a.AgentID, err)
	}
	if err := st.BindAgent(snap); err != nil {
		return nil, nil, err
	}
	built, err := domain.AssembleContext(domain.ContextInput{Agent: st.Agent, Skills: skills})
	if err != nil {
		return nil, nil, fmt.Errorf("context of step %s: %w", st.ID, err)
	}
	return &domain.StepContext{
		ExecutionID: st.ExecutionID, StepID: st.ID, Format: domain.ContextFormat, Hash: built.Hash,
		Document: built.Document, Items: built.Items, CreatedAt: now,
	}, nil, nil
}
