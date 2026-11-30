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

type agentRig struct {
	auth    *localauth.Auth
	h       http.Handler
	files   *fakes.AgentFiles
	journal *fakes.ExecutionStore
}

func agentSetup(t *testing.T) agentRig {
	t.Helper()
	auth, err := localauth.New(&tcpLoopback)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(auth.Close)
	journal := fakes.NewExecutionStore()
	projects := fakes.NewProjectStore()
	for key, root := range map[domain.ProjectKey]string{projectA: "/work/a", projectB: "/work/b"} {
		if _, _, err := projects.RegisterClone(context.Background(), domain.Project{Key: key, Name: root, CreatedAt: approvalNow}, domain.ProjectClone{ProjectKey: key, Root: root}); err != nil {
			t.Fatal(err)
		}
	}
	files := fakes.NewAgentFiles()
	defs, err := coordinator.NewAgentDefinitions(fakes.NewAgentStore(journal), files, projects, func() time.Time { return approvalNow }, func(domain.ProjectKey, string) {})
	if err != nil {
		t.Fatal(err)
	}
	access, err := coordinator.NewProjectAccess(coordinator.New(journal, func() time.Time { return approvalNow }), projects, auth.Principal)
	if err != nil {
		t.Fatal(err)
	}
	h, err := AgentsHandler(auth, access, defs)
	if err != nil {
		t.Fatal(err)
	}
	return agentRig{auth, h, files, journal}
}

func agentsPath(key domain.ProjectKey) string {
	return "/v1/projects/" + url.PathEscape(string(key)) + "/agents"
}

func decodeAgent(t *testing.T, body string) wireAgent {
	t.Helper()
	var a wireAgent
	if err := json.Unmarshal([]byte(body), &a); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestAgentsHandlerLifecycle(t *testing.T) {
	r := agentSetup(t)
	base := agentsPath(projectA)
	w := call(r.h, r.auth, "GET", base, "", nil)
	check(t, w, 200, "")
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("empty catalog: %s", w.Body)
	}
	w = call(r.h, r.auth, "POST", base, `{"name":"Code Reviewer","instructions":"Review.","requestedCapabilities":["code.review"]}`, nil)
	check(t, w, 201, "")
	created := decodeAgent(t, w.Body.String())
	if created.ID != "code-reviewer" || created.Revision != 1 || len(created.Hash) != 64 || created.Status != domain.AgentActive || !created.CreatedAt.Equal(approvalNow) {
		t.Fatalf("created: %+v", created)
	}
	for _, field := range []string{`"revision":1`, `"hash":"`, `"providerPreference":[]`, `"createdAt":"`} {
		if !strings.Contains(w.Body.String(), field) {
			t.Fatalf("missing %s in %s", field, w.Body)
		}
	}
	check(t, call(r.h, r.auth, "POST", base, `{"id":"code-reviewer","name":"Again","instructions":"x"}`, nil), 409, "conflict")
	one := base + "/code-reviewer"
	check(t, call(r.h, r.auth, "PATCH", one, `{"role":"Go","expectedRevision":2}`, nil), 409, "conflict")
	w = call(r.h, r.auth, "PATCH", one, `{"role":"Go","expectedRevision":1}`, nil)
	check(t, w, 200, "")
	if a := decodeAgent(t, w.Body.String()); a.Revision != 2 || a.Role != "Go" || a.Name != "Code Reviewer" {
		t.Fatalf("patched: %+v", a)
	}
	w = call(r.h, r.auth, "GET", one, "", nil)
	check(t, w, 200, "")
	if a := decodeAgent(t, w.Body.String()); a.Revision != 2 {
		t.Fatalf("get: %+v", a)
	}
	check(t, call(r.h, r.auth, "DELETE", one, "", nil), 400, "invalid_request")
	check(t, call(r.h, r.auth, "DELETE", one+"?expectedRevision=1", "", nil), 409, "conflict")
	w = call(r.h, r.auth, "DELETE", one+"?expectedRevision=2", "", nil)
	if w.Code != 204 || w.Body.Len() != 0 {
		t.Fatalf("delete: %d %s", w.Code, w.Body)
	}
	check(t, call(r.h, r.auth, "GET", one, "", nil), 404, "not_found")
	check(t, call(r.h, r.auth, "PATCH", one, `{"role":"x","expectedRevision":3}`, nil), 409, "conflict")
	// The other Project never saw any of it.
	w = call(r.h, r.auth, "GET", agentsPath(projectB), "", nil)
	check(t, w, 200, "")
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("isolation: %s", w.Body)
	}
	check(t, call(r.h, r.auth, "GET", agentsPath(projectB)+"/code-reviewer", "", nil), 404, "not_found")
	check(t, call(r.h, r.auth, "GET", agentsPath("ssh://github.com/acme/unknown#0123456789abcdef0123456789abcdef01234567"), "", nil), 404, "not_found")
}

