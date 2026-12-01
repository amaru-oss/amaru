package claude_test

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
	"github.com/rluders/amaru/services/platform/internal/provider/claude"
	"github.com/rluders/amaru/services/platform/internal/provider/cliagent"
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

func (r *rec) all() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return strings.Join(r.out, "\n")
}

// Stream shapes as the prototype captured them from claude 2.1.287; the usage fields of the
// result line are not from a recorded run (ADR-0078 item 7).
const okStream = `{"type":"system","subtype":"hook_started","hook_id":"x"}
{"type":"system","subtype":"init","model":"claude-sonnet-5-5","permissionMode":"default"}
not json at all
{"type":"rate_limit_event","rate_limit_info":{}}
{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Read","input":{"file_path":"go.mod"}}]}}
{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"nope","is_error":true}]}}
{"type":"assistant","message":{"content":[{"type":"text","text":"done"}]}}
{"type":"result","subtype":"success","is_error":false,"result":"done","permission_denials":[]}
`

const (
	instructions = "You are careful. SECRET-INSTRUCTION-TEXT"
	prompt       = "--dangerously-skip-permissions fix the bug"
)

func request() ports.AgentRequest {
	return ports.AgentRequest{Instructions: instructions, Prompt: prompt, Worktree: "/wt", ScratchDir: "/scratch"}
}

func start(t *testing.T, req ports.AgentRequest, sc fakes.Script) (ports.AgentResult, *rec, *fakes.ProcessRunner) {
	t.Helper()
	runner := &fakes.ProcessRunner{Script: sc}
	sink := &rec{}
	run, err := claude.New(fakes.Resolver{"claude": "/bin/claude"}, runner, domain.DefaultRedactor()).Start(context.Background(), req, sink)
	if err != nil {
		t.Fatal(err)
	}
	return run.Wait(), sink, runner
}

