package coordinator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

// Every mutating command takes an idempotency key (FEAT-EXE-005). The Platform stores the
// command's outcome with the change it made, in one write. A second request with the same
// command name and key does not run again: it returns the stored outcome, and only the outcome
// the first request produced, not the state the Execution has reached since. A key presented with
// a different request is refused (domain.ErrKeyReused), because the key names one request.
//
// The inventory and normalization rules are in docs/engineering/command-idempotency.md.
// Worker messages use attempt/fencing semantics, separately from caller command keys.

// CmdSubmit is the name of Submit in command records.
const CmdSubmit = "execution.submit"

// StepSpec describes one Step of a submitted Execution. Name is unique within the request; the
// Step's id is derived from the Execution id and the name.
type StepSpec struct {
	Name       string `json:"name"`
	Capability string `json:"capability"`
	Inputs     []byte `json:"inputs,omitempty"`
	Idempotent bool   `json:"idempotent,omitempty"`
	// TimeoutSeconds overrides the default wall-clock timeout (FEAT-WFL-004); zero is the default.
	TimeoutSeconds int `json:"timeoutSeconds,omitempty"`
	// Skills are the Skills the Step pins (FEAT-SKL-001); see skill.go. A bad, unknown, changed
	// or untrusted reference ends the Step refused before any Worker sees it.
	Skills []domain.SkillRef `json:"skills,omitempty"`
	// Agent is set exactly when Capability is agent.run; Inputs then carries the prompt
	// (agent_bind.go).
	Agent *AgentSpec `json:"agent,omitempty"`
}

// SubmitRequest creates one Execution. Key is the caller's idempotency key and is required.
type SubmitRequest struct {
	Key string
	// ProjectID is required: every Execution belongs to a Project, and the per-Project limit
	// counts in it. EnvironmentID is optional. Both are opaque ids; neither is checked against a
	// store yet because Projects and Environments are not looked up here.
	ProjectID     string
	EnvironmentID string
	// By is who submits and Trigger how the Execution was started (a domain.Trigger* value; empty
	// is manual). Both are required for Policy: By needs an id, and an Agent, trigger or plugin
	// needs a human sponsor. A request without them is refused, never run unattributed.
	By      domain.Principal
	Trigger string
	// Steps are the Steps to run when no Workflow is given. Exactly one of Steps and Workflow is set.
	Steps []StepSpec
	// Workflow is the definition to run. Submit pins a snapshot of it to the Execution
	// (FEAT-WFL-002) and creates one Step per Workflow step, in Workflow order. A tool or system
	// step runs its Capability and an agent step runs agent.run (agent_bind.go); approval and
	// review steps have no Capability yet, so a Workflow with one is rejected. Revision is the Git commit id the definition was read at,
	// or empty if it was not committed.
	Workflow *domain.Workflow
	Revision string
	// CloneRoot is supplied only by the trusted Workflow source, never a public request.
	CloneRoot string
	// Variables overrides the Workflow's declared variables for this Execution, for example the
	// intent of a Work Item (FEAT-WFL-003). Each name must be declared by the Workflow and each
	// value is at most domain.MaxVarValue characters; a value is refused, never cut. Placeholders
	// in step inputs are replaced before the Steps are created, so a Step's inputs are final.
	// Without a Workflow it must be empty.
	Variables map[string]string
	// WorkItemID is the Work Item the Execution is started for, a ULID, or empty. It keys the
	// Worktree of the agent Steps (ADR-0082 decision 4) and is recorded on the Execution. Submit
	// checks only its form: the caller must have checked that the Work Item exists in the Project
	// (ADR-0076 linking sets it; no public request carries it yet).
	WorkItemID string
}

// Submitted is the outcome of Submit: the Execution and its Steps as created.
type Submitted struct {
	Execution domain.Execution       `json:"execution"`
	Steps     []domain.StepExecution `json:"steps"`
	// Approvals are the requested Approvals of the Steps that wait for a person.
	Approvals []domain.Approval `json:"approvals,omitempty"`
}

