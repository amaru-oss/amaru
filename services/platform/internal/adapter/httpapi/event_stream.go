package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/rluders/amaru/services/platform/internal/adapter/localauth"
	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

// eventStreamPatterns are the served stream operations: events (ADR-0075).
var eventStreamPatterns = []string{
	"GET /v1/projects/{projectId}/events",
}

// Accepted ADR-0075 bounds.
const (
	DefaultStreamPoll          = 250 * time.Millisecond
	DefaultStreamWriteTimeout  = 10 * time.Second
	DefaultStreamPingInterval  = 30 * time.Second
	DefaultStreamPongTimeout   = 10 * time.Second
	DefaultStreamInstanceLimit = 64
	DefaultStreamProjectLimit  = 8
	streamReadLimit            = 32 << 10
	streamProtocolVersion      = 1
)

// StreamOptions bounds the events stream. Zero fields take the accepted defaults.
type StreamOptions struct {
	Poll, WriteTimeout, PingInterval, PongTimeout time.Duration
	InstanceLimit, ProjectLimit                   int
	// Diagnose receives the fixed outcome and cause of the `events.stream` operation. It must
	// not block; nil drops them. Nothing else about the stream is reported.
	Diagnose func(outcome, cause string)
}

func (o StreamOptions) withDefaults() StreamOptions {
	if o.Poll <= 0 {
		o.Poll = DefaultStreamPoll
	}
	if o.WriteTimeout <= 0 {
		o.WriteTimeout = DefaultStreamWriteTimeout
	}
	if o.PingInterval <= 0 {
		o.PingInterval = DefaultStreamPingInterval
	}
	if o.PongTimeout <= 0 {
		o.PongTimeout = DefaultStreamPongTimeout
	}
	if o.InstanceLimit <= 0 {
		o.InstanceLimit = DefaultStreamInstanceLimit
	}
	if o.ProjectLimit <= 0 {
		o.ProjectLimit = DefaultStreamProjectLimit
	}
	if o.Diagnose == nil {
		o.Diagnose = func(string, string) {}
	}
	return o
}

// streamLimits counts open streams per Instance and per Project.
type streamLimits struct {
	mu                sync.Mutex
	total             int
	projects          map[domain.ProjectKey]int
	instance, project int
}

func (l *streamLimits) acquire(p domain.ProjectKey) (func(), bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.total >= l.instance || l.projects[p] >= l.project {
		return nil, false
	}
	l.total++
	l.projects[p]++
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			defer l.mu.Unlock()
			l.total--
			if l.projects[p]--; l.projects[p] == 0 {
				delete(l.projects, p)
			}
		})
	}, true
}

// errAuthorityLost cancels a stream whose session expired, logged out or whose Auth closed.
var errAuthorityLost = errors.New("stream authority lost")

type streamEnd int

const (
	endResync streamEnd = iota
	endAuthority
	endSlow
	endShutdown
	endPeer
	endInternal
)

type wireHello struct {
	Type            string `json:"type"`
	ProtocolVersion int    `json:"protocolVersion"`
	PlatformVersion string `json:"platformVersion"`
	LastSeq         int64  `json:"lastSeq"`
}

type eventStreamer struct {
	access  *coordinator.ProjectAccess
	stream  ports.EventStream
	window  time.Duration
	version string
	opts    StreamOptions
	limits  *streamLimits
}

// EventStreamHandler serves the Project event stream over WebSocket from the committed journal
// (ADR-0075). It includes the compact Host/Origin/session guard. Admission errors are ordinary
// contract errors; after the upgrade the socket carries Hello, then either one ResyncRequired
// and a normal close, or Event frames polled from the journal. access must use this Auth
// instance and the same Instance stores as stream; window and version are trusted deployment
// values.
func EventStreamHandler(auth *localauth.Auth, access *coordinator.ProjectAccess, stream ports.EventStream, window time.Duration, version string, opts StreamOptions) (http.Handler, error) {
	if auth == nil || access == nil || stream == nil || window <= 0 || strings.TrimSpace(version) == "" {
		return nil, domain.ErrInvalid
	}
	opts = opts.withDefaults()
	s := &eventStreamer{access: access, stream: stream, window: window, version: version, opts: opts,
		limits: &streamLimits{projects: map[domain.ProjectKey]int{}, instance: opts.InstanceLimit, project: opts.ProjectLimit}}
	mux := http.NewServeMux()
	mux.HandleFunc(eventStreamPatterns[0], s.serveHTTP)
	return auth.Handler(mux), nil
}

