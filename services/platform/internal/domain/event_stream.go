package domain

import (
	"bytes"
	"encoding/json"
	"time"
)

const (
	CompactReplayWindow = 7 * 24 * time.Hour
	ServerReplayWindow  = 30 * 24 * time.Hour // also Cloud
)

// StreamEvent is one Project journal record with its Project cursor. It is either an
// Execution Event (Change is nil; Event carries the original Execution sequence) or a typed
// Work, Workflow or Agent change (ADR-0074; Event is zero). It is an internal record; API
// event envelopes are composed at the API boundary.
type StreamEvent struct {
	ProjectID string
	Seq       int64
	Event     ExecutionEvent
	Change    *ChangeEvent
}

// Change Event types (ADR-0074 §2). The public schemas own their payloads.
const (
	ChangeWorkPackage = "work.package.changed"
	ChangeWorkItem    = "work.item.changed"
	ChangeAgent       = "agent.changed"
	ChangeWorkflow    = "workflow.changed"
)

// ChangeEvent is a committed change to one Project resource, written in the transaction that
// commits the change itself. Resource names the changed resource for internal filtering; the
// public envelope's resource is the Project. CorrelationID is the API command's idempotency
// key and is empty for a change detected on disk. Data is the strict public payload object.
type ChangeEvent struct {
	Type          string
	ResourceType  string
	ResourceID    string
	CorrelationID string
	At            time.Time
	Data          json.RawMessage
}

// Validate checks the journal invariants shared by every store; payload schemas are checked by
// the producer that builds Data.
func (c ChangeEvent) Validate() error {
	switch c.Type {
	case ChangeWorkPackage, ChangeWorkItem, ChangeAgent, ChangeWorkflow:
	default:
		return invalid("unknown change Event type %q", c.Type)
	}
	if c.ResourceType == "" || c.ResourceID == "" || c.At.IsZero() || len(c.CorrelationID) > 200 {
		return invalid("change Event needs a resource, a time and a correlation id of at most 200 bytes")
	}
	if !json.Valid(c.Data) || !bytes.HasPrefix(bytes.TrimSpace(c.Data), []byte("{")) {
		return invalid("change Event data must be one JSON object")
	}
	return nil
}

// EventQuery always resumes with a Project cursor, including when filtering one Execution.
// The caller must authorize Project access before querying this internal port.
type EventQuery struct {
	ProjectID   string
	ExecutionID string
	After       int64
	Limit       int
}

func (q EventQuery) Validate() error {
	if q.ProjectID == "" || q.After < 0 || q.Limit < 1 || q.Limit > 1000 {
		return invalid("event query needs a Project, nonnegative cursor and limit 1..1000")
	}
	return nil
}

// ResyncRequired follows the existing ResyncRequired contract. ResumeFrom is a snapshot
// high-water mark: reload authoritative state before resuming there.
type ResyncRequired struct {
	Type       string `json:"type"`
	Reason     string `json:"reason"`
	ResumeFrom int64  `json:"resumeFrom"`
}

// EventPage is one committed snapshot. Cursor is where the next read resumes; Last is the
// snapshot's Project high-water mark, whatever the filter or page size.
type EventPage struct {
	Events []StreamEvent
	Cursor int64
	Last   int64
	Resync *ResyncRequired
}

// ReplayResync never silently skips an unavailable prefix of history.
func ReplayResync(after, last, unavailable, expired int64) *ResyncRequired {
	reason := ""
	switch {
	case after > last:
		reason = "cursor_ahead"
	case after < unavailable:
		reason = "history_unavailable"
	case after < expired:
		reason = "cursor_too_old"
	}
	if reason == "" {
		return nil
	}
	return &ResyncRequired{Type: "resync_required", Reason: reason, ResumeFrom: last}
}
