// Package cliagent runs a headless agent CLI that prints one JSON event per line and maps it to a
// ports.AgentRun. Vendor packages own their flags and event shapes and pass a Parser; this package
// owns the process lifecycle, cancellation, failure classification, stderr redaction and the
// completion of usage reports (ADR-0079 item 4, shared with ADR-0078 and ADR-0080).
//
// Adapted from the earlier internal implementation's provider/cliagent at commit c8a2f6e
// (ADR-0079); see PROVENANCE.md.
package cliagent

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

const (
	terminateGrace = 5 * time.Second
	stderrTail     = 2 << 10
	maxLine        = 4 << 20
	maxDetail      = 4 << 10
)

// Failure codes of a run that started (ErrorCode of the result).
const (
	CodeAgentError    = "agent_error"    // the CLI reported that the run failed
	CodeProcessError  = "process_error"  // waiting for the process failed
	CodeOutputError   = "output_error"   // stdout could not be read
	CodeExitError     = "exit_error"     // non-zero exit without a reported failure
	CodeProtocolError = "protocol_error" // the stream ended without a terminal event
)

// Item is one piece of output from a stream line.
type Item struct {
	Stream ports.AgentStream
	Text   string
}

// Verdict is decided by a terminal (or error) event of the stream.
type Verdict struct {
	Failed  bool
	Message string
}

// Line is what a Parser reads from one stdout line. Malformed or unknown lines give the zero
// value, so CLI additions never break a run.
type Line struct {
	Items   []Item
	Verdict *Verdict
	// Usage is set by a line that reports usage. The latest report wins; fields left nil become
	// unknown (Complete).
	Usage *ports.UsageReport
}

// Parser maps one stdout line.
type Parser func(raw []byte) Line

// Spec is the vendor part of a run.
type Spec struct {
	Name     string // Provider id, used in messages and usage ("codex")
	Model    string // the requested model, recorded on usage when set
	Parse    Parser
	Redactor domain.Redactor
}

// Check validates the parts of a request every CLI adapter relies on: the model, absolute
// directories, and command prefixes. It returns domain.ErrInvalid.
func Check(req ports.AgentRequest) error {
	if req.Model != "" && !domain.ValidModel(req.Model) {
		return fmt.Errorf("%w: invalid model", domain.ErrInvalid)
	}
	if !absClean(req.Worktree) || !absClean(req.ScratchDir) || req.Worktree == req.ScratchDir {
		return fmt.Errorf("%w: worktree and scratch directory must be distinct absolute clean paths", domain.ErrInvalid)
	}
	for _, c := range req.WorktreeCommands {
		if err := domain.ValidWorktreeCommand(c); err != nil {
			return err
		}
	}
	if len(req.WorktreeCommands) > 0 && !req.WorktreeWrite {
		return fmt.Errorf("%w: worktree commands need worktree write", domain.ErrInvalid)
	}
	return nil
}

func absClean(p string) bool { return p != "" && filepath.IsAbs(p) && filepath.Clean(p) == p }

// Confinement is the write confinement of a run (ADR-0057, ADR-0081): the scratch directory
// always, and the Worktree too for a write run. No CLI home is ever a root.
func Confinement(req ports.AgentRequest) *ports.Confinement {
	if req.WorktreeWrite {
		return &ports.Confinement{WritableRoots: []string{req.Worktree, req.ScratchDir}}
	}
	return &ports.Confinement{WritableRoots: []string{req.ScratchDir}}
}

// Stdin puts the Agent's instructions ahead of the task. Neither ever goes on argv.
func Stdin(req ports.AgentRequest) string {
	if strings.TrimSpace(req.Instructions) == "" {
		return req.Prompt
	}
	return req.Instructions + "\n\n---\n\nTask:\n" + req.Prompt
}

// Refuse returns the typed refusal of a Provider.
func Refuse(name, reason, detail string) error {
	return &ports.AgentRefusal{Provider: name, Reason: reason, Detail: detail}
}

// Start launches spec and follows its stream. A runner that cannot enforce the requested
// confinement gives a RefusalConfinementUnavailable refusal; nothing was started.
func Start(ctx context.Context, runner ports.ProcessRunner, spec ports.ProcSpec, sink ports.AgentSink, s Spec) (ports.AgentRun, error) {
	if spec.Confine == nil {
		return nil, fmt.Errorf("%w: %s: an agent is started confined or not at all", domain.ErrInvalid, s.Name)
	}
	proc, err := runner.Start(ctx, spec)
	switch {
	case errors.Is(err, ports.ErrConfinementUnavailable):
		return nil, Refuse(s.Name, ports.RefusalConfinementUnavailable, "write confinement cannot be enforced on this host")
	case err != nil:
		return nil, fmt.Errorf("%s: %w", s.Name, err)
	}
	r := &run{ctx: ctx, spec: s, proc: proc, done: make(chan ports.AgentResult, 1)}
	go func() { r.done <- r.pump(sink) }()
	return r, nil
}

