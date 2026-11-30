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

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/workflowdef"
)

// Workflows implements ports.WorkflowFiles over the local filesystem, with the rules of Agents.
type Workflows struct{}

var _ ports.WorkflowFiles = Workflows{}

func (Workflows) ReadWorkflows(ctx context.Context, root string) ([]ports.WorkflowFile, error) {
	r, exists, err := openDir(root, workflowsDir)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	if !exists {
		return []ports.WorkflowFile{}, nil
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
	out := []ports.WorkflowFile{}
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".yaml")
		if !ok || !domain.ValidWorkflowID(id) {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		out = append(out, readWorkflow(r, id))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (Workflows) ReadWorkflow(_ context.Context, root, id string) (ports.WorkflowFile, bool, error) {
	if !domain.ValidWorkflowID(id) {
		return ports.WorkflowFile{}, false, domain.ErrInvalid
	}
	r, exists, err := openDir(root, workflowsDir)
	if err != nil {
		return ports.WorkflowFile{}, false, err
	}
	defer r.Close()
	if !exists {
		return ports.WorkflowFile{}, false, nil
	}
	if _, err := r.Lstat(path.Join(workflowsDir, id+".yaml")); errors.Is(err, fs.ErrNotExist) {
		return ports.WorkflowFile{}, false, nil
	} else if err != nil {
		return ports.WorkflowFile{}, false, err
	}
	return readWorkflow(r, id), true, nil
}

// readWorkflow reports every failure on the entry: it exists, so it is never a deletion.
func readWorkflow(r *os.Root, id string) ports.WorkflowFile {
	f := ports.WorkflowFile{ID: id}
	name := path.Join(workflowsDir, id+".yaml")
	info, err := r.Lstat(name)
	if err == nil && !info.Mode().IsRegular() {
		err = errors.New("not a regular file")
	}
	var data []byte
	if err == nil {
		var file *os.File
		if file, err = r.Open(name); err == nil {
			data, err = io.ReadAll(io.LimitReader(file, workflowdef.MaxBytes+1))
			file.Close()
		}
	}
	sum := sha256.Sum256(data)
	f.Hash = hex.EncodeToString(sum[:])
	if err != nil {
		f.Err = fmt.Errorf("%w: unreadable workflow definition", domain.ErrInvalid)
		return f
	}
	f.Source = data
	if f.Workflow, err = workflowdef.Parse(data); err != nil {
		f.Err = err
		return f
	}
	if f.Workflow.ID != id {
		f.Workflow, f.Err = domain.Workflow{}, fmt.Errorf("%w: file name and id differ", domain.ErrInvalid)
	}
	return f
}

func (Workflows) WriteWorkflow(_ context.Context, root string, w domain.Workflow) error {
	data, err := workflowdef.Encode(w)
	if err != nil {
		return err
	}
	r, exists, err := openDir(root, workflowsDir)
	if err != nil {
		return err
	}
	defer r.Close()
	if !exists {
		if err := r.MkdirAll(workflowsDir, 0o755); err != nil {
			return err
		}
		r.Close()
		if r, _, err = openDir(root, workflowsDir); err != nil {
			return err
		}
		defer r.Close()
	}
	final := path.Join(workflowsDir, w.ID+".yaml")
	if info, err := r.Lstat(final); err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("%s: %w: not a regular file", final, domain.ErrConflict)
	}
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return err
	}
	tmp := path.Join(workflowsDir, "."+w.ID+".yaml.tmp-"+hex.EncodeToString(suffix[:]))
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
	return syncNamedDir(r, workflowsDir)
}

func (Workflows) RemoveWorkflow(_ context.Context, root, id string) error {
	if !domain.ValidWorkflowID(id) {
		return domain.ErrInvalid
	}
	r, exists, err := openDir(root, workflowsDir)
	if err != nil {
		return err
	}
	defer r.Close()
	if !exists {
		return nil
	}
	if err := r.Remove(path.Join(workflowsDir, id+".yaml")); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return syncNamedDir(r, workflowsDir)
}

func syncNamedDir(r *os.Root, name string) error {
	dir, err := r.Open(name)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
