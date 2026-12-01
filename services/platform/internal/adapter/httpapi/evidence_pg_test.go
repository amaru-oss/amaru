//go:build pg

package httpapi

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/adapter/localauth"
	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/store/migrations"
	"github.com/rluders/amaru/services/platform/internal/store/postgres"
)

// TestEvidencePostgresProjectScopedSnapshot serves Evidence from the PostgreSQL metadata reader
// (one repeatable-read transaction) for two Projects: each Execution is readable only through its
// own Project, the digest is stable while nothing changes and follows a recorded decision, and the
// bundle carries the Approval and its audit entry (ADR-0071).
func TestEvidencePostgresProjectScopedSnapshot(t *testing.T) {
	db := projectDatabase(t)()
	dir, err := migrations.OpenDir(migrations.Embedded())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if _, err := migrations.NewRunner(db, dir, 10*time.Second).Apply(ctx); err != nil {
		t.Fatal("cannot migrate disposable database")
	}
	projects := postgres.NewProjectStore(db)
	c := coordinator.New(postgres.NewExecutionStore(db), time.Now, coordinator.WithTrust(postgres.NewTrustStore(db)))
	owner := domain.Principal{Kind: domain.PrincipalHuman, ID: "local-administrator", Role: domain.RoleOwner}
	for _, key := range []domain.ProjectKey{projectA, projectB} {
		if err := projects.Create(ctx, domain.Project{Key: key, Name: "same", CreatedAt: time.Now().UTC()}); err != nil {
			t.Fatal(err)
		}
		if _, err := c.TrustContent(ctx, "trust-"+string(key), owner, key, domain.TrustProject, "", ""); err != nil {
			t.Fatal(err)
		}
	}
	seed, err := coordinator.NewProjectAccess(c, projects, func(context.Context) (domain.Principal, error) { return owner, nil })
	if err != nil {
		t.Fatal(err)
	}
	submitted := map[domain.ProjectKey]coordinator.Submitted{}
	for _, key := range []domain.ProjectKey{projectA, projectB} {
		got, _, err := seed.Submit(ctx, key, coordinator.SubmitRequest{Key: "same-key-" + string(key), Steps: []coordinator.StepSpec{{Name: "push", Capability: "git.push"}}})
		if err != nil {
			t.Fatal(err)
		}
		submitted[key] = got
	}
	auth, err := localauth.New(&tcpLoopback)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(auth.Close)
	access, err := coordinator.NewProjectAccess(c, projects, auth.Principal)
	if err != nil {
		t.Fatal(err)
	}
	h, err := EvidenceHandler(auth, access, postgres.NewEvidenceReader(db), nil, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	type body struct {
		Metadata struct {
			Execution struct{ ID, ProjectID string }
			Approvals []struct{ ID, State string }
			Audit     []struct{ Kind, TargetID, Reason string }
		}
		MetadataDigest string
	}
	read := func(project domain.ProjectKey, id string) body {
		t.Helper()
		w := call(h, auth, "GET", evidencePath(project, id), "", nil)
		check(t, w, 200, "")
		var b body
		if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil {
			t.Fatal(err)
		}
		return b
	}
	a, b := submitted[projectA], submitted[projectB]
	first := read(projectA, a.Execution.ID)
	if first.Metadata.Execution.ID != a.Execution.ID || len(first.Metadata.Approvals) != 1 || first.Metadata.Approvals[0].State != "requested" ||
		len(first.Metadata.Audit) != 1 || first.Metadata.Audit[0].Kind != domain.AuditApprovalRequested || first.Metadata.Audit[0].Reason == "" {
		t.Fatalf("Project A evidence %+v", first)
	}
	if again := read(projectA, a.Execution.ID); again.MetadataDigest != first.MetadataDigest {
		t.Fatal("the digest changed while nothing did")
	}
	// Each Execution only through its own Project; the other Project's read looks like a missing one.
	check(t, call(h, auth, "GET", evidencePath(projectB, a.Execution.ID), "", nil), 404, "not_found")
	check(t, call(h, auth, "GET", evidencePath(projectA, b.Execution.ID), "", nil), 404, "not_found")
	if other := read(projectB, b.Execution.ID); other.Metadata.Execution.ID != b.Execution.ID || len(other.Metadata.Approvals) != 1 ||
		other.Metadata.Approvals[0].ID == first.Metadata.Approvals[0].ID {
		t.Fatalf("Project B evidence %+v", other)
	}
	// A recorded decision changes the metadata and so the digest, and adds its audit entry.
	approval := a.Approvals[0]
	if _, _, err := seed.DecideApproval(ctx, projectA, coordinator.DecideRequest{Key: "decide-a", ApprovalID: approval.ID, Outcome: domain.OutcomeApproved,
		Rationale: "reviewed", EvidenceDigest: approval.Evidence.Digest}); err != nil {
		t.Fatal(err)
	}
	after := read(projectA, a.Execution.ID)
	if after.MetadataDigest == first.MetadataDigest || len(after.Metadata.Audit) != 2 || after.Metadata.Audit[1].Kind != domain.AuditApprovalApproved ||
		after.Metadata.Audit[1].Reason != "reviewed" {
		t.Fatalf("after the decision %+v", after)
	}
}