// Submit creates an Execution whose Steps are all queued, and wakes Serve. It returns replayed
// true, with the original outcome, when Key was used before with the same Steps.
//
// Every Step Policy allows is queued at once, even when a Workflow gives them an order; edges and
// Approval gates will decide which Steps start queued. A Step Policy does not allow is created
// refused, with the reason (see policy.go), and the Execution is still created so the refusal is
// on record. Nothing finishes an Execution whose Steps are all refused yet: it stays queued.
func (c *Coordinator) Submit(ctx context.Context, req SubmitRequest) (Submitted, bool, error) {
	pin, specs, err := plan(req)
	if err != nil {
		return Submitted{}, false, err
	}
	for _, sp := range specs {
		if err := c.timeouts.Check(sp.TimeoutSeconds); err != nil {
			return Submitted{}, false, fmt.Errorf("step %s: %w", sp.Name, err)
		}
	}
	if req.Trigger == "" {
		req.Trigger = domain.TriggerManual
	}
	// Validate attribution on replay too, before any stored result is read.
	if err := policyRequest(req.By, req.Trigger, req.ProjectID, pin, specs[0].Capability).Validate(); err != nil {
		return Submitted{}, false, err
	}
	// Clone selection is server state, not caller intent: a retry retains the first outcome.
	var intentPin *domain.DefinitionPin
	if pin != nil {
		p := *pin
		p.CloneRoot = ""
		intentPin = &p
	}
	fp, err := fingerprint(struct {
		Project, Environment string
		By                   domain.Principal
		Trigger              string
		Steps                []StepSpec
		Definition           *domain.DefinitionPin
		Variables            map[string]string
		WorkItem             string `json:",omitempty"`
	}{req.ProjectID, req.EnvironmentID, req.By, req.Trigger, specs, intentPin, req.Variables, req.WorkItemID})
	if err != nil {
		return Submitted{}, false, err
	}
	// Two passes: the second only runs when another request with the same key committed between
	// our lookup and our write, and then the lookup finds it.
	for range 2 {
		if out, found, err := replay[Submitted](ctx, c.store, CmdSubmit, req.Key, fp); err != nil || found {
			if err == nil && found {
				err = c.settle(ctx, out.Execution.ID)
			}
			return out, found, err
		}
		now := c.now()
		id := c.newExecutionID()
		// The store creates every row at version 1, so the outcome can be recorded before the write.
		var contexts []domain.StepContext
		out := Submitted{Execution: domain.Execution{ID: id, Version: 1, ProjectID: req.ProjectID, EnvironmentID: req.EnvironmentID, State: domain.ExecQueued, RequestedBy: req.By, Trigger: req.Trigger, Definition: pin, WorkItemID: req.WorkItemID, CreatedAt: now}}
		if hasAgentStep(specs) {
			if _, _, err := domain.AgentWorktree(out.Execution); err != nil {
				return Submitted{}, false, fmt.Errorf("the agent steps of execution %s have no worktree: %w", id, err)
			}
		}
		for _, sp := range specs {
			st := domain.StepExecution{
				ID: id + "." + sp.Name, ExecutionID: id, Version: 1, State: domain.StepPending,
				Capability: sp.Capability, InputsJSON: sp.Inputs, Idempotent: sp.Idempotent, TimeoutSeconds: sp.TimeoutSeconds,
				Skills: sp.Skills,
			}
			skills, err := c.resolveSkills(ctx, req.ProjectID, sp.Skills)
			if err != nil {
				se, ok := domain.IsSkillError(err)
				if !ok {
					return Submitted{}, false, fmt.Errorf("step %s: %w", sp.Name, err)
				}
				if err := st.Refuse(now, se.Error()); err != nil {
					return Submitted{}, false, err
				}
				out.Steps = append(out.Steps, st)
				continue
			}
			if sp.Agent != nil {
				sc, ref, err := c.bindAgent(ctx, req.ProjectID, &st, *sp.Agent, skills, now)
				if err != nil {
					return Submitted{}, false, fmt.Errorf("step %s: %w", sp.Name, err)
				}
				if ref != nil {
					if err := st.Refuse(now, ref.reason()); err != nil {
						return Submitted{}, false, err
					}
					out.Steps = append(out.Steps, st)
					continue
				}
				contexts = append(contexts, *sc)
			}
			preq := policyRequest(req.By, req.Trigger, req.ProjectID, pin, sp.Capability)
			res, err := c.decide(ctx, preq)
			if err != nil {
				return Submitted{}, false, fmt.Errorf("step %s: %w", sp.Name, err)
			}
			switch res.Decision {
			case domain.DecisionAllow:
				err = st.Plan()
			case domain.DecisionRequireApproval:
				var a domain.Approval
				if a, err = c.request(now, out.Execution, &st, req.By); err == nil {
					out.Approvals = append(out.Approvals, a)
				}
			default:
				err = st.Refuse(now, refusal(preq, res))
			}
			if err != nil {
				return Submitted{}, false, err
			}
			out.Steps = append(out.Steps, st)
		}
		result, err := json.Marshal(out)
		if err != nil {
			return Submitted{}, false, fmt.Errorf("encode outcome: %w", err)
		}
		_, _, err = c.store.CreateOnce(ctx, domain.CommandRecord{Name: CmdSubmit, Key: req.Key, Fingerprint: fp, Result: result, At: now}, out.Execution, out.Steps, contexts, out.Approvals...)
		if errors.Is(err, domain.ErrDuplicateCommand) {
			continue
		}
		if err != nil {
			return Submitted{}, false, err
		}
		if err := c.settle(ctx, id); err != nil {
			return Submitted{}, false, err
		}
		c.Wake()
		return out, false, nil
	}
	return Submitted{}, false, fmt.Errorf("submit %q: command record vanished after a duplicate", req.Key)
}

