//go:build pg

package platform

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/coordinator/coordtest"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/store/postgres"
	"github.com/rluders/lane/v2"
)

// TestPostgresRecoveryWiresPolicyStores runs Recovery under default Policy, without the
// permissive test rules: an untrusted Project's Step is refused, a human trust and a Grant are
// committed through the Recovery Coordinator, and both survive a restart on the same database.
func TestPostgresRecoveryWiresPolicyStores(t *testing.T) {
	config := lifecycleDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	project := domain.ProjectKey("id:01ARZ3NDEKTSV4RRFFQ69G5FAV")
	maintainer := domain.Principal{Kind: domain.PrincipalHuman, ID: "maint-1", Role: domain.RoleMaintainer}
	owner := domain.Principal{Kind: domain.PrincipalHuman, ID: "owner-1", Role: domain.RoleOwner}
	grant := domain.Grant{Reason: "needed for the test", ID: "g-1", Level: domain.GrantProject, ProjectID: string(project),
		Subject: domain.Subject{Kind: domain.SubjectWorkflow, ID: "w"}, Capabilities: []domain.Capability{"mcp.call"}}
	submit := func(ctx context.Context, c *coordinator.Coordinator, key string) (domain.StepExecution, error) {
		got, _, err := c.Submit(ctx, coordinator.SubmitRequest{By: coordtest.Requester, Key: key, ProjectID: string(project),
			Steps: []coordinator.StepSpec{{Name: "test", Capability: "code.test"}}})
		if err != nil {
			return domain.StepExecution{}, err
		}
		return got.Steps[0], nil
	}
	rounds := []func(ctx context.Context, c *coordinator.Coordinator, storage *Storage) error{
		func(ctx context.Context, c *coordinator.Coordinator, storage *Storage) error {
			db, err := storage.DB(ctx)
			if err != nil {
				return err
			}
			if err := postgres.NewProjectStore(db).Create(ctx, domain.Project{Key: project, Name: "app", CreatedAt: time.Now().UTC()}); err != nil {
				return err
			}
			st, err := submit(ctx, c, "k1")
			if err != nil {
				return err
			}
			if st.State != domain.StepRefused || !strings.Contains(st.Reason, domain.ReasonProjectUntrusted) {
				t.Errorf("untrusted Project Step: state %s reason %q", st.State, st.Reason)
			}
			if _, err := c.TrustContent(ctx, "trust-1", maintainer, project, domain.TrustProject, "", ""); err != nil {
				return err
			}
			if _, err := c.CreateGrant(ctx, "grant-1", owner, grant); err != nil {
				return err
			}
			// A wired context store reaches the Execution lookup instead of refusing outright.
			if _, err := c.AssembleContext(ctx, coordinator.ContextRequest{ExecutionID: "missing", StepID: "missing"}); err == nil || strings.Contains(err.Error(), "not configured") {
				t.Errorf("context store not wired: %v", err)
			}
			st, err = submit(ctx, c, "k2")
			if err != nil {
				return err
			}
			if st.State != domain.StepQueued {
				t.Errorf("trusted Project Step: state %s reason %q", st.State, st.Reason)
			}
			return nil
		},
		func(ctx context.Context, c *coordinator.Coordinator, storage *Storage) error {
			db, err := storage.DB(ctx)
			if err != nil {
				return err
			}
			st, err := submit(ctx, c, "k3")
			if err != nil {
				return err
			}
			if st.State != domain.StepQueued {
				t.Errorf("trust lost across restart: state %s reason %q", st.State, st.Reason)
			}
			if got, err := postgres.NewGrantStore(db).Get(ctx, grant.ID); err != nil || got.Status != domain.GrantActive {
				t.Errorf("Grant lost across restart: %+v %v", got, err)
			}
			return nil
		},
	}
	for i, check := range rounds {
		func() {
			deadline := time.Now().Add(15 * time.Second)
			storage, err := NewStorage(stdlib.GetConnector(*config), deadline)
			if err != nil {
				t.Fatal(err)
			}
			schema, _ := NewSchema(storage)
			recovery, _ := NewRecovery(storage)
			lifecycle, _ := NewLifecycle(deadline, 5*time.Second, nil)
			process, stop := context.WithCancel(ctx)
			defer stop()
			checked := make(chan error, 1)
			done := make(chan error, 1)
			go func() {
				done <- lifecycle.Run(process, []lane.Runner{storage}, []lane.Runner{schema}, []lane.Runner{recovery}, []lane.Runner{dependent{ready: func(ctx context.Context) error {
					c, err := recovery.Coordinator(ctx)
					if err == nil {
						err = check(ctx, c, storage)
					}
					checked <- err
					return err
				}}})
			}()
			select {
			case err := <-checked:
				if err != nil {
					t.Fatalf("round %d: %v", i, err)
				}
			case err := <-done:
				t.Fatalf("round %d: lifecycle ended before checks: %v", i, err)
			case <-ctx.Done():
				t.Fatalf("round %d: %v", i, ctx.Err())
			}
			stop()
			if err := <-done; err != nil && !errors.Is(err, context.Canceled) {
				t.Fatalf("round %d shutdown: %v", i, err)
			}
		}()
	}
}
