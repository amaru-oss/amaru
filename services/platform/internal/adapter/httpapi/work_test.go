package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/adapter/localauth"
	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports/fakes"
)

func workSetup(t *testing.T) (*localauth.Auth, http.Handler, *fakes.ExecutionStore) {
	t.Helper()
	auth, err := localauth.New(&tcpLoopback)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(auth.Close)
	journal, projects, files := fakes.NewExecutionStore(), fakes.NewProjectStore(), fakes.NewWorkflowFiles()
	for key, root := range map[domain.ProjectKey]string{projectA: "/work/a", projectB: "/work/b"} {
		if _, _, err := projects.RegisterClone(context.Background(), domain.Project{Key: key, Name: root, CreatedAt: approvalNow}, domain.ProjectClone{ProjectKey: key, Root: root}); err != nil {
			t.Fatal(err)
		}
	}
	files.Put("/work/a", domain.Workflow{ID: "release-check", Name: "Release check", Status: domain.WorkflowActive, Type: domain.WorkflowPipeline,
		Steps: []domain.WorkflowStep{{ID: "ship", Name: "Ship", Type: domain.StepTypeApproval, Prompt: "Ship it?"}}})
	defs, err := coordinator.NewWorkflowDefinitions(fakes.NewWorkflowStore(journal), files, projects, func() time.Time { return approvalNow }, func(domain.ProjectKey, string) {})
	if err != nil {
		t.Fatal(err)
	}
	work, err := coordinator.NewWorkService(fakes.NewWorkStore(journal), defs, func() time.Time { return approvalNow }, nil)
	if err != nil {
		t.Fatal(err)
	}
	access, err := coordinator.NewProjectAccess(coordinator.New(journal, func() time.Time { return approvalNow }), projects, auth.Principal)
	if err != nil {
		t.Fatal(err)
	}
	h, err := WorkHandler(auth, access, work)
	if err != nil {
		t.Fatal(err)
	}
	return auth, h, journal
}

func workPath(key domain.ProjectKey, rest string) string {
	return "/v1/projects/" + url.PathEscape(string(key)) + rest
}

func decodeInto[T any](t *testing.T, body string) T {
	t.Helper()
	var out T
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	return out
}

func workEvents(t *testing.T, journal *fakes.ExecutionStore, project domain.ProjectKey) int {
	t.Helper()
	page, err := journal.ReadEvents(context.Background(), domain.EventQuery{ProjectID: string(project), Limit: 1000}, time.Now(), domain.CompactReplayWindow)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range page.Events {
		if e.Change != nil && strings.HasPrefix(e.Change.Type, "work.") {
			n++
		}
	}
	return n
}

