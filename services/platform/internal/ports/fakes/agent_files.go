package fakes

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"sync"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

var _ ports.AgentFiles = (*AgentFiles)(nil)

// AgentFiles is an in-memory ports.AgentFiles: one map of entries per clone root. Tests edit it
// directly to stand for a person editing files on disk.
type AgentFiles struct {
	mu      sync.Mutex
	entries map[string]map[string]ports.AgentFile
	refs    map[string]map[string][]string
	// Fail, when set, is returned by every call for that root, as an unreadable directory.
	Fail map[string]error
}

func NewAgentFiles() *AgentFiles {
	return &AgentFiles{entries: map[string]map[string]ports.AgentFile{}, Fail: map[string]error{}}
}

func hashOf(v any) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%#v", v)))
	return hex.EncodeToString(sum[:])
}

// Put stands for a valid file edited on disk.
func (f *AgentFiles) Put(root string, a domain.Agent) {
	f.set(root, ports.AgentFile{ID: a.ID, Agent: clone(a), Hash: hashOf(a)})
}

// PutInvalid stands for a present file that is not a valid definition; content tells
// distinct invalid contents apart.
func (f *AgentFiles) PutInvalid(root, id, content string) {
	f.set(root, ports.AgentFile{ID: id, Hash: hashOf(content), Err: fmt.Errorf("%w: invalid test definition", domain.ErrInvalid)})
}

// Delete stands for a file removed on disk.
func (f *AgentFiles) Delete(root, id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.entries[root], id)
}

func (f *AgentFiles) set(root string, e ports.AgentFile) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.entries[root] == nil {
		f.entries[root] = map[string]ports.AgentFile{}
	}
	f.entries[root][e.ID] = e
}

func (f *AgentFiles) ReadAgents(_ context.Context, root string) ([]ports.AgentFile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.Fail[root]; err != nil {
		return nil, err
	}
	out := []ports.AgentFile{}
	for _, e := range f.entries[root] {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (f *AgentFiles) ReadAgent(_ context.Context, root, id string) (ports.AgentFile, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.Fail[root]; err != nil {
		return ports.AgentFile{}, false, err
	}
	e, ok := f.entries[root][id]
	return e, ok, nil
}

func (f *AgentFiles) WriteAgent(_ context.Context, root string, a domain.Agent) error {
	if err := f.Fail[root]; err != nil {
		return err
	}
	if err := a.Validate(); err != nil {
		return err
	}
	f.Put(root, a)
	return nil
}

func (f *AgentFiles) RemoveAgent(_ context.Context, root, id string) error {
	if err := f.Fail[root]; err != nil {
		return err
	}
	f.Delete(root, id)
	return nil
}

// References, keyed by root then Agent id, stands for Workflow files that name an Agent.
func (f *AgentFiles) SetReferences(root, id string, workflows ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.refs == nil {
		f.refs = map[string]map[string][]string{}
	}
	if f.refs[root] == nil {
		f.refs[root] = map[string][]string{}
	}
	f.refs[root][id] = append([]string{}, workflows...)
}

func (f *AgentFiles) AgentReferences(_ context.Context, root, id string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.Fail[root]; err != nil {
		return nil, err
	}
	return append([]string{}, f.refs[root][id]...), nil
}

// Snapshot returns the ids present under root, for tests.
func (f *AgentFiles) Snapshot(root string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []string{}
	for id := range f.entries[root] {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}
