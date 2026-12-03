package agentrun_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/worker/agentrun"
	"github.com/rluders/amaru/services/platform/internal/worker/embedded"
)

// worktrees prepares each key as a directory under root and records the calls.
type worktrees struct {
	root string
	err  error

	mu       sync.Mutex
	prepared []domain.Workspace
}

func (w *worktrees) Prepare(_ context.Context, key, branch string) (domain.Workspace, error) {
	if w.err != nil {
		return domain.Workspace{}, w.err
	}
	ws := domain.Workspace{Key: key, Branch: branch, Base: "main"}
	if err := ws.Validate(); err != nil {
		return domain.Workspace{}, err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.prepared = append(w.prepared, ws)
	return ws, os.MkdirAll(filepath.Join(w.root, key), 0o700)
}

func (w *worktrees) Dir(ws domain.Workspace) (string, error) {
	return filepath.Join(w.root, ws.Key), nil
}

// provider is a fake agent Provider: it records the request, checks the scratch directory exists
// while the agent runs, writes one line of output and returns result, or hangs until cancelled.
type provider struct {
	name   string
	result ports.AgentResult
	refuse *ports.AgentRefusal
	hang   bool

	req        ports.AgentRequest
	scratchSaw bool
}

func (p *provider) Name() string                    { return p.name }
func (p *provider) Isolation() domain.ToolIsolation { return domain.IsolationAmbient }
func (p *provider) Limits() ports.AgentLimits       { return ports.AgentLimits{WorktreeWrite: true} }
func (p *provider) Start(ctx context.Context, req ports.AgentRequest, sink ports.AgentSink) (ports.AgentRun, error) {
	if p.refuse != nil {
		return nil, p.refuse
	}
	p.req = req
	_, err := os.Stat(req.ScratchDir)
	p.scratchSaw = err == nil
	sink.Output(ports.AgentText, "done")
	r := &run{ctx: ctx, res: p.result, hang: p.hang, stop: make(chan struct{})}
	return r, nil
}

type run struct {
	ctx  context.Context
	res  ports.AgentResult
	hang bool
	stop chan struct{}
	once sync.Once
}

func (r *run) Wait() ports.AgentResult {
	if r.hang {
		select {
		case <-r.ctx.Done():
		case <-r.stop:
		}
		return ports.AgentResult{Outcome: ports.OutcomeCancelled}
	}
	return r.res
}

func (r *run) Cancel() { r.once.Do(func() { close(r.stop) }) }

type sink struct{ lines []string }

func (s *sink) Output(_ ports.AgentStream, text string) { s.lines = append(s.lines, text) }

const key = "01J0Q8Z3X50000000000000030"

func assignment() ports.Assignment {
	return ports.Assignment{ExecutionID: "e1", StepID: "e1.write", AttemptID: "att-1", Capability: "agent.run",
		AgentTask: &ports.AgentTask{
			ProviderID: "claude", Model: "big", Prompt: "Fix the flaky login test.",
			ContextDocument: "# Context\nAGENT-INSTRUCTIONS\n", ContextHash: "sha256:" + domain.HashBody("x"),
			WorktreeWrite: true, WorktreeKey: key, WorktreeBranch: "amaru/" + key,
		}}
}

func newRunner(t *testing.T, wt *worktrees, s *sink, ps ...ports.AgentProvider) (*agentrun.Runner, string) {
	t.Helper()
	scratch := filepath.Join(t.TempDir(), "scratch")
	r, err := agentrun.New(agentrun.Config{Worktrees: wt, Providers: ps, ScratchRoot: scratch,
		Sink: func(ports.Assignment) ports.AgentSink { return s }})
	if err != nil {
		t.Fatal(err)
	}
	return r, scratch
}

func TestAnAttemptRunsTheChosenProviderInItsWorktree(t *testing.T) {
	wt := &worktrees{root: t.TempDir()}
	usage := []ports.UsageReport{{}}
	claude := &provider{name: "claude", result: ports.AgentResult{Outcome: ports.OutcomeSucceeded, Usage: usage}}
	other := &provider{name: "opencode"}
	out := &sink{}
	r, scratch := newRunner(t, wt, out, claude, other)
	got := r.Run(context.Background(), assignment())
	if got.Result != ports.OutcomeSucceeded || got.ErrorCode != "" || len(got.Usage) != 1 {
		t.Fatalf("outcome %+v", got)
	}
	req := claude.req
	if req.Instructions != "# Context\nAGENT-INSTRUCTIONS\n" || req.Prompt != "Fix the flaky login test." || req.Model != "big" ||
		req.Worktree != filepath.Join(wt.root, key) || !req.WorktreeWrite || len(req.WorktreeCommands) != 0 || len(req.MCPServers) != 0 {
		t.Fatalf("request %+v", req)
	}
	if len(wt.prepared) != 1 || wt.prepared[0].Branch != "amaru/"+key {
		t.Fatalf("prepared %+v", wt.prepared)
	}
	if filepath.Dir(req.ScratchDir) != scratch || !claude.scratchSaw {
		t.Fatalf("scratch %q (existed while running: %v)", req.ScratchDir, claude.scratchSaw)
	}
	if _, err := os.Stat(req.ScratchDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the scratch directory outlived the attempt: %v", err)
	}
	if _, err := os.Stat(req.Worktree); err != nil {
		t.Fatalf("the Worktree was removed: %v", err)
	}
	if len(out.lines) != 1 || out.lines[0] != "done" {
		t.Fatalf("sink saw %v", out.lines)
	}
	if other.req.Prompt != "" {
		t.Fatal("the other Provider was started")
	}
}

func TestAgentResultIsReportedAsReturned(t *testing.T) {
	claude := &provider{name: "claude", result: ports.AgentResult{Outcome: ports.OutcomeFailed, ErrorCode: "agent_error", ErrorDetail: "[redacted] failed"}}
	r, _ := newRunner(t, &worktrees{root: t.TempDir()}, &sink{}, claude)
	got := r.Run(context.Background(), assignment())
	if got.Result != ports.OutcomeFailed || got.ErrorCode != "agent_error" || got.ErrorDetail != "[redacted] failed" {
		t.Fatalf("outcome %+v", got)
	}
}

func TestAttemptsThatCannotStartFailWithACode(t *testing.T) {
	refusing := &provider{name: "claude", refuse: &ports.AgentRefusal{Provider: "claude", Reason: ports.RefusalConfinementUnavailable, Detail: "no Landlock"}}
	cases := map[string]struct {
		wt     *worktrees
		p      *provider
		mutate func(*ports.Assignment)
		code   string
	}{
		"no agent task":       {nil, nil, func(a *ports.Assignment) { a.AgentTask = nil }, agentrun.CodeAgentTaskMissing},
		"other capability":    {nil, nil, func(a *ports.Assignment) { a.Capability = "code.test" }, embedded.CodeCapabilityUnsupported},
		"provider not here":   {nil, nil, func(a *ports.Assignment) { a.AgentTask.ProviderID = "gemini" }, agentrun.CodeProviderUnavailable},
		"worktree fails":      {&worktrees{err: errors.New("fetch failed")}, nil, nil, agentrun.CodeWorktreeError},
		"provider refuses":    {nil, refusing, nil, ports.RefusalConfinementUnavailable},
		"bad worktree branch": {nil, nil, func(a *ports.Assignment) { a.AgentTask.WorktreeBranch = "../x" }, agentrun.CodeWorktreeError},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			wt := c.wt
			if wt == nil {
				wt = &worktrees{}
			}
			wt.root = t.TempDir()
			p := c.p
			if p == nil {
				p = &provider{name: "claude"}
			}
			r, _ := newRunner(t, wt, &sink{}, p)
			a := assignment()
			if c.mutate != nil {
				c.mutate(&a)
			}
			got := r.Run(context.Background(), a)
			if got.Result != ports.OutcomeFailed || got.ErrorCode != c.code {
				t.Fatalf("outcome %+v, want code %s", got, c.code)
			}
		})
	}
}

