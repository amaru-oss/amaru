package porttest

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

// WorkflowStore runs the Workflow revision contract (ADR-0074 §3) against newStore, which returns
// an empty store and the Project journal it writes to; the rules are AgentStore's.
func WorkflowStore(t *testing.T, newStore func(t *testing.T) (ports.WorkflowStore, ports.EventStream)) {
	ctx := context.Background()
	pa := domain.ProjectKey("ssh://github.com/acme/a#0123456789abcdef0123456789abcdef01234567")
	pb := domain.ProjectKey("ssh://github.com/acme/b#0123456789abcdef0123456789abcdef01234567")
	at := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	version := func(id, name string, rev int, deleted bool) domain.WorkflowVersion {
		w := domain.Workflow{ID: id, Name: name, Status: domain.WorkflowActive, Type: domain.WorkflowPipeline,
			Steps:  []domain.WorkflowStep{{ID: "ship", Name: "Ship", Type: domain.StepTypeApproval, Prompt: "Ship it?"}},
			Layout: &domain.WorkflowLayout{Nodes: map[string]domain.WorkflowPoint{"ship": {X: 1.5, Y: -2}}}}
		return domain.WorkflowVersion{Revision: rev, Hash: domain.HashWorkflow(w), Deleted: deleted,
			RecordedAt: at.Add(time.Duration(rev) * time.Minute), CreatedAt: at, Definition: w}
	}
	change := func(id, key string) domain.ChangeEvent {
		return domain.ChangeEvent{Type: domain.ChangeWorkflow, ResourceType: "workflow", ResourceID: id, CorrelationID: key, At: at, Data: []byte(fmt.Sprintf(`{"ids":[%q]}`, id))}
	}
	cursor := func(t *testing.T, stream ports.EventStream, project domain.ProjectKey) domain.EventPage {
		t.Helper()
		page, err := stream.ReadEvents(ctx, domain.EventQuery{ProjectID: string(project), Limit: 100}, time.Now(), domain.CompactReplayWindow)
		if err != nil {
			t.Fatal(err)
		}
		return page
	}

	t.Run("revisions append with one change Event each and read back", func(t *testing.T) {
		s, stream := newStore(t)
		for _, v := range []domain.WorkflowVersion{version("release", "Release", 1, false), version("release", "Release v2", 2, false), version("release", "Release v2", 3, true), version("hotfix", "Hotfix", 1, false)} {
			if err := s.AppendWorkflow(ctx, pa, v, change(v.Definition.ID, "")); err != nil {
				t.Fatal(err)
			}
		}
		h, err := s.WorkflowHistory(ctx, pa, "release")
		if err != nil || len(h) != 3 || h[1].Definition.Name != "Release v2" || !h[2].Deleted || h[0].Definition.Layout.Nodes["ship"].X != 1.5 {
			t.Fatalf("history: %+v %v", h, err)
		}
		if _, err := domain.RestoreWorkflowHistory(h); err != nil {
			t.Fatalf("stored history does not restore: %v", err)
		}
		if !h[0].CreatedAt.Equal(at) || !h[1].RecordedAt.Equal(at.Add(2*time.Minute)) {
			t.Fatalf("times: %+v", h[1])
		}
		heads, err := s.WorkflowHeads(ctx, pa)
		if err != nil || len(heads) != 2 || heads[0].Definition.ID != "hotfix" || !heads[1].Deleted {
			t.Fatalf("heads: %+v %v", heads, err)
		}
		page := cursor(t, stream, pa)
		if page.Cursor != 4 || len(page.Events) != 4 {
			t.Fatalf("journal: %+v", page)
		}
		for _, ev := range page.Events {
			if ev.Change == nil || ev.Change.Type != domain.ChangeWorkflow {
				t.Fatalf("event: %+v", ev)
			}
		}
	})

	t.Run("stale skipped or invalid appends write nothing; Projects are isolated", func(t *testing.T) {
		s, stream := newStore(t)
		if err := s.AppendWorkflow(ctx, pa, version("release", "Release", 1, false), change("release", "")); err != nil {
			t.Fatal(err)
		}
		for _, rev := range []int{1, 3} {
			if err := s.AppendWorkflow(ctx, pa, version("release", "Other", rev, false), change("release", "")); !errors.Is(err, domain.ErrConflict) {
				t.Fatalf("revision %d: %v", rev, err)
			}
		}
		bad := version("release", "Other", 2, false)
		bad.Hash = domain.HashWorkflow(domain.Workflow{ID: "release"})
		agentChange := change("release", "")
		agentChange.Type = domain.ChangeAgent
		for name, tc := range map[string]struct {
			v domain.WorkflowVersion
			c domain.ChangeEvent
		}{"bad hash": {bad, change("release", "")}, "change type": {version("release", "Other", 2, false), agentChange}, "change subject": {version("release", "Other", 2, false), change("hotfix", "")}} {
			if err := s.AppendWorkflow(ctx, pa, tc.v, tc.c); !errors.Is(err, domain.ErrInvalid) {
				t.Fatalf("%s: %v", name, err)
			}
		}
		if h, err := s.WorkflowHistory(ctx, pa, "release"); err != nil || len(h) != 1 {
			t.Fatalf("history changed: %+v %v", h, err)
		}
		if _, err := s.WorkflowHistory(ctx, pb, "release"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("other Project: %v", err)
		}
		if page := cursor(t, stream, pa); page.Cursor != 1 {
			t.Fatalf("refused appends moved the journal: %+v", page)
		}
	})

	t.Run("concurrent editors of one revision: exactly one commits", func(t *testing.T) {
		s, stream := newStore(t)
		if err := s.AppendWorkflow(ctx, pa, version("release", "Release", 1, false), change("release", "")); err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		errs := make([]error, 8)
		for i := range errs {
			wg.Add(1)
			go func() {
				defer wg.Done()
				errs[i] = s.AppendWorkflow(ctx, pa, version("release", fmt.Sprintf("Editor %d", i), 2, false), change("release", ""))
			}()
		}
		wg.Wait()
		won := 0
		for _, err := range errs {
			if err == nil {
				won++
			} else if !errors.Is(err, domain.ErrConflict) {
				t.Fatalf("loser: %v", err)
			}
		}
		if won != 1 || cursor(t, stream, pa).Cursor != 2 {
			t.Fatalf("%d editors committed", won)
		}
	})
}
