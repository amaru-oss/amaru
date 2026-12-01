package fakes

import (
	"context"
	"fmt"
	"sync"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

var _ ports.WorkStore = (*WorkStore)(nil)

// WorkStore is the in-memory ports.WorkStore. Its command records and change Events go to the
// fake journal, so Command reads the same namespace as the ExecutionStore's.
type WorkStore struct {
	mu       sync.Mutex
	journal  *ExecutionStore
	work     map[domain.ProjectKey]ports.WorkState
	prefixes map[domain.ProjectKey]string
	lastItem map[domain.ProjectKey]int
	ids      map[string]domain.ProjectKey // every Package and Item id in the Instance
	counter  int64
}

func NewWorkStore(journal *ExecutionStore) *WorkStore {
	return &WorkStore{journal: journal, work: map[domain.ProjectKey]ports.WorkState{},
		prefixes: map[domain.ProjectKey]string{}, lastItem: map[domain.ProjectKey]int{}, ids: map[string]domain.ProjectKey{}}
}

// SetPrefixCounter sets the Instance prefix counter, so tests can reach its end.
func (s *WorkStore) SetPrefixCounter(n int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counter = n
}

// SetLastItem sets a Project's last Item number, so tests can reach its end.
func (s *WorkStore) SetLastItem(project domain.ProjectKey, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastItem[project] = n
}

func (s *WorkStore) Command(ctx context.Context, name, key string) (domain.CommandRecord, error) {
	return s.journal.Command(ctx, name, key)
}

func (s *WorkStore) Work(_ context.Context, project domain.ProjectKey) (ports.WorkState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.work[project]
	return ports.WorkState{Packages: cloneSlice(st.Packages), Items: cloneSlice(st.Items)}, nil
}

func (s *WorkStore) MutateWork(_ context.Context, project domain.ProjectKey, allocate bool, decide func(ports.WorkState) (ports.WorkWrite, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.work[project]
	state := ports.WorkState{Packages: cloneSlice(st.Packages), Items: cloneSlice(st.Items)}
	prefix, counter, number := s.prefixes[project], s.counter, s.lastItem[project]+1
	if allocate {
		var err error
		if prefix == "" {
			counter++
			if prefix, err = domain.WorkPrefix(counter); err != nil {
				return err
			}
		}
		if number > domain.MaxWorkItemNumber {
			return fmt.Errorf("%w: work item numbers of the Project", domain.ErrExhausted)
		}
		if state.NextKey, err = domain.NewWorkKey(prefix, number); err != nil {
			return err
		}
	}
	w, err := decide(state)
	if err != nil {
		return err
	}
	w = clone(w)
	next, err := ports.CheckWorkWrite(project, state, allocate, w)
	if err != nil {
		return err
	}
	id := w.Change.ResourceID
	if owner, ok := s.ids[id]; ok && owner != project {
		return fmt.Errorf("%w: work id %s", domain.ErrExists, id)
	}
	if err := s.journal.recordWithChanges(w.Command, string(project), []domain.ChangeEvent{w.Change}); err != nil {
		return err
	}
	s.ids[id] = project
	if allocate {
		s.prefixes[project], s.counter, s.lastItem[project] = prefix, counter, number
	}
	s.work[project] = next
	return nil
}

func cloneSlice[T any](s []T) []T {
	if len(s) == 0 {
		return nil
	}
	return clone(s)
}

// recordWithChanges stores rec and appends changes to the Project journal under one lock, or
// returns domain.ErrDuplicateCommand and stores nothing.
func (s *ExecutionStore) recordWithChanges(rec domain.CommandRecord, project string, changes []domain.ChangeEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := [2]string{rec.Name, rec.Key}
	if _, ok := s.cmds[k]; ok {
		return fmt.Errorf("%w: %s %q", domain.ErrDuplicateCommand, rec.Name, rec.Key)
	}
	s.cmds[k] = clone(rec)
	s.appendChangesLocked(project, changes)
	return nil
}
