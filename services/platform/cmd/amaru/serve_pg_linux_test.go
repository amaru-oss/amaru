//go:build pg && linux

package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/coder/websocket"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/rluders/amaru/services/platform/internal/adapter/discovery"
)

// serveDatabase creates a disposable database on AMARU_TEST_PG and returns its URL.
func serveDatabase(t *testing.T) (string, string) {
	t.Helper()
	dsn := os.Getenv("AMARU_TEST_PG")
	if dsn == "" {
		t.Skip("AMARU_TEST_PG is not set")
	}
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid disposable PostgreSQL configuration")
	}
	admin := sql.OpenDB(stdlib.GetConnector(*config))
	t.Cleanup(func() { admin.Close() })
	name := fmt.Sprintf("amaru_serve_%d", os.Getpid())
	identifier := pgx.Identifier{name}.Sanitize()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, _ = admin.ExecContext(ctx, "DROP DATABASE IF EXISTS "+identifier+" WITH (FORCE)")
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+identifier); err != nil {
		t.Fatal("create disposable database:", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, _ = admin.ExecContext(ctx, "DROP DATABASE IF EXISTS "+identifier+" WITH (FORCE)")
	})
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme == "" {
		t.Skip("AMARU_TEST_PG must be a URL for this test")
	}
	u.Path = "/" + name
	password, _ := u.User.Password()
	return u.String(), password
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// startServe runs `amaru serve` in a child process (this test binary) and waits for live discovery.
func startServe(t *testing.T, state, database string) (*exec.Cmd, *lockedBuffer, discovery.Info) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestServeChild$")
	stderr := &lockedBuffer{}
	cmd.Stdout, cmd.Stderr = io.Discard, stderr
	cmd.Env = []string{"AMARU_SERVE_CHILD=1", "XDG_STATE_HOME=" + state, "HOME=" + state, "PATH=" + os.Getenv("PATH"), databaseSetting + "=" + database}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	dir := filepath.Join(state, "amaru")
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if info, err := discovery.Read(dir); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			live := discovery.Live(ctx, info)
			cancel()
			if live {
				return cmd, stderr, info
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("serve did not publish live discovery; stderr: %s", stderr.String())
	return nil, nil, discovery.Info{}
}

// stopServe signals the child and requires a clean exit and removed publication.
func stopServe(t *testing.T, cmd *exec.Cmd, state string, sig syscall.Signal) {
	t.Helper()
	if err := cmd.Process.Signal(sig); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("%v: serve did not exit 0: %v", sig, err)
		}
	case <-time.After(35 * time.Second):
		t.Fatalf("%v: serve exceeded its shutdown budget", sig)
	}
	if _, err := discovery.Read(filepath.Join(state, "amaru")); err == nil {
		t.Fatalf("%v: discovery outlived the process", sig)
	}
}

func TestServeChild(t *testing.T) {
	if os.Getenv("AMARU_SERVE_CHILD") != "1" {
		t.Skip("child process only")
	}
	os.Exit(serve(os.Getenv, os.Stderr))
}

