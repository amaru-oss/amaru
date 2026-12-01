package coordinator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports/fakes"
)

type workRig struct {
	*agentRig
	access  *ProjectAccess
	work    *WorkService
	files   *fakes.WorkflowFiles
	wdefs   *WorkflowDefinitions
	revoked atomic.Bool
	ids     atomic.Int64
}

func newWorkRig(t *testing.T) *workRig {
	t.Helper()
	r := &workRig{agentRig: newAgentRig(t), files: fakes.NewWorkflowFiles()}
	var err error
	r.wdefs, err = NewWorkflowDefinitions(fakes.NewWorkflowStore(r.journal), r.files, r.clones, func() time.Time { return r.clock }, func(domain.ProjectKey, string) {})
	if err != nil {
		t.Fatal(err)
	}
	r.files.Put("/a", testWorkflow("release-check", "Release check"))
	r.files.Put("/b", testWorkflow("hotfix", "Hotfix"))
	r.work, err = NewWorkService(fakes.NewWorkStore(r.journal), r.wdefs, func() time.Time { return r.clock },
		func() string { return fmt.Sprintf("01K%023d", r.ids.Add(1)) })
	if err != nil {
		t.Fatal(err)
	}
	r.access, err = NewProjectAccess(New(r.journal, func() time.Time { return r.clock }), r.clones, func(context.Context) (domain.Principal, error) {
		if r.revoked.Load() {
			return domain.Principal{}, domain.ErrNotPermitted
		}
		return domain.Principal{Kind: domain.PrincipalHuman, ID: "owner", Role: domain.RoleOwner}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func (r *workRig) pkg(t *testing.T, project domain.ProjectKey, key, title string) domain.WorkPackage {
	t.Helper()
	out, err := r.access.CreateWorkPackage(context.Background(), project, CreateWorkPackageRequest{Key: key, Title: title}, r.work)
	if err != nil || out.Replayed {
		t.Fatalf("create package %s: %+v %v", key, out, err)
	}
	return out.Value
}

func (r *workRig) item(t *testing.T, project domain.ProjectKey, req CreateWorkItemRequest) domain.WorkItem {
	t.Helper()
	out, err := r.access.CreateWorkItem(context.Background(), project, req, r.work)
	if err != nil || out.Replayed {
		t.Fatalf("create item %s: %+v %v", req.Key, out, err)
	}
	return out.Value
}

func (r *workRig) update(t *testing.T, project domain.ProjectKey, req UpdateWorkItemRequest) domain.WorkItem {
	t.Helper()
	out, err := r.access.UpdateWorkItem(context.Background(), project, req, r.work)
	if err != nil || out.Replayed {
		t.Fatalf("update item %s: %+v %v", req.Key, out, err)
	}
	return out.Value
}

// changes returns the Project's change Events' types and data.
func (r *workRig) changes(t *testing.T, project domain.ProjectKey) []domain.ChangeEvent {
	t.Helper()
	page, err := r.journal.ReadEvents(context.Background(), domain.EventQuery{ProjectID: string(project), Limit: 1000}, time.Now(), domain.CompactReplayWindow)
	if err != nil {
		t.Fatal(err)
	}
	var out []domain.ChangeEvent
	for _, e := range page.Events {
		if e.Change != nil && (e.Change.Type == domain.ChangeWorkItem || e.Change.Type == domain.ChangeWorkPackage) {
			out = append(out, *e.Change)
		}
	}
	return out
}

func data(t *testing.T, c domain.ChangeEvent) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(c.Data, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func ptr[T any](v T) *T { return &v }

func TestWorkCommandsCreateKeysAndReplay(t *testing.T) {
	r := newWorkRig(t)
	ctx := context.Background()
	pa := r.pkg(t, agentProjectA, "pkg-a", "Release")
	if pa.Version != 1 || pa.Status != domain.WPPlanned || pa.Summary != "" {
		t.Fatalf("package: %+v", pa)
	}
	again, err := r.access.CreateWorkPackage(ctx, agentProjectA, CreateWorkPackageRequest{Key: "pkg-a", Title: "Release"}, r.work)
	if err != nil || !again.Replayed || again.Value != pa {
		t.Fatalf("replay: %+v %v", again, err)
	}
	for name, c := range map[string]struct {
		project domain.ProjectKey
		req     CreateWorkPackageRequest
	}{
		"another title":   {agentProjectA, CreateWorkPackageRequest{Key: "pkg-a", Title: "Other"}},
		"another Project": {agentProjectB, CreateWorkPackageRequest{Key: "pkg-a", Title: "Release"}},
	} {
		if _, err := r.access.CreateWorkPackage(ctx, c.project, c.req, r.work); !errors.Is(err, domain.ErrKeyReused) {
			t.Errorf("%s: %v", name, err)
		}
	}
	pb := r.pkg(t, agentProjectB, "pkg-b", "Release")

	first := r.item(t, agentProjectA, CreateWorkItemRequest{Key: "a1", PackageID: pa.ID, Title: "First"})
	if first.Key != "P1-1" || first.Owner != (domain.WorkOwner{Kind: domain.OwnerHuman}) || first.Status != domain.WITodo || first.Version != 1 {
		t.Fatalf("first: %+v", first)
	}
	// An explicit human owner without a label is the omitted owner (ADR-0070 §1).
	same, err := r.access.CreateWorkItem(ctx, agentProjectA, CreateWorkItemRequest{Key: "a1", PackageID: pa.ID, Title: "First", Owner: &domain.WorkOwner{Kind: domain.OwnerHuman}, DependsOn: []string{}}, r.work)
	if err != nil || !same.Replayed || !reflect.DeepEqual(same.Value, first) {
		t.Fatalf("explicit owner replay: %+v %v", same, err)
	}
	if _, err := r.access.CreateWorkItem(ctx, agentProjectA, CreateWorkItemRequest{Key: "a1", PackageID: pa.ID, Title: "First", Owner: &domain.WorkOwner{Kind: domain.OwnerHuman, Label: "Alex"}}, r.work); !errors.Is(err, domain.ErrKeyReused) {
		t.Fatalf("labelled owner reuses the key: %v", err)
	}
	if k := r.item(t, agentProjectB, CreateWorkItemRequest{Key: "b1", PackageID: pb.ID, Title: "First"}).Key; k != "P2-1" {
		t.Fatalf("Project B: %s", k)
	}
	if k := r.item(t, agentProjectA, CreateWorkItemRequest{Key: "a2", PackageID: pa.ID, Title: "Second"}).Key; k != "P1-2" {
		t.Fatalf("second in A: %s", k)
	}
	if again, err := r.access.CreateWorkItem(ctx, agentProjectA, CreateWorkItemRequest{Key: "a1", PackageID: pa.ID, Title: "First"}, r.work); err != nil || again.Value.Key != "P1-1" {
		t.Fatalf("a retry allocated again: %+v %v", again, err)
	}

	// Another Project's Package, Item or filter is not found, and nothing is disclosed.
	if _, err := r.access.CreateWorkItem(ctx, agentProjectA, CreateWorkItemRequest{Key: "x", PackageID: pb.ID, Title: "X"}, r.work); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("foreign package: %v", err)
	}
	if _, err := r.access.CreateWorkItem(ctx, agentProjectA, CreateWorkItemRequest{Key: "b1", PackageID: pb.ID, Title: "First"}, r.work); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("B's key and body through A: %v", err)
	}
	if _, err := r.access.WorkItems(ctx, agentProjectA, pb.ID, r.work); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("foreign filter: %v", err)
	}
	if _, err := r.access.WorkPackage(ctx, agentProjectA, pb.ID, r.work); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("foreign package read: %v", err)
	}
	items, err := r.access.WorkItems(ctx, agentProjectA, pa.ID, r.work)
	if err != nil || len(items) != 2 || items[0].ID != first.ID {
		t.Fatalf("items of A: %+v %v", items, err)
	}

	// Events: one per committed command, none for replays or refusals.
	cs := r.changes(t, agentProjectA)
	if len(cs) != 3 {
		t.Fatalf("A changes: %+v", cs)
	}
	d := data(t, cs[1])
	if cs[1].Type != domain.ChangeWorkItem || cs[1].CorrelationID != "a1" || d["change"] != "created" || d["version"] != 1.0 ||
		d["packageId"] != pa.ID || d["status"] != "todo" || !reflect.DeepEqual(d["actor"], map[string]any{"kind": "human"}) || d["previousStatus"] != nil {
		t.Fatalf("created item event: %+v %v", cs[1], d)
	}
	if d := data(t, cs[0]); cs[0].Type != domain.ChangeWorkPackage || d["packageId"] != nil || d["change"] != "created" {
		t.Fatalf("created package event: %v", d)
	}
}