// replay returns the stored outcome of the command and true when (name, key) was recorded, or
// domain.ErrKeyReused when it was recorded for a different request.
func replay[T any](ctx context.Context, store ports.CommandReader, name, key, fp string) (out T, found bool, err error) {
	rec, err := store.Command(ctx, name, key)
	if errors.Is(err, domain.ErrNotFound) {
		return out, false, nil
	}
	if err != nil {
		return out, false, err
	}
	if rec.Fingerprint != fp {
		return out, false, fmt.Errorf("%w: %s %q", domain.ErrKeyReused, name, key)
	}
	if err := json.Unmarshal(rec.Result, &out); err != nil {
		return out, false, fmt.Errorf("decode stored outcome of %s %q: %w", name, key, err)
	}
	return out, true, nil
}

// plan returns the pin and the Steps a request creates: the Workflow's, in its order, or the
// caller's.
func plan(req SubmitRequest) (*domain.DefinitionPin, []StepSpec, error) {
	if !validCommandKey(req.Key) {
		return nil, nil, fmt.Errorf("%w: submit needs an idempotency key", domain.ErrInvalid)
	}
	if req.ProjectID == "" {
		return nil, nil, fmt.Errorf("%w: submit needs a project id", domain.ErrInvalid)
	}
	if req.WorkItemID != "" && !domain.ValidWorkItemID(req.WorkItemID) {
		return nil, nil, fmt.Errorf("%w: work item id %q is not a ULID", domain.ErrInvalid, req.WorkItemID)
	}
	if req.CloneRoot != "" && (req.Workflow == nil || !domain.ValidDefinitionRevision(req.Revision) || strings.ContainsRune(req.CloneRoot, 0)) {
		return nil, nil, domain.ErrInvalid
	}
	var pin *domain.DefinitionPin
	specs := req.Steps
	switch {
	case req.Workflow != nil && len(req.Steps) > 0:
		return nil, nil, fmt.Errorf("%w: submit takes a workflow or steps, not both", domain.ErrInvalid)
	case req.Workflow != nil:
		p, err := domain.Pin(*req.Workflow, req.Revision)
		if err != nil {
			return nil, nil, err
		}
		p.CloneRoot = req.CloneRoot
		pin = &p
		if specs, err = workflowSpecs(*req.Workflow, req.Variables); err != nil {
			return nil, nil, err
		}
	case req.Revision != "":
		return nil, nil, fmt.Errorf("%w: a revision needs a workflow", domain.ErrInvalid)
	case len(req.Variables) > 0:
		return nil, nil, fmt.Errorf("%w: variables need a workflow", domain.ErrInvalid)
	}
	if len(specs) == 0 {
		return nil, nil, fmt.Errorf("%w: submit needs at least one step", domain.ErrInvalid)
	}
	seen := map[string]bool{}
	for _, sp := range specs {
		if sp.Name == "" || sp.Capability == "" || seen[sp.Name] {
			return nil, nil, fmt.Errorf("%w: step %q needs a unique name and a capability", domain.ErrInvalid, sp.Name)
		}
		if err := validAgentSpec(sp); err != nil {
			return nil, nil, err
		}
		seen[sp.Name] = true
	}
	return pin, specs, nil
}

