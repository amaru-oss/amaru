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

// AgentStore runs the Agent revision contract (ADR-0074 §3) against newStore, which returns an
// empty store and the Project journal it writes to: revisions append without gaps, a stale or
// skipped revision is a conflict that writes nothing, every revision commits with exactly one
// agent.changed Event, and Projects are isolated.
func AgentStore(t *testing.T, newStore func(t *testing.T) (ports.AgentStore, ports.EventStream)) {
	ctx := context.Background()
	pa := domain.ProjectKey("ssh://github.com/acme/a#0123456789abcdef0123456789abcdef01234567")
	pb := domain.ProjectKey("ssh://github.com/acme/b#0123456789abcdef0123456789abcdef01234567")
	at := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	version := func(t *testing.T, id, name string, rev int, deleted bool) domain.AgentVersion {
		t.Helper()
		a := domain.Agent{ID: id, Name: name, Instructions: "Review.", Status: domain.AgentActive, CreatedAt: at, UpdatedAt: at.Add(time.Duration(rev) * time.Minute)}
		return domain.AgentVersion{Revision: rev, Hash: domain.HashAgent(a), Deleted: deleted, RecordedAt: at.Add(time.Duration(rev) * time.Minute), Definition: a}
	}
	change := func(id, key string) domain.ChangeEvent {
		return domain.ChangeEvent{Type: domain.ChangeAgent, ResourceType: "agent", ResourceID: id, CorrelationID: key, At: at, Data: []byte(fmt.Sprintf(`{"ids":[%q]}`, id))}
	}
	journal := func(t *testing.T, stream ports.EventStream, project domain.ProjectKey) domain.EventPage {
		t.Helper()
		page, err := stream.ReadEvents(ctx, domain.EventQuery{ProjectID: string(project), Limit: 100}, time.Now(), domain.CompactReplayWindow)
		if err != nil {
			t.Fatal(err)
		}
		return page
	}

	t.Run("revisions append with one change Event each and read back", func(t *testing.T) {
		s, stream := newStore(t)
		for rev, name := range []string{"Reviewer", "Senior reviewer"} {
			if err := s.AppendAgent(ctx, pa, version(t, "reviewer", name, rev+1, false), change("reviewer", "")); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.AppendAgent(ctx, pa, version(t, "reviewer", "Senior reviewer", 3, true), change("reviewer", "key-3")); err != nil {
			t.Fatal(err)
		}
		if err := s.AppendAgent(ctx, pa, version(t, "author", "Author", 1, false), change("author", "")); err != nil {
			t.Fatal(err)
		}
		history, err := s.AgentHistory(ctx, pa, "reviewer")
		if err != nil || len(history) != 3 || history[1].Definition.Name != "Senior reviewer" || !history[2].Deleted {
			t.Fatalf("history: %+v %v", history, err)
		}
		if _, err := domain.RestoreAgentHistory(history); err != nil {
			t.Fatalf("stored history does not restore: %v", err)
		}
		if !history[0].RecordedAt.Equal(at.Add(time.Minute)) || !history[0].Definition.UpdatedAt.Equal(at.Add(time.Minute)) {
			t.Fatalf("times: %+v", history[0])
		}
		heads, err := s.AgentHeads(ctx, pa)
		if err != nil || len(heads) != 2 || heads[0].Definition.ID != "author" || heads[1].Revision != 3 || !heads[1].Deleted {
			t.Fatalf("heads: %+v %v", heads, err)
		}
		page := journal(t, stream, pa)
		if len(page.Events) != 4 || page.Cursor != 4 {
			t.Fatalf("journal: %+v", page)
		}
		for i, ev := range page.Events {
			if ev.Seq != int64(i+1) || ev.Change == nil || ev.Change.Type != domain.ChangeAgent {
				t.Fatalf("event %d: %+v", i, ev)
			}
		}
		if page.Events[2].Change.CorrelationID != "key-3" || page.Events[3].Change.ResourceID != "author" {
			t.Fatalf("change identity: %+v %+v", page.Events[2].Change, page.Events[3].Change)
		}
	})

	t.Run("stale skipped or invalid appends write nothing", func(t *testing.T) {
		s, stream := newStore(t)
		if err := s.AppendAgent(ctx, pa, version(t, "reviewer", "Reviewer", 1, false), change("reviewer", "")); err != nil {
			t.Fatal(err)
		}
		for _, rev := range []int{1, 3} {
			if err := s.AppendAgent(ctx, pa, version(t, "reviewer", "Other", rev, false), change("reviewer", "")); !errors.Is(err, domain.ErrConflict) {
				t.Fatalf("revision %d: %v", rev, err)
			}
		}
		if err := s.AppendAgent(ctx, pa, version(t, "new-agent", "New", 2, false), change("new-agent", "")); !errors.Is(err, domain.ErrConflict) {
			t.Fatalf("new id at revision 2: %v", err)
		}
		badHash := version(t, "reviewer", "Other", 2, false)
		badHash.Hash = domain.HashAgent(domain.Agent{ID: "reviewer"})
		wrongType := change("reviewer", "")
		wrongType.Type = domain.ChangeWorkflow
		for name, tc := range map[string]struct {
			project domain.ProjectKey
			v       domain.AgentVersion
			c       domain.ChangeEvent
		}{
			"bad hash":       {pa, badHash, change("reviewer", "")},
			"no time":        {pa, domain.AgentVersion{Revision: 2, Hash: version(t, "reviewer", "Other", 2, false).Hash, Definition: version(t, "reviewer", "Other", 2, false).Definition}, change("reviewer", "")},
			"change type":    {pa, version(t, "reviewer", "Other", 2, false), wrongType},
			"change subject": {pa, version(t, "reviewer", "Other", 2, false), change("author", "")},
			"bad project":    {"", version(t, "reviewer", "Other", 2, false), change("reviewer", "")},
		} {
			if err := s.AppendAgent(ctx, tc.project, tc.v, tc.c); !errors.Is(err, domain.ErrInvalid) {
				t.Fatalf("%s: %v", name, err)
			}
		}
		if history, err := s.AgentHistory(ctx, pa, "reviewer"); err != nil || len(history) != 1 {
			t.Fatalf("history changed: %+v %v", history, err)
		}
		if _, err := s.AgentHistory(ctx, pa, "new-agent"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("unknown Agent: %v", err)
		}
		if page := journal(t, stream, pa); page.Cursor != 1 {
			t.Fatalf("refused appends moved the journal: %+v", page)
		}
	})

	t.Run("Projects are isolated", func(t *testing.T) {
		s, stream := newStore(t)
		if err := s.AppendAgent(ctx, pa, version(t, "reviewer", "A", 1, false), change("reviewer", "")); err != nil {
			t.Fatal(err)
		}
		if err := s.AppendAgent(ctx, pb, version(t, "reviewer", "B", 1, false), change("reviewer", "")); err != nil {
			t.Fatal(err)
		}
		hb, err := s.AgentHistory(ctx, pb, "reviewer")
		if err != nil || len(hb) != 1 || hb[0].Definition.Name != "B" {
			t.Fatalf("other Project: %+v %v", hb, err)
		}
		if heads, err := s.AgentHeads(ctx, "ssh://github.com/acme/c#0123456789abcdef0123456789abcdef01234567"); err != nil || len(heads) != 0 {
			t.Fatalf("empty Project: %+v %v", heads, err)
		}
		if page := journal(t, stream, pb); page.Cursor != 1 || len(page.Events) != 1 {
			t.Fatalf("other Project journal: %+v", page)
		}
	})

	t.Run("concurrent editors of one revision: exactly one commits", func(t *testing.T) {
		s, stream := newStore(t)
		if err := s.AppendAgent(ctx, pa, version(t, "reviewer", "Reviewer", 1, false), change("reviewer", "")); err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		errs := make([]error, 8)
		for i := range errs {
			wg.Add(1)
			go func() {
				defer wg.Done()
				errs[i] = s.AppendAgent(ctx, pa, version(t, "reviewer", fmt.Sprintf("Editor %d", i), 2, false), change("reviewer", ""))
			}()
		}
		wg.Wait()
		won := 0
		for _, err := range errs {
			switch {
			case err == nil:
				won++
			case !errors.Is(err, domain.ErrConflict):
				t.Fatalf("loser: %v", err)
			}
		}
		if won != 1 {
			t.Fatalf("%d editors committed revision 2", won)
		}
		if page := journal(t, stream, pa); page.Cursor != 2 {
			t.Fatalf("journal after the race: %+v", page)
		}
	})
}