func serveCall(t *testing.T, info discovery.Info, method, path, body string, configure func(*http.Request)) (int, string, *http.Response) {
	t.Helper()
	req, err := http.NewRequest(method, info.Endpoint+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if configure != nil {
		configure(req)
	}
	client := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(out), resp
}

func serveGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

// TestServeRunsTheCompactPlatform starts the real `amaru serve` process against PostgreSQL and
// exercises it only through discovery and the public HTTP API: health, native and browser
// authentication with Host, Origin and CSRF rejection that mutates nothing, a real Git attach
// through the production inspector, SIGTERM shutdown, restart on the same database, and SIGINT.
func TestServeRunsTheCompactPlatform(t *testing.T) {
	database, password := serveDatabase(t)
	root := t.TempDir()
	serveGit(t, root, "init", "-q", "-b", "main")
	serveGit(t, root, "commit", "-q", "--allow-empty", "-m", "serve fixture")
	serveGit(t, root, "remote", "add", "origin", "https://github.com/acme/serve-fixture.git")
	state := t.TempDir()

	cmd, stderr, info := startServe(t, state, database)
	native := func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+info.AdministratorSecret) }
	if code, body, _ := serveCall(t, info, "GET", "/v1/health", "", nil); code != 200 || !strings.Contains(body, `"status":"ok"`) {
		t.Fatalf("health: %d %s", code, body)
	}
	if code, _, _ := serveCall(t, info, "GET", "/v1/projects", "", nil); code != 401 {
		t.Fatalf("unauthenticated list: %d", code)
	}
	if code, _, _ := serveCall(t, info, "GET", "/v1/projects", "", func(r *http.Request) { native(r); r.Host = "hostile.invalid" }); code != 403 {
		t.Fatalf("hostile Host: %d", code)
	}
	if code, body, _ := serveCall(t, info, "GET", "/v1/projects", "", native); code != 200 || strings.TrimSpace(body) != "[]" {
		t.Fatalf("empty list: %d %s", code, body)
	}

	// The `amaru open` code path issues the browser launch URL from live discovery.
	launch, err := requestLaunchURL(t.Context(), info)
	if err != nil {
		t.Fatal("launch URL:", err)
	}
	code, _, resp := serveCall(t, info, "GET", strings.TrimPrefix(launch, info.Endpoint), "", nil)
	cookies := resp.Cookies()
	if code != 303 || len(cookies) != 1 {
		t.Fatalf("launch exchange: %d cookies %d", code, len(cookies))
	}
	browser := func(r *http.Request) { r.AddCookie(cookies[0]) }
	code, body, _ := serveCall(t, info, "GET", "/v1/auth/session", "", browser)
	var session struct {
		CSRF string `json:"csrfToken"`
	}
	if code != 200 || json.Unmarshal([]byte(body), &session) != nil || session.CSRF == "" {
		t.Fatalf("session: %d", code)
	}
	attach, _ := json.Marshal(map[string]string{"root": root})
	for name, configure := range map[string]func(*http.Request){
		"missing CSRF": func(r *http.Request) { browser(r); r.Header.Set("Origin", info.Endpoint) },
		"invalid CSRF": func(r *http.Request) {
			browser(r)
			r.Header.Set("Origin", info.Endpoint)
			r.Header.Set("X-Amaru-CSRF", "invalid-csrf-fixture")
		},
		"hostile Origin": func(r *http.Request) {
			browser(r)
			r.Header.Set("Origin", "http://hostile.invalid")
			r.Header.Set("X-Amaru-CSRF", session.CSRF)
		},
	} {
		code, _, _ := serveCall(t, info, "POST", "/v1/projects", string(attach), func(r *http.Request) {
			r.Header.Set("Content-Type", "application/json")
			configure(r)
		})
		if code != 403 {
			t.Fatalf("%s admitted: %d", name, code)
		}
	}
	if code, body, _ := serveCall(t, info, "GET", "/v1/projects", "", native); code != 200 || strings.TrimSpace(body) != "[]" {
		t.Fatalf("rejected mutations changed state: %d %s", code, body)
	}
	code, body, _ = serveCall(t, info, "POST", "/v1/projects", string(attach), func(r *http.Request) {
		browser(r)
		r.Header.Set("Origin", info.Endpoint)
		r.Header.Set("X-Amaru-CSRF", session.CSRF)
		r.Header.Set("Content-Type", "application/json")
	})
	var project struct{ ID string }
	if code != 200 || json.Unmarshal([]byte(body), &project) != nil || project.ID == "" {
		t.Fatalf("browser attach: %d %s", code, body)
	}
	// The launch code is single use (#92).
	if code, _, resp := serveCall(t, info, "GET", strings.TrimPrefix(launch, info.Endpoint), "", nil); code == 303 || len(resp.Cookies()) != 0 {
		t.Fatalf("replayed launch code: %d", code)
	}
	// The browser session opens the Project event stream only from an allowed Origin, and logout
	// closes the open socket with policy violation (ADR-0034, ADR-0075).
	events := strings.Replace(info.Endpoint, "http://", "ws://", 1) + "/v1/projects/" + url.PathEscape(project.ID) + "/events"
	dial := func(origin string) (*websocket.Conn, *http.Response, error) {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		header := http.Header{"Cookie": {cookies[0].String()}}
		if origin != "" {
			header.Set("Origin", origin)
		}
		return websocket.Dial(ctx, events, &websocket.DialOptions{HTTPHeader: header})
	}
	for name, origin := range map[string]string{"foreign Origin": "http://hostile.invalid", "no Origin": ""} {
		if conn, resp, err := dial(origin); err == nil || resp == nil || resp.StatusCode != 403 {
			if conn != nil {
				_ = conn.CloseNow()
			}
			t.Fatalf("%s upgraded: %v", name, err)
		}
	}
	socket, _, err := dial(info.Endpoint)
	if err != nil {
		t.Fatal("cookie event stream:", err)
	}
	defer socket.CloseNow()
	readCtx, stopRead := context.WithTimeout(t.Context(), 10*time.Second)
	defer stopRead()
	if _, hello, err := socket.Read(readCtx); err != nil || !strings.Contains(string(hello), `"type":"hello"`) {
		t.Fatalf("hello: %s %v", hello, err)
	}
	if code, _, _ := serveCall(t, info, "DELETE", "/v1/auth/session", "", func(r *http.Request) {
		browser(r)
		r.Header.Set("Origin", info.Endpoint)
		r.Header.Set("X-Amaru-CSRF", session.CSRF)
	}); code != 204 {
		t.Fatalf("logout: %d", code)
	}
	if _, _, err := socket.Read(readCtx); websocket.CloseStatus(err) != websocket.StatusPolicyViolation {
		t.Fatalf("socket after logout: %v", err)
	}
	// The Instance also listens on ::1 at the published port, with the same Host guard (ADR-0034).
	if probe, err := net.Listen("tcp6", "[::1]:0"); err == nil {
		_ = probe.Close()
		endpoint, _ := url.Parse(info.Endpoint)
		v6 := discovery.Info{Endpoint: "http://" + net.JoinHostPort("::1", endpoint.Port())}
		if code, _, _ := serveCall(t, v6, "GET", "/v1/projects", "", native); code != 200 {
			t.Fatalf("::1 listener: %d", code)
		}
	}
	stopServe(t, cmd, state, syscall.SIGTERM)
	first := stderr.String()

	// A fresh process on the same database rotates credentials and keeps durable state.
	cmd, stderr, restarted := startServe(t, state, database)
	if restarted.AdministratorSecret == info.AdministratorSecret {
		t.Fatal("restart reused the administrator secret")
	}
	code, body, _ = serveCall(t, restarted, "GET", "/v1/projects", "", func(r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+restarted.AdministratorSecret)
	})
	if code != 200 || !strings.Contains(body, project.ID) {
		t.Fatalf("Project lost across restart: %d %s", code, body)
	}
	if code, _, _ := serveCall(t, restarted, "GET", "/v1/projects", "", native); code != 401 {
		t.Fatalf("previous secret admitted after restart: %d", code)
	}
	stopServe(t, cmd, state, syscall.SIGINT)

	for _, out := range []string{first, stderr.String()} {
		for _, secret := range []string{password, info.AdministratorSecret, restarted.AdministratorSecret, session.CSRF, cookies[0].Value} {
			if secret != "" && strings.Contains(out, secret) {
				t.Fatal("serve stderr contains a secret")
			}
		}
		if strings.Contains(out, "stopped after a failure") {
			t.Fatalf("clean shutdown reported failure: %s", out)
		}
	}
}

