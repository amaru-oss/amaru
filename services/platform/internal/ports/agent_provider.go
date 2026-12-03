package ports

import (
	"context"
	"errors"
	"fmt"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

// This file is the agent Provider port of the Worker (FEAT-CAP-002, ADR-0078, ADR-0079,
// ADR-0080). An agent Provider adapts one agent CLI: it owns the vendor's executable name, flags
// and stream format, and starts the CLI through a ProcessRunner. What a Step may do is decided
// before start: every restriction the request asks for is either enforced (by the Worker's OS
// confinement or a proven vendor mechanism) or the Step is refused with an AgentRefusal and no
// process is started (FEAT-POL-006). A Provider never broadens a request and never adds an
// approval-bypass flag.

// ErrUnenforceable is wrapped by every AgentRefusal: the Step asked for a restriction the
// Provider cannot enforce on this host. Test with errors.Is.
var ErrUnenforceable = errors.New("requested restriction cannot be enforced")

// Refusal reasons of an AgentRefusal (FEAT-POL-006). They are stable identifiers for Events and
// the API; Detail carries the human text.
const (
	// RefusalWorktreeWrite: the Provider cannot let the agent write the Worktree under the
	// Worker's confinement (ADR-0079: Codex).
	RefusalWorktreeWrite = "confinement.worktree_write"
	// RefusalWorktreeCommands: no proven command sandbox for the requested commands (#189).
	RefusalWorktreeCommands = "confinement.worktree_commands"
	// RefusalMCP: MCP servers need the Worker-side gateway (ADR-0035), which does not exist yet.
	RefusalMCP = "confinement.mcp"
	// RefusalCommandSandbox: the CLI's own command sandbox cannot run inside the Worker's
	// confinement, so the agent could not use its tools (ADR-0081: Codex).
	RefusalCommandSandbox = "confinement.command_sandbox"
	// RefusalConfinementUnavailable: the ProcessRunner cannot enforce write confinement on this
	// host (ErrConfinementUnavailable, ADR-0057). No process was started.
	RefusalConfinementUnavailable = "confinement.unavailable"
)

// AgentRefusal is the typed refusal of an agent Step before any process starts.
type AgentRefusal struct {
	Provider string
	Reason   string
	Detail   string
}

func (r *AgentRefusal) Error() string {
	return fmt.Sprintf("%s: %s: %s", r.Provider, r.Reason, r.Detail)
}

// Unwrap makes errors.Is(err, ErrUnenforceable) true.
func (r *AgentRefusal) Unwrap() error { return ErrUnenforceable }

// AgentRequest is the provider-neutral input of one agent Step attempt.
type AgentRequest struct {
	// Instructions are the Agent's instructions with the assembled context (Skills, knowledge).
	// They reach the CLI on stdin only, never on argv or in the environment.
	Instructions string
	// Prompt is the Step's task. Stdin only, like Instructions.
	Prompt string
	// Model is the Agent's model name, checked with domain.ValidModel; empty means the CLI's
	// default.
	Model string
	// Worktree is the absolute directory of the Work Item's worktree; the CLI runs in it.
	Worktree string
	// ScratchDir is an absolute, existing, per-attempt directory the Worker owns and removes with
	// the attempt. It is writable in every run: the only writable root of a read-only run (so the
	// Worktree is not writable at OS level, ADR-0057 item 5) and beside the Worktree in a write
	// run. A Provider points its CLI's state, cache and data directories into it (ADR-0081).
	ScratchDir string
	// WorktreeWrite lets the agent edit files in the Worktree; the run is then confined to it.
	WorktreeWrite bool
	// WorktreeCommands are the command prefixes the Agent may run (domain.ValidWorktreeCommand).
	WorktreeCommands []string
	// MCPServers are the ids of MCP servers the Step asks for. Until the Worker-side gateway
	// exists every Provider refuses a non-empty list.
	MCPServers []string
}

// AgentStream labels one piece of agent output.
type AgentStream string

const (
	AgentText   AgentStream = "text"   // the agent's own words
	AgentTool   AgentStream = "tool"   // a tool call the agent made
	AgentError  AgentStream = "error"  // an error the CLI or a tool reported
	AgentDenial AgentStream = "denial" // a tool use the CLI's permissions refused
)

// AgentSink receives the output of a running agent. It is called from one goroutine at a time.
type AgentSink interface {
	Output(stream AgentStream, text string)
}

// AgentResult is how an agent run ended. ErrorDetail has passed redaction.
type AgentResult struct {
	Outcome     ResultOutcome
	ErrorCode   string
	ErrorDetail string
	// Usage holds one report for the run; a value the CLI did not report is unknown, never 0.
	Usage []UsageReport
	// Confinement is what the OS layer enforced, when it reported it (ConfinedProc).
	Confinement *Confinement
}

// AgentRun is a started agent CLI.
type AgentRun interface {
	// Wait blocks until the run has ended and its output has been read.
	Wait() AgentResult
	// Cancel asks the process tree to stop; the result is then OutcomeCancelled. It returns at
	// once and is safe to call more than once. Cancelling the Start context does the same.
	Cancel()
}

// AgentProvider adapts one agent CLI.
type AgentProvider interface {
	// Name is the Provider id recorded on usage and the Agent snapshot, e.g. "claude".
	Name() string
	// Isolation says whether a run sees only the tools the Platform provisioned.
	Isolation() domain.ToolIsolation
	// Limits declares, before any run, what Start refuses. The Coordinator checks it when a Step
	// is submitted (ADR-0082 decision 6), so a refusal is on record before the Step is queued.
	// It must agree with Start: Start refuses exactly what Limits declares unsupported.
	Limits() AgentLimits
	// Start checks the request, refuses what it cannot enforce (an *AgentRefusal, nothing
	// started) and otherwise starts the CLI. An invalid request is domain.ErrInvalid; a missing
	// executable wraps ErrExecutableNotFound.
	Start(ctx context.Context, req AgentRequest, sink AgentSink) (AgentRun, error)
}

// AgentLimits is what an agent Provider can enforce. A false field means requests that ask for it
// are refused with the matching reason; Unusable, when set, is the reason every request is refused.
type AgentLimits struct {
	Unusable         string `json:"unusable,omitempty"`
	WorktreeWrite    bool   `json:"worktreeWrite"`
	WorktreeCommands bool   `json:"worktreeCommands"`
	MCP              bool   `json:"mcp"`
}

// Refusal returns the refusal reason of a request with the given scope, or "" when the Provider
// can run it. The order is the order Start checks in.
func (l AgentLimits) Refusal(write bool, commands, mcpServers int) string {
	switch {
	case l.Unusable != "":
		return l.Unusable
	case write && !l.WorktreeWrite:
		return RefusalWorktreeWrite
	case commands > 0 && !l.WorktreeCommands:
		return RefusalWorktreeCommands
	case mcpServers > 0 && !l.MCP:
		return RefusalMCP
	}
	return ""
}
