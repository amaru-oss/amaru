// Package claude adapts the headless Claude Code CLI (`claude -p`) to ports.AgentProvider
// (FEAT-CAP-002, ADR-0078). It is the only place that knows Claude's flags and stream-json format.
//
// Security (ADR-0078, ADR-0057):
//   - The run is always started with a non-nil write confinement: the Worktree for a write Step,
//     the per-attempt scratch directory alone for a read-only Step. The Worker's OS layer enforces
//     it; a host that cannot is a refusal and no process starts. Claude's permission mode is a
//     tool permission, not the guarantee.
//   - The prompt and the Agent's instructions go on stdin, never on argv. Only a validated
//     --model value is added to argv. No approval bypass flag is ever passed.
//   - Repository Claude settings are not loaded (ADR-0078 item 8): a repository must not change an
//     agent's tools without a recorded Agent change.
//   - Worktree commands and MCP servers are refused before start until #189 and the ADR-0035
//     gateway provide their enforcement.
//
// Recorded run (2026-12-01, claude 2.1.333, docs/validation/m3/2026-12-01-linux-cap-002-real-cli.md):
// the flags are accepted, the stream and usage fields parse as implemented, and the CLI runs with
// only the Worktree or the scratch directory writable.
//
// Adapted from the earlier internal implementation's provider/claude at commit c8a2f6e
// (ADR-0078); see PROVENANCE.md.
package claude

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/provider/cliagent"
)

// Name is the Provider id.
const Name = "claude"

const executable = "claude"

// baseArgs are the flags of every run; the prompt is on stdin. --verbose is required for
// stream-json with -p. --setting-sources with an empty list loads neither user nor repository
// settings; --strict-mcp-config loads no MCP server that is not passed; --disable-slash-commands
// removes native skills, so Amaru Skills (in the instructions) are the only ones.
var baseArgs = []string{"-p", "--output-format", "stream-json", "--verbose", "--no-session-persistence",
	"--setting-sources", "", "--strict-mcp-config", "--disable-slash-commands"}

// readOnlyTools is the whole built-in tool set of a run that may not edit: no shell, no network.
var readOnlyTools = []string{"Read", "Grep", "Glob"}

// writeTools is the whole built-in tool set of a write run: file tools only. acceptEdits
// pre-approves the edits; the Worker's confinement keeps them in the Worktree.
var writeTools = []string{"Read", "Edit", "Write", "Glob", "Grep"}

// Provider is the Claude agent Provider.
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

func (*Provider) Name() string { return Name }

// Isolation is ambient until a recorded real run shows that no user MCP server, connector or
// native Skill reaches a run (ADR-0078 item 4).
func (*Provider) Isolation() domain.ToolIsolation { return domain.IsolationAmbient }

// Args returns the argv of a request, without the executable. It is exported for tests and the
// recorded real run.
func Args(req ports.AgentRequest) []string {
	argv := append([]string(nil), baseArgs...)
	if req.Model != "" {
		argv = append(argv, "--model", req.Model)
	}
	tools := readOnlyTools
	if req.WorktreeWrite {
		tools = writeTools
		argv = append(argv, "--permission-mode", "acceptEdits", "--allowedTools", strings.Join(writeTools, ","))
	}
	return append(argv, "--tools", strings.Join(tools, ","))
}

func (p *Provider) Start(ctx context.Context, req ports.AgentRequest, sink ports.AgentSink) (ports.AgentRun, error) {
	if err := cliagent.Check(req); err != nil {
		return nil, fmt.Errorf("claude: %w", err)
	}
	if len(req.WorktreeCommands) > 0 {
		return nil, cliagent.Refuse(Name, ports.RefusalWorktreeCommands, "worktree commands need a proven command sandbox (#189)")
	}
	if len(req.MCPServers) > 0 {
		return nil, cliagent.Refuse(Name, ports.RefusalMCP, "MCP servers need the Worker-side gateway (ADR-0035)")
	}
	path, err := p.res.Find(executable)
	if err != nil {
		return nil, fmt.Errorf("claude: %w", err)
	}
	spec := ports.ProcSpec{Path: path, Args: Args(req), Dir: req.Worktree, Stdin: cliagent.Stdin(req), Confine: cliagent.Confinement(req, p.state...)}
	return cliagent.Start(ctx, p.run, spec, sink, cliagent.Spec{Name: Name, Model: req.Model, Parse: newParser(), Redactor: p.red})
}

// Stream parsing of `claude -p --output-format stream-json --verbose`, one JSON object per line.
// Unknown lines and types are ignored, so CLI additions do not break a run.

