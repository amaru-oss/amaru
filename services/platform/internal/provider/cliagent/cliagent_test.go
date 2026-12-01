package cliagent_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/ports/fakes"
	"github.com/rluders/amaru/services/platform/internal/provider/cliagent"
)

// parse reads a tiny test protocol: {"t":"text"|"done"|"fail"|"usage", ...}.
func parse(raw []byte) cliagent.Line {
	var ev struct {
		T   string `json:"t"`
		V   string `json:"v"`
		In  uint64 `json:"in"`
		Out uint64 `json:"out"`
	}
	if json.Unmarshal(raw, &ev) != nil {
		return cliagent.Line{}
	}
	switch ev.T {
	case "text":
		return cliagent.Line{Items: []cliagent.Item{{Stream: ports.AgentText, Text: ev.V}}}
	case "done":
		return cliagent.Line{Verdict: &cliagent.Verdict{}}
	case "fail":
		return cliagent.Line{Verdict: &cliagent.Verdict{Failed: true, Message: ev.V}}
	case "usage":
		return cliagent.Line{Usage: &ports.UsageReport{InputTokens: cliagent.Reported(ev.In), OutputTokens: cliagent.Reported(ev.Out)}}
	}
	return cliagent.Line{}
}

type sink struct {
	mu  sync.Mutex
	out []string
}

func (s *sink) Output(st ports.AgentStream, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.out = append(s.out, string(st)+":"+text)
}

func spec() cliagent.Spec {
	return cliagent.Spec{Name: "fake", Model: "m-1", Parse: parse, Redactor: domain.DefaultRedactor()}
}

func procSpec() ports.ProcSpec {
	return ports.ProcSpec{Path: "/bin/fake", Dir: "/w", Confine: &ports.Confinement{WritableRoots: []string{"/s"}}}
}

func start(t *testing.T, s fakes.Script) (ports.AgentResult, *sink) {
	t.Helper()
	r := &fakes.ProcessRunner{Script: s}
	var out sink
	run, err := cliagent.Start(context.Background(), r, procSpec(), &out, spec())
	if err != nil {
		t.Fatal(err)
	}
	return run.Wait(), &out
}

func TestSuccessStreamsOutputAndReportsUnknownUsage(t *testing.T) {
	res, out := start(t, fakes.Script{Stdout: `{"t":"text","v":"hello"}` + "\n" + `{"t":"done"}` + "\n"})
	if res.Outcome != ports.OutcomeSucceeded || res.ErrorCode != "" {
		t.Fatalf("result %+v", res)
	}
	if strings.Join(out.out, "|") != "text:hello" {
		t.Fatalf("output %v", out.out)
	}
	if len(res.Usage) != 1 {
		t.Fatalf("usage %+v", res.Usage)
	}
	u := res.Usage[0]
	if u.Provider != "fake" || u.Model != "m-1" {
		t.Fatalf("labels %+v", u)
	}
	for _, m := range []*ports.IntMeasurement{u.InputTokens, u.OutputTokens, u.CacheReadTokens, u.CacheWriteTokens, u.WallDurationMS} {
		if m == nil || m.Source != ports.UsageUnknown || m.Value != nil {
			t.Fatalf("missing measurement is not unknown: %+v", m)
		}
	}
	if u.Cost.Source != ports.UsageUnknown || u.Credits.Source != ports.UsageUnknown {
		t.Fatalf("cost/credits %+v %+v", u.Cost, u.Credits)
	}
	if err := domain.ValidateUsage(res.Usage); err != nil {
		t.Fatal(err)
	}
	if res.Confinement == nil || res.Confinement.ABI != 1 || res.Confinement.WritableRoots[0] != "/s" {
		t.Fatalf("enforced confinement not reported: %+v", res.Confinement)
	}
}