func TestAgentsHandlerRefusesMalformedRequests(t *testing.T) {
	r := agentSetup(t)
	base := agentsPath(projectA)
	check(t, call(r.h, r.auth, "POST", base, `{"name":"Reviewer","instructions":"x"}`, nil), 201, "")
	before := len(r.files.Snapshot("/work/a"))
	for name, body := range map[string]string{
		"unknown field":   `{"name":"N","instructions":"x","workspaceWrite":true}`,
		"timestamps":      `{"name":"N","instructions":"x","createdAt":"2026-01-01T00:00:00Z"}`,
		"null":            `{"name":"N","instructions":null}`,
		"trailing":        `{"name":"N","instructions":"x"} {}`,
		"array":           `[]`,
		"no instructions": `{"name":"N"}`,
		"bad id":          `{"id":"Bad_Id","name":"N","instructions":"x"}`,
		"commands only":   `{"name":"N","instructions":"x","worktreeCommands":["go test"]}`,
		"bad status":      `{"name":"N","instructions":"x","status":"retired"}`,
	} {
		t.Run(name, func(t *testing.T) { check(t, call(r.h, r.auth, "POST", base, body, nil), 400, "invalid_request") })
	}
	check(t, call(r.h, r.auth, "POST", base, `{"name":"N","instructions":"x"}`, map[string]string{"Content-Type": "text/plain"}), 400, "invalid_request")
	one := base + "/reviewer"
	for _, body := range []string{
		`{"role":"x"}`, `{"expectedRevision":1}`, `{"role":"x","expectedRevision":0}`, `{"role":null,"expectedRevision":1}`,
		`{"id":"other","expectedRevision":1}`, `{"role":"x","expectedRevision":"1"}`,
	} {
		check(t, call(r.h, r.auth, "PATCH", one, body, nil), 400, "invalid_request")
	}
	for _, q := range []string{"?expectedRevision=0", "?expectedRevision=x", "?expectedRevision=1&expectedRevision=1"} {
		check(t, call(r.h, r.auth, "DELETE", one+q, "", nil), 400, "invalid_request")
	}
	if after := len(r.files.Snapshot("/work/a")); after != before {
		t.Fatalf("refused requests changed files: %d to %d", before, after)
	}
	page, err := r.journal.ReadEvents(context.Background(), domain.EventQuery{ProjectID: string(projectA), Limit: 10}, time.Now(), domain.CompactReplayWindow)
	if err != nil || page.Cursor != 1 {
		t.Fatalf("refused requests emitted Events: %+v %v", page, err)
	}
}

// A browser mutation needs the session cookie, an allowed Origin and the CSRF token; a refused
// one creates nothing.
func TestAgentsHandlerBrowserGuard(t *testing.T) {
	r := agentSetup(t)
	cookie, csrf := launch(t, r.auth, r.h)
	body := `{"name":"Reviewer","instructions":"x"}`
	for name, headers := range map[string]map[string]string{
		"no CSRF":      {"Cookie": cookie, "Origin": "http://localhost:7777"},
		"wrong CSRF":   {"Cookie": cookie, "Origin": "http://localhost:7777", "X-Amaru-CSRF": "wrong"},
		"foreign site": {"Cookie": cookie, "Origin": "http://evil.example", "X-Amaru-CSRF": csrf},
	} {
		if w := call(r.h, nil, "POST", agentsPath(projectA), body, headers); w.Code != 403 {
			t.Fatalf("%s: %d", name, w.Code)
		}
	}
	if len(r.files.Snapshot("/work/a")) != 0 {
		t.Fatal("a refused browser request wrote a file")
	}
	check(t, call(r.h, nil, "POST", agentsPath(projectA), body, map[string]string{"Cookie": cookie, "Origin": "http://localhost:7777", "X-Amaru-CSRF": csrf}), 201, "")
}
