// Package codex adapts the headless OpenAI Codex CLI (`codex exec --json`) to
// ports.AgentProvider (FEAT-CAP-002, ADR-0079). It is the only place that knows Codex's flags and
// event format.
//
// Codex runs only read-only Steps (ADR-0079 item 4): a requested Worktree write, worktree
// commands and MCP servers are refused before any process starts, because this adapter cannot
// enforce them; the prototype silently ran a requested write as read-only, which Amaru does not
// keep. The run is confined to the per-attempt scratch directory by the Worker's OS layer, and
// Codex's own read-only sandbox stays on. It never passes --dangerously-bypass-approvals-and-sandbox,
// --full-auto or a wider --sandbox. Instructions and task go on stdin; only a validated --model is
// added to argv. Isolation is ambient: Codex reads the user's own configuration (ADR-0079 item 6),
// which the owner accepted for read-only Steps without MCP until isolation is verified (item 8).
//
// Refused (ADR-0081): every Step is refused with confinement.command_sandbox. The recorded run
// (2026-12-01, codex-cli 0.172.0, docs/validation/m3/2026-12-01-linux-cap-002-real-cli.md) showed
// that Codex's own command sandbox (bubblewrap) cannot set up its user namespace under the
// Worker's Landlock confinement, so a confined Codex runs no command and cannot read the Worktree,
// and that Codex needs its whole home writable, which ADR-0081 forbids. The flags and event
// shapes it accepted are kept here for a later decision.
//
// Adapted from the earlier internal implementation's provider/codex at commit c8a2f6e
// (ADR-0079); see PROVENANCE.md.
package codex

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/provider/cliagent"
)

// Name is the Provider id.
const Name = "codex"

const executable = "codex"

// baseArgs: the prompt is read from stdin ("-", added last); the Worktree may not be a git
// repository; --ephemeral keeps no session files.
var baseArgs = []string{"exec", "--json", "--sandbox", "read-only", "--skip-git-repo-check", "--ephemeral"}

// Provider is the Codex agent Provider.
type Provider struct {
	res ports.ExecutableResolver
	run ports.ProcessRunner
	red domain.Redactor
	// verified is set only by the real-run harness that reproduces the ADR-0081 finding.
	verified bool
}

// WithVerifiedCommandSandbox lets Steps start. It exists for the recorded real-run harness only:
// no Worker configuration sets it until a recorded run shows Codex's command sandbox working
// inside Worker confinement (ADR-0081).
func (p *Provider) WithVerifiedCommandSandbox() *Provider {
	p.verified = true
	return p
}

// New returns the Provider. red redacts error details before they are reported.
func New(res ports.ExecutableResolver, run ports.ProcessRunner, red domain.Redactor) *Provider {
	return &Provider{res: res, run: run, red: red}
}

func (*Provider) Name() string                    { return Name }
func (*Provider) Isolation() domain.ToolIsolation { return domain.IsolationAmbient }

// Args returns the argv of a request, without the executable.
func Args(req ports.AgentRequest) []string {
	argv := append([]string(nil), baseArgs...)
	if req.Model != "" {
		argv = append(argv, "--model", req.Model)
	}
	return append(argv, "-")
}

// Limits: read-only Steps only (ADR-0079), and none at all until its command sandbox is shown to
// work inside Worker confinement (ADR-0081).
func (p *Provider) Limits() ports.AgentLimits {
	if !p.verified {
		return ports.AgentLimits{Unusable: ports.RefusalCommandSandbox}
	}
	return ports.AgentLimits{}
}

