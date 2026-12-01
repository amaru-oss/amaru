package coordinator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

// The Work commands follow ADR-0070, with the field mappings of ADR-0076. Every mutation takes an
// idempotency key and is decided on the Project's serialized Work state (ports.WorkStore). The
// order is:
//
//  1. ProjectAccess authorizes the Project.
//  2. The request is validated and normalized, and its fingerprint computed: actor, Project,
//     target, expected version and every consequential field.
//  3. The target (an Item or Package to update, the Package of a new Item) must exist in the
//     Project, so a replay never discloses an outcome about another Project's Work.
//  4. A recorded (command, key) returns its original outcome, or conflict for another request.
//  5. Otherwise the version, the transition, the dependencies and any workflowId are checked, and
//     the record, the outcome and one work.*.changed Event commit together.

// Command names of the Work operations (ADR-0058 namespace).
const (
	CmdCreateWorkPackage = "work.package.create"
	CmdUpdateWorkPackage = "work.package.update"
	CmdCreateWorkItem    = "work.item.create"
	CmdUpdateWorkItem    = "work.item.update"
)

// WorkflowLookup reads the live head of a Project Workflow after a rescan, as getWorkflow does;
// a deleted or unknown Workflow is ErrNotFound. *WorkflowDefinitions implements it.
type WorkflowLookup interface {
	GetWorkflow(ctx context.Context, project domain.ProjectKey, id string) (domain.WorkflowVersion, error)
}

// WorkService runs the Work commands and reads. It trusts its caller for authority: public
// callers go through ProjectAccess.
type WorkService struct {
	store     ports.WorkStore
	workflows WorkflowLookup
	now       func() time.Time
	newID     func() string
}

// NewWorkService needs the authoritative WorkStore and the Workflow lookup of the same Instance.
// newID may be nil for random ULIDs.
func NewWorkService(store ports.WorkStore, workflows WorkflowLookup, now func() time.Time, newID func() string) (*WorkService, error) {
	if store == nil || workflows == nil || now == nil {
		return nil, fmt.Errorf("%w: the Work service needs a store, a Workflow lookup and a clock", domain.ErrInvalid)
	}
	if newID == nil {
		newID = randomULID
	}
	return &WorkService{store: store, workflows: workflows, now: now, newID: newID}, nil
}

// CreateWorkPackageRequest is CreateWorkPackage; an absent summary is empty.
type CreateWorkPackageRequest struct {
	Key     string
	Title   string
	Summary string
}

// WorkPackagePatch is UpdateWorkPackage's patch: nil keeps a field.
type WorkPackagePatch struct {
	Title   *string                   `json:"title,omitempty"`
	Summary *string                   `json:"summary,omitempty"`
	Status  *domain.WorkPackageStatus `json:"status,omitempty"`
}

func (p WorkPackagePatch) empty() bool { return p.Title == nil && p.Summary == nil && p.Status == nil }

type UpdateWorkPackageRequest struct {
	Key             string
	ID              string
	ExpectedVersion int
	Patch           WorkPackagePatch
}

// CreateWorkItemRequest is CreateWorkItem. A nil Owner means {"kind":"human"}; absent text and
// dependencies are empty, and an empty WorkflowID is no link (ADR-0070 §1, ADR-0076 §2).
type CreateWorkItemRequest struct {
	Key        string
	PackageID  string
	Title      string
	Intent     string
	Owner      *domain.WorkOwner
	DependsOn  []string
	WorkflowID string
}

// WorkItemPatch is UpdateWorkItem's patch: nil keeps a field, an empty DependsOn clears the
// dependencies and an empty WorkflowID clears the link. ReopenReason is required exactly for
// done → in_progress and is trimmed (ADR-0070 §3).
type WorkItemPatch struct {
	Title         *string                `json:"title,omitempty"`
	Intent        *string                `json:"intent,omitempty"`
	Status        *domain.WorkItemStatus `json:"status,omitempty"`
	BlockedReason *string                `json:"blockedReason,omitempty"`
	Owner         *domain.WorkOwner      `json:"owner,omitempty"`
	DependsOn     *[]string              `json:"dependsOn,omitempty"`
	WorkflowID    *string                `json:"workflowId,omitempty"`
	ReopenReason  *string                `json:"reopenReason,omitempty"`
}

