package agentresolve_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/ports/fakes"
	"github.com/rluders/amaru/services/platform/internal/provider/agentresolve"
	"github.com/rluders/amaru/services/platform/internal/provider/claude"
	"github.com/rluders/amaru/services/platform/internal/provider/codex"
	"github.com/rluders/amaru/services/platform/internal/provider/opencode"
)

type sink struct{}

func (sink) Output(ports.AgentStream, string) {}

func providers() []ports.AgentProvider {
	res := fakes.Resolver{"claude": "/bin/claude", "codex": "/bin/codex", "opencode": "/bin/opencode"}
	red := domain.DefaultRedactor()
	return []ports.AgentProvider{
		claude.New(res, &fakes.ProcessRunner{}, red),
		codex.New(res, &fakes.ProcessRunner{}, red),
		codex.New(res, &fakes.ProcessRunner{}, red).WithVerifiedCommandSandbox(),
		opencode.New(res, &fakes.ProcessRunner{}, red),
	}
}

// TestLimitsAgreeWithStart: what a Provider declares to the Coordinator is exactly what its
// Start refuses, so a Step refused at Submit would have been refused by the Worker, and a Step
// accepted at Submit is not refused by the Worker for its scope.
func TestLimitsAgreeWithStart(t *testing.T) {
	scopes := []struct {
		write    bool
		commands []string
		mcp      []string
	}{
		{}, {write: true}, {mcp: []string{"docs"}}, {write: true, mcp: []string{"docs"}},
		{write: true, commands: []string{"go test"}}, {write: true, commands: []string{"go test"}, mcp: []string{"docs"}},
	}
	for i, p := range providers() {
		for _, sc := range scopes {
			t.Run(fmt.Sprintf("%d-%s-%v-%d-%d", i, p.Name(), sc.write, len(sc.commands), len(sc.mcp)), func(t *testing.T) {
				req := ports.AgentRequest{Prompt: "p", Worktree: "/wt", ScratchDir: "/scratch", WorktreeWrite: sc.write, WorktreeCommands: sc.commands, MCPServers: sc.mcp}
				want := p.Limits().Refusal(sc.write, len(sc.commands), len(sc.mcp))
				run, err := p.Start(context.Background(), req, sink{})
				var ref *ports.AgentRefusal
				switch {
				case want == "" && err != nil:
					t.Fatalf("limits accept, Start: %v", err)
				case want == "":
					run.Cancel()
					run.Wait()
				case !errors.As(err, &ref) || ref.Reason != want:
					t.Fatalf("limits refuse %s, Start: %v", want, err)
				}
			})
		}
	}
}

func TestResolve(t *testing.T) {
	ps := providers()
	r, err := agentresolve.New(ps[0], ps[1], ps[3]) // claude, unverified codex, opencode
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	cases := []struct {
		pref []string
		id   string
		res  domain.Resolution
	}{
		{nil, "claude", domain.ResolutionDefault},
		{[]string{"opencode", "claude"}, "opencode", domain.ResolutionPreference},
		{[]string{"gemini", "codex"}, "codex", domain.ResolutionPreference},
	}
	for _, c := range cases {
		got, err := r.Resolve(ctx, c.pref)
		if err != nil || got.ID != c.id || got.Resolution != c.res || got.Isolation != domain.IsolationAmbient {
			t.Fatalf("%v: %+v %v", c.pref, got, err)
		}
	}
	if got, _ := r.Resolve(ctx, []string{"codex"}); got.Limits.Unusable != ports.RefusalCommandSandbox {
		t.Fatalf("codex limits %+v", got.Limits)
	}
	if _, err := r.Resolve(ctx, []string{"gemini"}); !errors.Is(err, ports.ErrProviderUnavailable) {
		t.Fatalf("unmet preference: %v", err)
	}
	empty, _ := agentresolve.New()
	if _, err := empty.Resolve(ctx, nil); !errors.Is(err, ports.ErrProviderUnavailable) {
		t.Fatalf("no providers: %v", err)
	}
	if _, err := agentresolve.New(ps[1], ps[2]); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("duplicate: %v", err)
	}
}
