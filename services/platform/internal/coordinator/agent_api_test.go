package coordinator

import (
	"context"
	"errors"
	"testing"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

func TestAgentAPICreateUpdateDelete(t *testing.T) {
	r := newAgentRig(t)
	ctx := context.Background()
	d := r.defs
	created, err := d.CreateAgent(ctx, agentProjectA, domain.Agent{Name: "Code Reviewer", Instructions: "Review."})
	if err != nil || created.Revision != 1 || created.Definition.ID != "code-reviewer" || created.Definition.Status != domain.AgentActive {
		t.Fatalf("create: %+v %v", created, err)
	}
	if f, ok, _ := r.files.ReadAgent(ctx, "/a", "code-reviewer"); !ok || f.Agent.Name != "Code Reviewer" {
		t.Fatal("create wrote no file")
	}
	if _, err := d.CreateAgent(ctx, agentProjectA, testAgent("code-reviewer", "Again")); !errors.Is(err, domain.ErrExists) {
		t.Fatalf("duplicate: %v", err)
	}
	role := "Reviews Go"
	if _, err := d.UpdateAgent(ctx, agentProjectA, "code-reviewer", 2, domain.AgentPatch{Role: &role}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale revision: %v", err)
	}
	updated, err := d.UpdateAgent(ctx, agentProjectA, "code-reviewer", 1, domain.AgentPatch{Role: &role})
	if err != nil || updated.Revision != 2 || updated.Definition.Role != role {
		t.Fatalf("update: %+v %v", updated, err)
	}
	same, err := d.UpdateAgent(ctx, agentProjectA, "code-reviewer", 2, domain.AgentPatch{Role: &role})
	if err != nil || same.Revision != 2 {
		t.Fatalf("no-op update: %+v %v", same, err)
	}
	if _, err := d.UpdateAgent(ctx, agentProjectA, "code-reviewer", 2, domain.AgentPatch{}); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("empty patch: %v", err)
	}
	r.files.SetReferences("/a", "code-reviewer", "WF-001")
	if err := d.DeleteAgent(ctx, agentProjectA, "code-reviewer", 2); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("referenced: %v", err)
	}
	r.files.SetReferences("/a", "code-reviewer")
	if err := d.DeleteAgent(ctx, agentProjectA, "code-reviewer", 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale delete: %v", err)
	}
	if err := d.DeleteAgent(ctx, agentProjectA, "code-reviewer", 2); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := r.files.ReadAgent(ctx, "/a", "code-reviewer"); ok {
		t.Fatal("delete left the file")
	}
	if _, err := d.GetAgent(ctx, agentProjectA, "code-reviewer"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleted get: %v", err)
	}
	if _, err := d.UpdateAgent(ctx, agentProjectA, "code-reviewer", 3, domain.AgentPatch{Role: &role}); !errors.Is(err, domain.ErrDeleted) {
		t.Fatalf("update deleted: %v", err)
	}
	back, err := d.CreateAgent(ctx, agentProjectA, testAgent("code-reviewer", "Back"))
	if err != nil || back.Revision != 4 {
		t.Fatalf("recreate: %+v %v", back, err)
	}
	if list, err := d.ListAgents(ctx, agentProjectA); err != nil || len(list) != 1 || list[0].Revision != 4 {
		t.Fatalf("list: %+v %v", list, err)
	}
	// create, update, delete, recreate: four Events; the refused and no-op calls added none.
	if got := len(r.changes(t, agentProjectA)); got != 4 {
		t.Fatalf("Events: %d", got)
	}
	if _, err := d.GetAgent(ctx, agentProjectA, "../etc"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("bad id: %v", err)
	}
}

// F-7 / WRK-003: a stale full-definition client cannot overwrite a newer unrelated field; after
// a refetch its own edit keeps the other client's change.
func TestAgentAPIStaleEditCannotOverwriteNewerField(t *testing.T) {
	r := newAgentRig(t)
	ctx := context.Background()
	if _, err := r.defs.CreateAgent(ctx, agentProjectA, testAgent("reviewer", "Reviewer")); err != nil {
		t.Fatal(err)
	}
	enable := true
	commands := []string{"go test"}
	if _, err := r.defs.UpdateAgent(ctx, agentProjectA, "reviewer", 1, domain.AgentPatch{WorktreeWrite: &enable, WorktreeCommands: &commands}); err != nil {
		t.Fatal(err)
	}
	role := "Reviews Go"
	stale := false
	if _, err := r.defs.UpdateAgent(ctx, agentProjectA, "reviewer", 1, domain.AgentPatch{Role: &role, WorktreeWrite: &stale}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale edit: %v", err)
	}
	head, err := r.defs.GetAgent(ctx, agentProjectA, "reviewer")
	if err != nil || head.Revision != 2 {
		t.Fatal(head, err)
	}
	merged, err := r.defs.UpdateAgent(ctx, agentProjectA, "reviewer", head.Revision, domain.AgentPatch{Role: &role})
	if err != nil || !merged.Definition.WorktreeWrite || len(merged.Definition.WorktreeCommands) != 1 || merged.Definition.Role != role {
		t.Fatalf("refetched edit: %+v %v", merged, err)
	}
}

// Edits on disk win the race: a valid one is recorded first and makes the API edit stale; an
// invalid one blocks API edits and is never overwritten.
func TestAgentAPIRespectsEditsOnDisk(t *testing.T) {
	r := newAgentRig(t)
	ctx := context.Background()
	if _, err := r.defs.CreateAgent(ctx, agentProjectA, testAgent("reviewer", "Reviewer")); err != nil {
		t.Fatal(err)
	}
	r.files.Put("/a", testAgent("reviewer", "Edited in an editor"))
	role := "x"
	if _, err := r.defs.UpdateAgent(ctx, agentProjectA, "reviewer", 1, domain.AgentPatch{Role: &role}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("API edit over a newer file: %v", err)
	}
	if h := r.history(t, agentProjectA, "reviewer"); len(h) != 2 || h[1].Definition.Name != "Edited in an editor" {
		t.Fatalf("file edit not recorded first: %+v", h)
	}
	r.files.PutInvalid("/a", "reviewer", "half-typed")
	if _, err := r.defs.UpdateAgent(ctx, agentProjectA, "reviewer", 2, domain.AgentPatch{Role: &role}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("API edit over an invalid file: %v", err)
	}
	if err := r.defs.DeleteAgent(ctx, agentProjectA, "reviewer", 2); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("API delete over an invalid file: %v", err)
	}
	if f, _, _ := r.files.ReadAgent(ctx, "/a", "reviewer"); f.Err == nil {
		t.Fatal("the invalid file was overwritten")
	}
	r.files.PutInvalid("/a", "drafted", "not yet valid")
	if _, err := r.defs.CreateAgent(ctx, agentProjectA, testAgent("drafted", "Drafted")); !errors.Is(err, domain.ErrExists) {
		t.Fatalf("create over an unrecorded file: %v", err)
	}
	if got, err := r.defs.GetAgent(ctx, agentProjectA, "reviewer"); err != nil || got.Revision != 2 {
		t.Fatalf("last valid revision: %+v %v", got, err)
	}
}

func TestAgentAPINeedsAClone(t *testing.T) {
	r := newAgentRig(t)
	if _, err := r.defs.ListAgents(context.Background(), "ssh://github.com/acme/none#0123456789abcdef0123456789abcdef01234567"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
}