func (s *eventStreamer) serveHTTP(w http.ResponseWriter, r *http.Request) {
	project := domain.ProjectKey(r.PathValue("projectId"))
	q, ok := streamQuery(r.URL.Query())
	if !ok || !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		reject(w, http.StatusBadRequest, "invalid_request")
		return
	}
	q.ProjectID = string(project)
	// ProjectAccess authorizes the Project, and the Execution when filtered, before anything
	// about the journal is exposed, as listExecutionEvents does.
	page, err := s.access.Events(r.Context(), q, s.stream, s.window)
	if err != nil {
		accessError(w, err)
		return
	}
	release, ok := s.limits.acquire(project)
	if !ok {
		s.opts.Diagnose("refused", "limit")
		reject(w, http.StatusTooManyRequests, "rate_limited")
		return
	}
	defer release()
	// Accept keeps the library's same-host Origin check; no subprotocol, no compression.
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{CompressionMode: websocket.CompressionDisabled})
	if err != nil {
		return // Accept answered the handshake failure.
	}
	conn.SetReadLimit(streamReadLimit)
	s.opts.Diagnose("ok", "admitted")
	s.serveSocket(r, conn, q, page)
}

// streamQuery accepts `since` (plain digits, at most 18) and a non-empty `executionId`, each at
// most once, and nothing else.
func streamQuery(values url.Values) (domain.EventQuery, bool) {
	q := domain.EventQuery{Limit: maxEventPage}
	for name, vals := range values {
		if len(vals) != 1 {
			return q, false
		}
		switch name {
		case "since":
			if !cursorRe.MatchString(vals[0]) {
				return q, false
			}
			n, err := strconv.ParseInt(vals[0], 10, 64)
			if err != nil {
				return q, false
			}
			q.After = n
		case "executionId":
			if vals[0] == "" || len(vals[0]) > 200 {
				return q, false
			}
			q.ExecutionID = vals[0]
		default:
			return q, false
		}
	}
	return q, true
}

func (s *eventStreamer) serveSocket(r *http.Request, conn *websocket.Conn, q domain.EventQuery, page domain.EventPage) {
	ctx, cancel := context.WithCancelCause(r.Context())
	defer cancel(nil)
	stop := localauth.WatchSocket(r, func() { cancel(errAuthorityLost) })
	defer stop()
	// The client sends no data. CloseRead answers control frames and ends peer when the client
	// closes or sends data. It must not share ctx: cancelling its context drops the TCP
	// connection before a close frame could be written.
	peer := conn.CloseRead(context.Background())
	switch s.run(ctx, peer, conn, q, page) {
	case endResync:
		s.opts.Diagnose("ok", "resync")
		_ = conn.Close(websocket.StatusNormalClosure, "resync required")
	case endAuthority:
		s.opts.Diagnose("closed", "authority_lost")
		_ = conn.Close(websocket.StatusPolicyViolation, "authority lost")
	case endSlow:
		// A timed-out write has already dropped the connection in the library, so the 1013 close
		// frame reaches only a client that recovered; the client resumes with `since`.
		s.opts.Diagnose("closed", "slow_client")
		_ = conn.Close(websocket.StatusTryAgainLater, "slow client")
	case endShutdown:
		_ = conn.Close(websocket.StatusGoingAway, "shutting down")
	case endInternal:
		s.opts.Diagnose("error", "internal")
		_ = conn.Close(websocket.StatusInternalError, "internal")
	default:
		_ = conn.CloseNow()
	}
}

// ended classifies a finished stream context: the client left, authority was lost, or the
// Platform is shutting down.
func ended(ctx, peer context.Context) (streamEnd, bool) {
	switch {
	case peer.Err() != nil:
		return endPeer, true
	case errors.Is(context.Cause(ctx), errAuthorityLost):
		return endAuthority, true
	case ctx.Err() != nil:
		return endShutdown, true
	}
	return 0, false
}

// failed classifies an access or mapping error during a stream.
func failed(ctx, peer context.Context, err error) streamEnd {
	if end, ok := ended(ctx, peer); ok {
		return end
	}
	if errors.Is(err, domain.ErrNotPermitted) || errors.Is(err, domain.ErrNotFound) {
		return endAuthority
	}
	return endInternal
}

