//go:build pg

package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

// forcedAudit installs a trigger that makes every audit_events insert fail. At "insert" the
// failure is raised by the insert itself, after the authority row was written in the same
// transaction; at "commit" a deferred constraint trigger raises it when the transaction commits,
// after both rows were written. The returned function removes the trigger.
func forcedAudit(t *testing.T, db *sql.DB, at string) func() {
	t.Helper()
	ctx := context.Background()
	stmts := []string{`CREATE OR REPLACE FUNCTION test_forced_audit_failure() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'forced audit failure';
END;
$$ LANGUAGE plpgsql`}
	switch at {
	case "insert":
		stmts = append(stmts, `CREATE TRIGGER test_forced_audit BEFORE INSERT ON audit_events FOR EACH ROW EXECUTE FUNCTION test_forced_audit_failure()`)
	case "commit":
		stmts = append(stmts, `CREATE CONSTRAINT TRIGGER test_forced_audit AFTER INSERT ON audit_events DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION test_forced_audit_failure()`)
	default:
		t.Fatalf("unknown failure point %q", at)
	}
	for _, s := range stmts {
		if _, err := db.ExecContext(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	return func() {
		t.Helper()
		if _, err := db.ExecContext(ctx, `DROP TRIGGER test_forced_audit ON audit_events`); err != nil {
			t.Fatal(err)
		}
	}
}

// auditState is what a failed write must leave untouched: the log and its sequence counter.
type auditState struct {
	events  []domain.AuditEvent
	lastSeq int64
}

func readAuditState(t *testing.T, db *sql.DB) auditState {
	t.Helper()
	evs, err := readAudit(context.Background(), db, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	var last int64
	if err := db.QueryRow(`SELECT last_seq FROM audit_counter`).Scan(&last); err != nil {
		t.Fatal(err)
	}
	return auditState{evs, last}
}

// render turns what a read returned into a comparable string; a missing row is "absent".
func render(t *testing.T, v any, err error) string {
	t.Helper()
	if errors.Is(err, domain.ErrNotFound) {
		return "absent"
	}
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestAuthorityChangesAndAuditEventsCommitTogether forces the audit write of each authority change
// to fail, at the insert and at commit, and checks that the change, its audit event, its command
// outcome and the audit sequence are all left as they were; the same change then succeeds with
// the next sequence number, an actor and a reason (FEAT-POL-003, ADR-0077 items 1 and 8).
func TestAuthorityChangesAndAuditEventsCommitTogether(t *testing.T) {
	ctx := context.Background()
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	owner := domain.Principal{Kind: domain.PrincipalHuman, ID: "owner-1", Role: domain.RoleOwner}
	maintainer := domain.Principal{Kind: domain.PrincipalHuman, ID: "m1", Role: domain.RoleMaintainer}
	project := domain.ProjectKey("ssh://github.com/acme/audit#0123456789abcdef0123456789abcdef01234567")
	newGrant := func(t *testing.T) domain.Grant {
		t.Helper()
		g, err := domain.NewGrant(t0, owner, domain.Grant{ID: "g1", Reason: "release automation needs to push tags",
			Level: domain.GrantProject, ProjectID: "p1", Subject: domain.Subject{Kind: domain.SubjectWorkflow, ID: "release"},
			Capabilities: []domain.Capability{"git.push"}})
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	// waiting returns an Execution whose only Step waits for the returned requested Approval.
	waiting := func(t *testing.T) (domain.Execution, []domain.StepExecution, domain.Approval) {
		t.Helper()
		e := domain.Execution{ID: "e1", State: domain.ExecQueued, CreatedAt: t0}
		steps := []domain.StepExecution{{ID: "e1.push", ExecutionID: "e1", State: domain.StepPending}}
		if err := steps[0].RequireApproval(); err != nil {
			t.Fatal(err)
		}
		ev, err := domain.NewEvidence(domain.EvidenceItem{Kind: "execution", ID: "e1"}, domain.EvidenceItem{Kind: "step_execution", ID: "e1.push"})
		if err != nil {
			t.Fatal(err)
		}
		a, err := domain.NewApproval(t0, "a1", "p1", domain.ApprovalGate{Kind: domain.GatePolicyRequired, ExecutionID: "e1", StepID: "e1.push", Capability: "git.push"},
			domain.Principal{Kind: domain.PrincipalHuman, ID: "u1", Role: domain.RoleContributor}, ev)
		if err != nil {
			t.Fatal(err)
		}
		return e, steps, a
	}
	submit := domain.CommandRecord{Name: "execution.submit", Key: "submit-1", Fingerprint: "fp", Result: []byte(`{}`), At: t0}

	type authority struct {
		// change makes the audited write; it must give the same result when run again after a
		// failure, because the failure left nothing behind.
		change func() error
		// observe renders every row the change writes.
		observe func() string
		// command is the command record the change stores with it, if any.
		command func() error
		kind    string
		reason  string
	}
	cases := []struct {
		name  string
		setup func(t *testing.T, db *sql.DB) authority
	}{
		{"grant created", func(t *testing.T, db *sql.DB) authority {
			s := NewGrantStore(db)
			rec := domain.CommandRecord{Name: "grant.create", Key: "grant-1", Fingerprint: "fp", Result: []byte(`{}`), At: t0}
			return authority{
				change:  func() error { _, err := s.CreateOnce(ctx, rec, newGrant(t)); return err },
				observe: func() string { g, err := s.Get(ctx, "g1"); return render(t, g, err) },
				command: func() error { _, err := s.Command(ctx, rec.Name, rec.Key); return err },
				kind:    domain.AuditGrantCreated, reason: "release automation needs to push tags",
			}
		}},
		{"grant revoked", func(t *testing.T, db *sql.DB) authority {
			s := NewGrantStore(db)
			if _, err := s.Create(ctx, newGrant(t)); err != nil {
				t.Fatal(err)
			}
			return authority{
				change: func() error {
					g, err := s.Get(ctx, "g1")
					if err != nil {
						return err
					}
					if err := g.Revoke(t0.Add(time.Hour), owner, "release moved to a new pipeline"); err != nil {
						return err
					}
					_, err = s.Update(ctx, g)
					return err
				},
				observe: func() string { g, err := s.Get(ctx, "g1"); return render(t, g, err) },
				kind:    domain.AuditGrantRevoked, reason: "release moved to a new pipeline",
			}
		}},
		{"grant expired", func(t *testing.T, db *sql.DB) authority {
			s := NewGrantStore(db)
			if _, err := s.Create(ctx, newGrant(t)); err != nil {
				t.Fatal(err)
			}
			return authority{
				change: func() error {
					g, err := s.Get(ctx, "g1")
					if err != nil {
						return err
					}
					if err := g.Expire(); err != nil {
						return err
					}
					_, err = s.Update(ctx, g)
					return err
				},
				observe: func() string { g, err := s.Get(ctx, "g1"); return render(t, g, err) },
				kind:    domain.AuditGrantExpired, reason: domain.AuditReasonExpired,
			}
		}},
		{"project trusted", func(t *testing.T, db *sql.DB) authority {
			if err := NewProjectStore(db).Create(ctx, domain.Project{Key: project, Name: "audit", CreatedAt: t0}); err != nil {
				t.Fatal(err)
			}
			s := NewTrustStore(db)
			rec := domain.CommandRecord{Name: "trust.grant", Key: "trust-1", Fingerprint: "fp", Result: []byte(`{}`), At: t0}
			return authority{
				change: func() error {
					tr, err := domain.NewTrust(t0, owner, project, domain.TrustProject, "", "")
					if err != nil {
						return err
					}
					return s.SaveOnce(ctx, rec, tr)
				},
				observe: func() string { tr, err := s.Get(ctx, project, domain.TrustProject, ""); return render(t, tr, err) },
				command: func() error { _, err := s.Command(ctx, rec.Name, rec.Key); return err },
				kind:    domain.AuditTrustGranted, reason: "trusted project",
			}
		}},
		{"project trust revoked", func(t *testing.T, db *sql.DB) authority {
			if err := NewProjectStore(db).Create(ctx, domain.Project{Key: project, Name: "audit", CreatedAt: t0}); err != nil {
				t.Fatal(err)
			}
			s := NewTrustStore(db)
			tr, err := domain.NewTrust(t0, owner, project, domain.TrustProject, "", "")
			if err != nil {
				t.Fatal(err)
			}
			if err := s.Save(ctx, tr); err != nil {
				t.Fatal(err)
			}
			return authority{
				change: func() error {
					cur, err := s.Get(ctx, project, domain.TrustProject, "")
					if err != nil {
						return err
					}
					if err := cur.Revoke(t0.Add(time.Hour), owner, "the repository changed hands"); err != nil {
						return err
					}
					return s.Save(ctx, cur)
				},
				observe: func() string { cur, err := s.Get(ctx, project, domain.TrustProject, ""); return render(t, cur, err) },
				kind:    domain.AuditTrustRevoked, reason: "the repository changed hands",
			}
		}},
		{"approval requested", func(t *testing.T, db *sql.DB) authority {
			s := NewExecutionStore(db)
			return authority{
				change: func() error {
					e, steps, a := waiting(t)
					_, _, err := s.CreateOnce(ctx, submit, e, steps, a)
					return err
				},
				observe: func() string {
					e, steps, err := s.Get(ctx, "e1")
					a, aerr := s.Approval(ctx, "a1")
					return render(t, []any{e, steps}, err) + render(t, a, aerr)
				},
				command: func() error { _, err := s.Command(ctx, submit.Name, submit.Key); return err },
				kind:    domain.AuditApprovalRequested, reason: "git.push needs approval; requested by human u1",
			}
		}},
		{"approval approved without a rationale", func(t *testing.T, db *sql.DB) authority {
			s := NewExecutionStore(db)
			e, steps, a := waiting(t)
			if _, _, err := s.CreateOnce(ctx, submit, e, steps, a); err != nil {
				t.Fatal(err)
			}
			return authority{
				change: func() error {
					a, err := s.Approval(ctx, "a1")
					if err != nil {
						return err
					}
					_, steps, err := s.Get(ctx, "e1")
					if err != nil {
						return err
					}
					if err := a.Decide(t0.Add(time.Minute), maintainer, domain.OutcomeApproved, "", a.Evidence.Digest); err != nil {
						return err
					}
					if err := steps[0].Approve(); err != nil {
						return err
					}
					_, err = s.Commit(ctx, ports.ExecutionChange{Steps: steps, Approvals: []domain.Approval{a}})
					return err
				},
				observe: func() string {
					_, steps, err := s.Get(ctx, "e1")
					a, aerr := s.Approval(ctx, "a1")
					return render(t, steps, err) + render(t, a, aerr)
				},
				kind: domain.AuditApprovalApproved, reason: "approved evidence " + a.Evidence.Digest,
			}
		}},
		{"approval voided", func(t *testing.T, db *sql.DB) authority {
			s := NewExecutionStore(db)
			e, steps, a := waiting(t)
			if _, _, err := s.CreateOnce(ctx, submit, e, steps, a); err != nil {
				t.Fatal(err)
			}
			return authority{
				change: func() error {
					a, err := s.Approval(ctx, "a1")
					if err != nil {
						return err
					}
					_, steps, err := s.Get(ctx, "e1")
					if err != nil {
						return err
					}
					if err := a.Void(t0.Add(time.Minute), "execution_cancelled"); err != nil {
						return err
					}
					if err := steps[0].CancelAwaiting(t0.Add(time.Minute)); err != nil {
						return err
					}
					_, err = s.Commit(ctx, ports.ExecutionChange{Steps: steps, Approvals: []domain.Approval{a}})
					return err
				},
				observe: func() string {
					_, steps, err := s.Get(ctx, "e1")
					a, aerr := s.Approval(ctx, "a1")
					return render(t, steps, err) + render(t, a, aerr)
				},
				kind: domain.AuditApprovalVoided, reason: "execution_cancelled",
			}
		}},
	}
	for _, c := range cases {
		for _, at := range []string{"insert", "commit"} {
			t.Run(c.name+"/fails at "+at, func(t *testing.T) {
				db := migratedDB(t)
				a := c.setup(t, db)
				before, beforeAudit := a.observe(), readAuditState(t, db)

				restore := forcedAudit(t, db, at)
				err := a.change()
				if err == nil || !strings.Contains(err.Error(), "forced audit failure") {
					t.Fatalf("the change did not fail on its audit write: %v", err)
				}
				if after := a.observe(); after != before {
					t.Fatalf("a failed audit write left the change:\nbefore %s\nafter  %s", before, after)
				}
				if got := readAuditState(t, db); len(got.events) != len(beforeAudit.events) || got.lastSeq != beforeAudit.lastSeq {
					t.Fatalf("a failed write left audit state %+v, had %+v", got, beforeAudit)
				}
				if a.command != nil {
					if err := a.command(); !errors.Is(err, domain.ErrNotFound) {
						t.Fatalf("a failed write left its command outcome: %v", err)
					}
				}
				restore()

				if err := a.change(); err != nil {
					t.Fatalf("the same change after the failure: %v", err)
				}
				if a.observe() == before {
					t.Fatal("the change wrote nothing")
				}
				got := readAuditState(t, db)
				if len(got.events) != len(beforeAudit.events)+1 {
					t.Fatalf("audit events %+v", got.events)
				}
				ev := got.events[len(got.events)-1]
				if ev.Seq != beforeAudit.lastSeq+1 {
					t.Fatalf("event %+v after last seq %d", ev, beforeAudit.lastSeq)
				}
				if ev.Kind != a.kind || ev.Reason != a.reason || ev.Actor == "" {
					t.Fatalf("event %+v, want kind %s and reason %q", ev, a.kind, a.reason)
				}
				if a.command != nil {
					if err := a.command(); err != nil {
						t.Fatalf("command outcome after success: %v", err)
					}
				}
			})
		}
	}
}
