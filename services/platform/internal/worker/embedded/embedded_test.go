package embedded_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/coordinator/coordtest"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/ports/fakes"
	"github.com/rluders/amaru/services/platform/internal/worker/embedded"
	"github.com/rluders/amaru/services/platform/internal/worker/inproc"
)

var created = time.Date(2026, 10, 27, 12, 0, 0, 0, time.UTC)

type rig struct {
	t     *testing.T
	store *fakes.ExecutionStore
	c     *coordinator.Coordinator
	pl    ports.PlatformLink
	wl    ports.WorkerLink
	ctx   context.Context
	done  chan error // the Worker's Run result
}

// newRig serves a coordinator and an embedded Worker over an in-process link, with the real clock.
func newRig(t *testing.T, w *embedded.Worker, lease time.Duration) *rig {
	t.Helper()
	return newRigWithLink(t, w, lease, inproc.Pair)
}

func newRigWithLink(t *testing.T, w *embedded.Worker, lease time.Duration, pair func() (ports.PlatformLink, ports.WorkerLink)) *rig {
	t.Helper()
	store := fakes.NewExecutionStore()
	c := coordinator.New(store, time.Now, coordtest.Permissive, coordinator.WithLeasePeriod(lease))
	pl, wl := pair()
	ctx, cancel := context.WithCancel(context.Background())
	r := &rig{t: t, store: store, c: c, pl: pl, wl: wl, ctx: ctx, done: make(chan error, 1)}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		if err := c.Serve(ctx, pl, "embedded"); err != nil {
			t.Errorf("Serve: %v", err)
		}
	}()
	go func() { defer wg.Done(); r.done <- w.Run(ctx, wl) }()
	t.Cleanup(func() { cancel(); pl.Close(); wg.Wait() })
	return r
}

func (r *rig) queue(execID string, steps ...string) {
	r.t.Helper()
	e := domain.Execution{ID: execID, State: domain.ExecQueued, CreatedAt: created, RequestedBy: coordtest.Requester, Trigger: domain.TriggerManual}
	ss := make([]domain.StepExecution, len(steps))
	for i, id := range steps {
		ss[i] = domain.StepExecution{ID: id, ExecutionID: execID, State: domain.StepPending, Capability: "code.test"}
	}
	_, ss, err := r.store.Create(r.ctx, e, ss)
	if err != nil {
		r.t.Fatal(err)
	}
	for i := range ss {
		_ = ss[i].Plan()
	}
	if _, err := r.store.Commit(r.ctx, ports.ExecutionChange{Steps: ss}); err != nil {
		r.t.Fatal(err)
	}
	r.c.Wake()
}

