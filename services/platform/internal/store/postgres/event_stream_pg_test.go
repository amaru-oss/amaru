//go:build pg

package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/ports/porttest"
)

func TestEventStream(t *testing.T) {
	porttest.EventStream(t, func(t *testing.T) (ports.ExecutionStore, ports.EventStream) {
		s := NewExecutionStore(migratedDB(t))
		return s, s
	})
}

func TestEventStreamVisibilityAndRestart(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db := migratedDB(t)
	s := NewExecutionStore(db)
	e, _, err := s.Create(ctx, domain.Execution{ID: "e", ProjectID: "p", State: domain.ExecQueued, CreatedAt: time.Now()}, nil)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE executions SET next_seq = 1 WHERE id = 'e'; INSERT INTO execution_events (execution_id, seq, kind, at) VALUES ('e', 1, 'step.started', now())`); err != nil {
		t.Fatal(err)
	}
	if err := appendProjectEvents(ctx, tx, e.ID, []domain.ExecutionEvent{{Seq: 1}}); err != nil {
		t.Fatal(err)
	}
	q := domain.EventQuery{ProjectID: "p", Limit: 10}
	if page, err := s.ReadEvents(ctx, q, time.Now(), domain.CompactReplayWindow); err != nil || len(page.Events) != 0 || page.Cursor != 0 {
		t.Fatalf("uncommitted: %+v %v", page, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	restarted := NewExecutionStore(db)
	if page, err := restarted.ReadEvents(ctx, q, time.Now(), domain.CompactReplayWindow); err != nil || len(page.Events) != 1 || page.Cursor != 1 {
		t.Fatalf("restart: %+v %v", page, err)
	}
}

func TestEventStreamWriteFailureRollsBackStateAndCursor(t *testing.T) {
	ctx := context.Background()
	db := migratedDB(t)
	s := NewExecutionStore(db)
	e, _, err := s.Create(ctx, domain.Execution{ID: "e", ProjectID: "p", State: domain.ExecQueued, CreatedAt: time.Now()}, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Fail after the Project counter was advanced, exercising the real Commit rollback.
	if _, err := db.Exec(`ALTER TABLE project_events ADD CONSTRAINT injected_failure CHECK (seq <> 1)`); err != nil {
		t.Fatal(err)
	}
	e.State = domain.ExecRunning
	change := ports.ExecutionChange{Execution: &e, Events: []domain.ExecutionEvent{{Kind: "step.started", At: time.Now()}}}
	if _, err := s.Commit(ctx, change); err == nil {
		t.Fatal("expected injected journal failure")
	}
	got, _, err := s.Get(ctx, e.ID)
	if err != nil || got.State != domain.ExecQueued || got.Version != e.Version {
		t.Fatalf("state leaked: %+v %v", got, err)
	}
	if events, err := s.Events(ctx, e.ID); err != nil || len(events) != 0 {
		t.Fatalf("Execution log leaked: %+v %v", events, err)
	}
	q := domain.EventQuery{ProjectID: "p", Limit: 10}
	if page, err := s.ReadEvents(ctx, q, time.Now(), domain.CompactReplayWindow); err != nil || len(page.Events) != 0 || page.Cursor != 0 {
		t.Fatalf("Project cursor leaked: %+v %v", page, err)
	}
	if _, err := db.Exec(`ALTER TABLE project_events DROP CONSTRAINT injected_failure`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Commit(ctx, change); err != nil {
		t.Fatal(err)
	}
	if page, err := s.ReadEvents(ctx, q, time.Now(), domain.CompactReplayWindow); err != nil || len(page.Events) != 1 || page.Events[0].Seq != 1 {
		t.Fatalf("retry left a hole: %+v %v", page, err)
	}
}

func TestEventStreamRetainedSuffixAndMissingHistory(t *testing.T) {
	ctx := context.Background()
	db := migratedDB(t)
	s := NewExecutionStore(db)
	now := time.Now().UTC()
	e, _, err := s.Create(ctx, domain.Execution{ID: "e", ProjectID: "p", State: domain.ExecQueued, CreatedAt: now}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Commit(ctx, ports.ExecutionChange{Execution: &e, Events: []domain.ExecutionEvent{
		{Kind: "step.started", At: now}, {Kind: "step.succeeded", At: now}, {Kind: "execution.waiting", At: now},
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE project_events SET recorded_at = $1 WHERE project_id = 'p' AND seq = 1`, now.Add(-8*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	q := domain.EventQuery{ProjectID: "p", Limit: 10}
	page, err := s.ReadEvents(ctx, q, now, domain.CompactReplayWindow)
	if err != nil || page.Resync == nil || page.Resync.Reason != "cursor_too_old" || page.Resync.ResumeFrom != 3 {
		t.Fatalf("expired prefix: %+v %v", page, err)
	}
	q.After = 1
	page, err = s.ReadEvents(ctx, q, now, domain.CompactReplayWindow)
	if err != nil || page.Resync != nil || len(page.Events) != 2 || page.Events[0].Seq != 2 || page.Cursor != 3 {
		t.Fatalf("retained suffix: %+v %v", page, err)
	}
	if _, err := db.Exec(`INSERT INTO project_event_counters (project_id, last_seq, unavailable_through) VALUES ('legacy', 1, 1)`); err != nil {
		t.Fatal(err)
	}
	q.ProjectID, q.After = "legacy", 0
	page, err = s.ReadEvents(ctx, q, now, domain.CompactReplayWindow)
	if err != nil || page.Resync == nil || page.Resync.Type != "resync_required" || page.Resync.Reason != "history_unavailable" || page.Resync.ResumeFrom != 1 {
		t.Fatalf("missing history: %+v %v", page, err)
	}
	q.After = page.Resync.ResumeFrom
	page, err = s.ReadEvents(ctx, q, now, domain.CompactReplayWindow)
	if err != nil || page.Resync != nil || len(page.Events) != 0 || page.Cursor != 1 {
		t.Fatalf("resume after reload: %+v %v", page, err)
	}
}

// ADR-0074: typed changes share the Project cursor with Execution Events, become visible only
// with their transaction, keep Project isolation and stay out of an Execution-filtered read.
func TestProjectChangesShareTheCursor(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db := migratedDB(t)
	s := NewExecutionStore(db)
	e, _, err := s.Create(ctx, domain.Execution{ID: "e", ProjectID: "p", State: domain.ExecQueued, CreatedAt: time.Now()}, nil)
	if err != nil {
		t.Fatal(err)
	}
	commitEvent := func(kind string) {
		t.Helper()
		got, _, err := s.Get(ctx, e.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Commit(ctx, ports.ExecutionChange{Execution: &got, Events: []domain.ExecutionEvent{{Kind: kind, At: time.Now()}}}); err != nil {
			t.Fatal(err)
		}
	}
	at := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	change := domain.ChangeEvent{Type: domain.ChangeAgent, ResourceType: "agent", ResourceID: "reviewer",
		CorrelationID: "key-1", At: at, Data: []byte(`{"ids": ["reviewer"]}`)}
	appendChanges := func(project string, commit bool, changes ...domain.ChangeEvent) error {
		t.Helper()
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if err := appendProjectChanges(ctx, tx, project, changes); err != nil {
			return err
		}
		if commit {
			return tx.Commit()
		}
		return nil
	}
	read := func(store *ExecutionStore, q domain.EventQuery) domain.EventPage {
		t.Helper()
		page, err := store.ReadEvents(ctx, q, time.Now(), domain.CompactReplayWindow)
		if err != nil {
			t.Fatal(err)
		}
		return page
	}
	q := domain.EventQuery{ProjectID: "p", Limit: 10}

	commitEvent("step.started")
	// A rolled-back change advances nothing.
	if err := appendChanges("p", false, change); err != nil {
		t.Fatal(err)
	}
	if page := read(s, q); page.Cursor != 1 || len(page.Events) != 1 {
		t.Fatalf("rolled-back change visible: %+v", page)
	}
	if err := appendChanges("p", true, change); err != nil {
		t.Fatal(err)
	}
	commitEvent("step.succeeded")
	withoutCorrelation := change
	withoutCorrelation.Type, withoutCorrelation.ResourceType, withoutCorrelation.ResourceID = domain.ChangeWorkflow, "workflow", "WF-001"
	withoutCorrelation.CorrelationID, withoutCorrelation.Data = "", []byte(`{"ids":["WF-001"]}`)
	if err := appendChanges("q", true, withoutCorrelation); err != nil {
		t.Fatal(err)
	}

	page := read(NewExecutionStore(db), q)
	if page.Resync != nil || page.Cursor != 3 || len(page.Events) != 3 {
		t.Fatalf("journal: %+v", page)
	}
	for i, ev := range page.Events {
		if ev.Seq != int64(i+1) || ev.ProjectID != "p" || (ev.Change != nil) != (i == 1) {
			t.Fatalf("order or form at %d: %+v", i, ev)
		}
	}
	got := page.Events[1].Change
	var data map[string][]string
	if err := json.Unmarshal(got.Data, &data); err != nil || len(data["ids"]) != 1 || data["ids"][0] != "reviewer" {
		t.Fatalf("data: %s %v", got.Data, err)
	}
	got.Data = nil
	if want := (domain.ChangeEvent{Type: domain.ChangeAgent, ResourceType: "agent", ResourceID: "reviewer", CorrelationID: "key-1", At: at}); !reflect.DeepEqual(*got, want) {
		t.Fatalf("change: %+v", *got)
	}
	if page.Events[0].Event.Kind != "step.started" || page.Events[2].Event.Kind != "step.succeeded" || page.Events[2].Event.Seq != 2 {
		t.Fatalf("Execution rows: %+v", page.Events)
	}
	filtered := q
	filtered.ExecutionID = "e"
	if p := read(s, filtered); p.Cursor != 3 || len(p.Events) != 2 || p.Events[0].Change != nil || p.Events[1].Change != nil {
		t.Fatalf("Execution filter: %+v", p)
	}
	other := read(s, domain.EventQuery{ProjectID: "q", Limit: 10})
	if other.Cursor != 1 || len(other.Events) != 1 || other.Events[0].Change == nil || other.Events[0].Change.CorrelationID != "" {
		t.Fatalf("isolation: %+v", other)
	}

	// Invalid changes are refused before the counter moves; the table refuses mixed rows.
	for _, bad := range []domain.ChangeEvent{
		{Type: "team.changed", ResourceType: "team", ResourceID: "t", At: at, Data: []byte(`{}`)},
		{Type: domain.ChangeAgent, ResourceID: "a", At: at, Data: []byte(`{}`)},
		{Type: domain.ChangeAgent, ResourceType: "agent", ResourceID: "a", Data: []byte(`{}`)},
		{Type: domain.ChangeAgent, ResourceType: "agent", ResourceID: "a", At: at, Data: []byte(`[]`)},
		{Type: domain.ChangeAgent, ResourceType: "agent", ResourceID: "a", At: at, Data: []byte(`{"ids":`)},
		{Type: domain.ChangeAgent, ResourceType: "agent", ResourceID: "a", At: at, Data: []byte(`{}`), CorrelationID: strings.Repeat("k", 201)},
	} {
		if err := appendChanges("p", true, bad); !errors.Is(err, domain.ErrInvalid) {
			t.Fatalf("%+v: %v", bad, err)
		}
	}
	if err := appendChanges("", true, change); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("no Project: %v", err)
	}
	for _, stmt := range []string{
		`INSERT INTO project_events (project_id, seq, execution_id, execution_seq, type, resource_type, resource_id, occurred_at, data)
			VALUES ('p', 99, 'e', 1, 'agent.changed', 'agent', 'a', now(), '{}')`,
		`INSERT INTO project_events (project_id, seq, type, resource_type, resource_id, occurred_at, data)
			VALUES ('p', 99, 'team.changed', 'team', 't', now(), '{}')`,
		`INSERT INTO project_events (project_id, seq, type, resource_type, resource_id, occurred_at, data)
			VALUES ('p', 99, 'agent.changed', 'agent', 'a', now(), '[]')`,
		`INSERT INTO project_events (project_id, seq) VALUES ('p', 99)`,
	} {
		if _, err := db.ExecContext(ctx, stmt); err == nil {
			t.Fatalf("table accepted: %s", stmt)
		}
	}
	if p := read(s, q); p.Cursor != 3 {
		t.Fatalf("refused changes moved the cursor: %+v", p)
	}
}

func TestAgentStoreConformance(t *testing.T) {
	porttest.AgentStore(t, func(t *testing.T) (ports.AgentStore, ports.EventStream) {
		db := migratedDB(t)
		return NewAgentStore(db), NewExecutionStore(db)
	})
}

func TestAgentRevisionsAreAppendOnly(t *testing.T) {
	ctx := context.Background()
	db := migratedDB(t)
	a := domain.Agent{ID: "reviewer", Name: "Reviewer", Instructions: "Review.", Status: domain.AgentActive, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	v := domain.AgentVersion{Revision: 1, Hash: domain.HashAgent(a), RecordedAt: time.Now(), Definition: a}
	c := domain.ChangeEvent{Type: domain.ChangeAgent, ResourceType: "agent", ResourceID: "reviewer", At: time.Now(), Data: []byte(`{"ids":["reviewer"]}`)}
	if err := NewAgentStore(db).AppendAgent(ctx, "ssh://github.com/acme/a#0123456789abcdef0123456789abcdef01234567", v, c); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{`UPDATE agent_revisions SET deleted = true`, `DELETE FROM agent_revisions`} {
		if _, err := db.ExecContext(ctx, stmt); err == nil {
			t.Fatalf("history accepted: %s", stmt)
		}
	}
}

func TestWorkflowStoreConformance(t *testing.T) {
	porttest.WorkflowStore(t, func(t *testing.T) (ports.WorkflowStore, ports.EventStream) {
		db := migratedDB(t)
		return NewWorkflowStore(db), NewExecutionStore(db)
	})
}