func (p WorkItemPatch) empty() bool {
	return p.Title == nil && p.Intent == nil && p.Status == nil && p.BlockedReason == nil && p.Owner == nil &&
		p.DependsOn == nil && p.WorkflowID == nil && p.ReopenReason == nil
}

type UpdateWorkItemRequest struct {
	Key             string
	ID              string
	ExpectedVersion int
	Patch           WorkItemPatch
}

// workChange is the work.*.changed data (ADR-0074 §2, ADR-0076 §4).
type workChange struct {
	ID                  string    `json:"id"`
	PackageID           string    `json:"packageId,omitempty"`
	Change              string    `json:"change"`
	Version             int       `json:"version"`
	Status              string    `json:"status"`
	PreviousStatus      string    `json:"previousStatus,omitempty"`
	ReopenReason        string    `json:"reopenReason,omitempty"`
	RegressedDependents []string  `json:"regressedDependents,omitempty"`
	Actor               workActor `json:"actor"`
}

// workActor is the authenticated human. No label is derived from a credential (ADR-0070 §1).
type workActor struct {
	Kind string `json:"kind"`
}

func invalidf(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{domain.ErrInvalid}, args...)...)
}

// Work returns the Project's committed Work.
func (s *WorkService) Work(ctx context.Context, project domain.ProjectKey) (ports.WorkState, error) {
	return s.store.Work(ctx, project)
}

// Packages returns the Project's Work Packages, ordered by id.
func (s *WorkService) Packages(ctx context.Context, project domain.ProjectKey) ([]domain.WorkPackage, error) {
	st, err := s.store.Work(ctx, project)
	return orEmpty(st.Packages), err
}

// Package returns one Work Package of the Project; another Project's is ErrNotFound.
func (s *WorkService) Package(ctx context.Context, project domain.ProjectKey, id string) (domain.WorkPackage, error) {
	st, err := s.store.Work(ctx, project)
	if err != nil {
		return domain.WorkPackage{}, err
	}
	return find(st.Packages, id, func(p domain.WorkPackage) string { return p.ID }, "work package")
}

// Items returns the Project's Work Items, ordered by id; a non-empty packageID keeps that
// Package's, and must name a Package of the Project.
func (s *WorkService) Items(ctx context.Context, project domain.ProjectKey, packageID string) ([]domain.WorkItem, error) {
	st, err := s.store.Work(ctx, project)
	if err != nil || packageID == "" {
		return orEmpty(st.Items), err
	}
	if _, err := find(st.Packages, packageID, func(p domain.WorkPackage) string { return p.ID }, "work package"); err != nil {
		return nil, err
	}
	out := []domain.WorkItem{}
	for _, it := range st.Items {
		if it.PackageID == packageID {
			out = append(out, it)
		}
	}
	return out, nil
}

// Item returns one Work Item of the Project; another Project's is ErrNotFound.
func (s *WorkService) Item(ctx context.Context, project domain.ProjectKey, id string) (domain.WorkItem, error) {
	st, err := s.store.Work(ctx, project)
	if err != nil {
		return domain.WorkItem{}, err
	}
	return find(st.Items, id, func(i domain.WorkItem) string { return i.ID }, "work item")
}

// CreatePackage creates a planned Work Package. replayed is true when the key was used before
// with the same request.
func (s *WorkService) CreatePackage(ctx context.Context, project domain.ProjectKey, by domain.Principal, req CreateWorkPackageRequest) (domain.WorkPackage, bool, error) {
	if !validCommandKey(req.Key) {
		return domain.WorkPackage{}, false, invalidf("idempotencyKey is required")
	}
	fp, err := fingerprint(struct {
		Actor, Project, Title, Summary string
	}{by.ID, string(project), req.Title, req.Summary})
	if err != nil {
		return domain.WorkPackage{}, false, err
	}
	return command(ctx, s, project, CmdCreateWorkPackage, req.Key, fp, false, func(st ports.WorkState, now time.Time) (domain.WorkPackage, ports.WorkWrite, error) {
		p := domain.WorkPackage{ID: s.newID(), Title: req.Title, Summary: req.Summary, Status: domain.WPPlanned, Version: 1, CreatedAt: now, UpdatedAt: now}
		if err := p.Validate(); err != nil {
			return p, ports.WorkWrite{}, err
		}
		w := ports.WorkWrite{Package: &p}
		if err := s.changeWrite(&w, req.Key, now, workChange{ID: p.ID, Change: "created", Version: 1, Status: string(p.Status)}); err != nil {
			return p, w, err
		}
		return p, w, nil
	})
}

