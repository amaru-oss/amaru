package httpapi

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/rluders/amaru/services/platform/internal/adapter/localauth"
	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

// evidencePatterns are the served Evidence operations: getExecutionEvidence (ADR-0071).
var evidencePatterns = []string{
	"GET /v1/projects/{projectId}/executions/{id}/evidence",
}

// The single-query limits of ADR-0071 item 6.
const (
	maxEvidenceRecords = 10000
	maxEvidenceBytes   = 16 << 20
)

// errEvidenceLimit is a bundle over the single-query limits: 409 with a generic reason.
var errEvidenceLimit = errors.New("evidence over the single-query limits")

// EvidenceHandler serves the Evidence of one Execution (FEAT-ART-002, ADR-0071) behind the compact
// Host/Origin/session guard. reader is the trusted metadata reader of the authoritative stores;
// ProjectAccess checks the administrator before and after the read and the Project ownership of
// the Execution. blobs, when not nil, is checked for each referenced Artifact version; without it
// availability is `not_checked`. now stamps availability checks.
func EvidenceHandler(auth *localauth.Auth, access *coordinator.ProjectAccess, reader ports.EvidenceReader, blobs ports.BlobStore, now func() time.Time) (http.Handler, error) {
	if auth == nil || access == nil || reader == nil || now == nil {
		return nil, domain.ErrInvalid
	}
	mux := http.NewServeMux()
	mux.HandleFunc(evidencePatterns[0], func(w http.ResponseWriter, r *http.Request) {
		if len(r.URL.Query()) > 0 {
			reject(w, 400, "invalid_request")
			return
		}
		bundle, err := access.Evidence(r.Context(), domain.ProjectKey(r.PathValue("projectId")), r.PathValue("id"), reader)
		if err != nil {
			evidenceError(w, err)
			return
		}
		body, err := evidenceBody(r, bundle, blobs, now)
		if err != nil {
			evidenceError(w, err)
			return
		}
		if r.Context().Err() != nil {
			// The caller left; no partial success is written.
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	})
	return auth.Handler(mux), nil
}

// evidenceError maps ADR-0071 item 7: an inconsistent bundle (ErrInvalid from the assembler) is
// the same generic not_found as a foreign or unknown Execution; the limit is a conflict with its
// reason; anything else follows the shared mapping.
func evidenceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errEvidenceLimit):
		respond(w, http.StatusConflict, map[string]any{"error": map[string]any{
			"code": "conflict", "message": "Request rejected.", "details": map[string]string{"reason": "evidence_query_limit"}}})
	case errors.Is(err, domain.ErrNotPermitted):
		reject(w, 403, "forbidden")
	case errors.Is(err, domain.ErrNotFound), errors.Is(err, domain.ErrInvalid):
		reject(w, 404, "not_found")
	default:
		reject(w, 500, "internal")
	}
}

type wireEvidence struct {
	Metadata       wireEvidenceMetadata   `json:"metadata"`
	MetadataDigest string                 `json:"metadataDigest"`
	Availability   []wireBlobAvailability `json:"availability"`
}

type wireEvidenceMetadata struct {
	Execution    wireExecutionBody      `json:"execution"`
	Terminal     bool                   `json:"terminal"`
	Consistency  string                 `json:"consistency"`
	Steps        []wireStepEvidence     `json:"steps"`
	Events       []wireEvidenceEvent    `json:"events"`
	Approvals    []wireApprovalBody     `json:"approvals"`
	Audit        []wireAuditRecord      `json:"audit"`
	Completeness []wireEvidenceCoverage `json:"completeness"`
}

type wireStepEvidence struct {
	StepID     string            `json:"stepId"`
	AttemptID  string            `json:"attemptId,omitempty"`
	InputsHash string            `json:"inputsHash,omitempty"`
	Skills     []domain.SkillRef `json:"skills"`
	Context    *wireContextRef   `json:"context,omitempty"`
	Artifacts  []wireArtifactRef `json:"artifacts"`
	Usage      []wireUsage       `json:"usage"`
}

type wireContextRef struct {
	Format    string `json:"format"`
	Hash      string `json:"hash"`
	CreatedAt string `json:"createdAt"`
	Items     int    `json:"items"`
}

type wireArtifactRef struct {
	ArtifactID string `json:"artifactId"`
	Version    int64  `json:"version"`
	Hash       string `json:"hash"`
	Size       int64  `json:"size"`
	MediaType  string `json:"mediaType"`
	Path       string `json:"path,omitempty"`
	AttemptID  string `json:"attemptId"`
	CreatedAt  string `json:"createdAt"`
}

