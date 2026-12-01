package platform

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/rluders/amaru/services/platform/internal/adapter/localauth"
)

// Shutdown cancels stream requests first, so a stream handler can send its going-away close
// frame (ADR-0075 §6); a handler that ignores the cancellation is closed at the transport after
// the grace, and shutdown still completes.
func TestHTTPShutdownLetsStreamsCloseWithGoingAway(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	l, _ := NewLifecycle(time.Now().Add(time.Second), 5*time.Second, nil)
	h, _ := httpOwner(t, dir, l, func(*localauth.Auth) (http.Handler, error) {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := websocket.Accept(w, r, nil)
			if err != nil {
				return
			}
			conn.CloseRead(context.Background())
			if strings.HasSuffix(r.URL.Path, "/stuck") {
				time.Sleep(3 * time.Second) // never notices the cancellation in time
				return
			}
			<-r.Context().Done()
			_ = conn.Close(websocket.StatusGoingAway, "shutting down")
		}), nil
	})
	cancel, done := startHTTP(t, h)
	info := readyHTTP(t, h)
	dial := func(path string) *websocket.Conn {
		ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
		defer stop()
		c, _, err := websocket.Dial(ctx, strings.Replace(info.Endpoint, "http://", "ws://", 1)+path,
			&websocket.DialOptions{HTTPHeader: http.Header{"Authorization": {"Bearer " + info.AdministratorSecret}}})
		if err != nil {
			t.Fatalf("dial %s: %v", path, err)
		}
		t.Cleanup(func() { _ = c.CloseNow() })
		return c
	}
	polite, stuck := dial("/polite"), dial("/stuck")
	statuses := make(chan websocket.StatusCode, 2)
	for _, c := range []*websocket.Conn{polite, stuck} {
		go func() {
			ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
			defer stop()
			_, _, err := c.Read(ctx)
			statuses <- websocket.CloseStatus(err)
		}()
	}
	started := time.Now()
	cancel()
	got := map[websocket.StatusCode]int{<-statuses: 1}
	got[<-statuses]++
	t.Logf("statuses %v after %v", got, time.Since(started))
	if got[websocket.StatusGoingAway] != 1 || got[-1] != 1 {
		t.Fatalf("close statuses: %v", got)
	}
	if err := result(t, done); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(started); elapsed > 4*time.Second {
		t.Fatalf("shutdown took %v", elapsed)
	}
}