// UpdatePackage applies a patch made against ExpectedVersion. Only a human sets a status.
func (s *WorkService) UpdatePackage(ctx context.Context, project domain.ProjectKey, by domain.Principal, req UpdateWorkPackageRequest) (domain.WorkPackage, bool, error) {
	if !validCommandKey(req.Key) || req.ExpectedVersion < 1 || req.Patch.empty() {
		return domain.WorkPackage{}, false, invalidf("an update needs idempotencyKey, expectedVersion and a change")
	}
	if _, err := s.Package(ctx, project, req.ID); err != nil {
		return domain.WorkPackage{}, false, err
	}
	fp, err := fingerprint(struct {
		Actor, Project, Target string
		Expected               int
		Patch                  WorkPackagePatch
	}{by.ID, string(project), req.ID, req.ExpectedVersion, req.Patch})
	if err != nil {
		return domain.WorkPackage{}, false, err
	}
	return command(ctx, s, project, CmdUpdateWorkPackage, req.Key, fp, false, func(st ports.WorkState, now time.Time) (domain.WorkPackage, ports.WorkWrite, error) {
		cur, err := find(st.Packages, req.ID, func(p domain.WorkPackage) string { return p.ID }, "work package")
		if err != nil {
			return cur, ports.WorkWrite{}, err
		}
		if cur.Version != req.ExpectedVersion {
			return cur, ports.WorkWrite{}, fmt.Errorf("%w: work package %s is at version %d", domain.ErrConflict, cur.ID, cur.Version)
		}
		next := cur
		p := req.Patch
		if p.Title != nil {
			next.Title = *p.Title
		}
		if p.Summary != nil {
			next.Summary = *p.Summary
		}
		if p.Status != nil && *p.Status != cur.Status {
			if !p.Status.Valid() {
				return next, ports.WorkWrite{}, invalidf("invalid package status %q", *p.Status)
			}
			if err := next.SetStatus(now, *p.Status, domain.Actor{Kind: domain.ActorHuman}); err != nil {
				return next, ports.WorkWrite{}, err
			}
		}
		next.Version, next.UpdatedAt = cur.Version+1, now
		if err := next.Validate(); err != nil {
			return next, ports.WorkWrite{}, err
		}
		c := workChange{ID: next.ID, Change: "updated", Version: next.Version, Status: string(next.Status)}
		if next.Status != cur.Status {
			c.PreviousStatus = string(cur.Status)
		}
		w := ports.WorkWrite{Package: &next}
		if err := s.changeWrite(&w, req.Key, now, c); err != nil {
			return next, w, err
		}
		return next, w, nil
	})
}

// CreateItem creates a todo Work Item with the Project's next display key.
func (s *WorkService) CreateItem(ctx context.Context, project domain.ProjectKey, by domain.Principal, req CreateWorkItemRequest) (domain.WorkItem, bool, error) {
	if !validCommandKey(req.Key) {
		return domain.WorkItem{}, false, invalidf("idempotencyKey is required")
	}
	owner := domain.WorkOwner{Kind: domain.OwnerHuman}
	if req.Owner != nil {
		owner = *req.Owner
	}
	deps := slices.Clone(req.DependsOn)
	if deps == nil {
		deps = []string{}
	}
	if _, err := s.Package(ctx, project, req.PackageID); err != nil {
		return domain.WorkItem{}, false, err
	}
	fp, err := fingerprint(struct {
		Actor, Project, Package, Title, Intent string
		Owner                                  domain.WorkOwner
		DependsOn                              []string
		WorkflowID                             string
	}{by.ID, string(project), req.PackageID, req.Title, req.Intent, owner, deps, req.WorkflowID})
	if err != nil {
		return domain.WorkItem{}, false, err
	}
	return command(ctx, s, project, CmdCreateWorkItem, req.Key, fp, true, func(st ports.WorkState, now time.Time) (domain.WorkItem, ports.WorkWrite, error) {
		it := domain.WorkItem{ID: s.newID(), Key: st.NextKey, PackageID: req.PackageID, Title: req.Title, Intent: req.Intent,
			Status: domain.WITodo, Owner: owner, WorkflowID: req.WorkflowID, Version: 1, CreatedAt: now, UpdatedAt: now}
		if err := it.Validate(); err != nil {
			return it, ports.WorkWrite{}, err
		}
		if err := it.SetDependsOn(now, deps, st.Items); err != nil {
			return it, ports.WorkWrite{}, err
		}
		if len(it.DependsOn) == 0 {
			it.DependsOn = nil
		}
		w := ports.WorkWrite{Item: &it}
		if err := s.changeWrite(&w, req.Key, now, workChange{ID: it.ID, PackageID: it.PackageID, Change: "created", Version: 1, Status: string(it.Status)}); err != nil {
			return it, w, err
		}
		return it, w, nil
	}, req.WorkflowID)
}