type line struct {
	Type           string `json:"type"`
	Subtype        string `json:"subtype"`
	Model          string `json:"model"`
	PermissionMode string `json:"permissionMode"`
	Message        struct {
		Content []block `json:"content"`
	} `json:"message"`
	IsError bool   `json:"is_error"`
	Result  string `json:"result"`
	Denials []struct {
		ToolName string `json:"tool_name"`
	} `json:"permission_denials"`
	Usage *struct {
		Input      *uint64 `json:"input_tokens"`
		Output     *uint64 `json:"output_tokens"`
		CacheRead  *uint64 `json:"cache_read_input_tokens"`
		CacheWrite *uint64 `json:"cache_creation_input_tokens"`
	} `json:"usage"`
	CostUSD    *float64 `json:"total_cost_usd"`
	DurationMS *uint64  `json:"duration_ms"`
}

type block struct {
	Type    string          `json:"type"`
	Text    string          `json:"text"`
	Name    string          `json:"name"`
	Input   json.RawMessage `json:"input"`
	IsError bool            `json:"is_error"`
	Content json.RawMessage `json:"content"`
}

const maxSnippet = 200

// newParser returns a parser for one run; it remembers the model the session reported.
func newParser() cliagent.Parser {
	var model string
	return func(raw []byte) cliagent.Line {
		var l line
		if json.Unmarshal(raw, &l) != nil {
			return cliagent.Line{}
		}
		switch l.Type {
		case "system":
			if l.Subtype == "init" {
				if domain.ValidModel(l.Model) {
					model = l.Model
				}
				return items(ports.AgentText, fmt.Sprintf("Claude session started (model %s, permission mode %s)", orUnknown(l.Model), orUnknown(l.PermissionMode)))
			}
		case "assistant":
			var out []cliagent.Item
			for _, b := range l.Message.Content {
				switch b.Type {
				case "text":
					if strings.TrimSpace(b.Text) != "" {
						out = append(out, cliagent.Item{Stream: ports.AgentText, Text: b.Text})
					}
				case "tool_use":
					out = append(out, cliagent.Item{Stream: ports.AgentTool, Text: b.Name + toolDetail(b.Input)})
				}
			}
			return cliagent.Line{Items: out}
		case "user":
			var out []cliagent.Item
			for _, b := range l.Message.Content {
				if b.Type == "tool_result" && b.IsError {
					out = append(out, cliagent.Item{Stream: ports.AgentError, Text: "Tool error: " + cliagent.Snippet(contentText(b.Content), maxSnippet)})
				}
			}
			return cliagent.Line{Items: out}
		case "result":
			out := cliagent.Line{Verdict: &cliagent.Verdict{Failed: l.IsError || strings.HasPrefix(l.Subtype, "error"), Message: l.Result}}
			for _, d := range l.Denials {
				out.Items = append(out.Items, cliagent.Item{Stream: ports.AgentDenial, Text: d.ToolName})
			}
			out.Usage = usage(l, model)
			return out
		}
		return cliagent.Line{}
	}
}

// usage maps the result line's usage, cost and duration (fixes prototype finding F-41). A field
// that is absent stays nil and becomes unknown; a present 0 is a reported 0.
func usage(l line, model string) *ports.UsageReport {
	u := &ports.UsageReport{Model: model}
	if l.Usage != nil {
		u.InputTokens = reported(l.Usage.Input)
		u.OutputTokens = reported(l.Usage.Output)
		u.CacheReadTokens = reported(l.Usage.CacheRead)
		u.CacheWriteTokens = reported(l.Usage.CacheWrite)
	}
	u.WallDurationMS = reported(l.DurationMS)
	if c := l.CostUSD; c != nil && *c >= 0 && !math.IsInf(*c, 0) && !math.IsNaN(*c) {
		u.Cost = &ports.Cost{Source: ports.UsageReported, Amount: strconv.FormatFloat(*c, 'f', -1, 64), Currency: "USD"}
	}
	return u
}

func reported(v *uint64) *ports.IntMeasurement {
	if v == nil {
		return nil
	}
	return cliagent.Reported(*v)
}

func items(s ports.AgentStream, text string) cliagent.Line {
	return cliagent.Line{Items: []cliagent.Item{{Stream: s, Text: text}}}
}

// toolDetail shows a short hint of what a tool was asked to do.
func toolDetail(input json.RawMessage) string {
	var m map[string]any
	if json.Unmarshal(input, &m) != nil {
		return ""
	}
	for _, k := range []string{"description", "file_path", "command", "pattern", "path", "url"} {
		if s, ok := m[k].(string); ok && s != "" {
			return " — " + cliagent.Snippet(s, maxSnippet)
		}
	}
	return ""
}

func contentText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var parts []struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &parts) == nil {
		var b strings.Builder
		for _, p := range parts {
			b.WriteString(p.Text)
		}
		return b.String()
	}
	return ""
}

func orUnknown(s string) string {
	if s == "" {
		return "unknown"
	}
	return s
}
