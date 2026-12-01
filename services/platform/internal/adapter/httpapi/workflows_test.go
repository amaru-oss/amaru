package httpapi

import (
	"context"
	"encoding/json"
	"errors"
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

func workflowSetup(t *testing.T) (*localauth.Auth, http.Handler, *fakes.WorkflowFiles, *fakes.ExecutionStore) {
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
	defs, err := coordinator.NewWorkflowDefinitions(fakes.NewWorkflowStore(journal), files, projects, func() time.Time { return approvalNow }, func(domain.ProjectKey, string) {})
	if err != nil {
		t.Fatal(err)
	}
	access, err := coordinator.NewProjectAccess(coordinator.New(journal, func() time.Time { return approvalNow }), projects, auth.Principal)
	if err != nil {
		t.Fatal(err)
	}
	h, err := WorkflowsHandler(auth, access, defs)
	if err != nil {
		t.Fatal(err)
	}
	return auth, h, files, journal
}

func workflowsPath(key domain.ProjectKey) string {
	return "/v1/projects/" + url.PathEscape(string(key)) + "/workflows"
}

const approvalStep = `[{"id":"ship","name":"Ship","type":"approval","prompt":"Ship it?"}]`

func TestWorkflowsHandlerLifecycle(t *testing.T) {
	auth, h, _, journal := workflowSetup(t)
	base := workflowsPath(projectA)
	w := call(h, auth, "GET", base, "", nil)
	check(t, w, 200, "")
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("empty: %s", w.Body)
	}
	check(t, call(h, auth, "POST", base, `{"name":"Release Check"}`, nil), 400, "invalid_request")
	w = call(h, auth, "POST", base, `{"name":"Release Check","status":"draft"}`, nil)
	check(t, w, 201, "")
	for _, field := range []string{`"id":"release-check"`, `"type":"pipeline"`, `"description":""`, `"steps":[]`, `"variables":[]`, `"revision":1`, `"hash":"`, `"createdAt":"`} {
		if !strings.Contains(w.Body.String(), field) {
			t.Fatalf("missing %s in %s", field, w.Body)
		}
	}
	check(t, call(h, auth, "POST", base, `{"id":"release-check","name":"Again","status":"draft"}`, nil), 409, "conflict")
	one := base + "/release-check"
	check(t, call(h, auth, "PATCH", one, `{"status":"active","steps":`+approvalStep+`,"expectedRevision":2}`, nil), 409, "conflict")
	w = call(h, auth, "PATCH", one, `{"status":"active","steps":`+approvalStep+`,"layout":{"nodes":{"ship":{"x":1,"y":2}}},"expectedRevision":1}`, nil)
	check(t, w, 200, "")
	var got wireWorkflow
	if json.Unmarshal(w.Body.Bytes(), &got) != nil || got.Revision != 2 || got.Status != domain.WorkflowActive || got.Layout.Nodes["ship"].Y != 2 {
		t.Fatalf("patched: %s", w.Body)
	}
	w = call(h, auth, "GET", one+"/source", "", nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/yaml" || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Body.String(), "id: release-check") {
		t.Fatalf("source: %d %q %s", w.Code, w.Header().Get("Content-Type"), w.Body)
	}
	check(t, call(h, auth, "DELETE", one+"?expectedRevision=1", "", nil), 409, "conflict")
	if w := call(h, auth, "DELETE", one+"?expectedRevision=2", "", nil); w.Code != 204 {
		t.Fatalf("delete: %d %s", w.Code, w.Body)
	}
	check(t, call(h, auth, "GET", one, "", nil), 404, "not_found")
	check(t, call(h, auth, "GET", one+"/source", "", nil), 404, "not_found")
	check(t, call(h, auth, "GET", workflowsPath(projectB)+"/release-check", "", nil), 404, "not_found")
	page, err := journal.ReadEvents(context.Background(), domain.EventQuery{ProjectID: string(projectA), Limit: 10}, time.Now(), domain.CompactReplayWindow)
	if err != nil || page.Cursor != 3 {
		t.Fatalf("create, update and delete Events: %+v %v", page, err)
	}
}

func TestWorkflowsHandlerRefusesMalformedRequests(t *testing.T) {
	auth, h, files, _ := workflowSetup(t)
	base := workflowsPath(projectA)
	check(t, call(h, auth, "POST", base, `{"name":"Flow","status":"draft"}`, nil), 201, "")
	for name, body := range map[string]string{
		"unknown field": `{"name":"N","status":"draft","owner":"x"}`,
		"tool label":    `{"name":"N","steps":[{"id":"ship","name":"Ship","type":"approval","prompt":"p","tool":"Slack"}]}`,
		"trigger step":  `{"name":"N","steps":[{"id":"go","name":"Go","type":"trigger"}]}`,
		"legacy id":     `{"id":"WF-001","name":"N","status":"draft"}`,
		"null":          `{"name":"N","status":null}`,
		"trailing":      `{"name":"N","status":"draft"} {}`,
		"bad layout":    `{"name":"N","status":"draft","layout":{"nodes":{"ghost":{"x":1,"y":1}}}}`,
		"bad type":      `{"name":"N","status":"draft","type":"batch"}`,
	} {
		t.Run(name, func(t *testing.T) { check(t, call(h, auth, "POST", base, body, nil), 400, "invalid_request") })
	}
	one := base + "/flow"
	for _, body := range []string{`{"name":"x"}`, `{"expectedRevision":1}`, `{"id":"other","expectedRevision":1}`, `{"name":null,"expectedRevision":1}`} {
		check(t, call(h, auth, "PATCH", one, body, nil), 400, "invalid_request")
	}
	for _, q := range []string{"", "?expectedRevision=0", "?expectedRevision=x"} {
		check(t, call(h, auth, "DELETE", one+q, "", nil), 400, "invalid_request")
	}
	if got, _ := files.ReadWorkflows(context.Background(), "/work/a"); len(got) != 1 || got[0].Workflow.Name != "Flow" {
		t.Fatalf("refused requests changed files: %+v", got)
	}
	// A browser mutation without CSRF is refused before anything is written.
	cookie, _ := launch(t, auth, h)
	if w := call(h, nil, "POST", base, `{"name":"Other","status":"draft"}`, map[string]string{"Cookie": cookie, "Origin": "http://localhost:7777"}); w.Code != 403 {
		t.Fatalf("browser without CSRF: %d", w.Code)
	}
	if got, _ := files.ReadWorkflows(context.Background(), "/work/a"); len(got) != 1 {
		t.Fatal("a refused browser request wrote a file")
	}
}

func TestWorkflowsHandlerUnavailableClone(t *testing.T) {
	auth, h, files, _ := workflowSetup(t)
	files.Fail["/work/a"] = errors.New("permission denied")
	check(t, call(h, auth, "GET", workflowsPath(projectA), "", nil), 409, "conflict")
	check(t, call(h, auth, "GET", workflowsPath(projectB), "", nil), 200, "")
}