func TestWorkCommandsWorkflowLinks(t *testing.T) {
	r := newWorkRig(t)
	ctx := context.Background()
	pa := r.pkg(t, agentProjectA, "pkg", "P")
	linked := r.item(t, agentProjectA, CreateWorkItemRequest{Key: "linked", PackageID: pa.ID, Title: "Linked", WorkflowID: "release-check"})
	if linked.WorkflowID != "release-check" {
		t.Fatalf("link: %+v", linked)
	}
	for name, id := range map[string]string{"unknown": "missing", "another Project's": "hotfix", "malformed": "Release Check"} {
		if _, err := r.access.CreateWorkItem(ctx, agentProjectA, CreateWorkItemRequest{Key: "bad-" + name, PackageID: pa.ID, Title: "X", WorkflowID: id}, r.work); !errors.Is(err, domain.ErrInvalid) {
			t.Errorf("%s Workflow: %v", name, err)
		}
	}
	if _, err := r.wdefs.CreateWorkflow(ctx, agentProjectA, testWorkflow("triage", "Triage")); err != nil {
		t.Fatal(err)
	}
	v := r.update(t, agentProjectA, UpdateWorkItemRequest{Key: "relink", ID: linked.ID, ExpectedVersion: 1, Patch: WorkItemPatch{WorkflowID: ptr("triage")}})
	if v.WorkflowID != "triage" || v.Version != 2 {
		t.Fatalf("relink: %+v", v)
	}
	if err := r.wdefs.DeleteWorkflow(ctx, agentProjectA, "triage", 1); err != nil {
		t.Fatal(err)
	}
	// A later delete leaves the Item as it was; setting the same deleted id again is refused.
	if got, err := r.access.WorkItem(ctx, agentProjectA, linked.ID, r.work); err != nil || got.WorkflowID != "triage" {
		t.Fatalf("after delete: %+v %v", got, err)
	}
	if _, err := r.access.UpdateWorkItem(ctx, agentProjectA, UpdateWorkItemRequest{Key: "same", ID: linked.ID, ExpectedVersion: 2, Patch: WorkItemPatch{WorkflowID: ptr("triage")}}, r.work); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("deleted Workflow: %v", err)
	}
	if v := r.update(t, agentProjectA, UpdateWorkItemRequest{Key: "clear", ID: linked.ID, ExpectedVersion: 2, Patch: WorkItemPatch{WorkflowID: ptr("")}}); v.WorkflowID != "" {
		t.Fatalf("clear: %+v", v)
	}
}