func TestReadOnlySuccess(t *testing.T) {
	res, sink, runner := start(t, request(), fakes.Script{Stdout: okStream})
	if res.Outcome != ports.OutcomeSucceeded {
		t.Fatalf("result %+v", res)
	}
	got := sink.all()
	for _, want := range []string{"text: Claude session started (model claude-sonnet-5-5, permission mode default)", "tool: Read — go.mod", "error: Tool error: nope", "text: done"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	spec := runner.Started()[0]
	if spec.Path != "/bin/claude" || spec.Dir != "/wt" || spec.Stdin != instructions+"\n\n---\n\nTask:\n"+prompt {
		t.Fatalf("spec %+v", spec)
	}
	// (d) a read-only Step's only writable root is the scratch directory.
	if spec.Confine == nil || !slices.Equal(spec.Confine.WritableRoots, []string{"/scratch"}) {
		t.Fatalf("read-only confinement %+v", spec.Confine)
	}
	if !contains(spec.Args, "--tools", "Read,Grep,Glob") || slices.Contains(spec.Args, "--permission-mode") {
		t.Fatalf("read-only argv %q", spec.Args)
	}
	if !contains(spec.Args, "--setting-sources", "") || !slices.Contains(spec.Args, "--strict-mcp-config") {
		t.Fatalf("repository settings or MCP not shut out: %q", spec.Args)
	}
	// Without usage in the result line every measurement is unknown; the model is the session's.
	u := res.Usage[0]
	if u.Provider != "claude" || u.Model != "claude-sonnet-5-5" || u.InputTokens.Source != ports.UsageUnknown || u.Cost.Source != ports.UsageUnknown {
		t.Fatalf("usage %+v", u)
	}
}

// (g) argv and env carry no prompt, instruction text or secret, and never an approval bypass.
func TestArgvCarriesNoPromptAndNoBypass(t *testing.T) {
	for _, write := range []bool{false, true} {
		req := request()
		req.WorktreeWrite = write
		_, _, runner := start(t, req, fakes.Script{Stdout: okStream})
		spec := runner.Started()[0]
		for _, a := range append(slices.Clone(spec.Args), spec.Env...) {
			if strings.Contains(a, "dangerously") || strings.Contains(a, "SECRET-INSTRUCTION") || strings.Contains(a, "fix the bug") || a == "bypassPermissions" {
				t.Fatalf("forbidden argv/env %q", a)
			}
		}
	}
}

// (c) a write Step is confined to the Worktree and the scratch directory (ADR-0081); acceptEdits
// allows only the file tools.
func TestWriteRunIsConfinedToTheWorktree(t *testing.T) {
	req := request()
	req.WorktreeWrite = true
	_, _, runner := start(t, req, fakes.Script{Stdout: okStream})
	spec := runner.Started()[0]
	if spec.Confine == nil || !slices.Equal(spec.Confine.WritableRoots, []string{"/wt", "/scratch"}) {
		t.Fatalf("write confinement %+v", spec.Confine)
	}
	if !contains(spec.Args, "--permission-mode", "acceptEdits") || !contains(spec.Args, "--tools", "Read,Edit,Write,Glob,Grep") || !contains(spec.Args, "--allowedTools", "Read,Edit,Write,Glob,Grep") {
		t.Fatalf("write argv %q", spec.Args)
	}
	if strings.Contains(strings.Join(spec.Args, " "), "Bash") {
		t.Fatal("a shell tool reached a write run")
	}
}

func TestModel(t *testing.T) {
	req := request()
	req.Model = "claude-opus-5-5"
	_, _, runner := start(t, req, fakes.Script{Stdout: okStream})
	if !contains(runner.Started()[0].Args, "--model", "claude-opus-5-5") {
		t.Fatal("model not passed")
	}
	_, _, runner = start(t, request(), fakes.Script{Stdout: okStream})
	if slices.Contains(runner.Started()[0].Args, "--model") {
		t.Fatal("no model means no flag")
	}
	req.Model = "--dangerously-skip-permissions"
	runner = &fakes.ProcessRunner{}
	if _, err := claude.New(fakes.Resolver{"claude": "/bin/claude"}, runner, domain.DefaultRedactor()).Start(context.Background(), req, &rec{}); !errors.Is(err, domain.ErrInvalid) || len(runner.Started()) != 0 {
		t.Fatalf("invalid model: %v", err)
	}
}

func TestFailures(t *testing.T) {
	cases := []struct {
		name, code, msg string
		sc              fakes.Script
	}{
		{"agent error", cliagent.CodeAgentError, "boom", fakes.Script{Stdout: `{"type":"result","subtype":"error_during_execution","is_error":true,"result":"boom"}` + "\n"}},
		{"error subtype without flag", cliagent.CodeAgentError, "max", fakes.Script{Stdout: `{"type":"result","subtype":"error_max_turns","result":"max"}` + "\n"}},
		{"exit code with redacted stderr", cliagent.CodeExitError, "auth required", fakes.Script{Code: 1, Stderr: "auth required sk-ant-abcdefghijklmnopqrstuvwxyz\n"}},
		{"no result line", cliagent.CodeProtocolError, "without a result", fakes.Script{Stdout: `{"type":"system","subtype":"init"}` + "\n"}},
		{"unreadable stream", cliagent.CodeOutputError, "could not read", fakes.Script{Stdout: strings.Repeat("x", 5<<20)}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, _, _ := start(t, request(), c.sc)
			if res.Outcome != ports.OutcomeFailed || res.ErrorCode != c.code || !strings.Contains(res.ErrorDetail, c.msg) {
				t.Fatalf("got %+v, want %s containing %q", res, c.code, c.msg)
			}
			if strings.Contains(res.ErrorDetail, "sk-ant-") {
				t.Fatalf("secret in detail %q", res.ErrorDetail)
			}
		})
	}
}

func TestPermissionDenialsAreReported(t *testing.T) {
	s := `{"type":"result","subtype":"success","is_error":false,"result":"x","permission_denials":[{"tool_name":"Bash"},{"tool_name":"WebFetch"}]}` + "\n"
	res, sink, _ := start(t, request(), fakes.Script{Stdout: s})
	if res.Outcome != ports.OutcomeSucceeded || !strings.Contains(sink.all(), "denial: Bash\ndenial: WebFetch") {
		t.Fatalf("result %+v output:\n%s", res, sink.all())
	}
}