func TestReportedUsageIsKeptAndValid(t *testing.T) {
	res, _ := start(t, fakes.Script{Stdout: `{"t":"usage","in":0,"out":7}` + "\n" + `{"t":"done"}` + "\n"})
	u := res.Usage[0]
	if u.InputTokens.Source != ports.UsageReported || *u.InputTokens.Value != 0 || *u.OutputTokens.Value != 7 {
		t.Fatalf("usage %+v", u)
	}
	if u.CacheReadTokens.Source != ports.UsageUnknown {
		t.Fatal("an unreported field must stay unknown")
	}
	if err := domain.ValidateUsage(res.Usage); err != nil {
		t.Fatal(err)
	}
}

func TestFailures(t *testing.T) {
	const secret = "sk-abcdefghijklmnopqrstuvwxyz012345"
	cases := []struct {
		name   string
		script fakes.Script
		code   string
		detail string
	}{
		{"agent error", fakes.Script{Stdout: `{"t":"fail","v":"quota"}` + "\n"}, cliagent.CodeAgentError, "quota"},
		{"failure is not overwritten by a later success", fakes.Script{Stdout: `{"t":"fail","v":"x"}` + "\n" + `{"t":"done"}` + "\n"}, cliagent.CodeAgentError, "x"},
		{"empty agent message", fakes.Script{Stdout: `{"t":"fail"}` + "\n"}, cliagent.CodeAgentError, "fake reported an error"},
		{"nonzero exit with redacted stderr", fakes.Script{Stdout: `{"t":"done"}` + "\n", Stderr: "boom token " + secret, Code: 2}, cliagent.CodeExitError, "fake exited with code 2: boom token"},
		{"no terminal event", fakes.Script{Stdout: `{"t":"text","v":"a"}` + "\n"}, cliagent.CodeProtocolError, "without a result"},
		{"wait error", fakes.Script{Stdout: `{"t":"done"}` + "\n", WaitErr: errors.New("wait broke")}, cliagent.CodeProcessError, "wait broke"},
		{"unreadable stream", fakes.Script{Stdout: strings.Repeat("x", 5<<20) + "\n"}, cliagent.CodeOutputError, "could not read fake output"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, _ := start(t, c.script)
			if res.Outcome != ports.OutcomeFailed || res.ErrorCode != c.code || !strings.Contains(res.ErrorDetail, c.detail) {
				t.Fatalf("got %+v, want %s containing %q", res, c.code, c.detail)
			}
			if strings.Contains(res.ErrorDetail, secret) {
				t.Fatalf("secret reached the error detail: %q", res.ErrorDetail)
			}
			if len(res.Usage) != 1 {
				t.Fatal("a failed run still reports usage")
			}
		})
	}
}

func TestMalformedAndUnknownLinesAreIgnored(t *testing.T) {
	res, out := start(t, fakes.Script{Stdout: "not json\n{\"t\":\"new-kind\"}\n\n{\"t\":\"text\",\"v\":\"a\"}\n{\"t\":\"done\"}\n"})
	if res.Outcome != ports.OutcomeSucceeded || len(out.out) != 1 {
		t.Fatalf("result %+v output %v", res, out.out)
	}
}

func TestCancelEndsTheRunAsCancelled(t *testing.T) {
	r := &fakes.ProcessRunner{Script: fakes.Script{Stdout: `{"t":"text","v":"working"}` + "\n", Hang: true}}
	run, err := cliagent.Start(context.Background(), r, procSpec(), &sink{}, spec())
	if err != nil {
		t.Fatal(err)
	}
	run.Cancel()
	run.Cancel() // idempotent
	if res := waitWithin(t, run); res.Outcome != ports.OutcomeCancelled || res.ErrorCode != "" {
		t.Fatalf("result %+v", res)
	}
}

func TestContextEndCancelsTheRun(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	r := &fakes.ProcessRunner{Script: fakes.Script{Hang: true}}
	run, err := cliagent.Start(ctx, r, procSpec(), &sink{}, spec())
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	if res := waitWithin(t, run); res.Outcome != ports.OutcomeCancelled {
		t.Fatalf("result %+v", res)
	}
}

