package fakes

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

var _ ports.AgentStore = (*AgentStore)(nil)

// AgentStore is the in-memory ports.AgentStore. Its change Events go to journal, the fake
// ExecutionStore that serves ReadEvents, so one Project cursor orders both.
type AgentStore struct {
	mu      sync.Mutex
	journal *ExecutionStore
	hist    map[domain.ProjectKey]map[string][]domain.AgentVersion
}

func NewAgentStore(journal *ExecutionStore) *AgentStore {
	return &AgentStore{journal: journal, hist: map[domain.ProjectKey]map[string][]domain.AgentVersion{}}
}

func (s *AgentStore) AgentHistory(_ context.Context, project domain.ProjectKey, id string) ([]domain.AgentVersion, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.hist[project][id]
	if len(h) == 0 {
		return nil, domain.ErrNotFound
	}
	return clone(h), nil
}

func (s *AgentStore) AgentHeads(_ context.Context, project domain.ProjectKey) ([]domain.AgentVersion, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.AgentVersion{}
	for _, h := range s.hist[project] {
		out = append(out, clone(h[len(h)-1]))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Definition.ID < out[j].Definition.ID })
	return out, nil
}

func (s *AgentStore) AppendAgent(_ context.Context, project domain.ProjectKey, v domain.AgentVersion, change domain.ChangeEvent) error {
	if err := ports.ValidAgentAppend(project, v, change); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.hist[project][v.Definition.ID]
	if v.Revision != len(h)+1 {
		return fmt.Errorf("%w: agent %s is at revision %d", domain.ErrConflict, v.Definition.ID, len(h))
	}
	if s.hist[project] == nil {
		s.hist[project] = map[string][]domain.AgentVersion{}
	}
	s.hist[project][v.Definition.ID] = append(h, clone(v))
	s.journal.appendChanges(string(project), []domain.ChangeEvent{change})
	return nil
}

// appendChanges records committed changes in the Project journal (ADR-0074 §1).
func (s *ExecutionStore) appendChanges(project string, changes []domain.ChangeEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.appendChangesLocked(project, changes)
}

func (s *ExecutionStore) appendChangesLocked(project string, changes []domain.ChangeEvent) {
	for _, c := range changes {
		c := clone(c)
		s.stream[project] = append(s.stream[project], recordedEvent{
			event: domain.StreamEvent{ProjectID: project, Seq: int64(len(s.stream[project])) + 1, Change: &c},
			at:    time.Now().UTC(),
		})
	}
}
