package projectfiles

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

func testWorkflow(id, name string) domain.Workflow {
	return domain.Workflow{ID: id, Name: name, Status: domain.WorkflowActive, Type: domain.WorkflowPipeline,
		Steps: []domain.WorkflowStep{{ID: "ship", Name: "Ship", Type: domain.StepTypeApproval, Prompt: "Ship it?"}}}
}

func TestWorkflowsWriteReadRemove(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	var files Workflows
	if got, err := files.ReadWorkflows(ctx, root); err != nil || len(got) != 0 {
		t.Fatalf("no directory: %+v %v", got, err)
	}
	for _, w := range []domain.Workflow{testWorkflow("release", "Release"), testWorkflow("hotfix", "Hotfix"), testWorkflow("release", "Release v2")} {
		if err := files.WriteWorkflow(ctx, root, w); err != nil {
			t.Fatal(err)
		}
	}
	got, err := files.ReadWorkflows(ctx, root)
	if err != nil || len(got) != 2 || got[0].ID != "hotfix" || got[1].Workflow.Name != "Release v2" || got[1].Err != nil || !strings.Contains(string(got[1].Source), "Release v2") {
		t.Fatalf("read: %+v %v", got, err)
	}
	entries, _ := os.ReadDir(filepath.Join(root, ".amaru", "workflows"))
	if len(entries) != 2 {
		t.Fatalf("temporary files left behind: %v", entries)
	}
	if err := files.RemoveWorkflow(ctx, root, "release"); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := files.ReadWorkflow(ctx, root, "release"); ok || err != nil {
		t.Fatalf("removed: %v %v", ok, err)
	}
	if _, _, err := files.ReadWorkflow(ctx, root, "../x"); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("bad id: %v", err)
	}
}

func TestWorkflowsReportInvalidEntries(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	dir := filepath.Join(root, ".amaru", "workflows")
	write(t, filepath.Join(dir, "broken.yaml"), "schemaVersion: [")
	write(t, filepath.Join(dir, "renamed.yaml"), "schemaVersion: 1\nid: other-id\nname: R\nstatus: active\nsteps:\n  - {id: s, name: S, type: approval, prompt: ok}\n")
	write(t, filepath.Join(dir, "WF-001.yaml"), "ignored: not a slug name")
	outside := filepath.Join(t.TempDir(), "x.yaml")
	write(t, outside, "schemaVersion: 1\n")
	if err := os.Symlink(outside, filepath.Join(dir, "linked.yaml")); err != nil {
		t.Fatal(err)
	}
	got, err := Workflows{}.ReadWorkflows(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, f := range got {
		ids = append(ids, f.ID)
		if !errors.Is(f.Err, domain.ErrInvalid) {
			t.Errorf("%s: want an invalid entry, got %+v", f.ID, f)
		}
	}
	if strings.Join(ids, ",") != "broken,linked,renamed" {
		t.Fatalf("entries: %v", ids)
	}
	if err := (Workflows{}).WriteWorkflow(ctx, root, testWorkflow("linked", "L")); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("write over a link: %v", err)
	}
}
