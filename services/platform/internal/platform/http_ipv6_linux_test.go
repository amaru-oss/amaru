package platform

import (
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/adapter/localauth"
)

// ADR-0034: the Platform listens on 127.0.0.1 and ::1, so a browser that resolves localhost
// to the IPv6 loopback still reaches the Instance. Both listeners share the published port,
// keep the Host allowlist, and close on shutdown.
func TestHTTPListensOnBothLoopbacks(t *testing.T) {
	if probe, err := net.Listen("tcp6", "[::1]:0"); err != nil {
		t.Skip("this host has no IPv6 loopback")
	} else {
		_ = probe.Close()
	}
	dir := filepath.Join(t.TempDir(), "state")
	l, _ := NewLifecycle(time.Now().Add(time.Second), 5*time.Second, nil)
	h, _ := httpOwner(t, dir, l, func(*localauth.Auth) (http.Handler, error) {
		return http.NotFoundHandler(), nil
	})
	cancel, done := startHTTP(t, h)
	info := readyHTTP(t, h)
	endpoint, err := url.Parse(info.Endpoint)
	if err != nil || endpoint.Hostname() != "127.0.0.1" {
		t.Fatalf("published endpoint %q", info.Endpoint)
	}
	port := endpoint.Port()
	// One connection per request: a pooled client may leave an unused, speculatively dialed
	// connection that Shutdown would wait for until its drain deadline.
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	get := func(addr, host string) int {
		t.Helper()
		req, _ := http.NewRequest("GET", "http://"+net.JoinHostPort(addr, port)+"/v1/health", nil)
		req.Host = host
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("%s as %s: %v", addr, host, err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	for _, c := range []struct{ addr, host string }{
		{"::1", net.JoinHostPort("::1", port)},
		{"::1", net.JoinHostPort("localhost", port)},
		{"127.0.0.1", net.JoinHostPort("localhost", port)},
	} {
		if status := get(c.addr, c.host); status != http.StatusOK {
			t.Errorf("%s as %s: %d", c.addr, c.host, status)
		}
	}
	if status := get("::1", "evil.example:"+port); status == http.StatusOK {
		t.Error("a foreign Host was admitted on ::1")
	}
	stopped := time.Now()
	cancel()
	if err := result(t, done); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(stopped); elapsed > 2*time.Second {
		t.Fatalf("shutdown took %v", elapsed)
	}
	for _, addr := range []string{"127.0.0.1", "::1"} {
		if conn, err := net.DialTimeout("tcp", net.JoinHostPort(addr, port), time.Second); err == nil {
			_ = conn.Close()
			t.Errorf("%s still accepts after shutdown", addr)
		}
	}
}
