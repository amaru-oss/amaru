//go:build linux

package main

import (
	"bytes"
	"strings"
	"testing"
)

// serveRefusal runs serve with only AMARU_DATABASE_URL set and returns its exit code and stderr.
func serveRefusal(t *testing.T, dsn string) (int, string) {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	var stderr bytes.Buffer
	code := serve(func(name string) string {
		if name == databaseSetting {
			return dsn
		}
		return ""
	}, &stderr)
	return code, stderr.String()
}

func TestServeRefusesWithoutUsableDatabaseSetting(t *testing.T) {
	const secret = "serve-secret-fixture"
	for _, tc := range []struct{ name, dsn, want string }{
		{"missing", "", "amaru: AMARU_DATABASE_URL is not set; set it to a PostgreSQL 16 or newer connection string\n"},
		{"blank", "  ", "amaru: AMARU_DATABASE_URL is not set; set it to a PostgreSQL 16 or newer connection string\n"},
		{"invalid", "postgres://amaru:" + secret + "@[invalid", "amaru: AMARU_DATABASE_URL is not a valid PostgreSQL connection string\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, out := serveRefusal(t, tc.dsn)
			if code != 1 || out != tc.want {
				t.Fatalf("exit %d, stderr %q", code, out)
			}
		})
	}
	t.Run("unreachable", func(t *testing.T) {
		// Port 1 refuses on loopback; Storage fails at its connectivity barrier.
		code, out := serveRefusal(t, "postgres://amaru:"+secret+"@127.0.0.1:1/amaru?sslmode=disable&connect_timeout=5")
		if code != 1 || !strings.HasSuffix(out, "amaru: the Platform stopped after a failure\n") {
			t.Fatalf("exit %d, stderr %q", code, out)
		}
		if strings.Contains(out, secret) || strings.Contains(out, "127.0.0.1:1") {
			t.Fatalf("stderr leaked the connection string: %q", out)
		}
	})
}

func TestServeRejectsExtraArguments(t *testing.T) {
	var stderr bytes.Buffer
	if code := run(t.Context(), []string{"serve", "extra"}, &stderr, nil); code != 2 || stderr.String() != usage+"\n" {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
}
