package coordinator

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports/fakes"
)

func testWorkflow(id, name string) domain.Workflow {
	return domain.Workflow{ID: id, Name: name, Status: domain.WorkflowActive, Type: domain.WorkflowPipeline,
		Steps: []domain.WorkflowStep{{ID: "ship", Name: "Ship", Type: domain.StepTypeApproval, Prompt: "Ship it?"}}}
}

func TestWorkflowRescanRecordsFileChanges(t *testing.T) {
	r := newAgentRig(t)
	files, store := fakes.NewWorkflowFiles(), fakes.NewWorkflowStore(r.journal)
	var reports []string
	clock := r.clock
	defs, err := NewWorkflowDefinitions(store, files, r.clones, func() time.Time { return clock }, func(_ domain.ProjectKey, id string) { reports = append(reports, id) })
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	rescan := func(want int) {
		t.Helper()
		clock = clock.Add(time.Minute)
		if got, err := defs.Rescan(ctx, agentProjectA); err != nil || got != want {
			t.Fatalf("recorded %d (want %d): %v", got, want, err)
		}
	}
	files.Put("/a", testWorkflow("release", "Release"))
	rescan(1)
	rescan(0)
	files.Put("/a", testWorkflow("release", "Release v2"))
	rescan(1)
	files.PutInvalid("/a", "release", "schemaVersion: [")
	rescan(0)
	rescan(0)
	files.Delete("/a", "release")
	rescan(1)
	files.Put("/a", testWorkflow("release", "Back"))
	rescan(1)
	h, err := store.WorkflowHistory(ctx, agentProjectA, "release")
	if err != nil || len(h) != 4 || !h[2].Deleted || h[3].Definition.Name != "Back" || h[3].CreatedAt.Equal(h[0].CreatedAt) {
		t.Fatalf("history: %+v %v", h, err)
	}
	if len(reports) != 1 || reports[0] != "release" {
		t.Fatalf("reports: %v", reports)
	}
	changes := r.changes(t, agentProjectA)
	if len(changes) != 4 {
		t.Fatalf("Events: %d", len(changes))
	}
	for _, c := range changes {
		if c.Type != domain.ChangeWorkflow || string(c.Data) != `{"ids":["release"]}` {
			t.Fatalf("change: %+v", c)
		}
	}
	files.Fail["/a"] = errors.New("permission denied")
	if _, err := defs.Rescan(ctx, agentProjectA); err == nil {
		t.Fatal("read failure")
	}
	if h, _ := store.WorkflowHistory(ctx, agentProjectA, "release"); len(h) != 4 {
		t.Fatal("a read failure looked like a deletion")
	}
	if err := defs.RescanAll(ctx); err == nil {
		t.Fatal("a failing Project must be reported")
	}
}
