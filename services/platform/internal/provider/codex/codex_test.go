package codex_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/ports/fakes"
	"github.com/rluders/amaru/services/platform/internal/provider/cliagent"
	"github.com/rluders/amaru/services/platform/internal/provider/codex"
)

type rec struct {
	mu  sync.Mutex
	out []string
}

func (r *rec) Output(s ports.AgentStream, t string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.out = append(r.out, string(s)+": "+t)
}

// Stream shapes as the prototype captured them from codex-cli on 2026-10-04; no recorded Amaru run.
const okStream = `{"type":"thread.started","thread_id":"t"}
{"type":"turn.started"}
not json
{"type":"brand.new","x":1}
{"type":"item.completed","item":{"id":"item_0","type":"agent_message","text":"I will run ls."}}
{"type":"item.started","item":{"id":"item_1","type":"command_execution","command":"/usr/bin/zsh -lc ls","exit_code":null,"status":"in_progress"}}
{"type":"item.completed","item":{"id":"item_1","type":"command_execution","command":"/usr/bin/zsh -lc false","exit_code":1,"status":"completed"}}
{"type":"item.completed","item":{"id":"item_2","type":"agent_message","text":"a.txt"}}
{"type":"turn.completed","usage":{"input_tokens":12,"cached_input_tokens":4,"output_tokens":3}}
`

const failStream = `{"type":"thread.started","thread_id":"t"}
{"type":"error","message":"{\"type\":\"error\",\"status\":400,\"error\":{\"type\":\"invalid_request_error\",\"message\":\"model not supported\"}}"}
{"type":"turn.failed","error":{"message":"{\"type\":\"error\",\"status\":400,\"error\":{\"type\":\"invalid_request_error\",\"message\":\"model not supported\"}}"}}
`

func request() ports.AgentRequest {
	return ports.AgentRequest{Instructions: "Be brief. INSTRUCTION-TEXT", Prompt: "-secret prompt", Worktree: "/wt", ScratchDir: "/scratch"}
}

// provider is the adapter with the ADR-0081 refusal lifted, to test what it would run.
func provider(runner *fakes.ProcessRunner) *codex.Provider {
	return codex.New(fakes.Resolver{"codex": "/bin/codex"}, runner, domain.DefaultRedactor()).WithVerifiedCommandSandbox()
}

// ADR-0081: by default every Codex Step is refused before start, whatever it asks for.
func TestRefusedByDefault(t *testing.T) {
	for _, write := range []bool{false, true} {
		req := request()
		req.WorktreeWrite = write
		runner := &fakes.ProcessRunner{}
		_, err := codex.New(fakes.Resolver{"codex": "/bin/codex"}, runner, domain.DefaultRedactor()).Start(context.Background(), req, &rec{})
		var ref *ports.AgentRefusal
		if !errors.As(err, &ref) || ref.Reason != ports.RefusalCommandSandbox || !errors.Is(err, ports.ErrUnenforceable) {
			t.Fatalf("err %v", err)
		}
		if len(runner.Started())+len(runner.Refused()) != 0 {
			t.Fatal("the runner was called")
		}
	}
}

func start(t *testing.T, req ports.AgentRequest, sc fakes.Script) (ports.AgentResult, *rec, ports.ProcSpec) {
	t.Helper()
	runner := &fakes.ProcessRunner{Script: sc}
	sink := &rec{}
	run, err := provider(runner).Start(context.Background(), req, sink)
	if err != nil {
		t.Fatal(err)
	}
	return run.Wait(), sink, runner.Started()[0]
}

