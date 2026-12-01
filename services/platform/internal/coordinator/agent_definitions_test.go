package coordinator

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/ports/fakes"
)

type agentRig struct {
	defs     *AgentDefinitions
	store    *fakes.AgentStore
	journal  *fakes.ExecutionStore
	files    *fakes.AgentFiles
	clones   *fakes.ProjectStore
	reports  []agentKey
	reportMu sync.Mutex
	clock    time.Time
}

const (
	agentProjectA = domain.ProjectKey("ssh://github.com/acme/a#0123456789abcdef0123456789abcdef01234567")
	agentProjectB = domain.ProjectKey("ssh://github.com/acme/b#0123456789abcdef0123456789abcdef01234567")
)

func newAgentRig(t *testing.T) *agentRig {
	t.Helper()
	r := &agentRig{journal: fakes.NewExecutionStore(), files: fakes.NewAgentFiles(), clones: fakes.NewProjectStore(),
		clock: time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)}
	r.store = fakes.NewAgentStore(r.journal)
	defs, err := NewAgentDefinitions(r.store, r.files, r.clones, func() time.Time { return r.clock }, func(p domain.ProjectKey, id string) {
		r.reportMu.Lock()
		defer r.reportMu.Unlock()
		r.reports = append(r.reports, agentKey{p, id})
	})
	if err != nil {
		t.Fatal(err)
	}
	r.defs = defs
	for _, p := range []domain.Project{{Key: agentProjectA, Name: "a", CreatedAt: r.clock}, {Key: agentProjectB, Name: "b", CreatedAt: r.clock}} {
		if _, _, err := r.clones.RegisterClone(context.Background(), p, domain.ProjectClone{ProjectKey: p.Key, Root: "/" + p.Name}); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

func (r *agentRig) rescan(t *testing.T, project domain.ProjectKey, want int) {
	t.Helper()
	r.clock = r.clock.Add(time.Minute)
	if got, err := r.defs.Rescan(context.Background(), project); err != nil || got != want {
		t.Fatalf("rescan recorded %d (want %d): %v", got, want, err)
	}
}

func (r *agentRig) history(t *testing.T, project domain.ProjectKey, id string) []domain.AgentVersion {
	t.Helper()
	h, err := r.store.AgentHistory(context.Background(), project, id)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func (r *agentRig) changes(t *testing.T, project domain.ProjectKey) []*domain.ChangeEvent {
	t.Helper()
	page, err := r.journal.ReadEvents(context.Background(), domain.EventQuery{ProjectID: string(project), Limit: 100}, time.Now(), domain.CompactReplayWindow)
	if err != nil {
		t.Fatal(err)
	}
	out := []*domain.ChangeEvent{}
	for _, ev := range page.Events {
		out = append(out, ev.Change)
	}
	return out
}

func testAgent(id, name string) domain.Agent {
	return domain.Agent{ID: id, Name: name, Instructions: "Review the diff.", Status: domain.AgentActive}
}

func TestAgentRescanRecordsFileChanges(t *testing.T) {
	r := newAgentRig(t)
	r.rescan(t, agentProjectA, 0) // no files, nothing recorded
	r.files.Put("/a", testAgent("reviewer", "Reviewer"))
	r.rescan(t, agentProjectA, 1)
	created := r.clock
	r.rescan(t, agentProjectA, 0) // duplicate detection: unchanged content
	r.files.Put("/a", testAgent("reviewer", "Senior reviewer"))
	r.rescan(t, agentProjectA, 1)
	r.files.Delete("/a", "reviewer")
	r.rescan(t, agentProjectA, 1)
	r.rescan(t, agentProjectA, 0) // the tombstone is recorded once
	r.files.Put("/a", testAgent("reviewer", "Returning reviewer"))
	r.rescan(t, agentProjectA, 1)

	h := r.history(t, agentProjectA, "reviewer")
	if len(h) != 4 || h[1].Definition.Name != "Senior reviewer" || !h[2].Deleted || h[3].Definition.Name != "Returning reviewer" {
		t.Fatalf("history: %+v", h)
	}
	if !h[0].Definition.CreatedAt.Equal(created) || !h[1].Definition.CreatedAt.Equal(created) || h[3].Definition.CreatedAt.Equal(created) {
		t.Fatalf("CreatedAt: %v %v %v", h[0].Definition.CreatedAt, h[1].Definition.CreatedAt, h[3].Definition.CreatedAt)
	}
	changes := r.changes(t, agentProjectA)
	if len(changes) != 4 {
		t.Fatalf("one Event per revision, got %d", len(changes))
	}
	for _, c := range changes {
		if c == nil || c.Type != domain.ChangeAgent || c.ResourceID != "reviewer" || c.CorrelationID != "" || string(c.Data) != `{"ids":["reviewer"]}` {
			t.Fatalf("change: %+v", c)
		}
	}
	if len(r.changes(t, agentProjectB)) != 0 {
		t.Fatal("another Project's journal changed")
	}
}

func TestAgentRescanKeepsLastValidRevisionForInvalidFiles(t *testing.T) {
	r := newAgentRig(t)
	r.files.Put("/a", testAgent("reviewer", "Reviewer"))
	r.rescan(t, agentProjectA, 1)
	r.files.PutInvalid("/a", "reviewer", "broken one")
	r.rescan(t, agentProjectA, 0)
	r.rescan(t, agentProjectA, 0)
	r.files.PutInvalid("/a", "reviewer", "broken two")
	r.rescan(t, agentProjectA, 0)
	r.files.PutInvalid("/a", "fresh-agent", "never valid")
	r.rescan(t, agentProjectA, 0)
	if want := []agentKey{{agentProjectA, "reviewer"}, {agentProjectA, "reviewer"}, {agentProjectA, "fresh-agent"}}; len(r.reports) != 3 || r.reports[0] != want[0] || r.reports[1] != want[1] || r.reports[2] != want[2] {
		t.Fatalf("reports: %+v", r.reports)
	}
	if h := r.history(t, agentProjectA, "reviewer"); len(h) != 1 || h[0].Deleted || h[0].Definition.Name != "Reviewer" {
		t.Fatalf("invalid file changed the authoritative state: %+v", h)
	}
	if len(r.changes(t, agentProjectA)) != 1 {
		t.Fatal("invalid files emitted Events")
	}
	// Fixed, then broken again with earlier content: reported again.
	r.files.Put("/a", testAgent("reviewer", "Reviewer"))
	r.rescan(t, agentProjectA, 0)
	r.files.PutInvalid("/a", "reviewer", "broken one")
	r.rescan(t, agentProjectA, 0)
	if len(r.reports) != 4 {
		t.Fatalf("a newly broken file was not reported: %+v", r.reports)
	}
}

func TestAgentRescanReadFailureRecordsNothing(t *testing.T) {
	r := newAgentRig(t)
	r.files.Put("/a", testAgent("reviewer", "Reviewer"))
	r.rescan(t, agentProjectA, 1)
	r.files.Fail["/a"] = errors.New("permission denied")
	if n, err := r.defs.Rescan(context.Background(), agentProjectA); err == nil || n != 0 {
		t.Fatalf("read failure: %d %v", n, err)
	}
	if h := r.history(t, agentProjectA, "reviewer"); len(h) != 1 || h[0].Deleted {
		t.Fatalf("a read failure looked like a deletion: %+v", h)
	}
}

func TestAgentRescanAllIsolatesProjects(t *testing.T) {
	r := newAgentRig(t)
	ctx := context.Background()
	if err := r.clones.Create(ctx, domain.Project{Key: "ssh://github.com/acme/c#0123456789abcdef0123456789abcdef01234567", Name: "c", CreatedAt: r.clock}); err != nil {
		t.Fatal(err) // attached without a clone: skipped
	}
	r.files.Put("/a", testAgent("reviewer", "A"))
	r.files.Put("/b", testAgent("reviewer", "B"))
	r.files.Fail["/a"] = errors.New("permission denied")
	if err := r.defs.RescanAll(ctx); err == nil {
		t.Fatal("a failing Project must be reported")
	}
	if _, err := r.store.AgentHistory(ctx, agentProjectA, "reviewer"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("failing Project recorded: %v", err)
	}
	if h := r.history(t, agentProjectB, "reviewer"); len(h) != 1 || h[0].Definition.Name != "B" {
		t.Fatalf("healthy Project blocked: %+v", h)
	}
	if _, err := r.defs.Rescan(ctx, "ssh://github.com/acme/c#0123456789abcdef0123456789abcdef01234567"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Project without a clone: %v", err)
	}
}

func TestAgentRescanConcurrentRescansRecordOnce(t *testing.T) {
	r := newAgentRig(t)
	r.files.Put("/a", testAgent("reviewer", "Reviewer"))
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := r.defs.Rescan(context.Background(), agentProjectA); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if h := r.history(t, agentProjectA, "reviewer"); len(h) != 1 {
		t.Fatalf("revisions: %d", len(h))
	}
	if len(r.changes(t, agentProjectA)) != 1 {
		t.Fatal("duplicate Events")
	}
}

// conflictingStore loses every append to another writer, as a second Instance would make it.
type conflictingStore struct{ ports.AgentStore }

func (conflictingStore) AppendAgent(context.Context, domain.ProjectKey, domain.AgentVersion, domain.ChangeEvent) error {
	return domain.ErrConflict
}

func TestAgentRescanToleratesALostRevisionRace(t *testing.T) {
	r := newAgentRig(t)
	defs, err := NewAgentDefinitions(conflictingStore{r.store}, r.files, r.clones, time.Now, func(domain.ProjectKey, string) {})
	if err != nil {
		t.Fatal(err)
	}
	r.files.Put("/a", testAgent("reviewer", "Reviewer"))
	if n, err := defs.Rescan(context.Background(), agentProjectA); err != nil || n != 0 {
		t.Fatalf("lost race: %d %v", n, err)
	}
}
