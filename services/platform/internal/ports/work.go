package ports

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

// WorkState is one committed snapshot of a Project's Work, ordered by id. NextKey is the display
// key the next created Work Item takes; it is set only inside MutateWork when allocation was asked.
type WorkState struct {
	Packages []domain.WorkPackage
	Items    []domain.WorkItem
	NextKey  domain.WorkKey
}

// WorkWrite is one Work mutation (ADR-0070 §5): exactly one Package or Item, the command outcome
// and the typed change Event, committed together or not at all.
//
// A Package or Item with Version 1 is created; any other Version updates the stored record, which
// must be at Version-1. Ids, keys, Packages and creation times never change on update.
type WorkWrite struct {
	Command domain.CommandRecord
	Package *domain.WorkPackage
	Item    *domain.WorkItem
	Change  domain.ChangeEvent
}

// WorkStore is the authoritative store of Work Packages and Work Items (ADR-0070), keyed by the
// Project that owns them. Command outcomes share the Instance command namespace (ADR-0058), so
// Command reads the same records as the ExecutionStore's.
type WorkStore interface {
	CommandReader
	// Work returns a committed snapshot of the Project's Work. An unknown Project has none.
	Work(ctx context.Context, project domain.ProjectKey) (WorkState, error)
	// MutateWork serializes every Work write of the Project (ADR-0070 §1, §5). It reads the
	// committed state, passes it to decide, checks the returned write with CheckWorkWrite and
	// commits it. When decide fails, nothing is written and its error is returned.
	//
	// allocate says that decide creates a Work Item: the store reserves the Project's prefix if it
	// has none, and sets NextKey. A reservation is kept only if the creation commits. A used-up
	// prefix counter or Item number range is domain.ErrExhausted, before decide runs.
	//
	// A command record whose (Name, Key) is stored makes the whole write fail with
	// domain.ErrDuplicateCommand.
	MutateWork(ctx context.Context, project domain.ProjectKey, allocate bool, decide func(WorkState) (WorkWrite, error)) error
}

// Change resource types of Work Events.
const (
	WorkPackageResource = "work_package"
	WorkItemResource    = "work_item"
)

// CheckWorkWrite checks w against the locked state of project, as every WorkStore must before
// writing, and returns the state after it. It enforces what storage owns: shape, versions,
// immutable fields, key allocation, the Package of an Item, and the dependency graph of the
// Project (existence, no cycle). Status rules and actors belong to the command.
func CheckWorkWrite(project domain.ProjectKey, state WorkState, allocate bool, w WorkWrite) (WorkState, error) {
	if !project.Valid() {
		return WorkState{}, fmt.Errorf("%w: work needs a Project", domain.ErrInvalid)
	}
	if err := w.Command.Valid(); err != nil {
		return WorkState{}, err
	}
	if err := w.Change.Validate(); err != nil {
		return WorkState{}, err
	}
	if (w.Package == nil) == (w.Item == nil) {
		return WorkState{}, fmt.Errorf("%w: a work write holds exactly one Package or Item", domain.ErrInvalid)
	}
	if allocate != (w.Item != nil && w.Item.Version == 1) {
		return WorkState{}, fmt.Errorf("%w: key allocation is for creating a Work Item", domain.ErrInvalid)
	}
	next := WorkState{Packages: slices.Clone(state.Packages), Items: slices.Clone(state.Items)}
	if p := w.Package; p != nil {
		if err := p.Validate(); err != nil {
			return WorkState{}, err
		}
		if err := checkWorkChange(w.Change, domain.ChangeWorkPackage, WorkPackageResource, p.ID); err != nil {
			return WorkState{}, err
		}
		i := slices.IndexFunc(next.Packages, func(s domain.WorkPackage) bool { return s.ID == p.ID })
		if err := checkVersion("work package", p.ID, p.Version, i, func() (int, bool) {
			s := next.Packages[i]
			return s.Version, s.CreatedAt.Equal(p.CreatedAt)
		}, p.CreatedAt.IsZero() || p.UpdatedAt.IsZero()); err != nil {
			return WorkState{}, err
		}
		next.Packages = put(next.Packages, i, *p, func(a, b domain.WorkPackage) int { return strings.Compare(a.ID, b.ID) })
		return next, nil
	}
	it := w.Item
	if err := it.Validate(); err != nil {
		return WorkState{}, err
	}
	if err := checkWorkChange(w.Change, domain.ChangeWorkItem, WorkItemResource, it.ID); err != nil {
		return WorkState{}, err
	}
	if !slices.ContainsFunc(next.Packages, func(p domain.WorkPackage) bool { return p.ID == it.PackageID }) {
		return WorkState{}, fmt.Errorf("%w: work package %s", domain.ErrNotFound, it.PackageID)
	}
	i := slices.IndexFunc(next.Items, func(s domain.WorkItem) bool { return s.ID == it.ID })
	if err := checkVersion("work item", it.ID, it.Version, i, func() (int, bool) {
		s := next.Items[i]
		return s.Version, s.Key == it.Key && s.PackageID == it.PackageID && s.CreatedAt.Equal(it.CreatedAt)
	}, it.CreatedAt.IsZero() || it.UpdatedAt.IsZero()); err != nil {
		return WorkState{}, err
	}
	if it.Version == 1 && it.Key != state.NextKey {
		return WorkState{}, fmt.Errorf("%w: work item key %q is not the allocated %q", domain.ErrInvalid, it.Key, state.NextKey)
	}
	next.Items = put(next.Items, i, *it, func(a, b domain.WorkItem) int { return strings.Compare(a.ID, b.ID) })
	if err := domain.ValidateDependencies(next.Items); err != nil {
		return WorkState{}, err
	}
	return next, nil
}

func checkWorkChange(c domain.ChangeEvent, typ, resource, id string) error {
	if c.Type != typ || c.ResourceType != resource || c.ResourceID != id {
		return fmt.Errorf("%w: change Event does not describe %s %s", domain.ErrInvalid, resource, id)
	}
	return nil
}

// checkVersion applies the create/update rule to a record found at index i (-1 when absent).
// stored returns the stored version and whether the immutable fields are unchanged.
func checkVersion(what, id string, version, i int, stored func() (int, bool), noTimes bool) error {
	switch {
	case version < 1 || noTimes:
		return fmt.Errorf("%w: %s %s needs a version and its times", domain.ErrInvalid, what, id)
	case version == 1 && i >= 0:
		return fmt.Errorf("%w: %s %s", domain.ErrExists, what, id)
	case version == 1:
		return nil
	case i < 0:
		return fmt.Errorf("%w: %s %s", domain.ErrNotFound, what, id)
	}
	v, same := stored()
	if v != version-1 {
		return fmt.Errorf("%w: %s %s is at version %d", domain.ErrConflict, what, id, v)
	}
	if !same {
		return fmt.Errorf("%w: %s %s changed an immutable field", domain.ErrInvalid, what, id)
	}
	return nil
}

func put[T any](s []T, i int, v T, cmp func(a, b T) int) []T {
	if i >= 0 {
		s[i] = v
		return s
	}
	s = append(s, v)
	slices.SortFunc(s, cmp)
	return s
}
