package coordinator_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports/fakes"
)

// WithAuthorizedProject is told a Project only after the call authorized it: never for an unknown
// or invalid key, a revoked session or another Project's resource (OBS-001 log identity).
func TestProjectAccessReportsOnlyAuthorizedProjects(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	a := domain.ProjectKey("ssh://github.com/acme/a#0123456789abcdef0123456789abcdef01234567")
	unknown := domain.ProjectKey("ssh://github.com/acme/x#0123456789abcdef0123456789abcdef01234567")
	projects, executions := fakes.NewProjectStore(), fakes.NewExecutionStore()
	if err := projects.Create(ctx, domain.Project{Key: a, Name: "a", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var noted []domain.ProjectKey
	var revoked atomic.Bool
	access, err := coordinator.NewProjectAccess(coordinator.New(executions, time.Now), projects, func(context.Context) (domain.Principal, error) {
		if revoked.Load() {
			return domain.Principal{}, domain.ErrNotPermitted
		}
		return domain.Principal{Kind: domain.PrincipalHuman, ID: "owner", Role: domain.RoleOwner}, nil
	}, coordinator.WithAuthorizedProject(func(_ context.Context, p domain.ProjectKey) {
		mu.Lock()
		defer mu.Unlock()
		noted = append(noted, p)
	}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := access.Executions(ctx, a); err != nil {
		t.Fatal(err)
	}
	for _, p := range []domain.ProjectKey{unknown, "not-a-key"} {
		if _, err := access.Executions(ctx, p); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("%s: %v", p, err)
		}
	}
	revoked.Store(true)
	if _, err := access.Executions(ctx, a); !errors.Is(err, domain.ErrNotPermitted) {
		t.Fatalf("revoked: %v", err)
	}
	// A call may authorize more than once (before and after its read); each note is Project A.
	if len(noted) == 0 || slices.ContainsFunc(noted, func(p domain.ProjectKey) bool { return p != a }) {
		t.Fatalf("noted %v", noted)
	}
}
