package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestGrantAuditEvent(t *testing.T) {
	made := time.Date(2026, 10, 28, 9, 0, 0, 0, time.UTC)
	now := time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)
	owner := Principal{Kind: PrincipalHuman, ID: "u1", Role: RoleOwner}
	g, err := NewGrant(made, owner, Grant{Reason: "needed for the test", ID: "g1", Level: GrantProject, ProjectID: "p1",
		Subject: Subject{Kind: SubjectWorkflow, ID: "wf"}, Capabilities: []Capability{"mcp.call"}})
	if err != nil {
		t.Fatal(err)
	}

	ev, err := GrantAuditEvent(nil, g, now)
	if err != nil || ev.Kind != AuditGrantCreated || ev.Actor != "u1" || ev.ActorKind != ActorHuman || !ev.At.Equal(made) || ev.ProjectID != "p1" {
		t.Fatalf("created: %+v, %v", ev, err)
	}

	revoked := g
	if err := revoked.Revoke(now, owner, "left the team"); err != nil {
		t.Fatal(err)
	}
	ev, err = GrantAuditEvent(&g, revoked, made)
	if err != nil || ev.Kind != AuditGrantRevoked || ev.Actor != "u1" || ev.Reason != "left the team" || !ev.At.Equal(now) {
		t.Fatalf("revoked: %+v, %v", ev, err)
	}

	lapsed := g
	if err := lapsed.Lapse(); err != nil {
		t.Fatal(err)
	}
	if ev, err = GrantAuditEvent(&g, lapsed, now); err != nil || ev.Kind != AuditGrantLapsed || ev.ActorKind != ActorPlatform || ev.Reason != AuditReasonDefinitionChanged {
		t.Fatalf("lapsed: %+v, %v", ev, err)
	}
	expired := g
	if err := expired.Expire(); err != nil {
		t.Fatal(err)
	}
	if ev, err = GrantAuditEvent(&g, expired, now); err != nil || ev.Kind != AuditGrantExpired || ev.Reason != AuditReasonExpired {
		t.Fatalf("expired: %+v, %v", ev, err)
	}

	// Not lifecycle steps: a no-op, a move out of a final state, and a new Grant that is not active.
	if _, err := GrantAuditEvent(&g, g, now); !errors.Is(err, ErrInvalid) {
		t.Fatalf("active to active: %v", err)
	}
	if _, err := GrantAuditEvent(&revoked, lapsed, now); !errors.Is(err, ErrInvalid) {
		t.Fatalf("revoked to lapsed: %v", err)
	}
	if _, err := GrantAuditEvent(nil, revoked, now); !errors.Is(err, ErrInvalid) {
		t.Fatalf("new grant already revoked: %v", err)
	}
}

// ADR-0077 items 1–4: every audit event has an actor and a reason.
func TestAuditEventsCarryAReason(t *testing.T) {
	owner := Principal{Kind: PrincipalHuman, ID: "u1", Role: RoleOwner}
	base := Grant{ID: "g1", Level: GrantOrganization, Subject: Subject{Kind: SubjectAgent, ID: "a"}, Capabilities: []Capability{"mcp.call"}}

	t.Run("a grant says why it is made", func(t *testing.T) {
		for _, reason := range []string{"", "  \n"} {
			g := base
			g.Reason = reason
			if _, err := NewGrant(t0, owner, g); !errors.Is(err, ErrReasonRequired) {
				t.Errorf("reason %q: %v", reason, err)
			}
		}
		long := base
		long.Reason = strings.Repeat("x", MaxGrantReason+1)
		if _, err := NewGrant(t0, owner, long); !errors.Is(err, ErrInvalid) {
			t.Errorf("long reason: %v", err)
		}
		g := base
		g.Reason = "the release Agent pushes tags"
		made, err := NewGrant(t0, owner, g)
		if err != nil {
			t.Fatal(err)
		}
		ev, err := GrantAuditEvent(nil, made, t0)
		if err != nil || ev.Reason != "the release Agent pushes tags" {
			t.Fatalf("created: %+v, %v", ev, err)
		}
		// A Grant read back without its reason is invalid, and cannot be audited.
		made.Reason = ""
		if err := made.Validate(); !errors.Is(err, ErrInvalid) {
			t.Errorf("validate without reason: %v", err)
		}
		if _, err := GrantAuditEvent(nil, made, t0); !errors.Is(err, ErrInvalid) {
			t.Errorf("audit without reason: %v", err)
		}
	})

	t.Run("an approval without a rationale is audited by the evidence approved", func(t *testing.T) {
		ev, err := NewEvidence(EvidenceItem{Kind: "execution", ID: "e1"})
		if err != nil {
			t.Fatal(err)
		}
		a, err := NewApproval(t0, "a1", "p1", ApprovalGate{Kind: GatePolicyRequired, ExecutionID: "e1", StepID: "s1", Capability: "git.push"},
			Principal{Kind: PrincipalHuman, ID: "u2", Role: RoleContributor}, ev)
		if err != nil {
			t.Fatal(err)
		}
		maintainer := Principal{Kind: PrincipalHuman, ID: "m1", Role: RoleMaintainer}
		bare, said := a, a
		if err := bare.Decide(t0, maintainer, OutcomeApproved, "", ev.Digest); err != nil {
			t.Fatal(err)
		}
		if err := said.Decide(t0, maintainer, OutcomeApproved, "diff reviewed", ev.Digest); err != nil {
			t.Fatal(err)
		}
		if got, err := ApprovalAuditEvent(&a, bare); err != nil || got.Reason != "approved evidence "+ev.Digest || got.Actor != "m1" {
			t.Errorf("without rationale: %+v, %v", got, err)
		}
		if got, err := ApprovalAuditEvent(&a, said); err != nil || got.Reason != "diff reviewed" {
			t.Errorf("with rationale: %+v, %v", got, err)
		}
	})

	t.Run("a trust without a hash is audited by its target", func(t *testing.T) {
		key := ProjectKey("ssh://github.com/acme/app#0123456789abcdef0123456789abcdef01234567")
		tr, err := NewTrust(t0, owner, key, TrustProject, "", "")
		if err != nil {
			t.Fatal(err)
		}
		if got, err := TrustAuditEvent(nil, tr); err != nil || got.Reason != "trusted project" || got.Actor != "u1" {
			t.Errorf("project trust: %+v, %v", got, err)
		}
	})
}