func (r *rig) until(what string, cond func() bool) {
	r.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			r.t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (r *rig) states(execID string) map[string]domain.StepState {
	_, steps, err := r.store.Get(r.ctx, execID)
	if err != nil {
		r.t.Fatal(err)
	}
	m := map[string]domain.StepState{}
	for _, s := range steps {
		m[s.ID] = s.State
	}
	return m
}

func succeed(context.Context, ports.Assignment) embedded.Outcome {
	return embedded.Outcome{Result: ports.OutcomeSucceeded}
}

func TestStepRunsEndToEndThroughTheWorkerInterface(t *testing.T) {
	var got ports.Assignment
	r := newRig(t, &embedded.Worker{HeartbeatPeriod: time.Hour, Runner: embedded.RunnerFunc(
		func(_ context.Context, a ports.Assignment) embedded.Outcome { got = a; return succeed(nil, a) })}, time.Minute)
	r.queue("e1", "s1")
	r.until("the Execution to succeed", func() bool { e, _, _ := r.store.Get(r.ctx, "e1"); return e.State == domain.ExecSucceeded })
	if got.StepID != "s1" || got.Capability != "code.test" || got.Lease.FencingToken != 1 || got.IdempotencyKey != "e1/s1" {
		t.Fatalf("the Runner saw %+v", got)
	}
	e, _, _ := r.store.Get(r.ctx, "e1")
	if e.State != domain.ExecSucceeded {
		t.Fatalf("execution %s", e.State)
	}
}

func TestFailureAndPanicAreReported(t *testing.T) {
	r := newRig(t, &embedded.Worker{Slots: 2, HeartbeatPeriod: time.Hour, Runner: embedded.RunnerFunc(
		func(_ context.Context, a ports.Assignment) embedded.Outcome {
			if a.StepID == "bad" {
				panic("boom")
			}
			return embedded.Outcome{Result: ports.OutcomeFailed, ErrorCode: "tests_failed", ErrorDetail: "1 failed"}
		})}, time.Minute)
	// One Execution each: a failed Step cancels the Steps of its Execution that are not leased yet
	// (settle), so two Steps of one Execution both fail only when both were leased in time.
	r.queue("e1", "bad")
	r.queue("e2", "ok")
	r.until("both Steps to fail", func() bool {
		return r.states("e1")["bad"] == domain.StepFailed && r.states("e2")["ok"] == domain.StepFailed
	})
	for exec, want := range map[string]string{"e1": "runner_panic", "e2": "tests_failed"} {
		_, steps, _ := r.store.Get(r.ctx, exec)
		for _, s := range steps {
			if s.Error == nil || s.Error.Code != want {
				t.Errorf("%s: error %+v, want code %s", s.ID, s.Error, want)
			}
		}
	}
}

func TestAssignmentsRunOnTheRunnerOfTheirCapability(t *testing.T) {
	var ran atomic.Int32
	byCapability := &embedded.Worker{Slots: 2, HeartbeatPeriod: time.Hour, Runners: map[string]embedded.Runner{
		"code.test": embedded.RunnerFunc(func(_ context.Context, a ports.Assignment) embedded.Outcome { ran.Add(1); return succeed(nil, a) }),
	}}
	r := newRig(t, byCapability, time.Minute)
	r.queue("e1", "s1")
	r.until("the mapped Step to succeed", func() bool { return r.states("e1")["s1"] == domain.StepSucceeded })
	if ran.Load() != 1 {
		t.Fatalf("the code.test Runner ran %d times", ran.Load())
	}

	// A Capability with no Runner, and no default Runner, fails the attempt.
	unmapped := &embedded.Worker{HeartbeatPeriod: time.Hour, Runners: map[string]embedded.Runner{"agent.run": embedded.RunnerFunc(succeed)}}
	r = newRig(t, unmapped, time.Minute)
	r.queue("e1", "s1")
	r.until("the unmapped Step to fail", func() bool { return r.states("e1")["s1"] == domain.StepFailed })
	if _, steps, _ := r.store.Get(r.ctx, "e1"); steps[0].Error == nil || steps[0].Error.Code != embedded.CodeCapabilityUnsupported {
		t.Fatalf("error %+v", steps[0].Error)
	}

	// The default Runner takes what the map does not name.
	var fallback atomic.Int32
	mixed := &embedded.Worker{HeartbeatPeriod: time.Hour, Runners: map[string]embedded.Runner{"agent.run": embedded.RunnerFunc(succeed)},
		Runner: embedded.RunnerFunc(func(_ context.Context, a ports.Assignment) embedded.Outcome { fallback.Add(1); return succeed(nil, a) })}
	r = newRig(t, mixed, time.Minute)
	r.queue("e1", "s1")
	r.until("the default Runner's Step to succeed", func() bool { return r.states("e1")["s1"] == domain.StepSucceeded })
	if fallback.Load() != 1 {
		t.Fatalf("the default Runner ran %d times", fallback.Load())
	}
}

func TestSlotsLimitConcurrency(t *testing.T) {
	var cur, peak atomic.Int32
	r := newRig(t, &embedded.Worker{Slots: 2, HeartbeatPeriod: time.Hour, Runner: embedded.RunnerFunc(
		func(_ context.Context, a ports.Assignment) embedded.Outcome {
			n := cur.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(30 * time.Millisecond)
			cur.Add(-1)
			return succeed(nil, a)
		})}, time.Minute)
	r.queue("e1", "s1", "s2", "s3", "s4", "s5")
	r.until("all Steps to succeed", func() bool {
		for _, st := range r.states("e1") {
			if st != domain.StepSucceeded {
				return false
			}
		}
		return true
	})
	if peak.Load() != 2 {
		t.Fatalf("peak concurrency %d, want 2", peak.Load())
	}
}

func TestHeartbeatRenewsTheLeaseWhileTheRunnerWorks(t *testing.T) {
	release := make(chan struct{})
	r := newRig(t, &embedded.Worker{HeartbeatPeriod: 10 * time.Millisecond, Runner: embedded.RunnerFunc(
		func(ctx context.Context, a ports.Assignment) embedded.Outcome {
			select {
			case <-release:
			case <-ctx.Done():
			}
			return succeed(nil, a)
		})}, time.Minute)
	r.queue("e1", "s1")
	var first time.Time
	r.until("a Lease", func() bool {
		_, steps, _ := r.store.Get(r.ctx, "e1")
		if steps[0].State == domain.StepRunning && steps[0].CurrentLease != nil {
			first = steps[0].CurrentLease.ExpiresAt
			return true
		}
		return false
	})
	r.until("the Lease to be renewed", func() bool {
		_, steps, _ := r.store.Get(r.ctx, "e1")
		return steps[0].CurrentLease != nil && steps[0].CurrentLease.ExpiresAt.After(first)
	})
	close(release)
	r.until("the Execution to succeed", func() bool { e, _, _ := r.store.Get(r.ctx, "e1"); return e.State == domain.ExecSucceeded })
}

func TestClosingTheLinkCancelsRunningWorkAndReportsNothing(t *testing.T) {
	started := make(chan struct{})
	var cancelled atomic.Bool
	r := newRig(t, &embedded.Worker{HeartbeatPeriod: time.Hour, Runner: embedded.RunnerFunc(
		func(ctx context.Context, a ports.Assignment) embedded.Outcome {
			close(started)
			<-ctx.Done()
			cancelled.Store(true)
			return embedded.Outcome{Result: ports.OutcomeCancelled}
		})}, time.Minute)
	r.queue("e1", "s1")
	<-started
	r.until("the Platform to record the start", func() bool { return r.states("e1")["s1"] == domain.StepRunning })
	r.pl.Close()
	select {
	case err := <-r.done:
		if err != nil {
			t.Fatalf("Run returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after the link closed")
	}
	if !cancelled.Load() {
		t.Fatal("the Runner was not cancelled")
	}
	// The Worker reported no Result: what becomes of the Step is the restart rule's business.
	if st := r.states("e1")["s1"]; st != domain.StepRunning {
		t.Fatalf("Step is %s, want it left running for the restart rule", st)
	}
}

func TestWorkerNeedsARunner(t *testing.T) {
	_, wl := inproc.Pair()
	if err := (&embedded.Worker{}).Run(context.Background(), wl); err == nil {
		t.Fatal("a Worker with no Runner started")
	}
}

// submitTimed submits one Step with the given timeout override through the coordinator, so the
// Assignment carries a real Deadline.
func (r *rig) submitTimed(key string, timeoutSeconds int) string {
	r.t.Helper()
	got, _, err := r.c.Submit(r.ctx, coordinator.SubmitRequest{By: coordtest.Requester, Key: key, ProjectID: "p1", Steps: []coordinator.StepSpec{
		{Name: "s", Capability: "code.test", TimeoutSeconds: timeoutSeconds}}})
	if err != nil {
		r.t.Fatal(err)
	}
	return got.Execution.ID
}

func newTimedRig(t *testing.T, tool time.Duration, run embedded.RunnerFunc) *rig {
	t.Helper()
	store := fakes.NewExecutionStore()
	c := coordinator.New(store, time.Now, coordtest.Permissive, coordinator.WithTimeouts(domain.Timeouts{Agent: tool, Tool: tool, Max: time.Hour}))
	pl, wl := inproc.Pair()
	ctx, cancel := context.WithCancel(context.Background())
	r := &rig{t: t, store: store, c: c, pl: pl, wl: wl, ctx: ctx, done: make(chan error, 1)}
	w := &embedded.Worker{HeartbeatPeriod: time.Hour, Runner: run}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); _ = c.Serve(ctx, pl, "embedded") }()
	go func() { defer wg.Done(); r.done <- w.Run(ctx, wl) }()
	t.Cleanup(func() { cancel(); pl.Close(); wg.Wait() })
	return r
}

