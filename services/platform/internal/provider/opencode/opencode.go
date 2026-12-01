// Package opencode adapts the headless OpenCode CLI (`opencode run --format json`) to
// ports.AgentProvider (FEAT-CAP-002, ADR-0080). It is the only place that knows OpenCode's flags
// and event format.
//
// Every restriction is enforced by the Worker or refused (ADR-0080 item 4): a write Step is
// confined to the Worktree and a read-only Step to the per-attempt scratch directory by the
// Worker's OS layer; worktree commands and MCP servers are refused before start. It never passes
// --auto or another approval bypass. Instructions and task go on stdin; only a validated --model
// is added to argv. Isolation is ambient: OpenCode reads the user's own configuration, which the
// owner accepted for Steps without MCP or worktree commands until per-Step configuration
// isolation is verified (item 8).
//
// Usage: OpenCode's stream is not parsed for usage until a recorded run shows which fields it
// carries (item 7), so every measurement is reported unknown.
//
// Recorded run (2026-12-01, opencode 1.18.32): OpenCode needs ~/.local/share/opencode as a
// declared state root (WithStateRoots). No model call succeeded on the recording host (its default
// provider was not reachable), so stdin delivery and the success event shapes stay unverified.
//
// Adapted from the earlier internal implementation's provider/opencode at commit c8a2f6e
// (ADR-0080); see PROVENANCE.md.
package opencode

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/provider/cliagent"
)

// Name is the Provider id.
const Name = "opencode"

const executable = "opencode"

var baseArgs = []string{"run", "--format", "json"}

// Provider is the OpenCode agent Provider.
type Provider struct {
	res ports.ExecutableResolver
	run ports.ProcessRunner
	red domain.Redactor
	// state are the Provider-declared writable roots beyond the Worktree or scratch directory:
	// the CLI's own state, log or cache directories (ADR-0057 item 4). They come from the
	// Worker's configuration, are validated by the OS layer and reported with the confinement.
	state []string
}

// WithStateRoots declares the CLI's own state directories as writable roots (ADR-0057 item 4).
// Each must be an existing absolute directory; the OS layer refuses the home directory, its
// ancestors and ~/.ssh.
func (p *Provider) WithStateRoots(roots ...string) *Provider {
	p.state = append([]string(nil), roots...)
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
	return argv
}

func (p *Provider) Start(ctx context.Context, req ports.AgentRequest, sink ports.AgentSink) (ports.AgentRun, error) {
	if err := cliagent.Check(req); err != nil {
		return nil, fmt.Errorf("opencode: %w", err)
	}
	switch {
	case len(req.WorktreeCommands) > 0:
		return nil, cliagent.Refuse(Name, ports.RefusalWorktreeCommands, "opencode has no verified command sandbox (#189)")
	case len(req.MCPServers) > 0:
		return nil, cliagent.Refuse(Name, ports.RefusalMCP, "opencode has no strict tool isolation and MCP needs the gateway (ADR-0035)")
	}
	path, err := p.res.Find(executable)
	if err != nil {
		return nil, fmt.Errorf("opencode: %w", err)
	}
	spec := ports.ProcSpec{Path: path, Args: Args(req), Dir: req.Worktree, Stdin: cliagent.Stdin(req), Confine: cliagent.Confinement(req, p.state...)}
	return cliagent.Start(ctx, p.run, spec, sink, cliagent.Spec{Name: Name, Model: req.Model, Parse: parse, Redactor: p.red})
}

type event struct {
	Type  string `json:"type"`
	Error struct {
		Name string `json:"name"`
		Data struct {
			Message string `json:"message"`
		} `json:"data"`
	} `json:"error"`
	Part struct {
		Type   string `json:"type"`
		Text   string `json:"text"`
		Tool   string `json:"tool"`
		Reason string `json:"reason"`
		State  struct {
			Status string `json:"status"`
			Title  string `json:"title"`
			Error  string `json:"error"`
		} `json:"state"`
	} `json:"part"`
}

const maxSnippet = 200

func parse(raw []byte) cliagent.Line {
	var e event
	if json.Unmarshal(raw, &e) != nil {
		return cliagent.Line{}
	}
	switch e.Type {
	case "text":
		if e.Part.Text != "" {
			return cliagent.Line{Items: []cliagent.Item{{Stream: ports.AgentText, Text: e.Part.Text}}}
		}
	case "tool_use":
		out := []cliagent.Item{{Stream: ports.AgentTool, Text: e.Part.Tool + detail(e.Part.State.Title)}}
		if e.Part.State.Status == "error" {
			out = append(out, cliagent.Item{Stream: ports.AgentError, Text: "Tool error: " + cliagent.Snippet(e.Part.State.Error, maxSnippet)})
		}
		return cliagent.Line{Items: out}
	case "step_finish":
		if e.Part.Reason == "stop" { // "tool-calls" means more steps follow
			return cliagent.Line{Verdict: &cliagent.Verdict{}}
		}
	case "error":
		msg := e.Error.Data.Message
		if msg == "" {
			msg = e.Error.Name
		}
		return cliagent.Line{Verdict: &cliagent.Verdict{Failed: true, Message: msg}}
	}
	return cliagent.Line{}
}

func detail(title string) string {
	if title == "" {
		return ""
	}
	return " — " + cliagent.Snippet(title, maxSnippet)
}
