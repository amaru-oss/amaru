package fakes

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/workflowdef"
)

var (
	_ ports.WorkflowStore = (*WorkflowStore)(nil)
	_ ports.WorkflowFiles = (*WorkflowFiles)(nil)
)

// WorkflowStore is the in-memory ports.WorkflowStore; its Events go to the fake journal.
type WorkflowStore struct {
	mu      sync.Mutex
	journal *ExecutionStore
	hist    map[domain.ProjectKey]map[string][]domain.WorkflowVersion
}

func NewWorkflowStore(journal *ExecutionStore) *WorkflowStore {
	return &WorkflowStore{journal: journal, hist: map[domain.ProjectKey]map[string][]domain.WorkflowVersion{}}
}

func (s *WorkflowStore) WorkflowHistory(_ context.Context, project domain.ProjectKey, id string) ([]domain.WorkflowVersion, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.hist[project][id]
	if len(h) == 0 {
		return nil, domain.ErrNotFound
	}
	return clone(h), nil
}

func (s *WorkflowStore) WorkflowHeads(_ context.Context, project domain.ProjectKey) ([]domain.WorkflowVersion, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []domain.WorkflowVersion{}
	for _, h := range s.hist[project] {
		out = append(out, clone(h[len(h)-1]))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Definition.ID < out[j].Definition.ID })
	return out, nil
}

func (s *WorkflowStore) AppendWorkflow(_ context.Context, project domain.ProjectKey, v domain.WorkflowVersion, change domain.ChangeEvent) error {
	if err := ports.ValidWorkflowAppend(project, v, change); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.hist[project][v.Definition.ID]
	if v.Revision != len(h)+1 {
		return fmt.Errorf("%w: workflow %s is at revision %d", domain.ErrConflict, v.Definition.ID, len(h))
	}
	if s.hist[project] == nil {
		s.hist[project] = map[string][]domain.WorkflowVersion{}
	}
	s.hist[project][v.Definition.ID] = append(h, clone(v))
	s.journal.appendChanges(string(project), []domain.ChangeEvent{change})
	return nil
}

// WorkflowFiles is an in-memory ports.WorkflowFiles; tests edit it to stand for edits on disk.
type WorkflowFiles struct {
	mu      sync.Mutex
	entries map[string]map[string]ports.WorkflowFile
	Fail    map[string]error
}

func NewWorkflowFiles() *WorkflowFiles {
	return &WorkflowFiles{entries: map[string]map[string]ports.WorkflowFile{}, Fail: map[string]error{}}
}

func (f *WorkflowFiles) set(root string, e ports.WorkflowFile) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.entries[root] == nil {
		f.entries[root] = map[string]ports.WorkflowFile{}
	}
	f.entries[root][e.ID] = e
}

// Put stands for a valid file edited on disk.
func (f *WorkflowFiles) Put(root string, w domain.Workflow) {
	src, err := workflowdef.Encode(w)
	if err != nil {
		panic(fmt.Sprintf("fake workflow file: %v", err)) // tests put only valid definitions here
	}
	f.set(root, ports.WorkflowFile{ID: w.ID, Workflow: clone(w), Source: src, Hash: hashOf(w)})
}

// PutInvalid stands for a present file that is not a valid definition.
func (f *WorkflowFiles) PutInvalid(root, id, content string) {
	f.set(root, ports.WorkflowFile{ID: id, Source: []byte(content), Hash: hashOf(content), Err: fmt.Errorf("%w: invalid test definition", domain.ErrInvalid)})
}

// Delete stands for a file removed on disk.
func (f *WorkflowFiles) Delete(root, id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.entries[root], id)
}

func (f *WorkflowFiles) failure(root string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Fail[root]
}

func (f *WorkflowFiles) ReadWorkflows(_ context.Context, root string) ([]ports.WorkflowFile, error) {
	if err := f.failure(root); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []ports.WorkflowFile{}
	for _, e := range f.entries[root] {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (f *WorkflowFiles) ReadWorkflow(_ context.Context, root, id string) (ports.WorkflowFile, bool, error) {
	if err := f.failure(root); err != nil {
		return ports.WorkflowFile{}, false, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	e, ok := f.entries[root][id]
	return e, ok, nil
}

func (f *WorkflowFiles) WriteWorkflow(_ context.Context, root string, w domain.Workflow) error {
	if err := f.failure(root); err != nil {
		return err
	}
	if err := w.Validate(); err != nil {
		return err
	}
	f.Put(root, w)
	return nil
}

func (f *WorkflowFiles) RemoveWorkflow(_ context.Context, root, id string) error {
	if err := f.failure(root); err != nil {
		return err
	}
	f.Delete(root, id)
	return nil
}
