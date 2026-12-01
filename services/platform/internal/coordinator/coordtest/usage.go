package coordtest

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/evidence"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/ports/fakes"
)

// UsageSuite exercises identical delivery and restart cases on both adapters.
func UsageSuite(t *testing.T, factory func(*testing.T) ports.ExecutionStore) {
	ctx := context.Background()
	for _, result := range []struct {
		name      string
		outcome   ports.ResultOutcome
		errorCode string
		state     domain.StepState
		event     string
	}{
		{"success", ports.OutcomeSucceeded, "runner_failed", domain.StepSucceeded, domain.EventStepSucceeded},
		{"failure", ports.OutcomeFailed, "runner_failed", domain.StepFailed, domain.EventStepFailed},
		{"cancel", ports.OutcomeCancelled, "runner_failed", domain.StepCancelled, domain.EventStepCancelled},
		{"timeout", ports.OutcomeFailed, domain.CodeTimeout, domain.StepTimedOut, domain.EventStepTimedOut},
	} {
		faults := []string{"none", "before", "after", "empty", "stale", "concurrent", "invalid", "multiple", "multiple_before", "multiple_after"}
		if result.name == "timeout" {
			faults = append(faults, "platform_settled")
		}
		for _, faultAt := range faults {
			t.Run(result.name+"/"+faultAt, func(t *testing.T) {
				s := factory(t)
				e := domain.Execution{ID: "e1", ProjectID: "p1", EnvironmentID: "env1", State: domain.ExecQueued, CreatedAt: t0, RequestedBy: Requester, Trigger: domain.TriggerManual}
				e, steps, err := s.Create(ctx, e, []domain.StepExecution{{ID: "s1", ExecutionID: "e1", State: domain.StepQueued}})
				if err != nil {
					t.Fatal(err)
				}
				st := steps[0]
				if err := st.Lease("w1", "att-1", t0.Add(time.Hour)); err != nil {
					t.Fatal(err)
				}
				if err := st.Start(t0); err != nil {
					t.Fatal(err)
				}
				if err := e.Start(t0); err != nil {
					t.Fatal(err)
				}
				if _, err := s.Commit(ctx, ports.ExecutionChange{Execution: &e, Steps: []domain.StepExecution{st}}); err != nil {
					t.Fatal(err)
				}
				zero := uint64(0)
				m := ports.Result{AttemptID: "att-1", FencingToken: 1, Outcome: result.outcome, ErrorCode: result.errorCode, ErrorDetail: "token=abcdefghijk", Usage: []ports.UsageReport{{Provider: "fake", Model: "token=abcdefghijk", InputTokens: &ports.IntMeasurement{Source: ports.UsageReported, Value: &zero}, OutputTokens: &ports.IntMeasurement{Source: ports.UsageUnknown}, Cost: &ports.Cost{Source: ports.UsageEstimated, Amount: "0.001230", Currency: "USD", PriceTableVersion: "v1"}}}}
				multiple := strings.HasPrefix(faultAt, "multiple")
				boundary := strings.TrimPrefix(faultAt, "multiple_")
				if multiple {
					seven := uint64(7)
					m.Usage = append(m.Usage, ports.UsageReport{
						Provider: "second", Model: "second-model",
						InputTokens:  &ports.IntMeasurement{Source: ports.UsageUnknown},
						OutputTokens: &ports.IntMeasurement{Source: ports.UsageReported, Value: &seven},
						Cost:         &ports.Cost{Source: ports.UsageReported, Amount: "2.3400", Currency: "EUR"},
					})
				}
				deliver := func(store ports.ExecutionStore, m ports.Result, want ports.ResultDisposition, wantErr error) {
					t.Helper()
					run, cancel := context.WithTimeout(ctx, wait)
					defer cancel()
					acks := 0
					link := &protocolLink{messages: []ports.WorkerMessage{m}, send: func(msg ports.PlatformMessage) error {
						if ack, ok := msg.(ports.ResultAck); ok {
							acks++
							if want != 0 && ack.Disposition != want {
								t.Fatalf("ack=%v want=%v", ack.Disposition, want)
							}
							if want != ports.ResultRejectedStale {
								if _, err := store.ResultCapture(ctx, m.AttemptID); err != nil {
									t.Fatalf("ack before capture: %v", err)
								}
							}
							cancel()
						}
						return nil
					}}
					err := coordinator.New(store, clock, Permissive).Serve(run, link, "w1")
					if !errors.Is(err, wantErr) {
						t.Fatalf("serve=%v want=%v", err, wantErr)
					}
					if wantErr != nil && acks != 0 || wantErr == nil && acks != 1 {
						t.Fatalf("acks=%d", acks)
					}
				}
				if faultAt == "platform_settled" {
					st := readStep(t, s)
					if err := st.TimeOut(t0); err != nil {
						t.Fatal(err)
					}
					// Settle it as the Platform does: a running Execution with a timed-out Step waits
					// for a person (ADR-0063), in the same write.
					e, _, err := s.Get(ctx, "e1")
					if err != nil {
						t.Fatal(err)
					}
					if err := e.Wait(); err != nil {
						t.Fatal(err)
					}
					if _, err := s.Commit(ctx, ports.ExecutionChange{Execution: &e, Steps: []domain.StepExecution{st}, Events: []domain.ExecutionEvent{
						{Kind: domain.EventStepTimedOut, StepID: st.ID, At: t0}, {Kind: domain.EventExecWaiting, At: t0}}}); err != nil {
						t.Fatal(err)
					}
					reader := evidence.Reader{Executions: s, Contexts: fakes.NewContextStore(), Artifacts: fakes.NewArtifactIndex()}
					before, err := reader.Bundle(ctx, "e1")
					if err != nil {
						t.Fatal(err)
					}
					deliver(s, m, ports.ResultRejectedStale, nil)
					if _, err := s.ResultCapture(ctx, m.AttemptID); !errors.Is(err, domain.ErrNotFound) {
						t.Fatalf("late timeout result captured: %v", err)
					}
					after, err := reader.Bundle(ctx, "e1")
					if err != nil || after.Digest != before.Digest || after.Steps[0].UsageGap == "" || len(after.Steps[0].Usage) != 0 {
						t.Fatalf("late result changed Platform-settled timeout evidence: %v", err)
					}
					return
				}
				if faultAt == "invalid" {
					m.Usage[0].InputTokens = &ports.IntMeasurement{Source: ports.UsageUnknown, Value: &zero}
					deliver(s, m, 0, domain.ErrInvalid)
					if _, err := s.ResultCapture(ctx, m.AttemptID); !errors.Is(err, domain.ErrNotFound) || readStep(t, s).State != domain.StepRunning {
						t.Fatal("invalid usage completed/captured")
					}
					return
				}
				if faultAt == "stale" {
					m.FencingToken = 2
					deliver(s, m, ports.ResultRejectedStale, nil)
					cs, err := s.UsageCaptures(ctx, "e1")
					if err != nil || len(cs) != 0 {
						t.Fatal("stale captured")
					}
					return
				}
				if faultAt == "empty" {
					m.Usage = nil
				}
				if boundary == "before" || boundary == "after" {
					fault := &boundaryStore{ExecutionStore: s}
					inject := func(int) error { return errCrash }
					if boundary == "before" {
						fault.before = inject
					} else {
						fault.after = inject
					}
					deliver(fault, m, 0, errCrash)
					cs, err := s.UsageCaptures(ctx, "e1")
					if err != nil {
						t.Fatal(err)
					}
					if boundary == "before" {
						if len(cs) != 0 || readStep(t, s).State != domain.StepRunning {
							t.Fatal("partial write")
						}
					} else {
						if len(cs) != 1 {
							t.Fatal("lost commit")
						}
					}
				}
				if faultAt == "concurrent" {
					var wg sync.WaitGroup
					for range 2 {
						wg.Add(1)
						go func() { defer wg.Done(); deliver(s, m, 0, nil) }()
					}
					wg.Wait()
				}
				want := ports.ResultAccepted
				if boundary == "after" || faultAt == "concurrent" {
					want = ports.ResultDuplicate
				}
				deliver(s, m, want, nil)
				cs, err := s.UsageCaptures(ctx, "e1")
				if err != nil || len(cs) != 1 {
					t.Fatalf("captures=%v err=%v", cs, err)
				}
				c := cs[0]
				if c.ProjectID != "p1" || c.EnvironmentID != "env1" || c.StepID != "s1" || c.AttemptID != "att-1" {
					t.Fatal("attribution lost")
				}
				if len(c.Reports) > 0 {
					r := c.Reports[0]
					if r.Model != "token=[REDACTED]" || r.InputTokens.Value == nil || *r.InputTokens.Value != 0 || r.OutputTokens.Value != nil || r.Cost.Amount != "0.001230" {
						t.Fatal("redaction/precision/presence lost")
					}
				}
				if multiple {
					if len(c.Reports) != 2 {
						t.Fatalf("reports=%d want=2", len(c.Reports))
					}
					second := c.Reports[1]
					if c.Reports[0].Provider != "fake" || second.Provider != "second" || second.Model != "second-model" ||
						second.InputTokens == nil || second.InputTokens.Source != domain.UsageUnknown || second.InputTokens.Value != nil ||
						second.OutputTokens == nil || second.OutputTokens.Source != domain.UsageReported || second.OutputTokens.Value == nil || *second.OutputTokens.Value != 7 ||
						second.Cost == nil || second.Cost.Source != domain.UsageReported || second.Cost.Amount != "2.3400" || second.Cost.Currency != "EUR" {
						t.Fatal("multiple reports lost producer order, provenance or precision")
					}
					if c.UsageID(0) == c.UsageID(1) {
						t.Fatal("report ordinals share a Usage identity")
					}
				}
				reader := evidence.Reader{Executions: s, Contexts: fakes.NewContextStore(), Artifacts: fakes.NewArtifactIndex()}
				before, err := reader.Bundle(ctx, "e1")
				if err != nil {
					t.Fatal(err)
				}
				events := readEvents(t, s)
				// The Step's completion; the Execution's own completion may follow in the same write.
				if st := readStep(t, s); st.State != result.state || len(events) == 0 || events[0].Kind != result.event ||
					slices.ContainsFunc(events[1:], func(ev domain.ExecutionEvent) bool { return ev.StepID != "" }) {
					t.Fatalf("completion state=%s events=%v", st.State, events)
				}
				if result.name == "timeout" && (before.Steps[0].Error == nil || before.Steps[0].Error.Code != domain.CodeTimeout || before.Steps[0].Error.Message != "token=[REDACTED]") {
					t.Fatal("timeout evidence lost error code/redaction")
				}
				deliver(s, m, ports.ResultDuplicate, nil)
				next, _ := s.UsageCaptures(ctx, "e1")
				if !reflect.DeepEqual(cs, next) || !reflect.DeepEqual(events, readEvents(t, s)) {
					t.Fatal("replay changed evidence")
				}
				conflict := m
				conflict.Usage = append(append([]ports.UsageReport{}, m.Usage...), ports.UsageReport{})
				deliver(s, conflict, 0, domain.ErrInvalid)
				conflict = m
				conflict.Outcome = ports.OutcomeFailed
				if result.outcome == ports.OutcomeFailed {
					conflict.Outcome = ports.OutcomeSucceeded
				}
				deliver(s, conflict, 0, domain.ErrInvalid)
				if multiple {
					// Reordering the same reports is a conflicting result, not an exact replay.
					reordered := m
					reordered.Usage = []ports.UsageReport{m.Usage[1], m.Usage[0]}
					deliver(s, reordered, 0, domain.ErrInvalid)
				}
				b, err := reader.Bundle(ctx, "e1")
				if err != nil || len(b.Steps) != 1 || len(b.Steps[0].Usage) != 1 {
					t.Fatalf("bundle usage: %v", err)
				}
				if b.Digest != before.Digest || !reflect.DeepEqual(b.Steps[0].Usage, cs) || !reflect.DeepEqual(events, readEvents(t, s)) {
					t.Fatal("duplicate or conflicting replay changed the bundle or its ordered Usage")
				}
				if faultAt != "empty" && b.Steps[0].UsageGap != "" {
					t.Fatal("captured reports have a missing-capture gap")
				}
				if faultAt == "empty" && b.Steps[0].UsageGap == "" {
					t.Fatal("unknown became zero")
				}
			})
		}
	}
}