type wireUsage struct {
	AttemptID  string            `json:"attemptId"`
	CapturedAt string            `json:"capturedAt"`
	Reports    []wireUsageReport `json:"reports"`
}

type wireMeasurement struct {
	Value  any    `json:"value,omitempty"`
	Source string `json:"source"`
}

type wireCost struct {
	Amount            string `json:"amount,omitempty"`
	Currency          string `json:"currency,omitempty"`
	Source            string `json:"source"`
	PriceTableVersion string `json:"priceTableVersion,omitempty"`
}

type wireUsageReport struct {
	Provider         string           `json:"provider,omitempty"`
	Model            string           `json:"model,omitempty"`
	InputTokens      *wireMeasurement `json:"inputTokens,omitempty"`
	OutputTokens     *wireMeasurement `json:"outputTokens,omitempty"`
	CacheReadTokens  *wireMeasurement `json:"cacheReadTokens,omitempty"`
	CacheWriteTokens *wireMeasurement `json:"cacheWriteTokens,omitempty"`
	Credits          *wireMeasurement `json:"credits,omitempty"`
	WallDurationMS   *wireMeasurement `json:"wallDurationMs,omitempty"`
	Cost             *wireCost        `json:"cost,omitempty"`
}

type wireEvidenceEvent struct {
	Seq    int64  `json:"seq"`
	Kind   string `json:"kind"`
	At     string `json:"at"`
	StepID string `json:"stepId,omitempty"`
}

type wireAuditRecord struct {
	Seq        int64  `json:"seq"`
	At         string `json:"at"`
	Kind       string `json:"kind"`
	Actor      string `json:"actor"`
	ActorKind  string `json:"actorKind"`
	TargetType string `json:"targetType"`
	TargetID   string `json:"targetId"`
	ProjectID  string `json:"projectId,omitempty"`
	Reason     string `json:"reason"`
}

type wireEvidenceCoverage struct {
	Kind      string `json:"kind"`
	StepID    string `json:"stepId,omitempty"`
	AttemptID string `json:"attemptId,omitempty"`
	Status    string `json:"status"`
	Reason    string `json:"reason,omitempty"`
}

type wireBlobAvailability struct {
	Hash      string `json:"hash"`
	Status    string `json:"status"`
	CheckedAt string `json:"checkedAt,omitempty"`
}

// evidenceBody projects the bundle, checks the limits, digests the metadata and checks blob
// availability. It returns the encoded envelope.
func evidenceBody(r *http.Request, b domain.ExecutionEvidence, blobs ports.BlobStore, now func() time.Time) ([]byte, error) {
	if n := evidenceRecords(b); n > maxEvidenceRecords {
		return nil, errEvidenceLimit
	}
	md, err := evidenceMetadata(b)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(md)
	if err != nil {
		return nil, err
	}
	if len(encoded) > maxEvidenceBytes {
		return nil, errEvidenceLimit
	}
	sum := sha256.Sum256(encoded)
	out := wireEvidence{Metadata: md, MetadataDigest: "sha256:" + hex.EncodeToString(sum[:]), Availability: []wireBlobAvailability{}}
	seen := map[string]bool{}
	for _, st := range b.Steps {
		for _, v := range st.Artifacts {
			if seen[v.Hash] {
				continue
			}
			seen[v.Hash] = true
			a, err := availability(r, blobs, v.Hash, now)
			if err != nil {
				return nil, err
			}
			out.Availability = append(out.Availability, a)
		}
	}
	body, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	if len(body) > maxEvidenceBytes {
		return nil, errEvidenceLimit
	}
	return append(body, '\n'), nil
}

// evidenceRecords counts every returned metadata record (ADR-0071 item 6).
func evidenceRecords(b domain.ExecutionEvidence) int {
	n := 1 + len(b.Events) + len(b.Approvals) + len(b.Audit)
	for _, st := range b.Steps {
		n += 1 + len(st.Skills) + len(st.Artifacts)
		if st.Context != nil {
			n += 1 + len(st.Context.Items)
		}
		for _, c := range st.Usage {
			n += 1 + len(c.Reports)
		}
	}
	return n
}