func (p *Provider) Start(ctx context.Context, req ports.AgentRequest, sink ports.AgentSink) (ports.AgentRun, error) {
	if err := cliagent.Check(req); err != nil {
		return nil, fmt.Errorf("codex: %w", err)
	}
	switch {
	case !p.verified:
		return nil, cliagent.Refuse(Name, ports.RefusalCommandSandbox, "codex's command sandbox cannot run inside Worker confinement (ADR-0081)")
	case req.WorktreeWrite:
		return nil, cliagent.Refuse(Name, ports.RefusalWorktreeWrite, "codex runs read-only Steps only (ADR-0079)")
	case len(req.WorktreeCommands) > 0:
		return nil, cliagent.Refuse(Name, ports.RefusalWorktreeCommands, "codex cannot enforce worktree commands")
	case len(req.MCPServers) > 0:
		return nil, cliagent.Refuse(Name, ports.RefusalMCP, "codex has no strict tool isolation and MCP needs the gateway (ADR-0035)")
	}
	path, err := p.res.Find(executable)
	if err != nil {
		return nil, fmt.Errorf("codex: %w", err)
	}
	spec := ports.ProcSpec{Path: path, Args: Args(req), Dir: req.Worktree, Stdin: cliagent.Stdin(req), Confine: cliagent.Confinement(req)}
	return cliagent.Start(ctx, p.run, spec, sink, cliagent.Spec{Name: Name, Model: req.Model, Parse: parse, Redactor: p.red})
}

type event struct {
	Type  string `json:"type"`
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
	Message string `json:"message"`
	Item    struct {
		Type     string `json:"type"`
		Text     string `json:"text"`
		Message  string `json:"message"`
		Command  string `json:"command"`
		ExitCode *int   `json:"exit_code"`
	} `json:"item"`
	Usage *struct {
		Input      *uint64 `json:"input_tokens"`
		CacheRead  *uint64 `json:"cached_input_tokens"`
		CacheWrite *uint64 `json:"cache_write_input_tokens"`
		Output     *uint64 `json:"output_tokens"`
	} `json:"usage"`
}

const maxSnippet = 200

func parse(raw []byte) cliagent.Line {
	var e event
	if json.Unmarshal(raw, &e) != nil {
		return cliagent.Line{}
	}
	switch e.Type {
	case "thread.started":
		return item(ports.AgentText, "Codex session started (read-only sandbox)")
	case "item.started":
		if e.Item.Type == "command_execution" {
			return item(ports.AgentTool, cliagent.Snippet(e.Item.Command, maxSnippet))
		}
	case "item.completed":
		switch e.Item.Type {
		case "agent_message":
			if e.Item.Text != "" {
				return item(ports.AgentText, e.Item.Text)
			}
		case "command_execution":
			if e.Item.ExitCode != nil && *e.Item.ExitCode != 0 {
				return item(ports.AgentError, fmt.Sprintf("Tool error: exit %d: %s", *e.Item.ExitCode, cliagent.Snippet(e.Item.Command, maxSnippet)))
			}
		case "error":
			return item(ports.AgentError, "Codex: "+cliagent.Snippet(e.Item.Message, maxSnippet))
		}
	case "turn.completed":
		l := cliagent.Line{Verdict: &cliagent.Verdict{}}
		if e.Usage != nil {
			// Field names as codex-cli 0.172.0 printed them in the recorded run of 2026-12-01. Codex
			// reports no cost, so cost stays unknown. input_tokens includes the cached ones.
			l.Usage = &ports.UsageReport{InputTokens: reported(e.Usage.Input), OutputTokens: reported(e.Usage.Output),
				CacheReadTokens: reported(e.Usage.CacheRead), CacheWriteTokens: reported(e.Usage.CacheWrite)}
		}
		return l
	case "turn.failed":
		return cliagent.Line{Verdict: &cliagent.Verdict{Failed: true, Message: reason(e.Error.Message)}}
	case "error":
		return cliagent.Line{Verdict: &cliagent.Verdict{Failed: true, Message: reason(e.Message)}}
	}
	return cliagent.Line{}
}

func reported(v *uint64) *ports.IntMeasurement {
	if v == nil {
		return nil
	}
	return cliagent.Reported(*v)
}

func item(s ports.AgentStream, text string) cliagent.Line {
	return cliagent.Line{Items: []cliagent.Item{{Stream: s, Text: text}}}
}

// reason unwraps the nested JSON error body Codex forwards from the API, when it is one.
func reason(msg string) string {
	var b struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal([]byte(msg), &b) == nil && b.Error.Message != "" {
		return b.Error.Message
	}
	return msg
}
