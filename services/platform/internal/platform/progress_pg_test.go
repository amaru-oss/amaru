//go:build pg

package platform

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/rluders/lane/v2"

	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/coordinator/coordtest"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/store/postgres"
	"github.com/rluders/amaru/services/platform/internal/worker/embedded"
)

// TestPostgresProjectsProgressIndependently runs two Projects through the real Storage, Schema,
// Recovery, Session and embedded Worker owners on PostgreSQL, with a test Runner standing in for
// Providers (none exists before #17). Project A waits for an Approval, has a failed Step whose
// Provider is unavailable, holds its only Project slot with a stuck Step and queues more work behind
// it; Project B completes its work meanwhile. After a restart on the same database, Project B
// completes more work, Project A's queued Step runs once the interrupted one frees the slot, and
// nothing recorded for either Project changes underneath (#191).
func TestPostgresProjectsProgressIndependently(t *testing.T) {
	config := lifecycleDatabase(t)
	observer := sql.OpenDB(stdlib.GetConnector(*config))
	t.Cleanup(func() { observer.Close() })
	store := postgres.NewExecutionStore(observer)
	projects := postgres.NewProjectStore(observer)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	a := domain.ProjectKey("ssh://github.com/acme/progress-a#0123456789abcdef0123456789abcdef01234567")
	b := domain.ProjectKey("ssh://github.com/acme/progress-b#0123456789abcdef0123456789abcdef01234567")
	stuck := make(chan string, 4)
	runner := embedded.RunnerFunc(func(ctx context.Context, as ports.Assignment) embedded.Outcome {
		// The stuck Step uses an ordinary Capability and is told apart by its Step name.
		if strings.HasSuffix(as.StepID, ".stuck-step") {
			stuck <- as.StepID
			<-ctx.Done() // never finishes on its own; shutdown interrupts it
			return embedded.Outcome{Result: ports.OutcomeCancelled}
		}
		switch as.Capability {
		case "code.test":
			return embedded.Outcome{Result: ports.OutcomeSucceeded}
		case "check.run":
			return embedded.Outcome{Result: ports.OutcomeFailed, ErrorCode: "provider_unavailable", ErrorDetail: "fake Provider unavailable"}
		}
		return embedded.Outcome{Result: ports.OutcomeFailed, ErrorCode: "unexpected_capability"}
	})
	type running struct {
		access *coordinator.ProjectAccess
		stop   func()
	}
	start := func(t *testing.T) running {
		t.Helper()
		deadline := time.Now().Add(15 * time.Second)
		storage, err := NewStorage(stdlib.GetConnector(*config), deadline)
		if err != nil {
			t.Fatal(err)
		}
		schema, _ := NewSchema(storage)
		// Trust is a test precondition; the default Policy still asks for Approval of git.push. One
		// Project slot makes saturation visible.
		recovery, _ := NewRecovery(storage, coordtest.NewOpenTrust().Option(), coordinator.WithLimits(coordinator.Limits{PerProject: 1}))
		session, _ := NewSession(recovery, "embedded")
		worker, _ := NewEmbeddedWorker(session, embedded.Worker{Slots: 4, HeartbeatPeriod: time.Hour, Runner: runner})
		lifecycle, _ := NewLifecycle(deadline, 10*time.Second, nil)
		process, stop := context.WithCancel(ctx)
		done := make(chan error, 1)
		go func() {
			done <- lifecycle.Run(process, []lane.Runner{storage}, []lane.Runner{schema}, []lane.Runner{recovery}, []lane.Runner{session}, []lane.Runner{worker})
		}()
		for !lifecycle.Ready() {
			if time.Now().After(deadline) {
				t.Fatal("lifecycle did not become ready")
			}
			time.Sleep(5 * time.Millisecond)
		}
		c, err := recovery.Coordinator(ctx)
		if err != nil {
			t.Fatal(err)
		}
		access, err := coordinator.NewProjectAccess(c, projects, func(context.Context) (domain.Principal, error) {
			return domain.Principal{Kind: domain.PrincipalHuman, ID: "owner", Role: domain.RoleOwner}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		stopped := false
		halt := func() {
			if stopped {
				return
			}
			stopped = true
			stop()
			if err := result(t, done); err != nil {
				t.Fatal(err)
			}
		}
		t.Cleanup(halt)
		return running{access, halt}
	}
	submitNamed := func(t *testing.T, r running, project domain.ProjectKey, key, name, capability string) coordinator.Submitted {
		t.Helper()
		got, replay, err := r.access.Submit(ctx, project, coordinator.SubmitRequest{Key: key,
			Steps: []coordinator.StepSpec{{Name: name, Capability: capability}}})
		if err != nil || replay {
			t.Fatalf("submit %s: replay %v, %v", key, replay, err)
		}
		return got
	}
	submit := func(t *testing.T, r running, project domain.ProjectKey, key, capability string) coordinator.Submitted {
		t.Helper()
		return submitNamed(t, r, project, key, "same-step", capability)
	}
	step := func(t *testing.T, id string) domain.StepExecution {
		t.Helper()
		_, steps, err := store.Get(ctx, id)
		if err != nil || len(steps) != 1 {
			t.Fatalf("get %s: %+v %v", id, steps, err)
		}
		return steps[0]
	}
	until := func(t *testing.T, what string, ok func() bool) {
		t.Helper()
		for end := time.Now().Add(15 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("timed out waiting for %s", what)
			}
		}
	}
	type snapshot struct {
		execution domain.Execution
		steps     []domain.StepExecution
		events    []domain.ExecutionEvent
		approvals []domain.Approval
	}
	snap := func(t *testing.T, id string) snapshot {
		t.Helper()
		e, steps, err := store.Get(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		events, err := store.Events(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		approvals, err := store.Approvals(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return snapshot{e, steps, events, approvals}
	}
	// A Step's terminal state and its Execution's completion are separate commits; snapshots wait
	// for the Execution itself.
	finished := func(t *testing.T, id string, want domain.ExecState) {
		t.Helper()
		until(t, "Execution "+id+" to be "+string(want), func() bool {
			e, _, err := store.Get(ctx, id)
			return err == nil && e.State == want
		})
	}
	listed := func(t *testing.T, r running, project domain.ProjectKey) []string {
		t.Helper()
		records, err := r.access.Executions(ctx, project)
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, rec := range records {
			ids = append(ids, rec.Execution.ID)
		}
		slices.Sort(ids)
		return ids
	}

	first := start(t)
	for _, key := range []domain.ProjectKey{a, b} {
		// The same name for both: only the key identifies a Project. The schema exists once Schema is ready.
		if err := projects.Create(ctx, domain.Project{Key: key, Name: "same-name", CreatedAt: time.Now().UTC()}); err != nil {
			t.Fatal(err)
		}
	}
	waiting := submit(t, first, a, "a-wait", "git.push")
	if len(waiting.Approvals) != 1 || waiting.Steps[0].State != domain.StepAwaitingApproval {
		t.Fatalf("git.push did not wait for Approval: %+v", waiting.Steps)
	}
	failed := submit(t, first, a, "a-fail", "check.run")
	until(t, "Project A's failure", func() bool { return step(t, failed.Execution.ID).State == domain.StepFailed })
	if e := step(t, failed.Execution.ID).Error; e == nil || e.Code != "provider_unavailable" {
		t.Fatalf("failure reason: %+v", e)
	}
	slow := submitNamed(t, first, a, "a-slow", "stuck-step", "code.test")
	select {
	case id := <-stuck:
		if id != slow.Steps[0].ID {
			t.Fatalf("stuck Step %s", id)
		}
	case <-ctx.Done():
		t.Fatal("the slow Step never started")
	}
	queued := submit(t, first, a, "a-queued", "code.test")
	until(t, "Project A's queued Step to wait for its slot", func() bool { return step(t, queued.Execution.ID).Reason == domain.ReasonLimitProject })
	// Project B completes while Project A waits, failed and is saturated.
	good := submit(t, first, b, "b-good", "code.test")
	until(t, "Project B's work", func() bool { return step(t, good.Execution.ID).State == domain.StepSucceeded })
	if s := step(t, queued.Execution.ID); s.State != domain.StepQueued || s.AttemptID != "" {
		t.Fatalf("Project A's queued Step ran past its limit: %+v", s)
	}
	// Each Project lists only its own Executions; another Project's id is not found.
	wantA := []string{failed.Execution.ID, queued.Execution.ID, slow.Execution.ID, waiting.Execution.ID}
	slices.Sort(wantA)
	if got := listed(t, first, a); !reflect.DeepEqual(got, wantA) {
		t.Fatalf("Project A lists %v, want %v", got, wantA)
	}
	if got := listed(t, first, b); !reflect.DeepEqual(got, []string{good.Execution.ID}) {
		t.Fatalf("Project B lists %v", got)
	}
	if _, _, err := first.access.Execution(ctx, b, waiting.Execution.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Project A's Execution through Project B: %v", err)
	}
	if _, _, err := first.access.Submit(ctx, b, coordinator.SubmitRequest{Key: "a-wait", Steps: []coordinator.StepSpec{{Name: "same-step", Capability: "git.push"}}}); !errors.Is(err, domain.ErrKeyReused) {
		t.Fatalf("Project A's key through Project B: %v", err)
	}
	finished(t, failed.Execution.ID, domain.ExecFailed)
	finished(t, good.Execution.ID, domain.ExecSucceeded)
	keepWaiting, keepFailed, keepGood := snap(t, waiting.Execution.ID), snap(t, failed.Execution.ID), snap(t, good.Execution.ID)
	first.stop()

	// Restart on the same database: the stuck Step was interrupted by the shutdown, which frees
	// Project A's slot for its queued Step; Project B keeps completing work.
	second := start(t)
	until(t, "Project A's queued Step after restart", func() bool { return step(t, queued.Execution.ID).State == domain.StepSucceeded })
	if s := step(t, slow.Execution.ID); s.State != domain.StepInterrupted {
		t.Fatalf("Project A's stuck Step after restart: %+v", s)
	}
	next := submit(t, second, b, "b-next", "code.test")
	until(t, "Project B's work after restart", func() bool { return step(t, next.Execution.ID).State == domain.StepSucceeded })
	for name, c := range map[string]struct {
		before snapshot
		id     string
	}{"waiting": {keepWaiting, waiting.Execution.ID}, "failed": {keepFailed, failed.Execution.ID}, "good": {keepGood, good.Execution.ID}} {
		if after := snap(t, c.id); !reflect.DeepEqual(after, c.before) {
			t.Errorf("%s Execution changed across the restart:\n%+v\n%+v", name, c.before, after)
		}
	}
	if got := listed(t, second, b); len(got) != 2 || !slices.Contains(got, next.Execution.ID) || !slices.Contains(got, good.Execution.ID) {
		t.Fatalf("Project B lists %v after restart", got)
	}
	second.stop()
}
