package agentdef

import (
	"errors"
	"strings"
	"testing"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

const reviewer = `schemaVersion: 1
id: reviewer
name: Reviewer
role: Reviews changes
instructions: Review the diff.
requestedCapabilities: [code.review]
providerPreference: [claude-code]
model: sonnet
models:
  codex: gpt-5
worktreeWrite: true
worktreeCommands: [go test]
status: disabled
`

func TestParseAndEncodeRoundTrip(t *testing.T) {
	a, err := Parse([]byte(reviewer))
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != "reviewer" || a.Status != domain.AgentDisabled || !a.WorktreeWrite || a.Models["codex"] != "gpt-5" || len(a.RequestedCapabilities) != 1 {
		t.Fatalf("parsed: %+v", a)
	}
	out, err := Encode(a)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Parse(out)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if domain.HashAgent(again) != domain.HashAgent(a) {
		t.Fatalf("round trip changed the definition:\n%s", out)
	}
	if strings.Contains(string(out), "revision") || strings.Contains(string(out), "createdAt") {
		t.Fatalf("Platform-recorded fields in the file:\n%s", out)
	}
}

func TestParseDefaultsStatusToActive(t *testing.T) {
	a, err := Parse([]byte("schemaVersion: 1\nid: helper\nname: Helper\ninstructions: Help.\n"))
	if err != nil || a.Status != domain.AgentActive {
		t.Fatalf("%+v %v", a, err)
	}
}

func TestParseRefuses(t *testing.T) {
	if _, err := Parse([]byte("schemaVersion: 1\nid: agent-a\nname: A\ninstructions: x\n")); err != nil {
		t.Fatalf("baseline must parse: %v", err)
	}
	for name, text := range map[string]string{
		"empty":          "",
		"no version":     "id: agent-a\nname: A\ninstructions: x\n",
		"future version": "schemaVersion: 2\nid: agent-a\nname: A\ninstructions: x\n",
		"unknown field":  "schemaVersion: 1\nid: agent-a\nname: A\ninstructions: x\nworkspaceWrite: true\n",
		"revision field": "schemaVersion: 1\nid: agent-a\nname: A\ninstructions: x\nrevision: 3\n",
		"two documents":  "schemaVersion: 1\nid: agent-a\nname: A\ninstructions: x\n---\nschemaVersion: 1\n",
		"alias":          "schemaVersion: 1\nid: agent-a\nname: &n A\ninstructions: *n\n",
		"invalid agent":  "schemaVersion: 1\nid: agent-a\nname: A\ninstructions: \"\"\n",
		"bad status":     "schemaVersion: 1\nid: agent-a\nname: A\ninstructions: x\nstatus: retired\n",
		"malformed":      "schemaVersion: [1\n",
		"too large":      "schemaVersion: 1\nid: agent-a\nname: A\ninstructions: " + strings.Repeat("x", MaxBytes) + "\n",
	} {
		if _, err := Parse([]byte(text)); !errors.Is(err, domain.ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestEncodeRefusesInvalidAgent(t *testing.T) {
	if _, err := Encode(domain.Agent{ID: "a"}); !errors.Is(err, domain.ErrInvalid) {
		t.Fatal(err)
	}
}