func TestWorkHandlerLifecycle(t *testing.T) {
	auth, h, journal := workSetup(t)
	pkgs, items := workPath(projectA, "/work-packages"), workPath(projectA, "/work-items")
	w := call(h, auth, "GET", pkgs, "", nil)
	check(t, w, 200, "")
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("empty: %s", w.Body)
	}
	w = call(h, auth, "POST", pkgs, `{"idempotencyKey":"p1","title":"Release"}`, nil)
	check(t, w, 201, "")
	pkg := decodeInto[domain.WorkPackage](t, w.Body.String())
	if pkg.Version != 1 || pkg.Status != domain.WPPlanned || !strings.Contains(w.Body.String(), `"summary":""`) {
		t.Fatalf("package: %s", w.Body)
	}
	// A replay answers the original outcome with the same status.
	if again := call(h, auth, "POST", pkgs, `{"idempotencyKey":"p1","title":"Release"}`, nil); again.Code != 201 || again.Body.String() != w.Body.String() {
		t.Fatalf("replay: %d %s", again.Code, again.Body)
	}
	check(t, call(h, auth, "POST", pkgs, `{"idempotencyKey":"p1","title":"Other"}`, nil), 409, "conflict")

	body := `{"idempotencyKey":"i1","packageId":"` + pkg.ID + `","title":"First","workflowId":"release-check"}`
	w = call(h, auth, "POST", items, body, nil)
	check(t, w, 201, "")
	first := decodeInto[domain.WorkItem](t, w.Body.String())
	if first.Key != "P1-1" || first.WorkflowID != "release-check" || first.Owner.Kind != domain.OwnerHuman || first.Version != 1 {
		t.Fatalf("item: %s", w.Body)
	}
	w = call(h, auth, "POST", items, `{"idempotencyKey":"i2","packageId":"`+pkg.ID+`","title":"Second","dependsOn":["`+first.ID+`"]}`, nil)
	check(t, w, 201, "")
	second := decodeInto[domain.WorkItem](t, w.Body.String())

	one := items + "/" + first.ID
	w = call(h, auth, "PATCH", one, `{"idempotencyKey":"u1","expectedVersion":1,"status":"in_progress"}`, nil)
	check(t, w, 200, "")
	w = call(h, auth, "PATCH", one, `{"idempotencyKey":"u2","expectedVersion":2,"status":"done"}`, nil)
	check(t, w, 200, "")
	check(t, call(h, auth, "PATCH", items+"/"+second.ID, `{"idempotencyKey":"u3","expectedVersion":1,"status":"in_progress"}`, nil), 200, "")
	check(t, call(h, auth, "PATCH", one, `{"idempotencyKey":"u4","expectedVersion":3,"status":"in_progress"}`, nil), 400, "invalid_request")
	w = call(h, auth, "PATCH", one, `{"idempotencyKey":"u5","expectedVersion":3,"status":"in_progress","reopenReason":" Fix missed case "}`, nil)
	check(t, w, 200, "")
	if got := decodeInto[domain.WorkItem](t, w.Body.String()); got.Version != 4 || got.Status != domain.WIInProgress {
		t.Fatalf("reopened: %s", w.Body)
	}

	w = call(h, auth, "GET", items+"?packageId="+pkg.ID, "", nil)
	check(t, w, 200, "")
	// Lists are ordered by id; two ULIDs made in one millisecond may sort either way.
	list := decodeInto[[]domain.WorkItem](t, w.Body.String())
	if len(list) != 2 || list[0].ID > list[1].ID {
		t.Fatalf("list: %s", w.Body)
	}
	for _, it := range list {
		if it.ID == second.ID && (len(it.DependsOn) != 1 || it.DependsOn[0] != first.ID) {
			t.Fatalf("second item: %+v", it)
		}
	}
	check(t, call(h, auth, "GET", workPath(projectA, "/work-packages/"+pkg.ID), "", nil), 200, "")
	w = call(h, auth, "PATCH", workPath(projectA, "/work-packages/"+pkg.ID), `{"idempotencyKey":"pu","expectedVersion":1,"status":"active","summary":"Ship it."}`, nil)
	check(t, w, 200, "")
	if got := decodeInto[domain.WorkPackage](t, w.Body.String()); got.Version != 2 || got.Summary != "Ship it." {
		t.Fatalf("package update: %s", w.Body)
	}
	if n := workEvents(t, journal, projectA); n != 8 {
		t.Fatalf("%d Events for 8 committed commands", n)
	}
}