func TestWorkCommandsVersionsStatusAndReopen(t *testing.T) {
	r := newWorkRig(t)
	ctx := context.Background()
	pa := r.pkg(t, agentProjectA, "pkg", "P")
	x := r.item(t, agentProjectA, CreateWorkItemRequest{Key: "x", PackageID: pa.ID, Title: "X"})
	y := r.item(t, agentProjectA, CreateWorkItemRequest{Key: "y", PackageID: pa.ID, Title: "Y", DependsOn: []string{x.ID}})
	z := r.item(t, agentProjectA, CreateWorkItemRequest{Key: "z", PackageID: pa.ID, Title: "Z", DependsOn: []string{x.ID}})
	before := len(r.changes(t, agentProjectA))
	refused := func(name string, req UpdateWorkItemRequest, want error) {
		t.Helper()
		if _, err := r.access.UpdateWorkItem(ctx, agentProjectA, req, r.work); !errors.Is(err, want) {
			t.Errorf("%s: want %v, got %v", name, want, err)
		}
		if got := len(r.changes(t, agentProjectA)); got != before {
			t.Errorf("%s wrote an Event", name)
		}
	}
	refused("metadata only", UpdateWorkItemRequest{Key: "m", ID: x.ID, ExpectedVersion: 1}, domain.ErrInvalid)
	refused("stale version", UpdateWorkItemRequest{Key: "s", ID: x.ID, ExpectedVersion: 2, Patch: WorkItemPatch{Title: ptr("X2")}}, domain.ErrConflict)
	refused("start with an unmet dependency", UpdateWorkItemRequest{Key: "u", ID: y.ID, ExpectedVersion: 1, Patch: WorkItemPatch{Status: ptr(domain.WIInProgress)}}, domain.ErrDependenciesNotDone)
	refused("cycle", UpdateWorkItemRequest{Key: "c", ID: x.ID, ExpectedVersion: 1, Patch: WorkItemPatch{DependsOn: &[]string{y.ID}}}, domain.ErrDependencyCycle)
	refused("missing dependency", UpdateWorkItemRequest{Key: "d", ID: x.ID, ExpectedVersion: 1, Patch: WorkItemPatch{DependsOn: &[]string{"01K99999999999999999999999"}}}, domain.ErrInvalid)
	refused("reason while not blocked", UpdateWorkItemRequest{Key: "b", ID: x.ID, ExpectedVersion: 1, Patch: WorkItemPatch{BlockedReason: ptr("why")}}, domain.ErrInvalid)
	refused("reopen reason without reopening", UpdateWorkItemRequest{Key: "r", ID: x.ID, ExpectedVersion: 1, Patch: WorkItemPatch{Status: ptr(domain.WIInProgress), ReopenReason: ptr("why")}}, domain.ErrInvalid)
	refused("blank reopen reason", UpdateWorkItemRequest{Key: "r2", ID: x.ID, ExpectedVersion: 1, Patch: WorkItemPatch{ReopenReason: ptr("   ")}}, domain.ErrInvalid)
	refused("done from todo", UpdateWorkItemRequest{Key: "t", ID: x.ID, ExpectedVersion: 1, Patch: WorkItemPatch{Status: ptr(domain.WIDone)}}, domain.ErrInvalidTransition)
	refused("unknown item", UpdateWorkItemRequest{Key: "n", ID: "01K99999999999999999999999", ExpectedVersion: 1, Patch: WorkItemPatch{Title: ptr("N")}}, domain.ErrNotFound)

	// A same-value assignment is still an update (ADR-0070 §4).
	x = r.update(t, agentProjectA, UpdateWorkItemRequest{Key: "x-same", ID: x.ID, ExpectedVersion: 1, Patch: WorkItemPatch{Title: ptr("X"), Status: ptr(domain.WITodo)}})
	if x.Version != 2 {
		t.Fatalf("same value: %+v", x)
	}
	x = r.update(t, agentProjectA, UpdateWorkItemRequest{Key: "x-start", ID: x.ID, ExpectedVersion: 2, Patch: WorkItemPatch{Status: ptr(domain.WIInProgress)}})
	x = r.update(t, agentProjectA, UpdateWorkItemRequest{Key: "x-done", ID: x.ID, ExpectedVersion: 3, Patch: WorkItemPatch{Status: ptr(domain.WIDone)}})
	y = r.update(t, agentProjectA, UpdateWorkItemRequest{Key: "y-start", ID: y.ID, ExpectedVersion: 1, Patch: WorkItemPatch{Status: ptr(domain.WIInProgress)}})
	z = r.update(t, agentProjectA, UpdateWorkItemRequest{Key: "z-block", ID: z.ID, ExpectedVersion: 1, Patch: WorkItemPatch{Status: ptr(domain.WIBlocked), BlockedReason: ptr("waiting on design")}})
	if z.BlockedReason != "waiting on design" {
		t.Fatalf("blocked: %+v", z)
	}
	before = len(r.changes(t, agentProjectA))
	refused("reopen without a reason", UpdateWorkItemRequest{Key: "x-open", ID: x.ID, ExpectedVersion: 4, Patch: WorkItemPatch{Status: ptr(domain.WIInProgress)}}, domain.ErrInvalid)

	reopened := r.update(t, agentProjectA, UpdateWorkItemRequest{Key: "x-reopen", ID: x.ID, ExpectedVersion: 4, Patch: WorkItemPatch{Status: ptr(domain.WIInProgress), ReopenReason: ptr("  Fix missed case ")}})
	if reopened.Status != domain.WIInProgress || reopened.Version != 5 || reopened.BlockedReason != "" {
		t.Fatalf("reopened: %+v", reopened)
	}
	cs := r.changes(t, agentProjectA)
	last := data(t, cs[len(cs)-1])
	if last["previousStatus"] != "done" || last["reopenReason"] != "Fix missed case" || last["version"] != 5.0 ||
		!reflect.DeepEqual(last["regressedDependents"], []any{y.ID}) {
		t.Fatalf("reopen event: %v", last)
	}
	// The running dependent is not changed by the regression (ADR-0076 §4).
	if got, _ := r.access.WorkItem(ctx, agentProjectA, y.ID, r.work); got.Version != y.Version || got.Status != domain.WIInProgress {
		t.Fatalf("dependent changed: %+v", got)
	}
	// A replay returns the original outcome after later edits; a fresh key with an old version conflicts.
	r.update(t, agentProjectA, UpdateWorkItemRequest{Key: "x-rename", ID: x.ID, ExpectedVersion: 5, Patch: WorkItemPatch{Title: ptr("Renamed")}})
	replay, err := r.access.UpdateWorkItem(ctx, agentProjectA, UpdateWorkItemRequest{Key: "x-reopen", ID: x.ID, ExpectedVersion: 4, Patch: WorkItemPatch{Status: ptr(domain.WIInProgress), ReopenReason: ptr("Fix missed case")}}, r.work)
	if err != nil || !replay.Replayed || replay.Value.Version != 5 || replay.Value.Title != "X" {
		t.Fatalf("replay after a later edit: %+v %v", replay, err)
	}
	if _, err := r.access.UpdateWorkItem(ctx, agentProjectA, UpdateWorkItemRequest{Key: "x-reopen", ID: x.ID, ExpectedVersion: 6, Patch: WorkItemPatch{Status: ptr(domain.WIInProgress), ReopenReason: ptr("Fix missed case")}}, r.work); !errors.Is(err, domain.ErrKeyReused) {
		t.Fatalf("key reused with another version: %v", err)
	}

	// Packages: a human sets the status along documented edges.
	p2, err := r.access.UpdateWorkPackage(ctx, agentProjectA, UpdateWorkPackageRequest{Key: "p-active", ID: pa.ID, ExpectedVersion: 1, Patch: WorkPackagePatch{Status: ptr(domain.WPActive)}}, r.work)
	if err != nil || p2.Value.Status != domain.WPActive || p2.Value.Version != 2 {
		t.Fatalf("package: %+v %v", p2, err)
	}
	if _, err := r.access.UpdateWorkPackage(ctx, agentProjectA, UpdateWorkPackageRequest{Key: "p-back", ID: pa.ID, ExpectedVersion: 2, Patch: WorkPackagePatch{Status: ptr(domain.WPPlanned)}}, r.work); !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("package back to planned: %v", err)
	}
	cs = r.changes(t, agentProjectA)
	if d := data(t, cs[len(cs)-1]); cs[len(cs)-1].Type != domain.ChangeWorkPackage || d["previousStatus"] != "planned" || d["status"] != "active" {
		t.Fatalf("package event: %v", d)
	}
}

