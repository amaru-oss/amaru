package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/evidence"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/ports/fakes"
)

// evidenceSetup serves Evidence over the executionSetup stores: projectA's Workflow waits on its
// git.push Approval (exec-a) and projectB's single git.push Step waits on its own (exec-b).
func evidenceSetup(t *testing.T, blobs ports.BlobStore) (*executionEnv, http.Handler) {
	t.Helper()
	env := executionSetup(t)
	reader := evidence.Reader{Executions: env.store, Contexts: fakes.NewContextStore(), Artifacts: fakes.NewArtifactIndex()}
	h, err := EvidenceHandler(env.auth, env.access, reader, blobs, func() time.Time { return approvalNow })
	if err != nil {
		t.Fatal(err)
	}
	return env, h
}

func evidencePath(key domain.ProjectKey, id string) string {
	return executionPath(key, id) + "/evidence"
}

// This service keeps the response it had before ADR-0111. The contract no longer carries the whole
// Execution, and the Rust Platform implements that shape.
func TestEvidenceMatchesRecordedResponse(t *testing.T) {
	const recorded = "testdata/evidence-before-adr-0111.json"
	_, h := evidenceSetup(t, nil)
	w := call(h, nil, "GET", evidencePath(projectB, "exec-b"), "", nil)
	if w.Code != 401 {
		t.Fatalf("without a session: %d", w.Code)
	}
	env, h := evidenceSetup(t, nil)
	w = call(h, env.auth, "GET", evidencePath(projectB, "exec-b"), "", nil)
	check(t, w, 200, "")
	if os.Getenv("AMARU_WRITE_EVIDENCE_FIXTURE") != "" {
		var out bytes.Buffer
		_ = json.Indent(&out, w.Body.Bytes(), "", "  ")
		out.WriteByte('\n')
		if err := os.WriteFile(recorded, out.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sameJSON(t, w.Body.Bytes(), recorded)
}

func TestEvidenceForeignMissingAndMalformedAreIdentical(t *testing.T) {
	env, h := evidenceSetup(t, nil)
	before := env.snapshot(t)
	var bodies []string
	for _, target := range []string{
		evidencePath(projectA, "exec-b"),            // another Project's Execution
		evidencePath(projectB, "exec-missing"),      // no such Execution
		evidencePath("not a project key", "exec-b"), // malformed Project
	} {
		w := call(h, env.auth, "GET", target, "", nil)
		check(t, w, 404, "not_found")
		bodies = append(bodies, w.Body.String())
	}
	if bodies[0] != bodies[1] || bodies[1] != bodies[2] {
		t.Fatalf("not-found bodies differ: %q", bodies)
	}
	check(t, call(h, env.auth, "GET", evidencePath(projectB, "exec-b")+"?full=1", "", nil), 400, "invalid_request")
	if env.snapshot(t) != before {
		t.Fatal("a read changed the store")
	}
}

func TestEvidenceDigestFollowsMetadataOnly(t *testing.T) {
	env, h := evidenceSetup(t, nil)
	read := func() (string, map[string]any) {
		t.Helper()
		w := call(h, env.auth, "GET", evidencePath(projectB, "exec-b"), "", nil)
		check(t, w, 200, "")
		var body struct {
			MetadataDigest string         `json:"metadataDigest"`
			Metadata       map[string]any `json:"metadata"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body.MetadataDigest, body.Metadata
	}
	first, _ := read()
	if again, _ := read(); again != first {
		t.Fatalf("the same snapshot gave %s then %s", first, again)
	}
	// A decision changes the represented data, so the digest changes.
	b := evidenceBundle(t, env)
	if len(b.Approvals) != 1 {
		t.Fatalf("approvals %+v", b.Approvals)
	}
	a := b.Approvals[0]
	approvals, err := ApprovalsHandler(env.auth, env.access)
	if err != nil {
		t.Fatal(err)
	}
	cookie, csrf := launch(t, env.auth, approvals)
	browser := map[string]string{"Cookie": cookie, "Origin": "http://localhost:7777", "X-Amaru-CSRF": csrf}
	check(t, call(approvals, nil, "POST", approvalPath(projectB, a.ID)+"/decision", decisionBody("approved", a.Evidence.Digest, "reviewed", "decide-b"), browser), 200, "")
	if after, _ := read(); after == first {
		t.Fatal("the digest did not change with the metadata")
	}
}

// exec-b as the reader returns it, with one Artifact, one Usage receipt and a context.
func evidenceBundle(t *testing.T, env *executionEnv) domain.ExecutionEvidence {
	t.Helper()
	reader := evidence.Reader{Executions: env.store, Contexts: fakes.NewContextStore(), Artifacts: fakes.NewArtifactIndex()}
	b, err := reader.Bundle(context.Background(), "exec-b")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestEvidenceAvailabilityIsOutsideTheDigest(t *testing.T) {
	env, _ := evidenceSetup(t, nil)
	b := evidenceBundle(t, env)
	blobs := fakes.NewBlobStore()
	hash, size, err := blobs.Put(context.Background(), strings.NewReader("report"), 0)
	if err != nil {
		t.Fatal(err)
	}
	missing := domain.ContentHash([]byte("gone"))
	b.Steps[0].Artifacts = []domain.ArtifactVersion{
		{ArtifactID: "a-report", Version: 1, Hash: hash, Size: size, MediaType: "text/plain", ExecutionID: "exec-b", StepID: b.Steps[0].ID, AttemptID: "att-1", CreatedAt: approvalNow},
		{ArtifactID: "b-gone", Version: 1, Hash: missing, Size: 4, MediaType: "text/plain", ExecutionID: "exec-b", StepID: b.Steps[0].ID, AttemptID: "att-1", CreatedAt: approvalNow},
	}
	r := httptest.NewRequest("GET", "/", nil)
	var got []wireEvidence
	for _, store := range []ports.BlobStore{blobs, nil} {
		body, err := evidenceBody(r, b, store, func() time.Time { return approvalNow })
		if err != nil {
			t.Fatal(err)
		}
		var out wireEvidence
		if err := json.Unmarshal(body, &out); err != nil {
			t.Fatal(err)
		}
		got = append(got, out)
	}
	checked, unchecked := got[0], got[1]
	if len(checked.Availability) != 2 || checked.Availability[0].Status != "available" || checked.Availability[1].Status != "missing" ||
		checked.Availability[0].CheckedAt == "" || unchecked.Availability[0].Status != "not_checked" || unchecked.Availability[0].CheckedAt != "" {
		t.Fatalf("availability %+v / %+v", checked.Availability, unchecked.Availability)
	}
	if checked.MetadataDigest != unchecked.MetadataDigest {
		t.Fatal("availability changed the metadata digest")
	}
	// A failed check fails the query; it is never reported as missing.
	if _, err := evidenceBody(r, b, failingBlobs{}, func() time.Time { return approvalNow }); err == nil {
		t.Fatal("a failing blob store produced a bundle")
	}
}

type failingBlobs struct{}

func (failingBlobs) Put(context.Context, io.Reader, int64) (string, int64, error) {
	return "", 0, errors.New("down")
}
func (failingBlobs) Open(context.Context, string) (io.ReadCloser, error) {
	return nil, errors.New("down")
}

func TestEvidenceSingleQueryLimit(t *testing.T) {
	env, _ := evidenceSetup(t, nil)
	b := evidenceBundle(t, env)
	r := httptest.NewRequest("GET", "/", nil)
	now := func() time.Time { return approvalNow }
	base := evidenceRecords(b)
	pad := func(n int) domain.ExecutionEvidence {
		c := b
		c.Events = append([]domain.ExecutionEvent(nil), b.Events...)
		for i := 0; i < n; i++ {
			c.Events = append(c.Events, domain.ExecutionEvent{ExecutionID: "exec-b", Seq: int64(len(c.Events) + 1), Kind: domain.EventExecWaiting, At: approvalNow})
		}
		return c
	}
	if _, err := evidenceBody(r, pad(maxEvidenceRecords-base), nil, now); err != nil {
		t.Fatalf("exactly at the limit: %v", err)
	}
	if _, err := evidenceBody(r, pad(maxEvidenceRecords-base+1), nil, now); !errors.Is(err, errEvidenceLimit) {
		t.Fatalf("one over the limit: %v", err)
	}
	w := httptest.NewRecorder()
	evidenceError(w, errEvidenceLimit)
	var body struct {
		Error struct {
			Code    string            `json:"code"`
			Details map[string]string `json:"details"`
		} `json:"error"`
	}
	if w.Code != 409 || json.Unmarshal(w.Body.Bytes(), &body) != nil || body.Error.Code != "conflict" || body.Error.Details["reason"] != "evidence_query_limit" ||
		strings.Contains(w.Body.String(), "exec-b") || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("limit response %d %s", w.Code, w.Body)
	}
}

func TestEvidenceUsageKeepsPresence(t *testing.T) {
	zero, seven := uint64(0), uint64(7)
	got, err := usageReport(domain.UsageReport{Provider: "fake",
		InputTokens:  &domain.IntMeasurement{Source: domain.UsageReported, Value: &zero},
		OutputTokens: &domain.IntMeasurement{Source: domain.UsageUnknown},
		Cost:         &domain.Cost{Source: domain.UsageEstimated, Amount: "0.0100", Currency: "USD", PriceTableVersion: "2026-11"}})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(got)
	if string(b) != `{"provider":"fake","inputTokens":{"value":0,"source":"reported"},"outputTokens":{"source":"unknown"},"cost":{"amount":"0.0100","currency":"USD","source":"estimated","priceTableVersion":"2026-11"}}` {
		t.Fatalf("report %s", b)
	}
	for _, bad := range []domain.UsageReport{
		{InputTokens: &domain.IntMeasurement{Source: domain.UsageUnknown, Value: &seven}},
		{InputTokens: &domain.IntMeasurement{Source: domain.UsageReported}},
		{InputTokens: &domain.IntMeasurement{Source: 9, Value: &seven}},
	} {
		if _, err := usageReport(bad); !errors.Is(err, errUnrepresentable) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
}

func TestEvidenceCoverageByAttempt(t *testing.T) {
	ended := domain.StepEvidence{ID: "e.s", State: domain.StepSucceeded, AttemptID: "att-2",
		Usage: []domain.ResultCapture{{AttemptID: "att-1", CapturedAt: approvalNow}}}
	_, cover, err := stepEvidence("s", ended)
	if err != nil {
		t.Fatal(err)
	}
	want := []wireEvidenceCoverage{
		{Kind: domain.GapContext, StepID: "s", Status: "unavailable", Reason: "not_recorded"},
		// A prior attempt's receipt does not cover the current attempt.
		{Kind: domain.GapUsage, StepID: "s", AttemptID: "att-2", Status: "unavailable", Reason: "not_recorded"},
	}
	if len(cover) != 2 || cover[0] != want[0] || cover[1] != want[1] {
		t.Fatalf("cover %+v", cover)
	}
	waiting := domain.StepEvidence{ID: "e.s", State: domain.StepAwaitingApproval}
	if _, cover, _ := stepEvidence("s", waiting); cover[0].Status != "pending" || cover[1].Reason != "not_yet_produced" {
		t.Fatalf("waiting cover %+v", cover)
	}
	ended.Usage = append(ended.Usage, domain.ResultCapture{AttemptID: "att-2", CapturedAt: approvalNow})
	if _, cover, _ := stepEvidence("s", ended); cover[1].Status != "captured" || cover[1].Reason != "" {
		t.Fatalf("current receipt cover %+v", cover[1])
	}
}
