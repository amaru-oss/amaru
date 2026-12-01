package coordinator

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports/fakes"
)

func TestWorkflowAPI(t *testing.T) {
	r := newAgentRig(t)
	files := fakes.NewWorkflowFiles()
	d, err := NewWorkflowDefinitions(fakes.NewWorkflowStore(r.journal), files, r.clones, func() time.Time { return r.clock }, func(domain.ProjectKey, string) {})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := d.CreateWorkflow(ctx, agentProjectA, domain.Workflow{Name: "Empty"}); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("empty active: %v", err)
	}
	draft, err := d.CreateWorkflow(ctx, agentProjectA, domain.Workflow{Name: "Release Check", Status: domain.WorkflowDraft})
	if err != nil || draft.Definition.ID != "release-check" || draft.Definition.Type != domain.WorkflowPipeline || draft.Revision != 1 {
		t.Fatalf("draft: %+v %v", draft, err)
	}
	if _, err := d.CreateWorkflow(ctx, agentProjectA, testWorkflow("release-check", "Again")); !errors.Is(err, domain.ErrExists) {
		t.Fatalf("duplicate: %v", err)
	}
	steps := testWorkflow("x", "x").Steps
	active := domain.WorkflowActive
	if _, err := d.UpdateWorkflow(ctx, agentProjectA, "release-check", 2, domain.WorkflowPatch{Steps: &steps}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale: %v", err)
	}
	v, err := d.UpdateWorkflow(ctx, agentProjectA, "release-check", 1, domain.WorkflowPatch{Steps: &steps, Status: &active})
	if err != nil || v.Revision != 2 || len(v.Definition.Steps) != 1 || !v.CreatedAt.Equal(draft.CreatedAt) {
		t.Fatalf("update: %+v %v", v, err)
	}
	if f, ok, _ := files.ReadWorkflow(ctx, "/a", "release-check"); !ok || f.Workflow.Status != domain.WorkflowActive {
		t.Fatal("update wrote no file")
	}
	// An invalid edit on disk blocks API edits, is never overwritten, and its source stays readable.
	files.PutInvalid("/a", "release-check", "half-typed: [")
	name := "Renamed"
	if _, err := d.UpdateWorkflow(ctx, agentProjectA, "release-check", 2, domain.WorkflowPatch{Name: &name}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("over an invalid file: %v", err)
	}
	if src, err := d.WorkflowSource(ctx, agentProjectA, "release-check"); err != nil || string(src) != "half-typed: [" {
		t.Fatalf("source: %q %v", src, err)
	}
	if got, err := d.GetWorkflow(ctx, agentProjectA, "release-check"); err != nil || got.Revision != 2 {
		t.Fatalf("last valid revision: %+v %v", got, err)
	}
	files.Put("/a", v.Definition)
	if err := d.DeleteWorkflow(ctx, agentProjectA, "release-check", 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale delete: %v", err)
	}
	if err := d.DeleteWorkflow(ctx, agentProjectA, "release-check", 2); err != nil {
		t.Fatal(err)
	}
	if _, err := d.GetWorkflow(ctx, agentProjectA, "release-check"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleted: %v", err)
	}
	if _, err := d.WorkflowSource(ctx, agentProjectA, "release-check"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleted source: %v", err)
	}
	if _, err := d.UpdateWorkflow(ctx, agentProjectA, "release-check", 3, domain.WorkflowPatch{Name: &name}); !errors.Is(err, domain.ErrDeleted) {
		t.Fatalf("update deleted: %v", err)
	}
	back, err := d.CreateWorkflow(ctx, agentProjectA, testWorkflow("release-check", "Back"))
	if err != nil || back.Revision != 4 {
		t.Fatalf("recreate: %+v %v", back, err)
	}
	if list, err := d.ListWorkflows(ctx, agentProjectA); err != nil || len(list) != 1 {
		t.Fatalf("list: %+v %v", list, err)
	}
	// create, update, delete, recreate: four Events.
	if got := len(r.changes(t, agentProjectA)); got != 4 {
		t.Fatalf("Events: %d", got)
	}
}
