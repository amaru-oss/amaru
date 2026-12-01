package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/ports/fakes"
)

// streamEnv serves EventStreamHandler on a real loopback listener. Clients dial the Instance
// address the Auth was bound to (localhost:7777); the transport connects to the listener.
type streamEnv struct {
	*executionEnv
	stream http.Handler
	srv    *httptest.Server
	cancel context.CancelFunc
	agents *coordinator.AgentDefinitions
	diag   chan string
}

func streamSetup(t *testing.T, opts StreamOptions, journal ports.EventStream) *streamEnv {
	t.Helper()
	env := &streamEnv{executionEnv: executionSetup(t), diag: make(chan string, 256)}
	if journal == nil {
		journal = env.store
	}
	opts.Diagnose = func(outcome, cause string) {
		select {
		case env.diag <- outcome + "/" + cause:
		default:
		}
	}
	h, err := EventStreamHandler(env.auth, env.access, journal, domain.CompactReplayWindow, "test-version", opts)
	if err != nil {
		t.Fatal(err)
	}
	env.stream = h
	clones := fakes.NewProjectStore()
	if _, _, err := clones.RegisterClone(context.Background(), domain.Project{Key: projectA, Name: "a", CreatedAt: approvalNow}, domain.ProjectClone{ProjectKey: projectA, Root: "/work/a"}); err != nil {
		t.Fatal(err)
	}
	if env.agents, err = coordinator.NewAgentDefinitions(fakes.NewAgentStore(env.store), fakes.NewAgentFiles(), clones,
		func() time.Time { return approvalNow }, func(domain.ProjectKey, string) {}); err != nil {
		t.Fatal(err)
	}
	base, cancel := context.WithCancel(context.Background())
	env.cancel = cancel
	env.srv = httptest.NewUnstartedServer(h)
	env.srv.Config.BaseContext = func(net.Listener) context.Context { return base }
	env.srv.Start()
	t.Cleanup(func() {
		cancel()
		env.srv.Close()
	})
	return env
}

func (env *streamEnv) createAgent(t *testing.T, name string) {
	t.Helper()
	if _, err := env.agents.CreateAgent(context.Background(), projectA, domain.Agent{Name: name, Instructions: "Review."}); err != nil {
		t.Fatal(err)
	}
}

func streamTarget(key domain.ProjectKey, query string) string {
	return "/v1/projects/" + url.PathEscape(string(key)) + "/events" + query
}

// dial opens a stream with headers; a nil map means a native bearer client.
func (env *streamEnv) dial(t *testing.T, target string, headers map[string]string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	h := http.Header{}
	if headers == nil {
		h.Set("Authorization", "Bearer "+env.auth.AdministratorSecret())
	}
	for k, v := range headers {
		h.Set(k, v)
	}
	addr := env.srv.Listener.Addr().String()
	client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, addr)
	}}}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, resp, err := websocket.Dial(ctx, "ws://localhost:7777"+target, &websocket.DialOptions{HTTPClient: client, HTTPHeader: h})
	if c != nil {
		t.Cleanup(func() { _ = c.CloseNow() })
	}
	return c, resp, err
}