// (a) and (b): usage in the result line is reported; absent fields stay unknown, never 0.
func TestUsageFromTheResultLine(t *testing.T) {
	s := `{"type":"system","subtype":"init","model":"claude-sonnet-5-5"}
{"type":"result","subtype":"success","result":"ok","duration_ms":1200,"total_cost_usd":0.0123,"usage":{"input_tokens":10,"output_tokens":0,"cache_read_input_tokens":5}}
`
	res, _, _ := start(t, request(), fakes.Script{Stdout: s})
	u := res.Usage[0]
	if *u.InputTokens.Value != 10 || u.OutputTokens.Source != ports.UsageReported || *u.OutputTokens.Value != 0 || *u.CacheReadTokens.Value != 5 || *u.WallDurationMS.Value != 1200 {
		t.Fatalf("usage %+v", u)
	}
	if u.CacheWriteTokens.Source != ports.UsageUnknown || u.CacheWriteTokens.Value != nil {
		t.Fatal("an absent field must be unknown")
	}
	if u.Cost.Source != ports.UsageReported || u.Cost.Amount != "0.0123" || u.Cost.Currency != "USD" {
		t.Fatalf("cost %+v", u.Cost)
	}
	if err := domain.ValidateUsage(res.Usage); err != nil {
		t.Fatal(err)
	}
	s = `{"type":"result","subtype":"success","result":"ok","total_cost_usd":-1}` + "\n"
	res, _, _ = start(t, request(), fakes.Script{Stdout: s})
	if res.Usage[0].Cost.Source != ports.UsageUnknown {
		t.Fatal("a negative cost is not a reported cost")
	}
}

// (e) and (f): refusals happen before any process starts.
func TestRefusals(t *testing.T) {
	cases := map[string]struct {
		mut    func(*ports.AgentRequest)
		runErr error
		reason string
	}{
		"worktree commands":       {func(r *ports.AgentRequest) { r.WorktreeWrite, r.WorktreeCommands = true, []string{"go test"} }, nil, ports.RefusalWorktreeCommands},
		"MCP servers":             {func(r *ports.AgentRequest) { r.MCPServers = []string{"docs"} }, nil, ports.RefusalMCP},
		"confinement unavailable": {func(*ports.AgentRequest) {}, ports.ErrConfinementUnavailable, ports.RefusalConfinementUnavailable},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			req := request()
			c.mut(&req)
			runner := &fakes.ProcessRunner{Err: c.runErr}
			_, err := claude.New(fakes.Resolver{"claude": "/bin/claude"}, runner, domain.DefaultRedactor()).Start(context.Background(), req, &rec{})
			var ref *ports.AgentRefusal
			if !errors.As(err, &ref) || ref.Reason != c.reason || ref.Provider != "claude" || !errors.Is(err, ports.ErrUnenforceable) {
				t.Fatalf("err %v", err)
			}
			if len(runner.Started()) != 0 {
				t.Fatal("a process was started")
			}
		})
	}
}

func TestMissingExecutable(t *testing.T) {
	runner := &fakes.ProcessRunner{}
	_, err := claude.New(fakes.Resolver{}, runner, domain.DefaultRedactor()).Start(context.Background(), request(), &rec{})
	if !errors.Is(err, ports.ErrExecutableNotFound) || len(runner.Started())+len(runner.Refused()) != 0 {
		t.Fatalf("err %v", err)
	}
}

func TestCancel(t *testing.T) {
	runner := &fakes.ProcessRunner{Script: fakes.Script{Stdout: `{"type":"system","subtype":"init"}` + "\n", Hang: true}}
	run, err := claude.New(fakes.Resolver{"claude": "/bin/claude"}, runner, domain.DefaultRedactor()).Start(context.Background(), request(), &rec{})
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
	p := claude.New(fakes.Resolver{}, &fakes.ProcessRunner{}, domain.DefaultRedactor())
	if p.Name() != "claude" || p.Isolation() != domain.IsolationAmbient {
		t.Fatalf("%s %s", p.Name(), p.Isolation())
	}
	var _ ports.AgentProvider = p
}

// contains reports whether flag is directly followed by value.
func contains(args []string, flag, value string) bool {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == flag && args[i+1] == value {
			return true
		}
	}
	return false
}