func TestAHangingStepTimesOutAndIsNotRunAgain(t *testing.T) {
	var runs, stopped atomic.Int32
	r := newTimedRig(t, 100*time.Millisecond, func(ctx context.Context, a ports.Assignment) embedded.Outcome {
		runs.Add(1)
		<-ctx.Done() // a hanging provider that stops when its context ends, as a Runner must
		stopped.Add(1)
		return embedded.Outcome{Result: ports.OutcomeFailed, ErrorCode: "cancelled"}
	})
	start := time.Now()
	id := r.submitTimed("k1", 0)
	r.until("the Step to time out", func() bool { return r.states(id)[id+".s"] == domain.StepTimedOut })
	if d := time.Since(start); d < 90*time.Millisecond || d > 3*time.Second {
		t.Fatalf("timed out after %s, want about 100ms", d)
	}
	_, steps, _ := r.store.Get(r.ctx, id)
	if e := steps[0].Error; e == nil || e.Code != domain.CodeTimeout || steps[0].Reason != domain.ReasonStepTimeout {
		t.Fatalf("step %+v", steps[0])
	}
	if stopped.Load() != 1 {
		t.Fatal("the Runner was not stopped")
	}
	time.Sleep(200 * time.Millisecond)
	r.c.Wake()
	time.Sleep(100 * time.Millisecond)
	if runs.Load() != 1 {
		t.Fatalf("the Step ran %d times, want once", runs.Load())
	}
}

func TestAnOverrideLetsAStepRunLongerThanTheDefault(t *testing.T) {
	r := newTimedRig(t, 50*time.Millisecond, func(ctx context.Context, a ports.Assignment) embedded.Outcome {
		select {
		case <-time.After(300 * time.Millisecond):
			return embedded.Outcome{Result: ports.OutcomeSucceeded}
		case <-ctx.Done():
			return embedded.Outcome{Result: ports.OutcomeFailed, ErrorCode: "cancelled"}
		}
	})
	id := r.submitTimed("k1", 5)
	r.until("the Step to succeed", func() bool { return r.states(id)[id+".s"] == domain.StepSucceeded })
}

func TestAStepThatFinishesInTimeIsNotTimedOut(t *testing.T) {
	var deadline time.Time
	r := newTimedRig(t, time.Minute, func(_ context.Context, a ports.Assignment) embedded.Outcome {
		deadline = a.Deadline
		return embedded.Outcome{Result: ports.OutcomeSucceeded}
	})
	id := r.submitTimed("k1", 0)
	r.until("the Step to succeed", func() bool { return r.states(id)[id+".s"] == domain.StepSucceeded })
	if time.Until(deadline) < 50*time.Second {
		t.Fatalf("deadline %s is not about a minute away", deadline)
	}
}
