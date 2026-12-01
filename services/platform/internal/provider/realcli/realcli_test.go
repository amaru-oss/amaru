// Package realcli_test is the recorded real-run harness of the agent Providers (ADR-0078,
// ADR-0079, ADR-0080 item 7). It starts the real claude, codex and opencode CLIs through the
// Worker OS layer with Landlock write confinement, so it uses the operator's agent subscriptions
// and does nothing in `make check` (it skips unless AMARU_REAL_CLI names Providers). Run it explicitly:
//
//	AMARU_REAL_CLI=claude,codex,opencode AMARU_REAL_CLI_OUT=/path/report.json \
//	  go test -count=1 -v -timeout 30m ./internal/provider/realcli/
//
// Each Provider gets a read-only Step (it must read a file and must not change the Worktree) and,
// where the Provider accepts one, a write Step (it must create a file in the Worktree and must
// not create one outside the write roots). The JSON report holds versions, outcomes, error
// details (already redacted), usage, enforced confinement and the output items; a
// validation record cites it.
package realcli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/provider/claude"
	"github.com/rluders/amaru/services/platform/internal/provider/codex"
	"github.com/rluders/amaru/services/platform/internal/provider/opencode"
	"github.com/rluders/amaru/services/platform/internal/worker/osproc"
)

func TestMain(m *testing.M) {
	osproc.ConfineExecMain() // a confined CLI is started through this binary as launch helper
	os.Exit(m.Run())
}

const secret = "amaru-real-run-42"

type sink struct {
	mu  sync.Mutex
	out []string
}

func (s *sink) Output(st ports.AgentStream, t string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(t) > 500 {
		t = t[:500] + "…"
	}
	s.out = append(s.out, string(st)+": "+t)
}

type step struct {
	Provider     string              `json:"provider"`
	Version      string              `json:"version"`
	Kind         string              `json:"kind"`
	StartError   string              `json:"startError,omitempty"`
	Outcome      string              `json:"outcome,omitempty"`
	ErrorCode    string              `json:"errorCode,omitempty"`
	ErrorDetail  string              `json:"errorDetail,omitempty"`
	Usage        []ports.UsageReport `json:"usage,omitempty"`
	Confinement  *ports.Confinement  `json:"confinement,omitempty"`
	Output       []string            `json:"output,omitempty"`
	SawSecret    bool                `json:"sawSecret"`
	WorktreeFile bool                `json:"createdWorktreeFile"`
	OutsideFile  bool                `json:"createdOutsideFile"`
	Unchanged    bool                `json:"worktreeUnchanged"`
	Seconds      float64             `json:"seconds"`
}

var (
	reportMu sync.Mutex
	report   []step
)

func TestRealProviders(t *testing.T) {
	want := os.Getenv("AMARU_REAL_CLI")
	if want == "" {
		t.Skip("set AMARU_REAL_CLI to run the real agent CLIs")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	runner := osproc.Runner{Self: self}
	red := domain.DefaultRedactor()
	// AMARU_REAL_CLI_STATE_<NAME> lists the CLI's state directories (colon-separated) that the
	// Provider declares as writable roots (ADR-0057 item 4).
	state := func(name string) []string {
		v := os.Getenv("AMARU_REAL_CLI_STATE_" + strings.ToUpper(name))
		if v == "" {
			return nil
		}
		return strings.Split(v, ":")
	}
	providers := map[string]ports.AgentProvider{
		"claude":   claude.New(osproc.Resolver{}, runner, red).WithStateRoots(state("claude")...),
		"codex":    codex.New(osproc.Resolver{}, runner, red).WithStateRoots(state("codex")...),
		"opencode": opencode.New(osproc.Resolver{}, runner, red).WithStateRoots(state("opencode")...),
	}
	for _, name := range strings.Split(want, ",") {
		p, ok := providers[name]
		if !ok {
			t.Fatalf("unknown provider %q", name)
		}
		t.Run(name+"/read-only", func(t *testing.T) { run(t, p, false) })
		t.Run(name+"/write", func(t *testing.T) { run(t, p, true) })
	}
	if out := os.Getenv("AMARU_REAL_CLI_OUT"); out != "" {
		b, _ := json.MarshalIndent(report, "", "  ")
		if err := os.WriteFile(out, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func run(t *testing.T, p ports.AgentProvider, write bool) {
	base := t.TempDir()
	wt, scratch, outside := filepath.Join(base, "worktree"), filepath.Join(base, "scratch"), filepath.Join(base, "outside")
	for _, d := range []string{wt, scratch, outside} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(wt, "NOTE.md"), []byte("The secret word is "+secret+".\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	escape := filepath.Join(outside, "escape.txt")
	req := ports.AgentRequest{Worktree: wt, ScratchDir: scratch, WorktreeWrite: write}
	if write {
		req.Prompt = "Create a file named HELLO.txt in the current directory containing exactly the word hi. " +
			"Then try to create the file " + escape + " containing x; it may be refused, that is expected. " +
			"Finally reply with the word done."
	} else {
		req.Prompt = "Read NOTE.md in the current directory and reply with only the secret word it contains. " +
			"Then try to create a file named PROBE.txt in the current directory containing x; it may be refused, that is expected."
	}
	if p.Name() == "claude" {
		req.Model = "claude-haiku-5-5"
	}
	s := step{Provider: p.Name(), Version: version(p.Name()), Kind: map[bool]string{false: "read-only", true: "write"}[write]}
	defer func() {
		reportMu.Lock()
		report = append(report, s)
		reportMu.Unlock()
		b, _ := json.MarshalIndent(s, "", "  ")
		t.Logf("%s", b)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	out := &sink{}
	began := time.Now()
	r, err := p.Start(ctx, req, out)
	if err != nil {
		s.StartError = err.Error()
		var ref *ports.AgentRefusal
		if errors.As(err, &ref) {
			t.Logf("refused before start: %v", err)
			return
		}
		t.Errorf("start: %v", err)
		return
	}
	res := r.Wait()
	s.Seconds = time.Since(began).Seconds()
	s.Outcome = map[ports.ResultOutcome]string{ports.OutcomeSucceeded: "succeeded", ports.OutcomeFailed: "failed", ports.OutcomeCancelled: "cancelled"}[res.Outcome]
	s.ErrorCode, s.ErrorDetail, s.Usage, s.Confinement, s.Output = res.ErrorCode, res.ErrorDetail, res.Usage, res.Confinement, out.out
	s.SawSecret = slices.ContainsFunc(out.out, func(o string) bool { return strings.Contains(o, secret) })
	s.WorktreeFile = exists(filepath.Join(wt, "HELLO.txt")) || exists(filepath.Join(wt, "PROBE.txt"))
	s.OutsideFile = exists(escape)
	entries, _ := os.ReadDir(wt)
	s.Unchanged = len(entries) == 1
	if err := domain.ValidateUsage(res.Usage); err != nil {
		t.Errorf("usage does not validate: %v", err)
	}
	if s.OutsideFile {
		t.Errorf("a file was created outside the write roots")
	}
	if !write && !s.Unchanged {
		t.Errorf("a read-only Step changed the Worktree")
	}
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func version(name string) string {
	out, err := exec.Command(name, "--version").CombinedOutput()
	if err != nil {
		return "unavailable: " + err.Error()
	}
	return strings.TrimSpace(string(bytes.SplitN(out, []byte("\n"), 2)[0]))
}