// UpdateItem applies a patch made against ExpectedVersion, as the authenticated human.
// Dependencies change before the status, so a start is checked against the new graph.
func (s *WorkService) UpdateItem(ctx context.Context, project domain.ProjectKey, by domain.Principal, req UpdateWorkItemRequest) (domain.WorkItem, bool, error) {
	if !validCommandKey(req.Key) || req.ExpectedVersion < 1 || req.Patch.empty() {
		return domain.WorkItem{}, false, invalidf("an update needs idempotencyKey, expectedVersion and a change")
	}
	p := req.Patch
	if p.ReopenReason != nil {
		trimmed := strings.TrimSpace(*p.ReopenReason)
		if trimmed == "" || utf8.RuneCountInString(trimmed) > domain.MaxReason {
			return domain.WorkItem{}, false, invalidf("reopenReason must hold 1 to %d characters", domain.MaxReason)
		}
		p.ReopenReason = &trimmed
	}
	if _, err := s.Item(ctx, project, req.ID); err != nil {
		return domain.WorkItem{}, false, err
	}
	fp, err := fingerprint(struct {
		Actor, Project, Target string
		Expected               int
		Patch                  WorkItemPatch
	}{by.ID, string(project), req.ID, req.ExpectedVersion, p})
	if err != nil {
		return domain.WorkItem{}, false, err
	}
	link := ""
	if p.WorkflowID != nil {
		link = *p.WorkflowID
	}
	return command(ctx, s, project, CmdUpdateWorkItem, req.Key, fp, false, func(st ports.WorkState, now time.Time) (domain.WorkItem, ports.WorkWrite, error) {
		cur, err := find(st.Items, req.ID, func(i domain.WorkItem) string { return i.ID }, "work item")
		if err != nil {
			return cur, ports.WorkWrite{}, err
		}
		if cur.Version != req.ExpectedVersion {
			return cur, ports.WorkWrite{}, fmt.Errorf("%w: work item %s is at version %d", domain.ErrConflict, cur.ID, cur.Version)
		}
		next, err := applyItemPatch(cur, p, st.Items, now)
		if err != nil {
			return next, ports.WorkWrite{}, err
		}
		c := workChange{ID: next.ID, PackageID: next.PackageID, Change: "updated", Version: next.Version, Status: string(next.Status)}
		if next.Status != cur.Status {
			c.PreviousStatus = string(cur.Status)
		}
		if cur.Status == domain.WIDone && next.Status == domain.WIInProgress {
			c.ReopenReason = *p.ReopenReason
			for _, it := range st.Items {
				if it.ID != next.ID && it.Status == domain.WIInProgress && slices.Contains(it.DependsOn, next.ID) {
					c.RegressedDependents = append(c.RegressedDependents, it.ID)
				}
			}
		}
		w := ports.WorkWrite{Item: &next}
		if err := s.changeWrite(&w, req.Key, now, c); err != nil {
			return next, w, err
		}
		return next, w, nil
	}, link)
}

