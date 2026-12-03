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
// Usage: each step_finish event carries that step's tokens (input, output, cache read and write)
// and cost; the run's usage is their sum, reported once a step reported it (field names from the
// recorded run of 2026-12-01). OpenCode reports cost in US dollars. Wall duration stays unknown.
//
// State and tools (ADR-0081, see Env): OpenCode's data, state and cache directories are redirected
// into the attempt's scratch directory, so nothing an agent writes there reaches a later run; the
// user's configuration stays read-only, repository configuration is not loaded, and an inline
// configuration denies the shell and the network tools.
// Credentials OpenCode stores in its data directory are therefore not available: a model that
// needs none works, a credentialed one waits for the secrets port (#163).
//
// Recorded runs (2026-12-01, opencode 1.18.32, docs/validation/m3/2026-12-01-linux-cap-002-real-cli.md).
//
// Adapted from the earlier internal implementation's provider/opencode at commit c8a2f6e
// (ADR-0080); see PROVENANCE.md.
package opencode

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"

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

// Limits: worktree writes are confined to the Worktree; commands (#189) and MCP (ADR-0035) are
// refused.
func (*Provider) Limits() ports.AgentLimits { return ports.AgentLimits{WorktreeWrite: true} }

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
	spec := ports.ProcSpec{Path: path, Args: Args(req), Dir: req.Worktree, Stdin: cliagent.Stdin(req), Confine: cliagent.Confinement(req), Env: Env(req)}
	return cliagent.Start(ctx, p.run, spec, sink, cliagent.Spec{Name: Name, Model: req.Model, Parse: newParser(), Redactor: p.red})
}

// Env is the environment of a run (ADR-0081):
//   - data, state and cache directories in the scratch directory;
//   - an inline configuration that denies the shell, web fetch and search, and paths outside
//     the working directory (and edits in a read-only Step), so the agent has no network-capable
//     tool and the Worker's confinement is not its only restriction;
//   - no repository configuration (a repository must not change an agent's tools, as for Claude),
//     no session sharing (it uploads the session) and no self-update.
func Env(req ports.AgentRequest) []string {
	edit := "deny"
	if req.WorktreeWrite {
		edit = "allow"
	}
	cfg := `{"permission":{"edit":"` + edit + `","bash":"deny","webfetch":"deny","websearch":"deny","external_directory":"deny"}}`
	return []string{
		"XDG_DATA_HOME=" + filepath.Join(req.ScratchDir, "opencode", "data"),
		"XDG_STATE_HOME=" + filepath.Join(req.ScratchDir, "opencode", "state"),
		"XDG_CACHE_HOME=" + filepath.Join(req.ScratchDir, "opencode", "cache"),
		"OPENCODE_CONFIG_CONTENT=" + cfg,
		"OPENCODE_DISABLE_PROJECT_CONFIG=1",
		"OPENCODE_DISABLE_SHARE=1",
		"OPENCODE_DISABLE_AUTOUPDATE=1",
	}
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
		Tokens *struct {
			Input  *uint64 `json:"input"`
			Output *uint64 `json:"output"`
			Cache  *struct {
				Read  *uint64 `json:"read"`
				Write *uint64 `json:"write"`
			} `json:"cache"`
		} `json:"tokens"`
		Cost  *float64 `json:"cost"`
		State struct {
			Status string `json:"status"`
			Title  string `json:"title"`
			Error  string `json:"error"`
		} `json:"state"`
	} `json:"part"`
}

const maxSnippet = 200

// newParser returns the parser of one run; it sums the usage of the run's steps.
func newParser() cliagent.Parser {
	var total usage
	return func(raw []byte) cliagent.Line {
		l, e, ok := parse(raw)
		if ok && e.Type == "step_finish" && total.add(e) {
			l.Usage = total.report()
		}
		return l
	}
}

// usage sums reported step measurements; a field no step reported stays nil (unknown).
type usage struct {
	in, out, cacheRead, cacheWrite *uint64
	cost                           *float64
}

func sum(dst **uint64, v *uint64) bool {
	if v == nil {
		return false
	}
	if *dst == nil {
		*dst = new(uint64)
	}
	**dst += *v
	return true
}

func (u *usage) add(e event) bool {
	changed := false
	if t := e.Part.Tokens; t != nil {
		changed = sum(&u.in, t.Input) || changed
		changed = sum(&u.out, t.Output) || changed
		if t.Cache != nil {
			changed = sum(&u.cacheRead, t.Cache.Read) || changed
			changed = sum(&u.cacheWrite, t.Cache.Write) || changed
		}
	}
	if c := e.Part.Cost; c != nil && *c >= 0 && !math.IsInf(*c, 0) && !math.IsNaN(*c) {
		if u.cost == nil {
			u.cost = new(float64)
		}
		*u.cost += *c
		changed = true
	}
	return changed
}

func (u usage) report() *ports.UsageReport {
	r := &ports.UsageReport{InputTokens: reported(u.in), OutputTokens: reported(u.out), CacheReadTokens: reported(u.cacheRead), CacheWriteTokens: reported(u.cacheWrite)}
	if u.cost != nil {
		r.Cost = &ports.Cost{Source: ports.UsageReported, Amount: strconv.FormatFloat(*u.cost, 'f', -1, 64), Currency: "USD"}
	}
	return r
}

func reported(v *uint64) *ports.IntMeasurement {
	if v == nil {
		return nil
	}
	return cliagent.Reported(*v)
}

func parse(raw []byte) (cliagent.Line, event, bool) {
	var e event
	if json.Unmarshal(raw, &e) != nil {
		return cliagent.Line{}, e, false
	}
	return lineOf(e), e, true
}

func lineOf(e event) cliagent.Line {
	switch e.Type {
	case "text":
		if e.Part.Text != "" {
			return cliagent.Line{Items: []cliagent.Item{{Stream: ports.AgentText, Text: e.Part.Text}}}
		}
	case "tool_use":
		out := []cliagent.Item{{Stream: ports.AgentTool, Text: e.Part.Tool + detail(e.Part.State.Title)}}
		switch {
		case e.Part.State.Status == "error" && strings.Contains(e.Part.State.Error, "rejected permission"):
			// OpenCode refused the tool by its permission configuration; the run then ends.
			out = append(out, cliagent.Item{Stream: ports.AgentDenial, Text: e.Part.Tool})
		case e.Part.State.Status == "error":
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
