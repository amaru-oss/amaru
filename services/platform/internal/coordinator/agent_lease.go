package coordinator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

// Lease grant of an agent.run Step (ADR-0082 decisions 3 and 4). The Assignment carries an
// AgentTask built from the Step's Agent snapshot, its prompt input and its stored context, with
// the Worktree named by domain.AgentWorktree. A Step that writes to its Worktree is not leased
// while another agent.run Step on the same Worktree is leased or running, and no agent Step is
// leased beside a writer; read-only Steps may overlap. The check runs under assignMu with the
// rest of the lease decision, so two sessions cannot both pass it.
//
// Not implemented: the Worker does not yet report the agent's output or the Confinement it
// applied (ADR-0082 decisions 5.5 and 5.6; follow-up of #127).

// agentTask returns the AgentTask of the queued Step ref, nil for a Step that is not agent.run, or
// the reason it must wait.
func (c *Coordinator) agentTask(ctx context.Context, ref ports.StepRef, active []ports.StepRef) (*ports.AgentTask, string, error) {
	e, steps, err := c.store.Get(ctx, ref.ExecutionID)
	if err != nil {
		return nil, "", fmt.Errorf("read step %s: %w", ref.StepID, err)
	}
	i := slices.IndexFunc(steps, func(s domain.StepExecution) bool { return s.ID == ref.StepID })
	if i < 0 || steps[i].Capability != string(domain.CapabilityAgentRun) {
		return nil, "", nil
	}
	st := steps[i]
	key, branch, err := domain.AgentWorktree(e)
	if st.Agent == nil || err != nil {
		return nil, domain.ReasonAgentTaskUnavailable, nil
	}
	busy, err := c.worktreeBusy(ctx, st, key, active)
	if err != nil || busy {
		return nil, domain.ReasonWorktreeBusy, err
	}
	var in map[string]string
	if err := json.Unmarshal(st.InputsJSON, &in); err != nil || in[domain.AgentRunPromptInput] == "" {
		return nil, domain.ReasonAgentTaskUnavailable, nil
	}
	if c.contexts == nil {
		return nil, domain.ReasonAgentTaskUnavailable, nil
	}
	sc, err := c.contexts.Get(ctx, e.ID, st.ID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ReasonAgentTaskUnavailable, nil
	}
	if err != nil {
		return nil, "", fmt.Errorf("read the context of step %s: %w", st.ID, err)
	}
	a := st.Agent
	return &ports.AgentTask{
		ProviderID: a.ProviderID, Model: a.Model, Prompt: in[domain.AgentRunPromptInput],
		ContextDocument: sc.Document, ContextHash: sc.Hash,
		WorktreeWrite: a.WorktreeWrite, WorktreeCommands: slices.Clone(a.WorktreeCommands),
		// No MCP servers until tool scope exists (ADR-0082 decision 7, #113).
		WorktreeKey: key, WorktreeBranch: branch,
	}, "", nil
}

// worktreeBusy reports whether st may not take the Worktree key now: it writes and another agent
// Step holds the Worktree, or a Step that writes holds it.
func (c *Coordinator) worktreeBusy(ctx context.Context, st domain.StepExecution, key string, active []ports.StepRef) (bool, error) {
	read := map[string][]domain.StepExecution{}
	keys := map[string]string{}
	for _, r := range active {
		steps, ok := read[r.ExecutionID]
		if !ok {
			e, all, err := c.store.Get(ctx, r.ExecutionID)
			if err != nil {
				return false, fmt.Errorf("read active step %s: %w", r.StepID, err)
			}
			steps = all
			read[r.ExecutionID] = all
			keys[r.ExecutionID], _, _ = domain.AgentWorktree(e)
		}
		if keys[r.ExecutionID] != key {
			continue
		}
		for _, o := range steps {
			if o.ID == r.StepID && o.ID != st.ID && o.Agent != nil && o.Capability == string(domain.CapabilityAgentRun) &&
				(st.Agent.WorktreeWrite || o.Agent.WorktreeWrite) {
				return true, nil
			}
		}
	}
	return false, nil
}