func availability(r *http.Request, blobs ports.BlobStore, hash string, now func() time.Time) (wireBlobAvailability, error) {
	if blobs == nil {
		return wireBlobAvailability{Hash: hash, Status: "not_checked"}, nil
	}
	rc, err := blobs.Open(r.Context(), hash)
	at := timestamp(now())
	switch {
	case err == nil:
		_ = rc.Close()
		return wireBlobAvailability{Hash: hash, Status: "available", CheckedAt: at}, nil
	case errors.Is(err, domain.ErrNotFound), errors.Is(err, domain.ErrHashMismatch):
		return wireBlobAvailability{Hash: hash, Status: "missing", CheckedAt: at}, nil
	default:
		// A failed check is a failed query, never "missing".
		return wireBlobAvailability{}, err
	}
}

func evidenceMetadata(b domain.ExecutionEvidence) (wireEvidenceMetadata, error) {
	e := b.Execution
	steps := make([]domain.StepExecution, 0, len(b.Steps))
	for _, st := range b.Steps {
		steps = append(steps, domain.StepExecution{ID: st.ID, ExecutionID: e.ID, State: st.State, Reason: st.Reason, Capability: st.Capability,
			AttemptID: st.AttemptID, StartedAt: st.StartedAt, EndedAt: st.EndedAt, Error: st.Error, Agent: st.Agent})
	}
	exec, err := wireExecution(e, steps)
	if err != nil {
		return wireEvidenceMetadata{}, err
	}
	md := wireEvidenceMetadata{Execution: exec, Terminal: b.Final, Consistency: "snapshot",
		Steps: []wireStepEvidence{}, Events: []wireEvidenceEvent{}, Approvals: []wireApprovalBody{}, Audit: []wireAuditRecord{}, Completeness: []wireEvidenceCoverage{}}
	for _, st := range b.Steps {
		stepID, _ := strings.CutPrefix(st.ID, e.ID+".") // wireExecution checked the prefix
		ws, cover, err := stepEvidence(stepID, st)
		if err != nil {
			return wireEvidenceMetadata{}, err
		}
		md.Steps = append(md.Steps, ws)
		md.Completeness = append(md.Completeness, cover...)
	}
	for _, ev := range b.Events {
		out := wireEvidenceEvent{Seq: ev.Seq, Kind: ev.Kind, At: timestamp(ev.At)}
		if ev.StepID != "" {
			id, ok := strings.CutPrefix(ev.StepID, e.ID+".")
			if !ok || id == "" {
				return wireEvidenceMetadata{}, fmt.Errorf("%w: event step identity", errUnrepresentable)
			}
			out.StepID = id
		}
		md.Events = append(md.Events, out)
	}
	for _, a := range b.Approvals {
		wa, err := wireApproval(a, e.Definition)
		if err != nil {
			return wireEvidenceMetadata{}, err
		}
		md.Approvals = append(md.Approvals, wa)
	}
	for _, ev := range b.Audit {
		if ev.Seq < 1 || ev.Actor == "" || ev.Reason == "" {
			return wireEvidenceMetadata{}, fmt.Errorf("%w: audit entry %d", errUnrepresentable, ev.Seq)
		}
		md.Audit = append(md.Audit, wireAuditRecord{Seq: ev.Seq, At: timestamp(ev.At), Kind: ev.Kind, Actor: ev.Actor, ActorKind: string(ev.ActorKind),
			TargetType: ev.TargetType, TargetID: ev.TargetID, ProjectID: ev.ProjectID, Reason: ev.Reason})
	}
	// Kinds the Platform has no recorder for are unavailable for the whole Execution.
	for _, gap := range b.Gaps {
		switch gap.Kind {
		case domain.GapCheck, domain.GapDiff, domain.GapLog, domain.GapWorkspace:
			md.Completeness = append(md.Completeness, wireEvidenceCoverage{Kind: gap.Kind, Status: "unavailable", Reason: "recorder_not_implemented"})
		}
	}
	return md, nil
}

