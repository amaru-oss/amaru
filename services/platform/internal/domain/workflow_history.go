package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

// WorkflowVersion is one immutable revision of a Project Workflow definition (ADR-0074 §3). The
// Platform records it; the file under .amaru/workflows is the definition. CreatedAt is when the
// current life of the id began: the first revision, or the last recreation after a delete.
type WorkflowVersion struct {
	Revision   int       `json:"revision"`
	Hash       string    `json:"hash"`
	Deleted    bool      `json:"deleted,omitempty"`
	RecordedAt time.Time `json:"recordedAt"`
	CreatedAt  time.Time `json:"createdAt"`
	Definition Workflow  `json:"definition"`
}

// HashWorkflow is the hex SHA-256 of the canonical JSON of a Workflow. Equal hashes mean equal
// definitions, so a save that changes nothing records nothing.
func HashWorkflow(w Workflow) string {
	b, err := json.Marshal(w)
	if err != nil { // unreachable: Workflow holds only plain data
		panic(fmt.Sprintf("hash workflow: %v", err))
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func cloneWorkflow(w Workflow) Workflow {
	b, err := json.Marshal(w)
	if err != nil {
		panic(fmt.Sprintf("clone workflow: %v", err))
	}
	var out Workflow
	if err := json.Unmarshal(b, &out); err != nil {
		panic(fmt.Sprintf("clone workflow: %v", err))
	}
	return out
}

// WorkflowPatch is an edit shaped like the UpdateWorkflow contract: a field that is set replaces
// the stored value, and a list replaces the whole list. The id is not editable.
type WorkflowPatch struct {
	Name        *string             `json:"name,omitempty"`
	Description *string             `json:"description,omitempty"`
	Status      *WorkflowStatus     `json:"status,omitempty"`
	Type        *WorkflowType       `json:"type,omitempty"`
	Steps       *[]WorkflowStep     `json:"steps,omitempty"`
	Variables   *[]WorkflowVariable `json:"variables,omitempty"`
	Edges       *[]WorkflowEdge     `json:"edges,omitempty"`
	Layout      *WorkflowLayout     `json:"layout,omitempty"`
}

func (p WorkflowPatch) Empty() bool {
	return p.Name == nil && p.Description == nil && p.Status == nil && p.Type == nil && p.Steps == nil &&
		p.Variables == nil && p.Edges == nil && p.Layout == nil
}

// Apply returns w with the patch applied. It does not validate.
func (p WorkflowPatch) Apply(w Workflow) Workflow {
	w = cloneWorkflow(w)
	if p.Name != nil {
		w.Name = *p.Name
	}
	if p.Description != nil {
		w.Description = *p.Description
	}
	if p.Status != nil {
		w.Status = *p.Status
	}
	if p.Type != nil {
		w.Type = *p.Type
	}
	if p.Steps != nil {
		w.Steps = *p.Steps
	}
	if p.Variables != nil {
		w.Variables = *p.Variables
	}
	if p.Edges != nil {
		w.Edges = *p.Edges
	}
	if p.Layout != nil {
		l := *p.Layout
		w.Layout = &l
	}
	return cloneWorkflow(w)
}

// WorkflowHistory is the append-only record of one Workflow id, with the same rules as
// AgentHistory: gap-free revisions, a stale expected revision is ErrConflict, deleting appends a
// tombstone, and recreating continues the same sequence.
type WorkflowHistory struct {
	versions []WorkflowVersion
}

func NewWorkflowHistory(w Workflow, now time.Time) (*WorkflowHistory, error) {
	w = cloneWorkflow(w)
	if err := w.Validate(); err != nil {
		return nil, err
	}
	return &WorkflowHistory{versions: []WorkflowVersion{{Revision: 1, Hash: HashWorkflow(w), RecordedAt: now, CreatedAt: now, Definition: w}}}, nil
}

// RestoreWorkflowHistory rebuilds a history from recorded revisions, oldest first. It refuses a
// gap, a changed id, a hash mismatch or an invalid definition.
func RestoreWorkflowHistory(versions []WorkflowVersion) (*WorkflowHistory, error) {
	if len(versions) == 0 {
		return nil, invalid("a workflow history needs at least one revision")
	}
	h := &WorkflowHistory{}
	for i, v := range versions {
		v.Definition = cloneWorkflow(v.Definition)
		if v.Revision != i+1 || v.Definition.ID != versions[0].Definition.ID || v.RecordedAt.IsZero() || v.CreatedAt.IsZero() {
			return nil, invalid("workflow history is not a gap-free sequence of one id")
		}
		if v.Hash != HashWorkflow(v.Definition) {
			return nil, invalid("workflow %s revision %d does not match its hash", v.Definition.ID, v.Revision)
		}
		if err := v.Definition.Validate(); err != nil {
			return nil, err
		}
		h.versions = append(h.versions, v)
	}
	return h, nil
}

func (h *WorkflowHistory) ID() string { return h.versions[0].Definition.ID }

func (h *WorkflowHistory) Head() WorkflowVersion {
	v := h.versions[len(h.versions)-1]
	v.Definition = cloneWorkflow(v.Definition)
	return v
}

func (h *WorkflowHistory) Versions() []WorkflowVersion {
	out := make([]WorkflowVersion, len(h.versions))
	for i, v := range h.versions {
		v.Definition = cloneWorkflow(v.Definition)
		out[i] = v
	}
	return out
}

func (h *WorkflowHistory) guard(expected int) error {
	if h.Head().Deleted {
		return fmt.Errorf("%w: workflow %s", ErrDeleted, h.ID())
	}
	if head := len(h.versions); expected != head {
		return fmt.Errorf("%w: workflow %s is at revision %d, edit was made against %d", ErrConflict, h.ID(), head, expected)
	}
	return nil
}

// Update applies a patch made against revision expected; see Replace.
func (h *WorkflowHistory) Update(expected int, p WorkflowPatch, now time.Time) (WorkflowVersion, bool, error) {
	if err := h.guard(expected); err != nil {
		return WorkflowVersion{}, false, err
	}
	if p.Empty() {
		return WorkflowVersion{}, false, invalid("patch sets no field")
	}
	return h.Replace(expected, p.Apply(h.Head().Definition), now)
}

// Replace records next as the new definition, made against revision expected. Unchanged content
// returns the head and false.
func (h *WorkflowHistory) Replace(expected int, next Workflow, now time.Time) (WorkflowVersion, bool, error) {
	if err := h.guard(expected); err != nil {
		return WorkflowVersion{}, false, err
	}
	head := h.Head()
	if next.ID != head.Definition.ID {
		return WorkflowVersion{}, false, invalid("workflow id is immutable")
	}
	next = cloneWorkflow(next)
	if err := next.Validate(); err != nil {
		return WorkflowVersion{}, false, err
	}
	hash := HashWorkflow(next)
	if hash == head.Hash {
		return head, false, nil
	}
	v := WorkflowVersion{Revision: len(h.versions) + 1, Hash: hash, RecordedAt: now, CreatedAt: head.CreatedAt, Definition: next}
	h.versions = append(h.versions, v)
	return h.Head(), true, nil
}

// Delete appends a tombstone made against revision expected.
func (h *WorkflowHistory) Delete(expected int, now time.Time) error {
	if err := h.guard(expected); err != nil {
		return err
	}
	head := h.Head()
	head.Revision, head.RecordedAt, head.Deleted = len(h.versions)+1, now, true
	h.versions = append(h.versions, head)
	return nil
}

// Recreate brings a deleted Workflow back as a further revision; expected is the tombstone's.
func (h *WorkflowHistory) Recreate(expected int, w Workflow, now time.Time) (WorkflowVersion, error) {
	if head := len(h.versions); expected != head {
		return WorkflowVersion{}, fmt.Errorf("%w: workflow %s is at revision %d, edit was made against %d", ErrConflict, h.ID(), head, expected)
	}
	if !h.Head().Deleted {
		return WorkflowVersion{}, invalid("workflow %s is not deleted", h.ID())
	}
	if w.ID != h.ID() {
		return WorkflowVersion{}, invalid("workflow id is immutable")
	}
	w = cloneWorkflow(w)
	if err := w.Validate(); err != nil {
		return WorkflowVersion{}, err
	}
	h.versions = append(h.versions, WorkflowVersion{Revision: len(h.versions) + 1, Hash: HashWorkflow(w), RecordedAt: now, CreatedAt: now, Definition: w})
	return h.Head(), nil
}
