// Package agentrun runs agent.run attempts on the embedded Worker (ADR-0082 decision 5). For each
// Assignment it prepares the Step's Worktree, creates a scratch directory for the attempt and
// removes it when the attempt ends (ADR-0081), and starts the Provider the Platform chose with
// the AgentTask the Assignment carries. The Worktree stays when the attempt ends: consecutive
// agent Steps of one Work Item share it.
//
// Not implemented: the agent's output is passed to the configured sink only (none by default);
// it is not reported to the Platform, and neither is the Confinement the Provider applied,
// because no Result field or event carries them yet (ADR-0082 decisions 5.5 and 5.6). A Provider
// refusal is reported as failed with the refusal reason as error code until #190 adds the
// refused outcome.
package agentrun

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/worker/embedded"
)

// Error codes of a failed attempt that did not reach the agent.
const (
	CodeAgentTaskMissing    = "agent_task_missing"
	CodeProviderUnavailable = "provider_unavailable"
	CodeWorktreeError       = "worktree_error"
	CodeScratchError        = "scratch_error"
	CodeAgentStartError     = "agent_start_error"
)

// Worktrees prepares the Worktree of a key; provider/worktree.Repo is one.
type Worktrees interface {
	// Prepare returns the Worktree of key on branch, creating it when it does not exist.
	Prepare(ctx context.Context, key, branch string) (domain.Workspace, error)
	// Dir returns the directory of a prepared Worktree.
	Dir(ws domain.Workspace) (string, error)
}

// Config configures a Runner. Worktrees, at least one Provider and ScratchRoot are required.
type Config struct {
	Worktrees Worktrees
	// Providers are the agent Providers this Worker runs, by Name; names must be unique.
	Providers []ports.AgentProvider
	// ScratchRoot is the absolute directory under which each attempt gets its scratch
	// directory. It must not be inside a Worktree.
	ScratchRoot string
	// Sink, when set, returns where the agent output of an attempt goes; nil discards it.
	Sink func(ports.Assignment) ports.AgentSink
}

// Runner is the embedded.Runner of agent.run.
type Runner struct {
	worktrees Worktrees
	providers map[string]ports.AgentProvider
	scratch   string
	sink      func(ports.Assignment) ports.AgentSink
}

// New checks cfg and returns a Runner. It does no I/O.
func New(cfg Config) (*Runner, error) {
	switch {
	case cfg.Worktrees == nil:
		return nil, fmt.Errorf("%w: agentrun needs worktrees", domain.ErrInvalid)
	case len(cfg.Providers) == 0:
		return nil, fmt.Errorf("%w: agentrun needs at least one provider", domain.ErrInvalid)
	case !filepath.IsAbs(cfg.ScratchRoot) || filepath.Clean(cfg.ScratchRoot) != cfg.ScratchRoot:
		return nil, fmt.Errorf("%w: scratch root %q must be an absolute, clean path", domain.ErrInvalid, cfg.ScratchRoot)
	}
	byName := map[string]ports.AgentProvider{}
	for _, p := range cfg.Providers {
		if p == nil {
			return nil, fmt.Errorf("%w: nil provider", domain.ErrInvalid)
		}
		if _, dup := byName[p.Name()]; dup {
			return nil, fmt.Errorf("%w: provider %s registered twice", domain.ErrInvalid, p.Name())
		}
		byName[p.Name()] = p
	}
	return &Runner{worktrees: cfg.Worktrees, providers: byName, scratch: cfg.ScratchRoot, sink: cfg.Sink}, nil
}

// Run runs one agent.run attempt. It returns when the agent has ended; the Provider stops the
// agent when ctx ends (cancel, revoked Lease or Deadline).
func (r *Runner) Run(ctx context.Context, a ports.Assignment) embedded.Outcome {
	if a.Capability != string(domain.CapabilityAgentRun) {
		return failed(embedded.CodeCapabilityUnsupported, "agentrun runs only agent.run steps, not "+a.Capability)
	}
	task := a.AgentTask
	if task == nil {
		return failed(CodeAgentTaskMissing, "the assignment carries no agent task")
	}
	p, ok := r.providers[task.ProviderID]
	if !ok {
		return failed(CodeProviderUnavailable, fmt.Sprintf("provider %q is not available on this worker", task.ProviderID))
	}
	ws, err := r.worktrees.Prepare(ctx, task.WorktreeKey, task.WorktreeBranch)
	if err != nil {
		return failed(CodeWorktreeError, fmt.Sprintf("prepare worktree %s: %v", task.WorktreeKey, err))
	}
	dir, err := r.worktrees.Dir(ws)
	if err != nil {
		return failed(CodeWorktreeError, fmt.Sprintf("worktree %s: %v", task.WorktreeKey, err))
	}
	if err := os.MkdirAll(r.scratch, 0o700); err != nil {
		return failed(CodeScratchError, fmt.Sprintf("scratch root: %v", err))
	}
	scratch, err := os.MkdirTemp(r.scratch, "attempt-")
	if err != nil {
		return failed(CodeScratchError, fmt.Sprintf("scratch directory: %v", err))
	}
	defer os.RemoveAll(scratch)

	var sink ports.AgentSink = discard{}
	if r.sink != nil {
		if s := r.sink(a); s != nil {
			sink = s
		}
	}
	// The context document already contains the Agent instructions (domain.AssembleContext), so
	// they are not sent twice.
	req := ports.AgentRequest{
		Instructions: task.ContextDocument, Prompt: task.Prompt, Model: task.Model,
		Worktree: dir, ScratchDir: scratch,
		WorktreeWrite: task.WorktreeWrite, WorktreeCommands: task.WorktreeCommands, MCPServers: task.MCPServers,
	}
	run, err := p.Start(ctx, req, sink)
	if err != nil {
		var ref *ports.AgentRefusal
		if errors.As(err, &ref) {
			// Until #190: a refusal is reported as failed, with the refusal reason as code.
			return failed(ref.Reason, ref.Detail)
		}
		return failed(CodeAgentStartError, err.Error())
	}
	res := run.Wait()
	return embedded.Outcome{Result: res.Outcome, ErrorCode: res.ErrorCode, ErrorDetail: res.ErrorDetail, Usage: res.Usage}
}

func failed(code, detail string) embedded.Outcome {
	return embedded.Outcome{Result: ports.OutcomeFailed, ErrorCode: code, ErrorDetail: detail}
}

type discard struct{}

func (discard) Output(ports.AgentStream, string) {}