// stepEvidence maps one Step's parts and states what is captured. A Step that has not ended may
// still produce its context or Usage; one that ended without them is `not_recorded`, because the
// Platform does not know why they are absent.
func stepEvidence(stepID string, st domain.StepEvidence) (wireStepEvidence, []wireEvidenceCoverage, error) {
	ws := wireStepEvidence{StepID: stepID, AttemptID: st.AttemptID, InputsHash: st.InputsHash, Skills: []domain.SkillRef{}, Artifacts: []wireArtifactRef{}, Usage: []wireUsage{}}
	for _, s := range st.Skills {
		if err := s.Validate(); err != nil {
			return ws, nil, fmt.Errorf("%w: skill %v", errUnrepresentable, err)
		}
		ws.Skills = append(ws.Skills, s)
	}
	ended := st.State.Terminal()
	var cover []wireEvidenceCoverage
	absent := func(kind, attempt string) wireEvidenceCoverage {
		if ended {
			return wireEvidenceCoverage{Kind: kind, StepID: stepID, AttemptID: attempt, Status: "unavailable", Reason: "not_recorded"}
		}
		return wireEvidenceCoverage{Kind: kind, StepID: stepID, AttemptID: attempt, Status: "pending", Reason: "not_yet_produced"}
	}
	if c := st.Context; c != nil {
		ws.Context = &wireContextRef{Format: c.Format, Hash: c.Hash, CreatedAt: timestamp(c.CreatedAt), Items: len(c.Items)}
		cover = append(cover, wireEvidenceCoverage{Kind: domain.GapContext, StepID: stepID, Status: "captured"})
	} else {
		cover = append(cover, absent(domain.GapContext, ""))
	}
	for _, v := range st.Artifacts {
		ws.Artifacts = append(ws.Artifacts, wireArtifactRef{ArtifactID: v.ArtifactID, Version: v.Version, Hash: v.Hash, Size: v.Size, MediaType: v.MediaType,
			Path: v.Path, AttemptID: v.AttemptID, CreatedAt: timestamp(v.CreatedAt)})
	}
	current := false
	for _, c := range st.Usage {
		u := wireUsage{AttemptID: c.AttemptID, CapturedAt: timestamp(c.CapturedAt), Reports: []wireUsageReport{}}
		for _, rep := range c.Reports {
			wr, err := usageReport(rep)
			if err != nil {
				return ws, nil, err
			}
			u.Reports = append(u.Reports, wr)
		}
		ws.Usage = append(ws.Usage, u)
		current = current || c.AttemptID == st.AttemptID
	}
	// Only the current attempt's receipt covers the Step; a prior attempt's does not.
	switch {
	case st.AttemptID == "" && !ended:
		cover = append(cover, absent(domain.GapUsage, ""))
	case current:
		cover = append(cover, wireEvidenceCoverage{Kind: domain.GapUsage, StepID: stepID, AttemptID: st.AttemptID, Status: "captured"})
	default:
		cover = append(cover, absent(domain.GapUsage, st.AttemptID))
	}
	return ws, cover, nil
}

var usageSources = map[domain.UsageSource]string{domain.UsageReported: "reported", domain.UsageEstimated: "estimated", domain.UsageUnknown: "unknown"}

func usageReport(r domain.UsageReport) (wireUsageReport, error) {
	out := wireUsageReport{Provider: r.Provider, Model: r.Model}
	ints := []struct {
		in  *domain.IntMeasurement
		out **wireMeasurement
	}{{r.InputTokens, &out.InputTokens}, {r.OutputTokens, &out.OutputTokens}, {r.CacheReadTokens, &out.CacheReadTokens},
		{r.CacheWriteTokens, &out.CacheWriteTokens}, {r.WallDurationMS, &out.WallDurationMS}}
	for _, m := range ints {
		if m.in == nil {
			continue
		}
		var v any
		if m.in.Value != nil {
			v = *m.in.Value
		}
		w, err := measurement(m.in.Source, v)
		if err != nil {
			return out, err
		}
		*m.out = w
	}
	if r.Credits != nil {
		var v any
		if r.Credits.Value != nil {
			v = *r.Credits.Value
		}
		w, err := measurement(r.Credits.Source, v)
		if err != nil {
			return out, err
		}
		out.Credits = w
	}
	if c := r.Cost; c != nil {
		src, ok := usageSources[c.Source]
		if !ok || (c.Source == domain.UsageUnknown) != (c.Amount == "") {
			return out, fmt.Errorf("%w: usage cost", errUnrepresentable)
		}
		out.Cost = &wireCost{Amount: c.Amount, Currency: c.Currency, Source: src, PriceTableVersion: c.PriceTableVersion}
	}
	return out, nil
}

// measurement keeps presence: an unknown source has no value, and a reported or estimated one
// must have one. Unknown is never zero.
func measurement(source domain.UsageSource, value any) (*wireMeasurement, error) {
	src, ok := usageSources[source]
	if !ok || (source == domain.UsageUnknown) != (value == nil) {
		return nil, fmt.Errorf("%w: usage measurement", errUnrepresentable)
	}
	return &wireMeasurement{Value: value, Source: src}, nil
}
