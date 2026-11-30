// Package projectfiles reads and writes Project definition files in a clone's working tree
// (ADR-0043, ADR-0074). Every path is opened through an os.Root at the canonical clone root, so
// no path escapes it, and the .amaru directories and definition files must be real directories
// and regular files: a symbolic link is refused, never followed.
package projectfiles

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"

	"github.com/rluders/amaru/services/platform/internal/agentdef"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/workflowdef"
)

const agentsDir = ".amaru/agents"

// Agents implements ports.AgentFiles over the local filesystem.
type Agents struct{}

var _ ports.AgentFiles = Agents{}

var errNotDir = errors.New("definition directory is not a directory")

// open returns the clone root and whether .amaru/agents exists.
func open(root string) (*os.Root, bool, error) { return openDir(root, agentsDir) }

// openDir returns the clone root and whether dir (under .amaru) exists. A symbolic link or other
// non-directory on the way is an error.
func openDir(root, defs string) (*os.Root, bool, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, false, err
	}
	for _, dir := range []string{".amaru", defs} {
		info, err := r.Lstat(dir)
		if errors.Is(err, fs.ErrNotExist) {
			return r, false, nil
		}
		if err != nil {
			r.Close()
			return nil, false, err
		}
		if !info.IsDir() {
			r.Close()
			return nil, false, fmt.Errorf("%s: %w", dir, errNotDir)
		}
	}
	return r, true, nil
}

func (Agents) ReadAgents(ctx context.Context, root string) ([]ports.AgentFile, error) {
	r, exists, err := open(root)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	if !exists {
		return []ports.AgentFile{}, nil
	}
	dir, err := r.Open(agentsDir)
	if err != nil {
		return nil, err
	}
	entries, err := dir.ReadDir(-1)
	dir.Close()
	if err != nil {
		return nil, err
	}
	out := []ports.AgentFile{}
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".yaml")
		if !ok || !domain.ValidAgentID(id) {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		out = append(out, readAgent(r, id))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (Agents) ReadAgent(_ context.Context, root, id string) (ports.AgentFile, bool, error) {
	if !domain.ValidAgentID(id) {
		return ports.AgentFile{}, false, domain.ErrInvalid
	}
	r, exists, err := open(root)
	if err != nil {
		return ports.AgentFile{}, false, err
	}
	defer r.Close()
	if !exists {
		return ports.AgentFile{}, false, nil
	}
	if _, err := r.Lstat(path.Join(agentsDir, id+".yaml")); errors.Is(err, fs.ErrNotExist) {
		return ports.AgentFile{}, false, nil
	} else if err != nil {
		return ports.AgentFile{}, false, err
	}
	return readAgent(r, id), true, nil
}

// readAgent reads one present entry. Every failure is reported on the entry, not returned:
// the entry exists, so it must not be mistaken for a removed definition.
func readAgent(r *os.Root, id string) ports.AgentFile {
	f := ports.AgentFile{ID: id}
	name := path.Join(agentsDir, id+".yaml")
	info, err := r.Lstat(name)
	if err == nil && !info.Mode().IsRegular() {
		err = errors.New("not a regular file")
	}
	var data []byte
	if err == nil {
		var file *os.File
		if file, err = r.Open(name); err == nil {
			data, err = io.ReadAll(io.LimitReader(file, agentdef.MaxBytes+1))
			file.Close()
		}
	}
	sum := sha256.Sum256(data)
	f.Hash = hex.EncodeToString(sum[:])
	if err != nil {
		f.Err = fmt.Errorf("%w: unreadable agent definition", domain.ErrInvalid)
		return f
	}
	if f.Agent, err = agentdef.Parse(data); err != nil {
		f.Err = err
		return f
	}
	if f.Agent.ID != id {
		f.Agent, f.Err = domain.Agent{}, fmt.Errorf("%w: file name and id differ", domain.ErrInvalid)
	}
	return f
}

func (Agents) WriteAgent(_ context.Context, root string, a domain.Agent) error {
	data, err := agentdef.Encode(a)
	if err != nil {
		return err
	}
	r, exists, err := open(root)
	if err != nil {
		return err
	}
	defer r.Close()
	if !exists {
		if err := r.MkdirAll(agentsDir, 0o755); err != nil {
			return err
		}
		r.Close()
		if r, _, err = open(root); err != nil { // recheck: nothing may have replaced a directory
			return err
		}
		defer r.Close()
	}
	final := path.Join(agentsDir, a.ID+".yaml")
	if info, err := r.Lstat(final); err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("%s: %w: not a regular file", final, domain.ErrConflict)
	}
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return err
	}
	tmp := path.Join(agentsDir, "."+a.ID+".yaml.tmp-"+hex.EncodeToString(suffix[:]))
	f, err := r.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = r.Rename(tmp, final)
	}
	if err != nil {
		r.Remove(tmp)
		return err
	}
	return syncDir(r)
}

func (Agents) RemoveAgent(_ context.Context, root, id string) error {
	if !domain.ValidAgentID(id) {
		return domain.ErrInvalid
	}
	r, exists, err := open(root)
	if err != nil {
		return err
	}
	defer r.Close()
	if !exists {
		return nil
	}
	if err := r.Remove(path.Join(agentsDir, id+".yaml")); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return syncDir(r)
}

// syncDir makes a rename or removal in the agents directory durable.
func syncDir(r *os.Root) error {
	dir, err := r.Open(agentsDir)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

const workflowsDir = ".amaru/workflows"

func (Agents) AgentReferences(ctx context.Context, root, id string) ([]string, error) {
	if !domain.ValidAgentID(id) {
		return nil, domain.ErrInvalid
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	for _, dir := range []string{".amaru", workflowsDir} {
		info, err := r.Lstat(dir)
		if errors.Is(err, fs.ErrNotExist) {
			return []string{}, nil
		}
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("%s: %w", dir, errNotDir)
		}
	}
	dir, err := r.Open(workflowsDir)
	if err != nil {
		return nil, err
	}
	entries, err := dir.ReadDir(-1)
	dir.Close()
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, e := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !strings.HasSuffix(e.Name(), ".yaml") || !e.Type().IsRegular() {
			continue
		}
		file, err := r.Open(path.Join(workflowsDir, e.Name()))
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(file, workflowdef.MaxBytes+1))
		file.Close()
		if err != nil {
			continue
		}
		w, err := workflowdef.Parse(data)
		if err != nil {
			continue
		}
		for _, s := range w.Steps {
			if s.AgentID == id {
				out = append(out, w.ID)
				break
			}
		}
	}
	sort.Strings(out)
	return out, nil
}
