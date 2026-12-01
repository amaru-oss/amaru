package fakes

import (
	"context"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/rluders/amaru/services/platform/internal/ports"
)

// Script is what a fake process prints and how it ends.
type Script struct {
	Stdout  string
	Stderr  string
	Code    int
	WaitErr error
	// Hang keeps stdout open after Stdout until the process is terminated or its context ends;
	// it then exits with code 143.
	Hang bool
}

// ProcessRunner is a ports.ProcessRunner that starts no process. It records every spec it was
// asked to start (including the refused ones in Refused) and plays Script. A non-nil Confine is
// reported back through ports.ConfinedProc with ABI 1. Err, when set, is returned by Start and
// nothing is recorded as started.
type ProcessRunner struct {
	Script Script
	Err    error

	mu      sync.Mutex
	started []ports.ProcSpec
	refused []ports.ProcSpec
}

// Started returns the specs of the processes that were started.
func (r *ProcessRunner) Started() []ports.ProcSpec {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]ports.ProcSpec(nil), r.started...)
}

// Refused returns the specs Start returned Err for.
func (r *ProcessRunner) Refused() []ports.ProcSpec {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]ports.ProcSpec(nil), r.refused...)
}

func (r *ProcessRunner) Start(ctx context.Context, spec ports.ProcSpec) (ports.Proc, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		r.refused = append(r.refused, spec)
		return nil, r.Err
	}
	r.started = append(r.started, spec)
	s := r.Script
	outR, outW := io.Pipe()
	p := &proc{s: s, out: outR, term: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(p.done)
		_, _ = io.WriteString(outW, s.Stdout)
		if s.Hang {
			select {
			case <-p.term:
			case <-ctx.Done():
			}
			p.killed = true
		}
		_ = outW.Close()
	}()
	if spec.Confine != nil {
		c := *spec.Confine
		c.WritableRoots = append([]string(nil), c.WritableRoots...)
		c.ABI = 1
		return &confined{proc: p, c: c}, nil
	}
	return p, nil
}

type proc struct {
	s      Script
	out    *io.PipeReader
	term   chan struct{}
	once   sync.Once
	done   chan struct{}
	killed bool
}

func (p *proc) Stdout() io.Reader { return p.out }
func (p *proc) Stderr() io.Reader { return strings.NewReader(p.s.Stderr) }
func (p *proc) Wait() (int, error) {
	<-p.done
	if p.killed {
		return 143, nil
	}
	return p.s.Code, p.s.WaitErr
}
func (p *proc) Terminate(time.Duration) { p.once.Do(func() { close(p.term) }) }

type confined struct {
	*proc
	c ports.Confinement
}

func (c *confined) Confinement() ports.Confinement { return c.c }

// Resolver is a ports.ExecutableResolver over a fixed name → path map.
type Resolver map[string]string

func (r Resolver) Find(name string) (string, error) {
	if p, ok := r[name]; ok {
		return p, nil
	}
	return "", ports.ErrExecutableNotFound
}