func (s *eventStreamer) run(ctx, peer context.Context, conn *websocket.Conn, q domain.EventQuery, page domain.EventPage) streamEnd {
	if err := s.write(conn, wireHello{Type: "hello", ProtocolVersion: streamProtocolVersion, PlatformVersion: s.version, LastSeq: page.Last}); err != nil {
		return s.writeFailed(ctx, peer, err)
	}
	ping := time.NewTicker(s.opts.PingInterval)
	defer ping.Stop()
	for {
		if end, ok := ended(ctx, peer); ok {
			return end
		}
		if page.Resync != nil {
			resync, err := wireResync(*page.Resync)
			if err != nil {
				return endInternal
			}
			if err := s.write(conn, resync); err != nil {
				return s.writeFailed(ctx, peer, err)
			}
			return endResync
		}
		frames, err := s.frames(ctx, domain.ProjectKey(q.ProjectID), page)
		if err != nil {
			return failed(ctx, peer, err)
		}
		for _, frame := range frames {
			// No frame is sent after authority is lost or the client left.
			if end, ok := ended(ctx, peer); ok {
				return end
			}
			if err := s.write(conn, frame); err != nil {
				return s.writeFailed(ctx, peer, err)
			}
		}
		q.After = page.Cursor
		if len(page.Events) < q.Limit {
			if end, ok := s.wait(ctx, peer, conn, ping.C); ok {
				return end
			}
		}
		// Every poll re-authorizes the Project, and the Execution when filtered.
		if page, err = s.access.Events(ctx, q, s.stream, s.window); err != nil {
			return failed(ctx, peer, err)
		}
	}
}

// wait sleeps one poll interval, answering pings due meanwhile.
func (s *eventStreamer) wait(ctx, peer context.Context, conn *websocket.Conn, ping <-chan time.Time) (streamEnd, bool) {
	timer := time.NewTimer(s.opts.Poll)
	defer timer.Stop()
	for {
		select {
		case <-timer.C:
			return 0, false
		case <-ctx.Done():
			return ended(ctx, peer)
		case <-peer.Done():
			return endPeer, true
		case <-ping:
			pctx, cancel := context.WithTimeout(context.Background(), s.opts.PongTimeout)
			err := conn.Ping(pctx)
			cancel()
			if err != nil {
				if end, ok := ended(ctx, peer); ok {
					return end, true
				}
				return endPeer, true
			}
		}
	}
}

// frames maps one journal page. Execution rows use the listExecutionEvents mapping with the
// Execution record read after the page; change rows use the ADR-0074 envelope. Kinds without a
// public shape are left out; one unrepresentable row fails the stream.
func (s *eventStreamer) frames(ctx context.Context, project domain.ProjectKey, page domain.EventPage) ([]wireEvent, error) {
	type record struct {
		e     domain.Execution
		steps []domain.StepExecution
	}
	records := map[string]record{}
	out := make([]wireEvent, 0, len(page.Events))
	for _, se := range page.Events {
		if se.Change != nil {
			ev, err := wireChangeEvent(se)
			if err != nil {
				return nil, err
			}
			out = append(out, ev)
			continue
		}
		id := se.Event.ExecutionID
		rec, ok := records[id]
		if !ok {
			e, steps, err := s.access.Execution(ctx, project, id)
			if err != nil {
				return nil, err
			}
			rec = record{e, steps}
			records[id] = rec
		}
		ev, ok, err := wireStreamEvent(se, rec.e, rec.steps)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, ev)
		}
	}
	return out, nil
}

// wireChangeEvent maps a committed change row (ADR-0074 §2): the envelope's resource is the
// Project and data is the stored payload.
func wireChangeEvent(se domain.StreamEvent) (wireEvent, error) {
	c := se.Change
	if se.Seq < 1 || se.ProjectID == "" || c.Validate() != nil {
		return wireEvent{}, fmt.Errorf("%w: change event", errUnrepresentable)
	}
	id, err := eventID(se.ProjectID, se.Seq, c.At)
	if err != nil {
		return wireEvent{}, err
	}
	return wireEvent{ID: id, Seq: se.Seq, Type: c.Type, Time: timestamp(c.At), ProjectID: se.ProjectID,
		Resource: wireResource{Type: "project", ID: se.ProjectID}, CorrelationID: c.CorrelationID,
		Data: json.RawMessage(c.Data)}, nil
}

func (s *eventStreamer) write(conn *websocket.Conn, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("%w: %v", errUnrepresentable, err)
	}
	// A context of its own: cancelling a write's context drops the connection.
	ctx, cancel := context.WithTimeout(context.Background(), s.opts.WriteTimeout)
	defer cancel()
	return conn.Write(ctx, websocket.MessageText, b)
}

func (s *eventStreamer) writeFailed(ctx, peer context.Context, err error) streamEnd {
	if errors.Is(err, errUnrepresentable) {
		return endInternal
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return endSlow
	}
	if end, ok := ended(ctx, peer); ok {
		return end
	}
	return endPeer
}