func TestWorkHandlerRefusals(t *testing.T) {
	auth, h, journal := workSetup(t)
	pkgs, items := workPath(projectA, "/work-packages"), workPath(projectA, "/work-items")
	w := call(h, auth, "POST", pkgs, `{"idempotencyKey":"p1","title":"Release"}`, nil)
	check(t, w, 201, "")
	pkg := decodeInto[domain.WorkPackage](t, w.Body.String())
	w = call(h, auth, "POST", items, `{"idempotencyKey":"i1","packageId":"`+pkg.ID+`","title":"First"}`, nil)
	check(t, w, 201, "")
	item := decodeInto[domain.WorkItem](t, w.Body.String())
	one := items + "/" + item.ID
	before := workEvents(t, journal, projectA)
	for name, c := range map[string]struct {
		method, target, body string
		status               int
		code                 string
	}{
		"no key":                {"POST", pkgs, `{"title":"X"}`, 400, "invalid_request"},
		"long key":              {"POST", pkgs, `{"idempotencyKey":"` + strings.Repeat("k", 129) + `","title":"X"}`, 400, "invalid_request"},
		"deliveryLoop":          {"PATCH", workPath(projectA, "/work-packages/"+pkg.ID), `{"idempotencyKey":"d","expectedVersion":1,"deliveryLoop":{"enabled":true}}`, 400, "invalid_request"},
		"null field":            {"PATCH", one, `{"idempotencyKey":"n","expectedVersion":1,"title":null}`, 400, "invalid_request"},
		"no expected version":   {"PATCH", one, `{"idempotencyKey":"v","title":"Y"}`, 400, "invalid_request"},
		"metadata only":         {"PATCH", one, `{"idempotencyKey":"m","expectedVersion":1}`, 400, "invalid_request"},
		"stale version":         {"PATCH", one, `{"idempotencyKey":"s","expectedVersion":2,"title":"Y"}`, 409, "conflict"},
		"bad transition":        {"PATCH", one, `{"idempotencyKey":"t","expectedVersion":1,"status":"done"}`, 409, "conflict"},
		"unknown status":        {"PATCH", one, `{"idempotencyKey":"st","expectedVersion":1,"status":"queued"}`, 400, "invalid_request"},
		"agent owner":           {"PATCH", one, `{"idempotencyKey":"o","expectedVersion":1,"owner":{"kind":"agent"}}`, 400, "invalid_request"},
		"unknown Workflow":      {"POST", items, `{"idempotencyKey":"w","packageId":"` + pkg.ID + `","title":"X","workflowId":"missing"}`, 400, "invalid_request"},
		"self dependency":       {"PATCH", one, `{"idempotencyKey":"self","expectedVersion":1,"dependsOn":["` + item.ID + `"]}`, 400, "invalid_request"},
		"unknown item":          {"PATCH", items + "/01K99999999999999999999999", `{"idempotencyKey":"u","expectedVersion":1,"title":"Y"}`, 404, "not_found"},
		"unknown package":       {"POST", items, `{"idempotencyKey":"up","packageId":"01K99999999999999999999999","title":"X"}`, 404, "not_found"},
		"foreign Project":       {"GET", workPath(projectB, "/work-items/"+item.ID), "", 404, "not_found"},
		"foreign package write": {"POST", workPath(projectB, "/work-items"), `{"idempotencyKey":"i1","packageId":"` + pkg.ID + `","title":"First"}`, 404, "not_found"},
		"unknown query":         {"GET", items + "?status=todo", "", 400, "invalid_request"},
		"empty package filter":  {"GET", items + "?packageId=", "", 400, "invalid_request"},
		"two package filters":   {"GET", items + "?packageId=a&packageId=b", "", 400, "invalid_request"},
		"query on a write":      {"POST", pkgs + "?x=1", `{"idempotencyKey":"q","title":"X"}`, 400, "invalid_request"},
		"text body":             {"POST", pkgs, `title=X`, 400, "invalid_request"},
	} {
		t.Run(name, func(t *testing.T) {
			check(t, call(h, auth, c.method, c.target, c.body, nil), c.status, c.code)
		})
	}
	if n := workEvents(t, journal, projectA); n != before {
		t.Fatalf("refusals wrote %d Events", n-before)
	}
	// A browser mutation needs the CSRF token; without it nothing is written.
	cookie, csrf := launch(t, auth, h)
	if w := call(h, nil, "POST", pkgs, `{"idempotencyKey":"b1","title":"Browser"}`, map[string]string{"Cookie": cookie, "Origin": "http://localhost:7777"}); w.Code != 403 {
		t.Fatalf("browser without CSRF: %d", w.Code)
	}
	if n := workEvents(t, journal, projectA); n != before {
		t.Fatal("a refused browser write was recorded")
	}
	check(t, call(h, nil, "POST", pkgs, `{"idempotencyKey":"b1","title":"Browser"}`, map[string]string{"Cookie": cookie, "Origin": "http://localhost:7777", "X-Amaru-CSRF": csrf}), 201, "")
	check(t, call(h, nil, "GET", pkgs, "", nil), 401, "unauthorized")
}