func (env *streamEnv) open(t *testing.T, target string, headers map[string]string) *websocket.Conn {
	t.Helper()
	c, _, err := env.dial(t, target, headers)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

type streamFrame struct {
	raw  string
	Type string `json:"type"`
	Seq  int64  `json:"seq"`
	// Hello and ResyncRequired.
	ProtocolVersion int    `json:"protocolVersion"`
	PlatformVersion string `json:"platformVersion"`
	LastSeq         int64  `json:"lastSeq"`
	Reason          string `json:"reason"`
	ResumeFrom      int64  `json:"resumeFrom"`
}

func readFrame(t *testing.T, c *websocket.Conn) streamFrame {
	t.Helper()
	f, err := tryFrame(c, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func tryFrame(c *websocket.Conn, wait time.Duration) (streamFrame, error) {
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	typ, b, err := c.Read(ctx)
	if err != nil {
		return streamFrame{}, err
	}
	if typ != websocket.MessageText {
		return streamFrame{}, fmt.Errorf("binary frame")
	}
	f := streamFrame{raw: string(b)}
	if err := json.Unmarshal(b, &f); err != nil {
		return streamFrame{}, err
	}
	return f, nil
}

// closed waits for the server's close and returns its status.
func closed(t *testing.T, c *websocket.Conn) websocket.StatusCode {
	t.Helper()
	for {
		f, err := tryFrame(c, 5*time.Second)
		if err != nil {
			return websocket.CloseStatus(err)
		}
		t.Fatalf("frame after the stream should have ended: %s", f.raw)
	}
}

func hello(t *testing.T, c *websocket.Conn, lastSeq int64) {
	t.Helper()
	f := readFrame(t, c)
	want := fmt.Sprintf(`{"type":"hello","protocolVersion":1,"platformVersion":"test-version","lastSeq":%d}`, lastSeq)
	if f.raw != want {
		t.Fatalf("hello: %s", f.raw)
	}
}

func (env *streamEnv) wantDiag(t *testing.T, record string) {
	t.Helper()
	deadline := time.After(10 * time.Second)
	for {
		select {
		case got := <-env.diag:
			if got == record {
				return
			}
		case <-deadline:
			t.Fatalf("no %s diagnostic", record)
		}
	}
}

func listedEvents(t *testing.T, env *streamEnv, key domain.ProjectKey, id string) []json.RawMessage {
	t.Helper()
	w := call(env.events, env.auth, "GET", executionEventsPath(key, id, ""), "", nil)
	check(t, w, 200, "")
	var list struct{ Events []json.RawMessage }
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	return list.Events
}

// The stream replays the journal after `since`, then follows it: Execution frames are the
// listExecutionEvents envelopes, left-out kinds skip their seq, and change rows arrive live
// with the Project as resource. A native and a browser client see the same frames.
func TestEventStreamReplaysThenFollowsTheJournal(t *testing.T) {
	env := streamSetup(t, StreamOptions{Poll: 10 * time.Millisecond}, nil)
	env.cancelA(t)
	listed := listedEvents(t, env, projectA, "exec-a")
	page, err := env.store.ReadEvents(context.Background(), domain.EventQuery{ProjectID: string(projectA), Limit: 1000}, approvalNow, domain.CompactReplayWindow)
	if err != nil {
		t.Fatal(err)
	}
	last := page.Last
	if len(listed) == 0 || int64(len(listed)) >= last {
		t.Fatalf("want left-out kinds in the journal: %d listed of %d", len(listed), last)
	}
	cookie, _ := launch(t, env.auth, env.h)
	browser := map[string]string{"Cookie": cookie, "Origin": "http://localhost:7777"}
	native := env.open(t, streamTarget(projectA, ""), nil)
	web := env.open(t, streamTarget(projectA, ""), browser)
	env.wantDiag(t, "ok/admitted")
	for _, c := range []*websocket.Conn{native, web} {
		hello(t, c, last)
		var seq int64
		for i, want := range listed {
			f := readFrame(t, c)
			if f.raw != string(want) || f.Seq <= seq {
				t.Fatalf("frame %d: %s, want %s", i, f.raw, want)
			}
			seq = f.Seq
		}
	}
	env.createAgent(t, "Reviewer")
	want := fmt.Sprintf(`"seq":%d,"type":"agent.changed",`, last+1)
	for _, c := range []*websocket.Conn{native, web} {
		f := readFrame(t, c)
		if !strings.Contains(f.raw, want) || strings.Contains(f.raw, "executionId") ||
			!strings.Contains(f.raw, `"projectId":"`+string(projectA)+`","resource":{"type":"project","id":"`+string(projectA)+`"},"data":{"ids":["reviewer"]}}`) {
			t.Fatalf("change frame: %s", f.raw)
		}
	}
	// A reconnect resumes after its cursor; the frame is the same, id included.
	resumed := env.open(t, streamTarget(projectA, fmt.Sprintf("?since=%d", last)), nil)
	hello(t, resumed, last+1)
	if f := readFrame(t, resumed); !strings.Contains(f.raw, want) {
		t.Fatalf("resumed: %s", f.raw)
	}
	// Project isolation: projectB's stream sees none of projectA's journal.
	other := env.open(t, streamTarget(projectB, ""), nil)
	f := readFrame(t, other)
	if f.Type != "hello" {
		t.Fatalf("projectB: %s", f.raw)
	}
	for {
		f, err := tryFrame(other, 200*time.Millisecond)
		if err != nil {
			break
		}
		if !strings.Contains(f.raw, `"projectId":"`+string(projectB)+`"`) {
			t.Fatalf("projectB received: %s", f.raw)
		}
	}
}

func TestEventStreamFiltersOneExecution(t *testing.T) {
	env := streamSetup(t, StreamOptions{Poll: 10 * time.Millisecond}, nil)
	env.cancelA(t)
	env.failB(t)
	env.createAgent(t, "Reviewer")
	listed := listedEvents(t, env, projectA, "exec-a")
	page, _ := env.store.ReadEvents(context.Background(), domain.EventQuery{ProjectID: string(projectA), Limit: 1000}, approvalNow, domain.CompactReplayWindow)
	c := env.open(t, streamTarget(projectA, "?executionId=exec-a"), nil)
	hello(t, c, page.Last)
	for _, want := range listed {
		if f := readFrame(t, c); f.raw != string(want) {
			t.Fatalf("filtered: %s", f.raw)
		}
	}
	env.createAgent(t, "Planner")
	if f, err := tryFrame(c, 200*time.Millisecond); err == nil {
		t.Fatalf("filtered stream delivered: %s", f.raw)
	}
}

func TestEventStreamResyncsAnUnservableCursor(t *testing.T) {
	env := streamSetup(t, StreamOptions{}, nil)
	env.createAgent(t, "Reviewer")
	c := env.open(t, streamTarget(projectA, "?since=9"), nil)
	hello(t, c, 1)
	if f := readFrame(t, c); f.raw != `{"type":"resync_required","reason":"cursor_ahead","resumeFrom":1}` {
		t.Fatalf("resync: %s", f.raw)
	}
	if status := closed(t, c); status != websocket.StatusNormalClosure {
		t.Fatalf("resync close: %v", status)
	}
	env.wantDiag(t, "ok/resync")
}

// Admission failures are ordinary contract errors and nothing is upgraded.
func TestEventStreamAdmission(t *testing.T) {
	env := streamSetup(t, StreamOptions{}, nil)
	upgrade := map[string]string{"Upgrade": "websocket", "Connection": "Upgrade", "Sec-WebSocket-Version": "13", "Sec-WebSocket-Key": "dGhlIHNhbXBsZSBub25jZQ=="}
	for target, want := range map[string][2]any{
		streamTarget(projectA, "?since=-1"):                       {400, "invalid_request"},
		streamTarget(projectA, "?since=x"):                        {400, "invalid_request"},
		streamTarget(projectA, "?since=1234567890123456789"):      {400, "invalid_request"},
		streamTarget(projectA, "?since=1&since=2"):                {400, "invalid_request"},
		streamTarget(projectA, "?executionId="):                   {400, "invalid_request"},
		streamTarget(projectA, "?after=1"):                        {400, "invalid_request"},
		streamTarget(projectA, "?token=x"):                        {400, "invalid_request"},
		streamTarget("missing", ""):                               {404, "not_found"},
		streamTarget(projectA, "?executionId=missing"):            {404, "not_found"},
		streamTarget(projectA, "?executionId=exec-b"):             {404, "not_found"},
		"/v1/projects/" + url.PathEscape(string(projectA)) + "/x": {404, ""},
	} {
		w := call(env.stream, env.auth, "GET", target, "", upgrade)
		if w.Code != want[0].(int) {
			t.Fatalf("%s: %d %s", target, w.Code, w.Body)
		}
		if want[1] != "" {
			check(t, w, want[0].(int), want[1].(string))
		}
	}
	// Without the upgrade the route is not a stream.
	check(t, call(env.stream, env.auth, "GET", streamTarget(projectA, ""), "", nil), 400, "invalid_request")
	check(t, call(env.stream, nil, "GET", streamTarget(projectA, ""), "", upgrade), 401, "unauthorized")
	cookie, _ := launch(t, env.auth, env.h)
	// A foreign Origin is refused by the compact guard, before the library sees it.
	if _, resp, err := env.dial(t, streamTarget(projectA, ""), map[string]string{"Cookie": cookie, "Origin": "http://evil.example"}); err == nil || resp == nil || resp.StatusCode != 403 {
		t.Fatalf("foreign Origin: %v %v", err, resp)
	}
	// An Origin the guard allows but that names another host than the request is refused by
	// the library's same-host check.
	if _, resp, err := env.dial(t, streamTarget(projectA, ""), map[string]string{"Cookie": cookie, "Origin": "http://127.0.0.1:7777"}); err == nil || resp == nil || resp.StatusCode != 403 {
		t.Fatalf("alias Origin: %v %v", err, resp)
	}
	// A browser upgrade without an Origin is refused.
	if _, resp, err := env.dial(t, streamTarget(projectA, ""), map[string]string{"Cookie": cookie}); err == nil || resp == nil || resp.StatusCode != 403 {
		t.Fatalf("no Origin: %v %v", err, resp)
	}
}

func TestEventStreamLimits(t *testing.T) {
	env := streamSetup(t, StreamOptions{InstanceLimit: 2, ProjectLimit: 1}, nil)
	refused := func(key domain.ProjectKey) {
		t.Helper()
		_, resp, err := env.dial(t, streamTarget(key, ""), nil)
		if err == nil || resp == nil || resp.StatusCode != http.StatusTooManyRequests {
			t.Fatalf("over the limit: %v %v", err, resp)
		}
		env.wantDiag(t, "refused/limit")
	}
	a := env.open(t, streamTarget(projectA, ""), nil)
	hello(t, a, 0)
	refused(projectA)
	b := env.open(t, streamTarget(projectB, ""), nil)
	hello(t, b, 0)
	refused(projectB)
	// Closing a stream releases its slots.
	_ = a.Close(websocket.StatusNormalClosure, "")
	deadline := time.Now().Add(5 * time.Second)
	for {
		c, _, err := env.dial(t, streamTarget(projectA, ""), nil)
		if err == nil {
			hello(t, c, 0)
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("slot not released")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Logout and Auth shutdown close the socket with 1008; a change committed afterwards is never
// sent.
func TestEventStreamClosesWhenAuthorityIsLost(t *testing.T) {
	env := streamSetup(t, StreamOptions{Poll: 10 * time.Millisecond}, nil)
	cookie, csrf := launch(t, env.auth, env.h)
	web := env.open(t, streamTarget(projectA, ""), map[string]string{"Cookie": cookie, "Origin": "http://localhost:7777"})
	native := env.open(t, streamTarget(projectA, ""), nil)
	hello(t, web, 0)
	hello(t, native, 0)
	if w := callHost(env.h, "DELETE", "/v1/auth/session", "", map[string]string{"Cookie": cookie, "Origin": "http://localhost:7777", "X-Amaru-CSRF": csrf}); w.Code != 204 {
		t.Fatalf("logout: %d", w.Code)
	}
	env.createAgent(t, "Reviewer")
	if status := closed(t, web); status != websocket.StatusPolicyViolation {
		t.Fatalf("logout: %v", status)
	}
	env.wantDiag(t, "closed/authority_lost")
	if f := readFrame(t, native); !strings.Contains(f.raw, `"agent.changed"`) {
		t.Fatalf("native stream: %s", f.raw)
	}
	env.auth.Close()
	env.createAgent(t, "Planner")
	if status := closed(t, native); status != websocket.StatusPolicyViolation {
		t.Fatalf("Auth closed: %v", status)
	}
}

func TestEventStreamClosesOnShutdownWithGoingAway(t *testing.T) {
	env := streamSetup(t, StreamOptions{Poll: 10 * time.Millisecond}, nil)
	c := env.open(t, streamTarget(projectA, ""), nil)
	hello(t, c, 0)
	env.cancel()
	if status := closed(t, c); status != websocket.StatusGoingAway {
		t.Fatalf("shutdown: %v", status)
	}
}

// Pings keep a reading client open; a client that never answers is dropped.
func TestEventStreamPingsTheClient(t *testing.T) {
	env := streamSetup(t, StreamOptions{Poll: 10 * time.Millisecond, PingInterval: 20 * time.Millisecond, PongTimeout: 50 * time.Millisecond}, nil)
	alive := env.open(t, streamTarget(projectA, ""), nil)
	hello(t, alive, 0)
	silent := env.open(t, streamTarget(projectA, ""), nil)
	hello(t, silent, 0)
	got := make(chan streamFrame, 1)
	go func() {
		f, _ := tryFrame(alive, 5*time.Second) // a pending Read answers pings
		got <- f
	}()
	time.Sleep(300 * time.Millisecond)
	env.createAgent(t, "Reviewer")
	if f := <-got; !strings.Contains(f.raw, `"agent.changed"`) {
		t.Fatalf("reading client: %q", f.raw)
	}
	if _, err := tryFrame(silent, 5*time.Second); err == nil {
		t.Fatal("silent client stayed open")
	}
}

// bulkJournal serves endless pages of large change rows, so a client that does not read
// fills the socket.
type bulkJournal struct{}

func (bulkJournal) ReadEvents(_ context.Context, q domain.EventQuery, _ time.Time, _ time.Duration) (domain.EventPage, error) {
	page := domain.EventPage{Cursor: q.After + int64(q.Limit), Last: 1 << 40}
	data, _ := json.Marshal(map[string]any{"ids": []string{strings.Repeat("a", 20000)}})
	for i := 1; i <= q.Limit; i++ {
		page.Events = append(page.Events, domain.StreamEvent{ProjectID: q.ProjectID, Seq: q.After + int64(i),
			Change: &domain.ChangeEvent{Type: domain.ChangeAgent, ResourceType: "agent", ResourceID: "a", At: approvalNow, Data: data}})
	}
	return page, nil
}

func TestEventStreamDropsASlowClient(t *testing.T) {
	env := streamSetup(t, StreamOptions{WriteTimeout: 100 * time.Millisecond, ProjectLimit: 1}, bulkJournal{})
	c := env.open(t, streamTarget(projectA, ""), nil)
	env.wantDiag(t, "closed/slow_client")
	// The client then reads what was buffered and finds the connection ended.
	for {
		if _, err := tryFrame(c, 5*time.Second); err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				t.Fatal("connection still open")
			}
			break
		}
	}
	// The slot was released.
	deadline := time.Now().Add(5 * time.Second)
	for {
		next, _, err := env.dial(t, streamTarget(projectA, ""), nil)
		if err == nil {
			_ = next.CloseNow()
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("slot not released")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestEventStreamHandlerRequiresDependencies(t *testing.T) {
	env := executionSetup(t)
	for name, build := range map[string]func() (http.Handler, error){
		"auth": func() (http.Handler, error) {
			return EventStreamHandler(nil, env.access, env.store, time.Hour, "v", StreamOptions{})
		},
		"access": func() (http.Handler, error) {
			return EventStreamHandler(env.auth, nil, env.store, time.Hour, "v", StreamOptions{})
		},
		"stream": func() (http.Handler, error) {
			return EventStreamHandler(env.auth, env.access, nil, time.Hour, "v", StreamOptions{})
		},
		"window": func() (http.Handler, error) {
			return EventStreamHandler(env.auth, env.access, env.store, 0, "v", StreamOptions{})
		},
		"version": func() (http.Handler, error) {
			return EventStreamHandler(env.auth, env.access, env.store, time.Hour, " ", StreamOptions{})
		},
	} {
		if h, err := build(); err == nil || h != nil {
			t.Fatalf("%s: accepted a missing dependency", name)
		}
	}
}