func TestCancellingTheAttemptStopsTheAgent(t *testing.T) {
	claude := &provider{name: "claude", hang: true}
	r, scratch := newRunner(t, &worktrees{root: t.TempDir()}, &sink{}, claude)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan embedded.Outcome, 1)
	go func() { done <- r.Run(ctx, assignment()) }()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case got := <-done:
		if got.Result != ports.OutcomeCancelled {
			t.Fatalf("outcome %+v", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the attempt did not end when cancelled")
	}
	if left, _ := os.ReadDir(scratch); len(left) != 0 {
		t.Fatalf("scratch directories left: %v", left)
	}
}

func TestNewChecksItsConfig(t *testing.T) {
	wt := &worktrees{}
	p := &provider{name: "claude"}
	bad := map[string]agentrun.Config{
		"no worktrees":       {Providers: []ports.AgentProvider{p}, ScratchRoot: "/s"},
		"no providers":       {Worktrees: wt, ScratchRoot: "/s"},
		"relative scratch":   {Worktrees: wt, Providers: []ports.AgentProvider{p}, ScratchRoot: "s"},
		"unclean scratch":    {Worktrees: wt, Providers: []ports.AgentProvider{p}, ScratchRoot: "/s/../t"},
		"duplicate provider": {Worktrees: wt, Providers: []ports.AgentProvider{p, &provider{name: "claude"}}, ScratchRoot: "/s"},
	}
	for name, cfg := range bad {
		if _, err := agentrun.New(cfg); !errors.Is(err, domain.ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
