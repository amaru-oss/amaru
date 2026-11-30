package domain

import (
	"errors"
	"testing"
	"time"
)

func TestRestoreAgentHistory(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	h, err := NewAgentHistory(Agent{ID: "agent-a", Name: "A", Instructions: "x", Status: AgentActive}, now)
	if err != nil {
		t.Fatal(err)
	}
	name := "B"
	if _, _, err := h.Update(1, AgentPatch{Name: &name}, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := h.Delete(2, now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreAgentHistory(h.Versions())
	if err != nil {
		t.Fatal(err)
	}
	if _, gone := restored.Deleted(); !gone || restored.Head().Revision != 3 {
		t.Fatalf("restored head: %+v", restored.Head())
	}
	if _, err := restored.Recreate(3, Agent{ID: "agent-a", Name: "C", Instructions: "y", Status: AgentActive}, now.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	versions := h.Versions()
	gap := []AgentVersion{versions[0], versions[2]}
	tampered := h.Versions()
	tampered[1].Definition.Name = "tampered"
	otherID := h.Versions()
	otherID[1].Definition.ID = "agent-b"
	otherID[1].Hash = HashAgent(otherID[1].Definition)
	for name, vs := range map[string][]AgentVersion{"empty": nil, "gap": gap, "tampered": tampered, "other id": otherID} {
		if _, err := RestoreAgentHistory(vs); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
