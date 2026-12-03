package coordtest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

// AgentStores are the stores AgentBindingSuite needs. Contexts must read what Executions.CreateOnce
// records, as one database does.
type AgentStores struct {
	Executions ports.ExecutionStore
	Projects   ports.ProjectStore
	Skills     ports.SkillStore
	Contexts   ports.ContextStore
	Agents     ports.AgentStore
}

// Providers is a ports.ProviderResolver over a fixed list, with the semantics of
// provider/agentresolve: the first registered preferred Provider, or the first of all with no
// preference.
type Providers []ports.ProviderChoice

func (p Providers) Resolve(_ context.Context, pref []string) (ports.ProviderChoice, error) {
	if len(pref) == 0 && len(p) > 0 {
		c := p[0]
		c.Resolution = domain.ResolutionDefault
		return c, nil
	}
	for _, id := range pref {
		for _, c := range p {
			if c.ID == id {
				c.Resolution = domain.ResolutionPreference
				return c, nil
			}
		}
	}
	return ports.ProviderChoice{}, ports.ErrProviderUnavailable
}

// TestProviders mirror what the real Providers declare: Claude and OpenCode confine writes and
// refuse commands and MCP; Codex is unusable until its command sandbox nests (ADR-0081).
var TestProviders = Providers{
	{ID: "claude", Isolation: domain.IsolationAmbient, Limits: ports.AgentLimits{WorktreeWrite: true}},
	{ID: "codex", Isolation: domain.IsolationAmbient, Limits: ports.AgentLimits{Unusable: ports.RefusalCommandSandbox}},
	{ID: "opencode", Isolation: domain.IsolationAmbient, Limits: ports.AgentLimits{WorktreeWrite: true}},
}