// repositoryRoot is the monorepo root, four levels above this package.
func repositoryRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// runFixture runs one fixture command and fails with its output, which carries no secret: inputs come only
// through the environment.
func runFixture(t *testing.T, dir string, env []string, name string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir, cmd.Env = dir, append(os.Environ(), env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
}

// TestServeAnswersTheSDKWithinTheContract drives the real `amaru serve` process with the generated
// TypeScript SDK, before and after a restart on the same database, and validates every captured
// response body against the schema OpenAPI declares for its operation and status (#18 acceptance:
// contract tests against the running server). Needs Node and the SDK dependencies, which
// `make platform-test-pg` installs.
func TestServeAnswersTheSDKWithinTheContract(t *testing.T) {
	database, password := serveDatabase(t)
	var roots []string
	for i := range 2 {
		root := t.TempDir()
		serveGit(t, root, "init", "-q", "-b", "main")
		serveGit(t, root, "commit", "-q", "--allow-empty", "-m", "contract fixture")
		serveGit(t, root, "remote", "add", "origin", fmt.Sprintf("https://github.com/acme/serve-contract-%d.git", i))
		roots = append(roots, root)
	}
	state, scratch := t.TempDir(), t.TempDir()
	captures := filepath.Join(scratch, "captures.jsonl")
	repo := repositoryRoot(t)
	var outputs, secrets []string
	secretFixture := "amaru-secret-fixture-" + rand.Text()
	for i, phase := range []string{"write", "read"} {
		cmd, stderr, info := startServe(t, state, database)
		runFixture(t, filepath.Join(repo, "packages", "sdk"), []string{
			"AMARU_SDK_ENDPOINT=" + info.Endpoint + "/v1", "AMARU_SDK_TOKEN=" + info.AdministratorSecret,
			"AMARU_SDK_PHASE=" + phase, "AMARU_SDK_CAPTURES=" + captures,
			"AMARU_SDK_SNAPSHOT=" + filepath.Join(scratch, "projects.json"),
			"AMARU_SDK_ROOT_A=" + roots[0], "AMARU_SDK_ROOT_B=" + roots[1], "AMARU_SDK_SECRET_FIXTURE=" + secretFixture,
		}, "node", "test/serve.fixture.ts")
		stopServe(t, cmd, state, []syscall.Signal{syscall.SIGTERM, syscall.SIGINT}[i])
		outputs, secrets = append(outputs, stderr.String()), append(secrets, info.AdministratorSecret)
	}
	if secrets[0] == secrets[1] {
		t.Fatal("restart reused the administrator secret")
	}
	runFixture(t, filepath.Join(repo, "packages", "contracts"), []string{"AMARU_CONTRACT_CAPTURES=" + captures},
		"go", "test", "-count=1", "-run", "^TestServedResponsesMatchTheContract$", "./")

	data, err := os.ReadFile(captures)
	if err != nil {
		t.Fatal(err)
	}
	// The stream frames went through the same contract check (ADR-0075).
	for _, frame := range []string{`"status":101,"frame":{"type":"hello"`, `"type":"agent.changed"`, `"type":"workflow.changed"`, `"type":"work.package.changed"`, `"type":"work.item.changed"`, `"regressedDependents":["`, `"frame":{"type":"resync_required"`} {
		if !bytes.Contains(data, []byte(frame)) {
			t.Fatalf("no captured stream frame %s", frame)
		}
	}
	// The write phase moved Project A's folder away for longer than one rescan interval: the
	// background rescan reported the failure with fixed fields and kept serving Project B (#191).
	if !strings.Contains(outputs[0], `"operation":"definitions","outcome":"error","cause":"rescan_failed"`) {
		t.Fatalf("no rescan failure diagnostic:\n%s", outputs[0])
	}
	for _, out := range outputs {
		for _, root := range roots {
			if strings.Contains(out, root) {
				t.Fatal("serve stderr names an attached folder")
			}
		}
	}
	// Each phase logged admitted streams with the fixed operation and nothing about their content.
	for _, out := range outputs {
		if !strings.Contains(out, `"operation":"events.stream","outcome":"ok","cause":"admitted"`) {
			t.Fatalf("no events.stream diagnostic:\n%s", out)
		}
	}
	// Every stderr line is one JSON operational record with the Instance and a correlation id;
	// HTTP records name a Project only when one was authorized, and only an attached one (OBS-001).
	var attached []struct {
		ID string `json:"id"`
	}
	if raw, err := os.ReadFile(filepath.Join(scratch, "projects.json")); err != nil || json.Unmarshal(raw, &attached) != nil || len(attached) != 2 {
		t.Fatalf("attached Projects: %v", err)
	}
	for phase, out := range outputs {
		instance, correlations, named := "", map[string]bool{}, map[string]bool{}
		for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
			var rec map[string]any
			if err := json.Unmarshal([]byte(line), &rec); err != nil {
				t.Fatalf("phase %d: stderr line is not JSON: %q", phase, line)
			}
			id, _ := rec["instanceId"].(string)
			correlation, _ := rec["correlationId"].(string)
			if id == "" || correlation == "" || (instance != "" && id != instance) {
				t.Fatalf("phase %d: record without one Instance and a correlation id: %v", phase, rec)
			}
			instance = id
			if rec["operation"] != "http.request" {
				continue
			}
			if correlations[correlation] {
				t.Fatalf("phase %d: two requests share correlation id %s", phase, correlation)
			}
			correlations[correlation] = true
			if p, ok := rec["projectId"].(string); ok {
				if p != attached[0].ID && p != attached[1].ID {
					t.Fatalf("phase %d: record names an unattached Project: %v", phase, rec)
				}
				named[p] = true
			}
		}
		if !named[attached[0].ID] || !named[attached[1].ID] || len(correlations) < 50 {
			t.Fatalf("phase %d: %d requests, Projects named %v", phase, len(correlations), named)
		}
	}
	for _, secret := range append(secrets, password, secretFixture) {
		if bytes.Contains(data, []byte(secret)) {
			t.Fatal("captured responses contain a secret")
		}
		for _, out := range outputs {
			if strings.Contains(out, secret) {
				t.Fatal("serve stderr contains a secret")
			}
		}
	}
}
