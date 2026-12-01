package opencode_test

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
	"github.com/rluders/amaru/services/platform/internal/provider/opencode"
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

// Stream shapes as the prototype captured them; no recorded Amaru run.
const okStream = `{"type":"step_start","part":{"type":"step-start"}}
{"type":"tool_use","part":{"type":"tool","tool":"bash","state":{"status":"completed","input":{"command":"ls"},"output":"a.txt\n","title":"ls"}}}
{"type":"tool_use","part":{"type":"tool","tool":"read","state":{"status":"error","title":"x.go","error":"no such file"}}}
{"type":"step_finish","part":{"type":"step-finish","reason":"tool-calls"}}
garbage
{"type":"something_new"}
{"type":"text","part":{"type":"text","text":"a.txt"}}
{"type":"step_finish","part":{"type":"step-finish","reason":"stop"}}
`

const errStream = `{"type":"error","sessionID":"s","error":{"name":"UnknownError","data":{"message":"Unexpected server error.","ref":"err_1"}}}` + "\n"

func request() ports.AgentRequest {
	return ports.AgentRequest{Instructions: "INSTRUCTION-TEXT", Prompt: "secret task", Worktree: "/wt", ScratchDir: "/scratch"}
}

func provider(runner *fakes.ProcessRunner) *opencode.Provider {
	return opencode.New(fakes.Resolver{"opencode": "/bin/opencode"}, runner, domain.DefaultRedactor())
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

func TestSuccessWithoutAutoApproval(t *testing.T) {
	req := request()
	req.Model = "anthropic/claude-sonnet-5-5"
	res, sink, spec := start(t, req, fakes.Script{Stdout: okStream})
	if res.Outcome != ports.OutcomeSucceeded {
		t.Fatalf("result %+v", res)
	}
	got := strings.Join(sink.out, "\n")
	for _, want := range []string{"tool: bash — ls", "error: Tool error: no such file", "text: a.txt"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if !slices.Equal(spec.Args, []string{"run", "--format", "json", "--model", "anthropic/claude-sonnet-5-5"}) || spec.Dir != "/wt" {
		t.Fatalf("spec %+v", spec)
	}
	// (h) no prompt, instruction text or approval bypass on argv or env.
	joined := strings.Join(append(slices.Clone(spec.Args), spec.Env...), " ")
	for _, bad := range []string{"--auto", "secret task", "INSTRUCTION"} {
		if strings.Contains(joined, bad) {
			t.Fatalf("argv/env contains %q", bad)
		}
	}
	if !strings.HasSuffix(spec.Stdin, "Task:\nsecret task") {
		t.Fatalf("stdin %q", spec.Stdin)
	}
	// (b) a read-only Step cannot write the Worktree.
	if !slices.Equal(spec.Confine.WritableRoots, []string{"/scratch"}) {
		t.Fatalf("confinement %+v", spec.Confine)
	}
	// (g) no usage is parsed yet: every measurement is unknown, with the requested model.
	u := res.Usage[0]
	if u.Provider != "opencode" || u.Model != "anthropic/claude-sonnet-5-5" || u.InputTokens.Source != ports.UsageUnknown || u.Cost.Source != ports.UsageUnknown {
		t.Fatalf("usage %+v", u)
	}
	if err := domain.ValidateUsage(res.Usage); err != nil {
		t.Fatal(err)
	}
}

// (a) a write Step is confined to the Worktree.
func TestWriteIsConfinedToTheWorktree(t *testing.T) {
	req := request()
	req.WorktreeWrite = true
	_, _, spec := start(t, req, fakes.Script{Stdout: okStream})
	if !slices.Equal(spec.Confine.WritableRoots, []string{"/wt"}) {
		t.Fatalf("confinement %+v", spec.Confine)
	}
}

func TestFailures(t *testing.T) {
	cases := []struct {
		name, code, msg string
		sc              fakes.Script
	}{
		{"error event", cliagent.CodeAgentError, "Unexpected server error.", fakes.Script{Stdout: errStream}},
		{"error without message", cliagent.CodeAgentError, "ProviderAuthError", fakes.Script{Stdout: `{"type":"error","error":{"name":"ProviderAuthError"}}` + "\n"}},
		{"tool steps without a final stop", cliagent.CodeProtocolError, "without a result", fakes.Script{Stdout: `{"type":"step_finish","part":{"reason":"tool-calls"}}` + "\n"}},
		{"nonzero exit with stderr", cliagent.CodeExitError, "no provider", fakes.Script{Code: 1, Stderr: "no provider\n"}},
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

func TestInvalidModel(t *testing.T) {
	req := request()
	req.Model = "--auto"
	runner := &fakes.ProcessRunner{}
	if _, err := provider(runner).Start(context.Background(), req, &rec{}); !errors.Is(err, domain.ErrInvalid) || len(runner.Started()) != 0 {
		t.Fatalf("err %v", err)
	}
}

// (c) and (d): refused before any process starts.
func TestRefusals(t *testing.T) {
	cases := map[string]struct {
		mut    func(*ports.AgentRequest)
		runErr error
		reason string
	}{
		"worktree commands":       {func(r *ports.AgentRequest) { r.WorktreeWrite, r.WorktreeCommands = true, []string{"go test"} }, nil, ports.RefusalWorktreeCommands},
		"MCP servers":             {func(r *ports.AgentRequest) { r.MCPServers = []string{"docs"} }, nil, ports.RefusalMCP},
		"confinement unavailable": {func(r *ports.AgentRequest) { r.WorktreeWrite = true }, ports.ErrConfinementUnavailable, ports.RefusalConfinementUnavailable},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			req := request()
			c.mut(&req)
			runner := &fakes.ProcessRunner{Err: c.runErr}
			_, err := provider(runner).Start(context.Background(), req, &rec{})
			var ref *ports.AgentRefusal
			if !errors.As(err, &ref) || ref.Reason != c.reason || ref.Provider != "opencode" {
				t.Fatalf("err %v", err)
			}
			if len(runner.Started()) != 0 {
				t.Fatal("a process was started")
			}
		})
	}
}

// (e) cancel ends the run as cancelled (missing in the prototype).
func TestMissingExecutableAndCancel(t *testing.T) {
	if _, err := opencode.New(fakes.Resolver{}, &fakes.ProcessRunner{}, domain.DefaultRedactor()).Start(context.Background(), request(), &rec{}); !errors.Is(err, ports.ErrExecutableNotFound) {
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
	if p.Name() != "opencode" || p.Isolation() != domain.IsolationAmbient {
		t.Fatal(p.Name(), p.Isolation())
	}
}
