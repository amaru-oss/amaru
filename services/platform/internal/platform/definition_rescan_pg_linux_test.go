//go:build pg && linux

package platform

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/rluders/amaru/services/platform/internal/adapter/operational"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/store/postgres"
)

// TestPostgresAgentRescanFollowsFiles runs the production composition with a short rescan
// interval and edits .amaru/agents on disk: create, edit, an invalid edit that keeps the last
// valid revision, deletion, and a restart that records nothing for unchanged files. Every
// recorded revision has exactly one agent.changed Event in the Project journal.
func TestPostgresAgentRescanFollowsFiles(t *testing.T) {
	config := lifecycleDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	root := t.TempDir()
	key := domain.ProjectKey("id:01ARZ3NDEKTSV4RRFFQ69G5FAV")
	file := filepath.Join(root, ".amaru", "agents", "reviewer.yaml")
	writeAgent := func(text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for round := range 2 {
		func() {
			logger, err := operational.New(io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			diagnostics := make(chan operational.Record, 64)
			compact, err := NewCompact(CompactConfig{
				Connector: stdlib.GetConnector(*config), Version: "test-build", InstanceID: "test-instance",
				Logger: logger, OnLogError: func(error) {}, StateDir: filepath.Join(t.TempDir(), "state"),
				Inspector: productClones{root: key}, Diagnostics: diagnostics,
				StartupTimeout: 15 * time.Second, ShutdownTimeout: 8 * time.Second, DefinitionRescanInterval: 25 * time.Millisecond,
			})
			if err != nil {
				t.Fatal(err)
			}
			process, stop := context.WithCancel(ctx)
			done := make(chan error, 1)
			go func() { done <- compact.Run(process) }()
			defer func() {
				stop()
				if err := result(t, done); err != nil {
					t.Error("lifecycle cleanup failed")
				}
			}()
			if err := compact.Definitions.WaitReady(ctx); err != nil {
				t.Fatal(err)
			}
			db, err := compact.Storage.DB(ctx)
			if err != nil {
				t.Fatal(err)
			}
			agents, journal := postgres.NewAgentStore(db), postgres.NewExecutionStore(db)
			// waitFor polls until the recorded history has n revisions and the journal n Events.
			waitFor := func(n int) []domain.AgentVersion {
				t.Helper()
				deadline := time.Now().Add(10 * time.Second)
				for {
					h, err := agents.AgentHistory(ctx, key, "reviewer")
					page, perr := journal.ReadEvents(ctx, domain.EventQuery{ProjectID: string(key), Limit: 100}, time.Now(), domain.CompactReplayWindow)
					if err == nil && perr == nil && len(h) == n && len(page.Events) == n {
						for _, ev := range page.Events {
							if ev.Change == nil || ev.Change.Type != domain.ChangeAgent || ev.Change.ResourceID != "reviewer" {
								t.Fatalf("journal: %+v", ev)
							}
						}
						return h
					}
					if time.Now().After(deadline) {
						t.Fatalf("want %d revisions and Events, have %d (%v) and %+v (%v)", n, len(h), err, page, perr)
					}
					time.Sleep(20 * time.Millisecond)
				}
			}
			if round == 1 {
				// Unchanged files after a restart record nothing.
				time.Sleep(200 * time.Millisecond)
				if h := waitFor(3); !h[2].Deleted {
					t.Fatalf("after restart: %+v", h)
				}
				return
			}
			if _, _, err := postgres.NewProjectStore(db).RegisterClone(ctx, domain.Project{Key: key, Name: "a", CreatedAt: time.Now().UTC()}, domain.ProjectClone{ProjectKey: key, Root: root}); err != nil {
				t.Fatal(err)
			}
			writeAgent("schemaVersion: 1\nid: reviewer\nname: Reviewer\ninstructions: Review the diff.\n")
			waitFor(1)
			writeAgent("schemaVersion: 1\nid: reviewer\nname: Senior reviewer\ninstructions: Review the diff.\n")
			if h := waitFor(2); h[1].Definition.Name != "Senior reviewer" {
				t.Fatalf("edit: %+v", h)
			}
			writeAgent("schemaVersion: 1\nid: reviewer\nname: Reviewer\ninstructions: Review the diff.\nworkspaceWrite: true\n")
			deadline := time.Now().Add(10 * time.Second)
			for got := false; !got; {
				select {
				case rec := <-diagnostics:
					got = rec.Operation == "agent.definitions" && rec.Cause == "invalid_definition"
				case <-time.After(time.Until(deadline)):
					t.Fatal("invalid definition was not reported")
				}
			}
			if h := waitFor(2); h[1].Definition.Name != "Senior reviewer" {
				t.Fatalf("invalid edit replaced the authoritative revision: %+v", h)
			}
			if err := os.Remove(file); err != nil {
				t.Fatal(err)
			}
			if h := waitFor(3); !h[2].Deleted {
				t.Fatalf("deletion: %+v", h)
			}
		}()
	}
}

// TestPostgresDefinitionRescanFollowsWorkflowFiles edits .amaru/workflows on disk under the
// production composition: create (type defaulted, layout kept), edit, invalid edit, delete, each
// with exactly one workflow.changed Event.
func TestPostgresDefinitionRescanFollowsWorkflowFiles(t *testing.T) {
	config := lifecycleDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	root := t.TempDir()
	key := domain.ProjectKey("id:01ARZ3NDEKTSV4RRFFQ69G5FAW")
	file := filepath.Join(root, ".amaru", "workflows", "release.yaml")
	logger, err := operational.New(io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	diagnostics := make(chan operational.Record, 64)
	compact, err := NewCompact(CompactConfig{
		Connector: stdlib.GetConnector(*config), Version: "test-build", InstanceID: "test-instance",
		Logger: logger, OnLogError: func(error) {}, StateDir: filepath.Join(t.TempDir(), "state"),
		Inspector: productClones{root: key}, Diagnostics: diagnostics,
		StartupTimeout: 15 * time.Second, ShutdownTimeout: 8 * time.Second, DefinitionRescanInterval: 25 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	process, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- compact.Run(process) }()
	defer func() {
		stop()
		if err := result(t, done); err != nil {
			t.Error("lifecycle cleanup failed")
		}
	}()
	if err := compact.Definitions.WaitReady(ctx); err != nil {
		t.Fatal(err)
	}
	db, err := compact.Storage.DB(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := postgres.NewProjectStore(db).RegisterClone(ctx, domain.Project{Key: key, Name: "w", CreatedAt: time.Now().UTC()}, domain.ProjectClone{ProjectKey: key, Root: root}); err != nil {
		t.Fatal(err)
	}
	flows, journal := postgres.NewWorkflowStore(db), postgres.NewExecutionStore(db)
	write := func(text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	waitFor := func(n int) []domain.WorkflowVersion {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for {
			h, err := flows.WorkflowHistory(ctx, key, "release")
			page, perr := journal.ReadEvents(ctx, domain.EventQuery{ProjectID: string(key), Limit: 100}, time.Now(), domain.CompactReplayWindow)
			if err == nil && perr == nil && len(h) == n && len(page.Events) == n {
				for _, ev := range page.Events {
					if ev.Change == nil || ev.Change.Type != domain.ChangeWorkflow || ev.Change.ResourceID != "release" {
						t.Fatalf("journal: %+v", ev)
					}
				}
				return h
			}
			if time.Now().After(deadline) {
				t.Fatalf("want %d revisions and Events, have %d (%v) and %+v (%v)", n, len(h), err, page, perr)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	const flow = "schemaVersion: 1\nid: release\nname: %s\nstatus: active\nsteps:\n  - id: ship\n    name: Ship\n    type: approval\n    prompt: Ship it?\nlayout:\n  nodes:\n    ship: {x: 10.5, y: -3}\n"
	write(fmt.Sprintf(flow, "Release"))
	if h := waitFor(1); h[0].Definition.Type != domain.WorkflowPipeline || h[0].Definition.Layout.Nodes["ship"].X != 10.5 {
		t.Fatalf("create: %+v", h[0].Definition)
	}
	write(fmt.Sprintf(flow, "Release v2"))
	waitFor(2)
	write("schemaVersion: 1\nid: release\nname: Broken\n")
	deadline := time.Now().Add(10 * time.Second)
	for got := false; !got; {
		select {
		case rec := <-diagnostics:
			got = rec.Operation == "workflow.definitions" && rec.Cause == "invalid_definition"
		case <-time.After(time.Until(deadline)):
			t.Fatal("invalid workflow was not reported")
		}
	}
	if h := waitFor(2); h[1].Definition.Name != "Release v2" {
		t.Fatalf("invalid edit replaced the authoritative revision: %+v", h[1].Definition)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if h := waitFor(3); !h[2].Deleted {
		t.Fatalf("deletion: %+v", h)
	}
}