func waitWithin(t *testing.T, run ports.AgentRun) ports.AgentResult {
	t.Helper()
	ch := make(chan ports.AgentResult, 1)
	go func() { ch <- run.Wait() }()
	select {
	case res := <-ch:
		if again := run.Wait(); again.Outcome != res.Outcome {
			t.Fatal("Wait is not stable")
		}
		return res
	case <-time.After(5 * time.Second):
		t.Fatal("run did not end")
	}
	return ports.AgentResult{}
}

func TestUnavailableConfinementIsATypedRefusal(t *testing.T) {
	r := &fakes.ProcessRunner{Err: ports.ErrConfinementUnavailable}
	_, err := cliagent.Start(context.Background(), r, procSpec(), &sink{}, spec())
	var ref *ports.AgentRefusal
	if !errors.As(err, &ref) || ref.Reason != ports.RefusalConfinementUnavailable || !errors.Is(err, ports.ErrUnenforceable) {
		t.Fatalf("err %v", err)
	}
	if len(r.Started()) != 0 {
		t.Fatal("a process was started")
	}
}

func TestAnUnconfinedAgentIsNeverStarted(t *testing.T) {
	r := &fakes.ProcessRunner{}
	s := procSpec()
	s.Confine = nil
	if _, err := cliagent.Start(context.Background(), r, s, &sink{}, spec()); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("err %v", err)
	}
	if len(r.Started())+len(r.Refused()) != 0 {
		t.Fatal("the runner was called")
	}
}

func TestOtherStartErrorsAreWrapped(t *testing.T) {
	r := &fakes.ProcessRunner{Err: ports.ErrExecutableNotFound}
	if _, err := cliagent.Start(context.Background(), r, procSpec(), &sink{}, spec()); !errors.Is(err, ports.ErrExecutableNotFound) || errors.Is(err, ports.ErrUnenforceable) {
		t.Fatalf("err %v", err)
	}
}

func TestCheck(t *testing.T) {
	ok := ports.AgentRequest{Worktree: "/w", ScratchDir: "/s", Model: "claude-x"}
	if err := cliagent.Check(ok); err != nil {
		t.Fatal(err)
	}
	bad := map[string]func(*ports.AgentRequest){
		"flag as model":              func(r *ports.AgentRequest) { r.Model = "--dangerously-skip-permissions" },
		"relative worktree":          func(r *ports.AgentRequest) { r.Worktree = "w" },
		"unclean scratch":            func(r *ports.AgentRequest) { r.ScratchDir = "/s/../x" },
		"same directories":           func(r *ports.AgentRequest) { r.ScratchDir = "/w" },
		"commands without write":     func(r *ports.AgentRequest) { r.WorktreeCommands = []string{"go test"} },
		"invalid command (no write)": func(r *ports.AgentRequest) { r.WorktreeWrite, r.WorktreeCommands = true, []string{"rm -rf /; x"} },
	}
	for name, mut := range bad {
		r := ok
		mut(&r)
		if err := cliagent.Check(r); !errors.Is(err, domain.ErrInvalid) {
			t.Errorf("%s: err %v", name, err)
		}
	}
}

func TestConfinementRoots(t *testing.T) {
	req := ports.AgentRequest{Worktree: "/w", ScratchDir: "/s"}
	if c := cliagent.Confinement(req, "/cache"); strings.Join(c.WritableRoots, ",") != "/s,/cache" {
		t.Fatalf("read-only roots %v", c.WritableRoots)
	}
	req.WorktreeWrite = true
	if c := cliagent.Confinement(req); strings.Join(c.WritableRoots, ",") != "/w" {
		t.Fatalf("write roots %v", c.WritableRoots)
	}
}

func TestStdinCarriesInstructionsBeforeTheTask(t *testing.T) {
	if got := cliagent.Stdin(ports.AgentRequest{Prompt: "p"}); got != "p" {
		t.Fatal(got)
	}
	got := cliagent.Stdin(ports.AgentRequest{Instructions: "be careful", Prompt: "fix it"})
	if !strings.HasPrefix(got, "be careful") || !strings.HasSuffix(got, "Task:\nfix it") {
		t.Fatal(got)
	}
}