func TestSuccessIsReadOnlyAndStdinOnly(t *testing.T) {
	res, sink, spec := start(t, request(), fakes.Script{Stdout: okStream})
	if res.Outcome != ports.OutcomeSucceeded {
		t.Fatalf("result %+v", res)
	}
	got := strings.Join(sink.out, "\n")
	for _, want := range []string{"text: Codex session started (read-only sandbox)", "tool: /usr/bin/zsh -lc ls", "error: Tool error: exit 1: /usr/bin/zsh -lc false", "text: a.txt"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if spec.Dir != "/wt" || spec.Args[len(spec.Args)-1] != "-" || !strings.HasSuffix(spec.Stdin, "Task:\n-secret prompt") {
		t.Fatalf("spec %+v", spec)
	}
	// (c) the Worktree is not writable: the scratch directory is the only root.
	if spec.Confine == nil || !slices.Equal(spec.Confine.WritableRoots, []string{"/scratch"}) {
		t.Fatalf("confinement %+v", spec.Confine)
	}
	// (i) no prompt, instruction or bypass on argv or env.
	joined := strings.Join(append(slices.Clone(spec.Args), spec.Env...), " ")
	for _, bad := range []string{"secret prompt", "INSTRUCTION", "dangerously", "full-auto", "workspace-write", "danger-full-access"} {
		if strings.Contains(joined, bad) {
			t.Fatalf("argv/env contains %q: %q", bad, joined)
		}
	}
	if !strings.Contains(joined, "--sandbox read-only") {
		t.Fatalf("argv %q", joined)
	}
}

// (e) usage in turn.completed is reported; an absent field and the cost stay unknown.
func TestUsage(t *testing.T) {
	res, _, _ := start(t, request(), fakes.Script{Stdout: okStream})
	u := res.Usage[0]
	if u.Provider != "codex" || *u.InputTokens.Value != 12 || *u.OutputTokens.Value != 3 || *u.CacheReadTokens.Value != 4 || u.CacheWriteTokens.Source != ports.UsageUnknown || u.Cost.Source != ports.UsageUnknown {
		t.Fatalf("usage %+v", u)
	}
	if err := domain.ValidateUsage(res.Usage); err != nil {
		t.Fatal(err)
	}
	// (f) without usage every field is unknown.
	res, _, _ = start(t, request(), fakes.Script{Stdout: `{"type":"turn.completed"}` + "\n"})
	if u := res.Usage[0]; u.InputTokens.Source != ports.UsageUnknown || u.OutputTokens.Value != nil {
		t.Fatalf("usage %+v", u)
	}
}

func TestFailures(t *testing.T) {
	cases := []struct {
		name, code, msg string
		sc              fakes.Script
	}{
		{"turn failed unwraps API message", cliagent.CodeAgentError, "model not supported", fakes.Script{Stdout: failStream}},
		{"nonzero exit with stderr", cliagent.CodeExitError, "not logged in", fakes.Script{Code: 1, Stderr: "not logged in\n"}},
		{"no terminal event", cliagent.CodeProtocolError, "without a result", fakes.Script{Stdout: `{"type":"thread.started"}` + "\n"}},
		// (h) a failure followed by a success event stays a failure.
		{"failure then success", cliagent.CodeAgentError, "boom", fakes.Script{Stdout: `{"type":"error","message":"boom"}` + "\n" + `{"type":"turn.completed"}` + "\n"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, _, _ := start(t, request(), c.sc)
			if res.Outcome != ports.OutcomeFailed || res.ErrorCode != c.code || !strings.Contains(res.ErrorDetail, c.msg) {
				t.Fatalf("got %+v, want %s containing %q", res, c.code, c.msg)
			}
		})
	}
}

func TestModel(t *testing.T) {
	req := request()
	req.Model = "gpt-5"
	_, _, spec := start(t, req, fakes.Script{Stdout: okStream})
	if i := slices.Index(spec.Args, "--model"); i < 0 || spec.Args[i+1] != "gpt-5" {
		t.Fatalf("argv %q", spec.Args)
	}
	req.Model = "--sandbox=danger-full-access"
	runner := &fakes.ProcessRunner{}
	if _, err := provider(runner).Start(context.Background(), req, &rec{}); !errors.Is(err, domain.ErrInvalid) || len(runner.Started()) != 0 {
		t.Fatalf("err %v", err)
	}
}

// (a), (b), (d): refused with the POL-006 reason before any process starts.
func TestRefusals(t *testing.T) {
	cases := map[string]struct {
		mut    func(*ports.AgentRequest)
		runErr error
		reason string
	}{
		"worktree write":          {func(r *ports.AgentRequest) { r.WorktreeWrite = true }, nil, ports.RefusalWorktreeWrite},
		"worktree commands":       {func(r *ports.AgentRequest) { r.WorktreeWrite, r.WorktreeCommands = true, []string{"go test"} }, nil, ports.RefusalWorktreeWrite},
		"MCP servers":             {func(r *ports.AgentRequest) { r.MCPServers = []string{"docs"} }, nil, ports.RefusalMCP},
		"confinement unavailable": {func(*ports.AgentRequest) {}, ports.ErrConfinementUnavailable, ports.RefusalConfinementUnavailable},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			req := request()
			c.mut(&req)
			runner := &fakes.ProcessRunner{Err: c.runErr}
			_, err := provider(runner).Start(context.Background(), req, &rec{})
			var ref *ports.AgentRefusal
			if !errors.As(err, &ref) || ref.Reason != c.reason || ref.Provider != "codex" {
				t.Fatalf("err %v", err)
			}
			if len(runner.Started()) != 0 {
				t.Fatal("a process was started")
			}
		})
	}
}

func TestMissingExecutableAndCancel(t *testing.T) {
	if _, err := codex.New(fakes.Resolver{}, &fakes.ProcessRunner{}, domain.DefaultRedactor()).WithVerifiedCommandSandbox().Start(context.Background(), request(), &rec{}); !errors.Is(err, ports.ErrExecutableNotFound) {
		t.Fatalf("err %v", err)
	}
	run, err := provider(&fakes.ProcessRunner{Script: fakes.Script{Hang: true}}).Start(context.Background(), request(), &rec{})
	if err != nil {
		t.Fatal(err)
	}
	run.Cancel()
	done := make(chan ports.AgentResult, 1)
	go func() { done <- run.Wait() }()
	select {
	case res := <-done:
		if res.Outcome != ports.OutcomeCancelled {
			t.Fatalf("result %+v", res)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cancel did not end the run")
	}
}

func TestIdentity(t *testing.T) {
	var p ports.AgentProvider = provider(&fakes.ProcessRunner{})
	if p.Name() != "codex" || p.Isolation() != domain.IsolationAmbient {
		t.Fatal(p.Name(), p.Isolation())
	}
}
