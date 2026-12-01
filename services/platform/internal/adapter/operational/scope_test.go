package operational

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// A request's record names the Project the application authorized, and only that: the request
// target alone never sets it, the first authorized Project wins, and outside a request scope
// NoteProject does nothing.
func TestHTTPRecordNamesTheAuthorizedProject(t *testing.T) {
	for name, c := range map[string]struct {
		notes []string
		want  any
	}{
		"not authorized":       {nil, nil},
		"authorized":           {[]string{"project-a"}, "project-a"},
		"first authorization":  {[]string{"project-a", "project-b"}, "project-a"},
		"empty key is ignored": {[]string{"", "project-a"}, "project-a"},
	} {
		t.Run(name, func(t *testing.T) {
			var output bytes.Buffer
			logger, _ := New(&output)
			h := logger.HTTP("instance", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				for _, p := range c.notes {
					NoteProject(r.Context(), p)
				}
				w.WriteHeader(http.StatusNoContent)
			}), func(err error) { t.Error(err) })
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/v1/projects/project-z/agents", nil))
			recs := records(t, &output)
			if len(recs) != 1 || recs[0]["projectId"] != c.want {
				t.Fatalf("records: %v", recs)
			}
		})
	}
	// Without a request scope NoteProject is a no-op, and explicit identity is not overridden.
	NoteProject(context.Background(), "project-a")
	var output bytes.Buffer
	logger, _ := New(&output)
	ctx := withScope(WithIdentity(context.Background(), Identity{InstanceID: "i", CorrelationID: "c", ProjectID: "explicit"}))
	NoteProject(ctx, "noted")
	if err := logger.Write(ctx, Record{Operation: "op", Outcome: "ok"}); err != nil {
		t.Fatal(err)
	}
	if recs := records(t, &output); recs[0]["projectId"] != "explicit" {
		t.Fatalf("explicit identity: %v", recs)
	}
}