func TestWorkCommandsAuthorityAndRaces(t *testing.T) {
	r := newWorkRig(t)
	ctx := context.Background()
	pa := r.pkg(t, agentProjectA, "pkg", "P")
	x := r.item(t, agentProjectA, CreateWorkItemRequest{Key: "x", PackageID: pa.ID, Title: "X"})
	before := len(r.changes(t, agentProjectA))
	r.revoked.Store(true)
	if _, err := r.access.UpdateWorkItem(ctx, agentProjectA, UpdateWorkItemRequest{Key: "late", ID: x.ID, ExpectedVersion: 1, Patch: WorkItemPatch{Title: ptr("Y")}}, r.work); !errors.Is(err, domain.ErrNotPermitted) {
		t.Fatalf("revoked: %v", err)
	}
	if _, err := r.access.WorkPackages(ctx, agentProjectA, r.work); !errors.Is(err, domain.ErrNotPermitted) {
		t.Fatalf("revoked read: %v", err)
	}
	r.revoked.Store(false)
	if got := len(r.changes(t, agentProjectA)); got != before {
		t.Fatal("a revoked command wrote")
	}
	if _, err := r.access.WorkItems(ctx, "not-a-project", "", r.work); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown Project: %v", err)
	}

	// Concurrent identical deliveries produce one outcome; distinct keys on one version, one commit.
	var wg sync.WaitGroup
	results := make(chan error, 8)
	versions := make(chan int, 8)
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			key := "same"
			if i%2 == 1 {
				key = fmt.Sprintf("distinct-%d", i)
			}
			out, err := r.access.UpdateWorkItem(ctx, agentProjectA, UpdateWorkItemRequest{Key: key, ID: x.ID, ExpectedVersion: 1, Patch: WorkItemPatch{Title: ptr("T " + key)}}, r.work)
			results <- err
			if err == nil {
				versions <- out.Value.Version
			}
		}()
	}
	wg.Wait()
	close(results)
	close(versions)
	ok, conflicts := 0, 0
	for err := range results {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, domain.ErrConflict):
			conflicts++
		default:
			t.Fatal(err)
		}
	}
	for v := range versions {
		if v != 2 {
			t.Errorf("version %d", v)
		}
	}
	if got := len(r.changes(t, agentProjectA)); got != before+1 {
		t.Errorf("%d Events for one committed edit (ok %d, conflicts %d)", got-before, ok, conflicts)
	}
}
