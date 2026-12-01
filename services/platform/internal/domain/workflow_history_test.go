package domain

import (
	"errors"
	"testing"
	"time"
)

func historyWorkflow(name string) Workflow {
	return Workflow{ID: "release-check", Name: name, Status: WorkflowActive, Type: WorkflowPipeline,
		Steps: []WorkflowStep{{ID: "ship", Name: "Ship", Type: StepTypeApproval, Prompt: "Ship it?"}}}
}

func TestWorkflowHistory(t *testing.T) {
	t0 := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	h, err := NewWorkflowHistory(historyWorkflow("Release"), t0)
	if err != nil {
		t.Fatal(err)
	}
	name := "Release check"
	if _, _, err := h.Update(2, WorkflowPatch{Name: &name}, t0); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale: %v", err)
	}
	v, changed, err := h.Update(1, WorkflowPatch{Name: &name, Layout: &WorkflowLayout{Nodes: map[string]WorkflowPoint{"ship": {X: 1, Y: 2}}}}, t0.Add(time.Minute))
	if err != nil || !changed || v.Revision != 2 || !v.CreatedAt.Equal(t0) || v.Definition.Layout.Nodes["ship"].Y != 2 {
		t.Fatalf("update: %+v %v %v", v, changed, err)
	}
	if same, changed, err := h.Update(2, WorkflowPatch{Name: &name}, t0); err != nil || changed || same.Revision != 2 {
		t.Fatalf("no-op: %+v %v %v", same, changed, err)
	}
	if _, _, err := h.Update(2, WorkflowPatch{}, t0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("empty patch: %v", err)
	}
	badLayout := WorkflowLayout{Nodes: map[string]WorkflowPoint{"missing": {}}}
	if _, _, err := h.Update(2, WorkflowPatch{Layout: &badLayout}, t0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("layout of an unknown step: %v", err)
	}
	if err := h.Delete(2, t0.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := h.Update(3, WorkflowPatch{Name: &name}, t0); !errors.Is(err, ErrDeleted) {
		t.Fatalf("update deleted: %v", err)
	}
	back, err := h.Recreate(3, historyWorkflow("Back"), t0.Add(3*time.Minute))
	if err != nil || back.Revision != 4 || !back.CreatedAt.Equal(t0.Add(3*time.Minute)) {
		t.Fatalf("recreate: %+v %v", back, err)
	}
	restored, err := RestoreWorkflowHistory(h.Versions())
	if err != nil || restored.Head().Revision != 4 {
		t.Fatalf("restore: %v", err)
	}
	tampered := h.Versions()
	tampered[1].Definition.Name = "tampered"
	for name, vs := range map[string][]WorkflowVersion{"empty": nil, "gap": {h.Versions()[0], h.Versions()[2]}, "tampered": tampered} {
		if _, err := RestoreWorkflowHistory(vs); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	bad := historyWorkflow("x")
	bad.Type = "batch"
	if err := bad.Validate(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("bad type: %v", err)
	}
}

func TestWorkflowEmptyDraft(t *testing.T) {
	w := Workflow{ID: "new-flow", Name: "New", Status: WorkflowDraft, Type: WorkflowPipeline}
	if err := w.Validate(); err != nil {
		t.Fatalf("empty draft: %v", err)
	}
	if _, err := Pin(w, ""); !errors.Is(err, ErrInvalid) {
		t.Fatalf("a draft must not run: %v", err)
	}
	for _, status := range []WorkflowStatus{WorkflowActive, WorkflowArchived} {
		w.Status = status
		if err := w.Validate(); !errors.Is(err, ErrInvalid) {
			t.Fatalf("empty %s: %v", status, err)
		}
	}
}