// AgentBindingSuite checks agent Steps at Submit (ADR-0082 decisions 1, 2 and 6): an agent
// Workflow step becomes an agent.run Step with its prompt as input; its Agent snapshot, Provider
// choice and context are recorded before it is queued; and an Agent or Provider that cannot run
// it ends the Step refused, with a coded reason, no snapshot and no context. It also checks the
// Lease grant (decisions 3 and 4): the Assignment carries the AgentTask, the Work Item or the
// Execution keys the Worktree, and a Step that writes never shares its Worktree with another
// agent Step. newStores returns empty stores each call.
func AgentBindingSuite(t *testing.T, newStores func(t *testing.T) AgentStores, nl NewLink) {
	t.Helper()
	ctx := context.Background()
	project := domain.ProjectKey("ssh://github.com/acme/app#0123456789abcdef0123456789abcdef01234567")
	at := clock()

	type env struct {
		AgentStores
		c *coordinator.Coordinator
	}
	var keys atomic.Int64
	build := func(t *testing.T, opts ...coordinator.Option) env {
		t.Helper()
		st := newStores(t)
		if err := st.Projects.Create(ctx, domain.Project{Key: project, Name: "app", CreatedAt: at}); err != nil {
			t.Fatal(err)
		}
		var execs atomic.Int64
		base := []coordinator.Option{Permissive, coordinator.WithSkills(st.Skills), coordinator.WithContexts(st.Contexts),
			coordinator.WithExecutionIDs(func() string { return fmt.Sprintf("e-%d", execs.Add(1)) })}
		return env{st, coordinator.New(st.Executions, clock, append(base, opts...)...)}
	}
	standard := func(t *testing.T, opts ...coordinator.Option) env {
		t.Helper()
		e := build(t)
		base := []coordinator.Option{Permissive, coordinator.WithSkills(e.Skills), coordinator.WithContexts(e.Contexts),
			coordinator.WithAgents(e.Agents), coordinator.WithProviderResolver(TestProviders),
			coordinator.WithExecutionIDs(func() string { return fmt.Sprintf("e-%d", keys.Add(1)) })}
		return env{e.AgentStores, coordinator.New(e.Executions, clock, append(base, opts...)...)}
	}
	addAgent := func(t *testing.T, e env, a domain.Agent, deleted bool) {
		t.Helper()
		a.Instructions, a.CreatedAt, a.UpdatedAt = "You review Go code. AGENT-INSTRUCTIONS", at, at
		if a.Status == "" {
			a.Status = domain.AgentActive
		}
		rev := 1
		if hist, err := e.Agents.AgentHistory(ctx, project, a.ID); err == nil {
			rev = len(hist) + 1
		}
		v := domain.AgentVersion{Revision: rev, Hash: domain.HashAgent(a), Deleted: deleted, RecordedAt: at.Add(time.Duration(rev) * time.Minute), Definition: a}
		change := domain.ChangeEvent{Type: domain.ChangeAgent, ResourceType: "agent", ResourceID: a.ID, At: v.RecordedAt, Data: []byte(fmt.Sprintf(`{"ids":[%q]}`, a.ID))}
		if err := e.Agents.AppendAgent(ctx, project, v, change); err != nil {
			t.Fatal(err)
		}
	}
	prompt := func(p string) []byte { b, _ := json.Marshal(map[string]string{"prompt": p}); return b }
	submit := func(t *testing.T, e env, specs ...coordinator.StepSpec) coordinator.Submitted {
		t.Helper()
		got, _, err := e.c.Submit(ctx, coordinator.SubmitRequest{By: Requester, Key: fmt.Sprintf("k%d", keys.Add(1)), ProjectID: string(project), Steps: specs})
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	agentStep := func(id string) coordinator.StepSpec {
		return coordinator.StepSpec{Name: "write", Capability: "agent.run", Inputs: prompt("Fix the flaky login test."), Agent: &coordinator.AgentSpec{AgentID: id}}
	}

	t.Run("an agent Workflow step is bound, gets its context and is queued", func(t *testing.T) {
		w := domain.Workflow{ID: "fix", Name: "Fix", Status: domain.WorkflowActive,
			Variables: []domain.WorkflowVariable{{Name: "intent", Value: "nothing"}},
			Steps:     []domain.WorkflowStep{{ID: "write", Name: "Write", Type: domain.StepTypeAgent, AgentID: "coder", Prompt: "Do this: {{intent}}"}}}
		pin, err := domain.Pin(w, "")
		if err != nil {
			t.Fatal(err)
		}
		trust := NewOpenTrust()
		trust.Workflow(w.ID, pin.Hash)
		e := standard(t, trust.Option())
		addAgent(t, e, domain.Agent{ID: "coder", Name: "Coder", ProviderPreference: []string{"gemini", "claude"}, WorktreeWrite: true}, false)
		req := coordinator.SubmitRequest{By: Requester, Key: "wf-1", ProjectID: string(project), Workflow: &w, Variables: map[string]string{"intent": "fix login"}}
		got, _, err := e.c.Submit(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		st := got.Steps[0]
		if st.Capability != "agent.run" || string(st.InputsJSON) != string(prompt("Do this: fix login")) {
			t.Fatalf("step %+v inputs %s", st, st.InputsJSON)
		}
		if st.State != domain.StepQueued || st.Agent == nil {
			t.Fatalf("state %s reason %q agent %+v", st.State, st.Reason, st.Agent)
		}
		a := st.Agent
		if a.ID != "coder" || a.Revision != 1 || a.ProviderID != "claude" || a.Resolution != domain.ResolutionPreference ||
			a.ToolIsolation != domain.IsolationAmbient || !a.WorktreeWrite {
			t.Fatalf("snapshot %+v", a)
		}
		_, steps, err := e.Executions.Get(ctx, got.Execution.ID)
		if err != nil || steps[0].Agent == nil || steps[0].Agent.Hash != a.Hash {
			t.Fatalf("stored snapshot %+v %v", steps, err)
		}
		sc, err := e.Contexts.Get(ctx, got.Execution.ID, st.ID)
		if err != nil {
			t.Fatal(err)
		}
		if err := sc.Validate(); err != nil || !strings.Contains(sc.Document, "AGENT-INSTRUCTIONS") || sc.Format != domain.ContextFormat {
			t.Fatalf("context %+v %v", sc, err)
		}
		again, replayed, err := e.c.Submit(ctx, req)
		if err != nil || !replayed || again.Execution.ID != got.Execution.ID {
			t.Fatalf("replay %v %v", replayed, err)
		}
		// Assembling again from the same inputs is the stored record; the call accepts a pending,
		// queued or waiting Step.
		re, err := e.c.AssembleContext(ctx, coordinator.ContextRequest{ExecutionID: got.Execution.ID, StepID: st.ID})
		if err != nil || re.Hash != sc.Hash {
			t.Fatalf("assemble again %v %v", re.Hash, err)
		}
	})

	t.Run("no preference resolves to the default Provider; pinned Skills are in the snapshot and context", func(t *testing.T) {
		e := standard(t)
		addAgent(t, e, domain.Agent{ID: "reader", Name: "Reader"}, false)
		s, err := domain.NewSkill(at, domain.Principal{Kind: domain.PrincipalHuman, ID: "maint-1", Role: domain.RoleMaintainer}, domain.SkillOrganization, "", "go-style", "1", "Prefer small functions. SKILL-BODY")
		if err != nil {
			t.Fatal(err)
		}
		if err := e.Skills.Add(ctx, s); err != nil {
			t.Fatal(err)
		}
		sp := agentStep("reader")
		sp.Skills = []domain.SkillRef{{Name: "go-style", Version: "1", Hash: s.Hash}}
		st := submit(t, e, sp).Steps[0]
		if st.State != domain.StepQueued || st.Agent.ProviderID != "claude" || st.Agent.Resolution != domain.ResolutionDefault ||
			len(st.Agent.Skills) != 1 || st.Agent.Skills[0].Hash != s.Hash {
			t.Fatalf("step %s %q %+v", st.State, st.Reason, st.Agent)
		}
		sc, err := e.Contexts.Get(ctx, st.ExecutionID, st.ID)
		if err != nil || !strings.Contains(sc.Document, "SKILL-BODY") {
			t.Fatalf("context %v", err)
		}
	})

	t.Run("an Agent or Provider that cannot run the Step refuses it before it is queued", func(t *testing.T) {
		e := standard(t)
		addAgent(t, e, domain.Agent{ID: "off", Name: "Off", Status: domain.AgentDisabled}, false)
		addAgent(t, e, domain.Agent{ID: "gone", Name: "Gone"}, false)
		addAgent(t, e, domain.Agent{ID: "gone", Name: "Gone"}, true)
		addAgent(t, e, domain.Agent{ID: "elsewhere", Name: "Elsewhere", ProviderPreference: []string{"gemini"}}, false)
		addAgent(t, e, domain.Agent{ID: "sandboxed", Name: "Sandboxed", ProviderPreference: []string{"codex"}}, false)
		addAgent(t, e, domain.Agent{ID: "runner", Name: "Runner", ProviderPreference: []string{"claude"}, WorktreeWrite: true, WorktreeCommands: []string{"go test"}}, false)
		team := coordinator.StepSpec{Name: "write", Capability: "agent.run", Inputs: prompt("p"), Agent: &coordinator.AgentSpec{TeamID: "core", Role: "dev"}}
		cases := map[string]struct {
			e    env
			spec coordinator.StepSpec
			code string
		}{
			"unknown agent":             {e, agentStep("nobody"), coordinator.ReasonAgentUnavailable},
			"disabled agent":            {e, agentStep("off"), coordinator.ReasonAgentUnavailable},
			"deleted agent":             {e, agentStep("gone"), coordinator.ReasonAgentUnavailable},
			"team step":                 {e, team, coordinator.ReasonTeamUnsupported},
			"preferred provider absent": {e, agentStep("elsewhere"), ports.ReasonProviderUnavailable},
			"codex is unusable":         {e, agentStep("sandboxed"), ports.RefusalCommandSandbox},
			"commands are not enforced": {e, agentStep("runner"), ports.RefusalWorktreeCommands},
		}
		noResolver := build(t, coordinator.WithAgents(e.Agents))
		cases["no provider resolver"] = struct {
			e    env
			spec coordinator.StepSpec
			code string
		}{noResolver, agentStep("elsewhere"), ports.ReasonProviderUnavailable}
		cases["no agent store"] = struct {
			e    env
			spec coordinator.StepSpec
			code string
		}{build(t, coordinator.WithProviderResolver(TestProviders)), agentStep("elsewhere"), coordinator.ReasonAgentUnavailable}
		for name, c := range cases {
			got := submit(t, c.e, c.spec)
			st := got.Steps[0]
			if st.State != domain.StepRefused || !strings.HasPrefix(st.Reason, c.code+": ") || st.Agent != nil {
				t.Fatalf("%s: state %s reason %q agent %+v", name, st.State, st.Reason, st.Agent)
			}
			if _, err := c.e.Contexts.Get(ctx, got.Execution.ID, st.ID); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("%s: refused step has a context: %v", name, err)
			}
		}
	})

	t.Run("a malformed agent Step fails the request and creates nothing", func(t *testing.T) {
		e := standard(t)
		bad := map[string]coordinator.StepSpec{
			"agent.run without agent": {Name: "a", Capability: "agent.run", Inputs: prompt("p")},
			"agent without agent.run": {Name: "a", Capability: "code.test", Agent: &coordinator.AgentSpec{AgentID: "coder"}},
			"no prompt":               {Name: "a", Capability: "agent.run", Agent: &coordinator.AgentSpec{AgentID: "coder"}},
			"blank prompt":            {Name: "a", Capability: "agent.run", Inputs: prompt(" "), Agent: &coordinator.AgentSpec{AgentID: "coder"}},
			"other input":             {Name: "a", Capability: "agent.run", Inputs: []byte(`{"prompt":"p","x":"y"}`), Agent: &coordinator.AgentSpec{AgentID: "coder"}},
			"agent and team":          {Name: "a", Capability: "agent.run", Inputs: prompt("p"), Agent: &coordinator.AgentSpec{AgentID: "coder", TeamID: "core", Role: "dev"}},
			"team without role":       {Name: "a", Capability: "agent.run", Inputs: prompt("p"), Agent: &coordinator.AgentSpec{TeamID: "core"}},
		}
		for name, sp := range bad {
			if _, _, err := e.c.Submit(ctx, coordinator.SubmitRequest{By: Requester, Key: "bad-" + strings.ReplaceAll(name, " ", "-"), ProjectID: string(project), Steps: []coordinator.StepSpec{sp}}); !errors.Is(err, domain.ErrInvalid) {
				t.Fatalf("%s: %v", name, err)
			}
		}
		if open, _ := e.Executions.Open(ctx); len(open) != 0 {
			t.Fatalf("created %d Executions", len(open))
		}
	})

	const item, other = "01J0Q8Z3X50000000000000030", "01J0Q8Z3X50000000000000031"
	submitFor := func(t *testing.T, e env, workItem string, specs ...coordinator.StepSpec) coordinator.Submitted {
		t.Helper()
		got, _, err := e.c.Submit(ctx, coordinator.SubmitRequest{By: Requester, Key: fmt.Sprintf("k%d", keys.Add(1)), ProjectID: string(project), WorkItemID: workItem, Steps: specs})
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	t.Run("a Work Item id is recorded, must be a ULID, and is part of the request", func(t *testing.T) {
		e := standard(t)
		addAgent(t, e, domain.Agent{ID: "coder", Name: "Coder"}, false)
		req := coordinator.SubmitRequest{By: Requester, Key: "wi-1", ProjectID: string(project), WorkItemID: item, Steps: []coordinator.StepSpec{agentStep("coder")}}
		got, _, err := e.c.Submit(ctx, req)
		if err != nil || got.Execution.WorkItemID != item {
			t.Fatalf("work item %q, %v", got.Execution.WorkItemID, err)
		}
		if stored, _, _ := e.Executions.Get(ctx, got.Execution.ID); stored.WorkItemID != item {
			t.Fatalf("stored work item %q", stored.WorkItemID)
		}
		req.WorkItemID = other
		if _, _, err := e.c.Submit(ctx, req); !errors.Is(err, domain.ErrKeyReused) {
			t.Fatalf("same key, other Work Item: %v", err)
		}
		req.Key, req.WorkItemID = "wi-2", "P1-3"
		if _, _, err := e.c.Submit(ctx, req); !errors.Is(err, domain.ErrInvalid) {
			t.Fatalf("display key accepted: %v", err)
		}
	})

	t.Run("an Execution id that cannot name a Worktree fails a request with agent Steps", func(t *testing.T) {
		e := standard(t, coordinator.WithExecutionIDs(func() string { return "exe.1" }))
		addAgent(t, e, domain.Agent{ID: "coder", Name: "Coder"}, false)
		if _, _, err := e.c.Submit(ctx, coordinator.SubmitRequest{By: Requester, Key: "dot", ProjectID: string(project), Steps: []coordinator.StepSpec{agentStep("coder")}}); !errors.Is(err, domain.ErrInvalid) {
			t.Fatalf("submit: %v", err)
		}
	})

	t.Run("the Assignment of an agent Step carries its AgentTask and Worktree", func(t *testing.T) {
		e := standard(t)
		addAgent(t, e, domain.Agent{ID: "coder", Name: "Coder", ProviderPreference: []string{"claude"}, Model: "big", WorktreeWrite: true}, false)
		linked := submitFor(t, e, item, agentStep("coder"))
		s := startSession(t, e.Executions, e.c, nl, "w1")
		s.send(ports.Offer{FreeSlots: 1})
		a := s.assignment()
		sc, err := e.Contexts.Get(ctx, linked.Execution.ID, linked.Steps[0].ID)
		if err != nil {
			t.Fatal(err)
		}
		task := a.AgentTask
		if a.Capability != "agent.run" || task == nil {
			t.Fatalf("assignment %+v", a)
		}
		if task.ProviderID != "claude" || task.Model != linked.Steps[0].Agent.Model || task.Prompt != "Fix the flaky login test." ||
			task.ContextDocument != sc.Document || task.ContextHash != sc.Hash || !task.WorktreeWrite ||
			len(task.WorktreeCommands) != 0 || len(task.MCPServers) != 0 ||
			task.WorktreeKey != item || task.WorktreeBranch != "amaru/"+item {
			t.Fatalf("agent task %+v", task)
		}
		// Without a Work Item the Execution id keys the Worktree; a Step that is not agent.run has
		// no AgentTask.
		alone := submitFor(t, e, "", agentStep("coder"))
		tool := submitFor(t, e, "", coordinator.StepSpec{Name: "test", Capability: "code.test"})
		s.send(ports.Offer{FreeSlots: 2})
		for _, a := range s.drain() {
			switch a.ExecutionID {
			case alone.Execution.ID:
				if a.AgentTask == nil || a.AgentTask.WorktreeKey != alone.Execution.ID || a.AgentTask.WorktreeBranch != "amaru/"+alone.Execution.ID {
					t.Fatalf("agent task %+v", a.AgentTask)
				}
			case tool.Execution.ID:
				if a.AgentTask != nil {
					t.Fatalf("a code.test Step has an agent task %+v", a.AgentTask)
				}
			default:
				t.Fatalf("unexpected assignment %+v", a)
			}
		}
	})

	t.Run("a Step that writes never shares its Worktree with another agent Step", func(t *testing.T) {
		e := standard(t, coordinator.WithLimits(coordinator.Limits{}))
		addAgent(t, e, domain.Agent{ID: "coder", Name: "Coder", WorktreeWrite: true}, false)
		addAgent(t, e, domain.Agent{ID: "reader", Name: "Reader"}, false)
		first := submitFor(t, e, item, agentStep("coder"))
		second := submitFor(t, e, item, agentStep("coder"))
		reader := submitFor(t, e, item, agentStep("reader"))
		elsewhere := submitFor(t, e, other, agentStep("coder"))
		s := startSession(t, e.Executions, e.c, nl, "w1")
		s.send(ports.Offer{FreeSlots: 10})
		leased := map[string]ports.Assignment{}
		for _, a := range s.drain() {
			leased[a.ExecutionID] = a
		}
		if len(leased) != 2 || leased[first.Execution.ID].AttemptID == "" || leased[elsewhere.Execution.ID].AttemptID == "" {
			t.Fatalf("leased %v, want the first writer and the other Worktree", leased)
		}
		for _, x := range []coordinator.Submitted{second, reader} {
			if w := queuedWithReason(t, e.Executions, x.Execution.ID); w[x.Steps[0].ID] != domain.ReasonWorktreeBusy {
				t.Fatalf("%s waits for %v", x.Execution.ID, w)
			}
		}
		// The writer ends; the next writer takes the Worktree and the reader still waits.
		finish := func(a ports.Assignment) ports.Assignment {
			t.Helper()
			s.send(ports.AcceptAttempt{AttemptID: a.AttemptID, FencingToken: a.Lease.FencingToken})
			s.send(ports.Result{AttemptID: a.AttemptID, FencingToken: a.Lease.FencingToken, Outcome: ports.OutcomeSucceeded})
			var next ports.Assignment
			for range 2 { // the Result is acknowledged, and the Worktree is taken again
				switch m := s.recv().(type) {
				case ports.Assignment:
					next = m
				case ports.ResultAck:
				default:
					t.Fatalf("unexpected message %#v", m)
				}
			}
			return next
		}
		next := finish(leased[first.Execution.ID])
		if next.ExecutionID != second.Execution.ID {
			t.Fatalf("after the first writer: %+v", next)
		}
		if next = finish(next); next.ExecutionID != reader.Execution.ID {
			t.Fatalf("after the second writer: %+v", next)
		}
		// Readers overlap.
		more := submitFor(t, e, item, agentStep("reader"))
		s.send(ports.Offer{FreeSlots: 1})
		if a := s.assignment(); a.ExecutionID != more.Execution.ID {
			t.Fatalf("second reader: %+v", a)
		}
	})
}