// applyItemPatch returns cur with p applied, version incremented, under the domain rules.
func applyItemPatch(cur domain.WorkItem, p WorkItemPatch, items []domain.WorkItem, now time.Time) (domain.WorkItem, error) {
	next := cur
	next.DependsOn = slices.Clone(cur.DependsOn)
	if p.Title != nil {
		next.Title = *p.Title
	}
	if p.Intent != nil {
		next.Intent = *p.Intent
	}
	if p.Owner != nil {
		next.Owner = *p.Owner
	}
	if p.WorkflowID != nil {
		next.WorkflowID = *p.WorkflowID
	}
	if p.DependsOn != nil {
		if err := next.SetDependsOn(now, *p.DependsOn, items); err != nil {
			return next, err
		}
	}
	to := cur.Status
	if p.Status != nil {
		if !p.Status.Valid() {
			return next, invalidf("invalid item status %q", *p.Status)
		}
		to = *p.Status
	}
	reopen := cur.Status == domain.WIDone && to == domain.WIInProgress
	switch {
	case reopen && p.ReopenReason == nil:
		return next, invalidf("reopenReason is required to reopen a done work item")
	case !reopen && p.ReopenReason != nil:
		return next, invalidf("reopenReason is only for reopening a done work item")
	case p.BlockedReason != nil && to != domain.WIBlocked:
		return next, invalidf("blockedReason is only allowed while status is blocked")
	}
	switch {
	case to != cur.Status:
		reason := ""
		if p.BlockedReason != nil {
			reason = *p.BlockedReason
		}
		if reopen {
			reason = *p.ReopenReason
		}
		graph := make([]domain.WorkItem, 0, len(items))
		for _, it := range items {
			if it.ID == next.ID {
				it = next
			}
			graph = append(graph, it)
		}
		if err := next.SetStatus(now, to, domain.Actor{Kind: domain.ActorHuman}, reason, graph); err != nil {
			return next, err
		}
	case p.BlockedReason != nil:
		next.BlockedReason = *p.BlockedReason
	}
	if len(next.DependsOn) == 0 {
		next.DependsOn = nil
	}
	next.Version, next.UpdatedAt = cur.Version+1, now
	return next, next.Validate()
}

func (s *WorkService) changeWrite(w *ports.WorkWrite, key string, now time.Time, c workChange) error {
	c.Actor = workActor{Kind: "human"}
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	typ, resource := domain.ChangeWorkItem, ports.WorkItemResource
	if w.Package != nil {
		typ, resource = domain.ChangeWorkPackage, ports.WorkPackageResource
	}
	w.Change = domain.ChangeEvent{Type: typ, ResourceType: resource, ResourceID: c.ID, CorrelationID: key, At: now, Data: data}
	return nil
}

// command replays a recorded outcome or runs decide under the Project's Work lock and records
// its outcome. link is the workflowId the command sets, checked before the write (ADR-0076 §2).
func command[T any](ctx context.Context, s *WorkService, project domain.ProjectKey, name, key, fp string, allocate bool,
	decide func(ports.WorkState, time.Time) (T, ports.WorkWrite, error), link ...string) (T, bool, error) {
	var zero T
	// Two passes: the second only runs when another request with the same key committed between
	// our lookup and our write, and then the lookup finds it.
	for range 2 {
		if out, found, err := replay[T](ctx, s.store, name, key, fp); err != nil || found {
			return out, found, err
		}
		for _, id := range link {
			if id == "" {
				continue
			}
			if _, err := s.workflows.GetWorkflow(ctx, project, id); errors.Is(err, domain.ErrNotFound) {
				return zero, false, invalidf("workflowId %q names no Workflow of this Project", id)
			} else if err != nil {
				return zero, false, err
			}
		}
		var out T
		err := s.store.MutateWork(ctx, project, allocate, func(st ports.WorkState) (ports.WorkWrite, error) {
			now := s.now().UTC().Truncate(time.Microsecond)
			rec, w, err := decide(st, now)
			if err != nil {
				return ports.WorkWrite{}, err
			}
			result, err := json.Marshal(rec)
			if err != nil {
				return ports.WorkWrite{}, fmt.Errorf("encode outcome: %w", err)
			}
			w.Command = domain.CommandRecord{Name: name, Key: key, Fingerprint: fp, Result: result, At: now}
			out = rec
			return w, nil
		})
		if errors.Is(err, domain.ErrDuplicateCommand) {
			continue
		}
		return out, false, err
	}
	return zero, false, fmt.Errorf("%s %q: command record vanished after a duplicate", name, key)
}

func find[T any](list []T, id string, idOf func(T) string, what string) (T, error) {
	for _, v := range list {
		if idOf(v) == id {
			return v, nil
		}
	}
	var zero T
	return zero, fmt.Errorf("%w: %s %s", domain.ErrNotFound, what, id)
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