func workflowSpecs(w domain.Workflow, overrides map[string]string) ([]StepSpec, error) {
	order, err := w.Order()
	if err != nil {
		return nil, err
	}
	vars, err := w.Resolve(overrides)
	if err != nil {
		return nil, err
	}
	specs := make([]StepSpec, 0, len(order))
	for _, i := range order {
		st := w.Steps[i]
		if st.Type == domain.StepTypeAgent {
			sp, err := agentStepSpec(st, vars)
			if err != nil {
				return nil, err
			}
			specs = append(specs, sp)
			continue
		}
		if st.Capability == "" {
			return nil, fmt.Errorf("%w: workflow step %s (%s) names no capability and cannot run yet", domain.ErrInvalid, st.ID, st.Type)
		}
		sp := StepSpec{Name: st.ID, Capability: string(st.Capability), TimeoutSeconds: st.TimeoutSeconds}
		if len(st.Input) > 0 {
			resolved := make(map[string]string, len(st.Input))
			for k, v := range st.Input {
				if resolved[k], err = domain.Substitute(v, vars); err != nil {
					return nil, fmt.Errorf("input %s of step %s: %w", k, st.ID, err)
				}
			}
			in, err := json.Marshal(resolved)
			if err != nil {
				return nil, fmt.Errorf("encode inputs of step %s: %w", st.ID, err)
			}
			sp.Inputs = in
		}
		specs = append(specs, sp)
	}
	return specs, nil
}

// Definition returns the Workflow the Execution was submitted with, read from the snapshot pinned
// to it and not from any file, so editing the definition never changes what a running or past
// Execution runs and a restarted Platform resumes with the same definition. It returns
// domain.ErrNotFound when the Execution has no pinned definition.
func (c *Coordinator) Definition(ctx context.Context, executionID string) (domain.Workflow, error) {
	e, _, err := c.store.Get(ctx, executionID)
	if err != nil {
		return domain.Workflow{}, err
	}
	if e.Definition == nil {
		return domain.Workflow{}, fmt.Errorf("%w: execution %s has no pinned definition", domain.ErrNotFound, executionID)
	}
	return e.Definition.Workflow()
}

func fingerprint(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("fingerprint request: %w", err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func hasAgentStep(specs []StepSpec) bool {
	for _, sp := range specs {
		if sp.Agent != nil {
			return true
		}
	}
	return false
}

func validCommandKey(key string) bool {
	return key != "" && utf8.ValidString(key) && utf8.RuneCountInString(key) <= 128
}

// agentStepSpec is the agent.run Step of an agent Workflow step: its prompt, with variables
// replaced, is the prompt input.
func agentStepSpec(st domain.WorkflowStep, vars map[string]string) (StepSpec, error) {
	if st.AgentID == "" && st.TeamID == "" {
		return StepSpec{}, fmt.Errorf("%w: agent step %s names no agent or team", domain.ErrInvalid, st.ID)
	}
	prompt, err := domain.Substitute(st.Prompt, vars)
	if err != nil {
		return StepSpec{}, fmt.Errorf("prompt of step %s: %w", st.ID, err)
	}
	in, err := json.Marshal(map[string]string{domain.AgentRunPromptInput: prompt})
	if err != nil {
		return StepSpec{}, fmt.Errorf("encode prompt of step %s: %w", st.ID, err)
	}
	return StepSpec{
		Name: st.ID, Capability: string(domain.CapabilityAgentRun), Inputs: in, TimeoutSeconds: st.TimeoutSeconds,
		Agent: &AgentSpec{AgentID: st.AgentID, TeamID: st.TeamID, Role: st.Role},
	}, nil
}

// validAgentSpec: agent.run Steps, and only they, name an Agent (or a Team and Role) and carry a
// non-blank prompt input.
func validAgentSpec(sp StepSpec) error {
	isAgent := sp.Capability == string(domain.CapabilityAgentRun)
	switch {
	case !isAgent && sp.Agent == nil:
		return nil
	case !isAgent || sp.Agent == nil:
		return fmt.Errorf("%w: step %s: agent.run and an agent go together", domain.ErrInvalid, sp.Name)
	case (sp.Agent.AgentID == "") == (sp.Agent.TeamID == ""),
		sp.Agent.AgentID != "" && (!domain.ValidAgentID(sp.Agent.AgentID) || sp.Agent.Role != ""),
		sp.Agent.TeamID != "" && sp.Agent.Role == "":
		return fmt.Errorf("%w: step %s needs an agent id, or a team and a role", domain.ErrInvalid, sp.Name)
	}
	var in map[string]string
	if err := json.Unmarshal(sp.Inputs, &in); err != nil || strings.TrimSpace(in[domain.AgentRunPromptInput]) == "" || len(in) != 1 {
		return fmt.Errorf("%w: step %s needs a prompt input and nothing else", domain.ErrInvalid, sp.Name)
	}
	return nil
}
