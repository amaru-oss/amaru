package projectfiles

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rluders/amaru/services/platform/internal/agentdef"
	"github.com/rluders/amaru/services/platform/internal/domain"
)

func agent(id, name string) domain.Agent {
	return domain.Agent{ID: id, Name: name, Instructions: "Review.", Status: domain.AgentActive}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAgentsWriteReadRemove(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	var files Agents
	if got, err := files.ReadAgents(ctx, root); err != nil || len(got) != 0 {
		t.Fatalf("no directory: %+v %v", got, err)
	}
	for _, a := range []domain.Agent{agent("reviewer", "Reviewer"), agent("author", "Author"), agent("reviewer", "Senior reviewer")} {
		if err := files.WriteAgent(ctx, root, a); err != nil {
			t.Fatal(err)
		}
	}
	got, err := files.ReadAgents(ctx, root)
	if err != nil || len(got) != 2 || got[0].ID != "author" || got[1].Agent.Name != "Senior reviewer" || got[1].Err != nil || got[1].Hash == "" {
		t.Fatalf("read: %+v %v", got, err)
	}
	entries, _ := os.ReadDir(filepath.Join(root, ".amaru", "agents"))
	if len(entries) != 2 {
		t.Fatalf("temporary files left behind: %v", entries)
	}
	one, ok, err := files.ReadAgent(ctx, root, "reviewer")
	if err != nil || !ok || one.Agent.Name != "Senior reviewer" {
		t.Fatalf("one: %+v %v %v", one, ok, err)
	}
	if err := files.RemoveAgent(ctx, root, "reviewer"); err != nil {
		t.Fatal(err)
	}
	if err := files.RemoveAgent(ctx, root, "reviewer"); err != nil {
		t.Fatalf("absent file: %v", err)
	}
	if _, ok, err := files.ReadAgent(ctx, root, "reviewer"); ok || err != nil {
		t.Fatalf("removed: %v %v", ok, err)
	}
	if _, _, err := files.ReadAgent(ctx, root, "../x"); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("bad id: %v", err)
	}
}

func TestAgentsReportInvalidEntriesAndIgnoreOthers(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	dir := filepath.Join(root, ".amaru", "agents")
	outside := filepath.Join(t.TempDir(), "outside.yaml")
	write(t, outside, "schemaVersion: 1\nid: linked\nname: Linked\ninstructions: x\n")
	write(t, filepath.Join(dir, "broken.yaml"), "schemaVersion: [")
	write(t, filepath.Join(dir, "renamed.yaml"), "schemaVersion: 1\nid: other-id\nname: R\ninstructions: x\n")
	write(t, filepath.Join(dir, "huge.yaml"), "schemaVersion: 1\nid: huge\nname: H\ninstructions: "+strings.Repeat("x", agentdef.MaxBytes)+"\n")
	write(t, filepath.Join(dir, "README.md"), "not a definition")
	write(t, filepath.Join(dir, "Bad_Name.yaml"), "ignored")
	write(t, filepath.Join(dir, ".reviewer.yaml.tmp-1"), "ignored")
	if err := os.Symlink(outside, filepath.Join(dir, "linked.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "folder.yaml"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := Agents{}.ReadAgents(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, f := range got {
		ids = append(ids, f.ID)
		if !errors.Is(f.Err, domain.ErrInvalid) || f.Hash == "" {
			t.Errorf("%s: want an invalid entry, got %+v", f.ID, f)
		}
	}
	if strings.Join(ids, ",") != "broken,folder,huge,linked,renamed" {
		t.Fatalf("entries: %v", ids)
	}
	// A symbolic link is refused, never followed or replaced.
	if err := (Agents{}).WriteAgent(ctx, root, agent("linked", "Linked")); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("write over a link: %v", err)
	}
	if data, _ := os.ReadFile(outside); !strings.Contains(string(data), "Linked") {
		t.Fatal("link target changed")
	}
}

func TestAgentsRefuseLinkedOrMisplacedDirectories(t *testing.T) {
	ctx := context.Background()
	elsewhere := t.TempDir()
	write(t, filepath.Join(elsewhere, "agents", "reviewer.yaml"), "schemaVersion: 1\nid: reviewer\nname: R\ninstructions: x\n")

	linked := t.TempDir()
	if err := os.Symlink(elsewhere, filepath.Join(linked, ".amaru")); err != nil {
		t.Fatal(err)
	}
	notDir := t.TempDir()
	write(t, filepath.Join(notDir, ".amaru", "agents"), "a file")
	for name, root := range map[string]string{"linked .amaru": linked, ".amaru/agents is a file": notDir} {
		if got, err := (Agents{}).ReadAgents(ctx, root); err == nil {
			t.Errorf("%s: read %+v", name, got)
		}
		if err := (Agents{}).WriteAgent(ctx, root, agent("reviewer", "R")); err == nil {
			t.Errorf("%s: write accepted", name)
		}
	}
	if got, err := (Agents{}).ReadAgents(ctx, filepath.Join(t.TempDir(), "missing-root")); err == nil {
		t.Fatalf("missing root: %+v", got)
	}
}

func TestAgentReferencesCountsValidWorkflowsOnly(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if refs, err := (Agents{}).AgentReferences(ctx, root, "reviewer"); err != nil || len(refs) != 0 {
		t.Fatalf("no workflows: %v %v", refs, err)
	}
	dir := filepath.Join(root, ".amaru", "workflows")
	step := func(id, agent string) string {
		return "schemaVersion: 1\nid: " + id + "\nname: Flow\nstatus: active\nsteps:\n  - id: review\n    name: Review\n    type: agent\n    prompt: Review it.\n    agentId: " + agent + "\n"
	}
	write(t, filepath.Join(dir, "flow-two.yaml"), step("flow-two", "reviewer"))
	write(t, filepath.Join(dir, "flow-one.yaml"), step("flow-one", "reviewer"))
	write(t, filepath.Join(dir, "flow-three.yaml"), step("flow-three", "author"))
	write(t, filepath.Join(dir, "flow-four.yaml"), "schemaVersion: [")
	if err := os.Symlink(filepath.Join(dir, "flow-one.yaml"), filepath.Join(dir, "flow-five.yaml")); err != nil {
		t.Fatal(err)
	}
	refs, err := (Agents{}).AgentReferences(ctx, root, "reviewer")
	if err != nil || strings.Join(refs, ",") != "flow-one,flow-two" {
		t.Fatalf("references: %v %v", refs, err)
	}
	if _, err := (Agents{}).AgentReferences(ctx, root, "../x"); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("bad id: %v", err)
	}
}