type run struct {
	ctx       context.Context
	spec      Spec
	proc      ports.Proc
	done      chan ports.AgentResult
	once      sync.Once
	cancelled atomic.Bool
	wait      sync.Once
	result    ports.AgentResult
}

func (r *run) Wait() ports.AgentResult {
	r.wait.Do(func() { r.result = <-r.done })
	return r.result
}

func (r *run) Cancel() {
	r.once.Do(func() {
		r.cancelled.Store(true)
		r.proc.Terminate(terminateGrace)
	})
}

func (r *run) pump(sink ports.AgentSink) ports.AgentResult {
	var tail tailBuffer
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); _, _ = io.Copy(&tail, r.proc.Stderr()) }()

	var final *Verdict
	var usage *ports.UsageReport
	sc := bufio.NewScanner(r.proc.Stdout())
	sc.Buffer(make([]byte, 0, 64<<10), maxLine)
	for sc.Scan() {
		l := r.spec.Parse(sc.Bytes())
		for _, it := range l.Items {
			sink.Output(it.Stream, it.Text)
		}
		if l.Verdict != nil && (final == nil || l.Verdict.Failed) { // a failure is never overwritten by a later success
			final = l.Verdict
		}
		if l.Usage != nil {
			usage = l.Usage
		}
	}
	scanErr := sc.Err()
	if scanErr != nil {
		r.proc.Terminate(time.Second)
		_, _ = io.Copy(io.Discard, r.proc.Stdout())
	}
	wg.Wait()
	code, waitErr := r.proc.Wait()

	res := ports.AgentResult{Usage: []ports.UsageReport{Complete(r.spec.Name, r.spec.Model, usage)}}
	if cp, ok := r.proc.(ports.ConfinedProc); ok {
		c := cp.Confinement()
		res.Confinement = &c
	}
	switch {
	case r.cancelled.Load() || r.ctx.Err() != nil:
		res.Outcome = ports.OutcomeCancelled
		return res
	case final != nil && final.Failed:
		return r.fail(res, CodeAgentError, orDefault(final.Message, r.spec.Name+" reported an error"))
	case waitErr != nil:
		return r.fail(res, CodeProcessError, waitErr.Error())
	case scanErr != nil:
		return r.fail(res, CodeOutputError, "could not read "+r.spec.Name+" output: "+scanErr.Error())
	case code != 0:
		msg := fmt.Sprintf("%s exited with code %d", r.spec.Name, code)
		if t := strings.TrimSpace(tail.String()); t != "" {
			msg += ": " + t
		}
		return r.fail(res, CodeExitError, msg)
	case final == nil:
		return r.fail(res, CodeProtocolError, r.spec.Name+" ended without a result")
	}
	res.Outcome = ports.OutcomeSucceeded
	return res
}

func (r *run) fail(res ports.AgentResult, code, msg string) ports.AgentResult {
	msg, _ = r.spec.Redactor.Redact(msg)
	if len(msg) > maxDetail {
		msg = strings.ToValidUTF8(msg[:maxDetail], "") + "…"
	}
	res.Outcome, res.ErrorCode, res.ErrorDetail = ports.OutcomeFailed, code, msg
	return res
}

func orDefault(s, d string) string {
	if strings.TrimSpace(s) == "" {
		return d
	}
	return s
}

// Complete returns the usage report of a run: the Provider id, the requested model when set, and
// every measurement the CLI did not report marked unknown, never 0 (ADR-0033). A nil report
// gives a report with every measurement unknown.
func Complete(provider, model string, u *ports.UsageReport) ports.UsageReport {
	var r ports.UsageReport
	if u != nil {
		r = *u
	}
	r.Provider = provider
	if r.Model == "" && model != "" {
		r.Model = model
	}
	unknown := func(m **ports.IntMeasurement) {
		if *m == nil {
			*m = &ports.IntMeasurement{Source: ports.UsageUnknown}
		}
	}
	unknown(&r.InputTokens)
	unknown(&r.OutputTokens)
	unknown(&r.CacheReadTokens)
	unknown(&r.CacheWriteTokens)
	unknown(&r.WallDurationMS)
	if r.Credits == nil {
		r.Credits = &ports.DoubleMeasurement{Source: ports.UsageUnknown}
	}
	if r.Cost == nil {
		r.Cost = &ports.Cost{Source: ports.UsageUnknown}
	}
	return r
}

// Reported is a reported integer measurement.
func Reported(v uint64) *ports.IntMeasurement {
	return &ports.IntMeasurement{Source: ports.UsageReported, Value: &v}
}

// Snippet collapses whitespace and shortens s for an output line.
func Snippet(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		return string(r[:max]) + "…"
	}
	return s
}

type tailBuffer struct{ b []byte }

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if len(t.b) > stderrTail {
		t.b = bytes.Clone(t.b[len(t.b)-stderrTail:])
	}
	return len(p), nil
}
func (t *tailBuffer) String() string { return strings.ToValidUTF8(string(t.b), "") }
