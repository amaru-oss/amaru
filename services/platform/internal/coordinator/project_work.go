package coordinator

import (
	"context"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

// workCall authorizes the Project, runs fn as the authorized human and authorizes again, as
// definitionCall does: a committed command stays committed if authority is lost before the
// response, but the response is withheld. The Work service is a trusted composition dependency.
func workCall[T any](ctx context.Context, a *ProjectAccess, project domain.ProjectKey, work *WorkService, fn func(by domain.Principal) (T, error)) (T, error) {
	var zero T
	by, err := a.authorize(ctx, project)
	if err != nil {
		return zero, err
	}
	if work == nil {
		return zero, domain.ErrInvalid
	}
	out, err := fn(by)
	if err != nil {
		return zero, err
	}
	current, err := a.authorize(ctx, project)
	if err != nil {
		return zero, err
	}
	if current.ID != by.ID {
		return zero, domain.ErrNotPermitted
	}
	return out, nil
}

// Replayed pairs a command outcome with whether it was a replay of a recorded request.
type Replayed[T any] struct {
	Value    T
	Replayed bool
}

func replayed[T any](v T, r bool, err error) (Replayed[T], error) { return Replayed[T]{v, r}, err }

func (a *ProjectAccess) WorkPackages(ctx context.Context, project domain.ProjectKey, work *WorkService) ([]domain.WorkPackage, error) {
	return workCall(ctx, a, project, work, func(domain.Principal) ([]domain.WorkPackage, error) { return work.Packages(ctx, project) })
}

func (a *ProjectAccess) WorkPackage(ctx context.Context, project domain.ProjectKey, id string, work *WorkService) (domain.WorkPackage, error) {
	return workCall(ctx, a, project, work, func(domain.Principal) (domain.WorkPackage, error) { return work.Package(ctx, project, id) })
}

func (a *ProjectAccess) WorkItems(ctx context.Context, project domain.ProjectKey, packageID string, work *WorkService) ([]domain.WorkItem, error) {
	return workCall(ctx, a, project, work, func(domain.Principal) ([]domain.WorkItem, error) { return work.Items(ctx, project, packageID) })
}

func (a *ProjectAccess) WorkItem(ctx context.Context, project domain.ProjectKey, id string, work *WorkService) (domain.WorkItem, error) {
	return workCall(ctx, a, project, work, func(domain.Principal) (domain.WorkItem, error) { return work.Item(ctx, project, id) })
}

func (a *ProjectAccess) CreateWorkPackage(ctx context.Context, project domain.ProjectKey, req CreateWorkPackageRequest, work *WorkService) (Replayed[domain.WorkPackage], error) {
	return workCall(ctx, a, project, work, func(by domain.Principal) (Replayed[domain.WorkPackage], error) {
		return replayed(work.CreatePackage(ctx, project, by, req))
	})
}

func (a *ProjectAccess) UpdateWorkPackage(ctx context.Context, project domain.ProjectKey, req UpdateWorkPackageRequest, work *WorkService) (Replayed[domain.WorkPackage], error) {
	return workCall(ctx, a, project, work, func(by domain.Principal) (Replayed[domain.WorkPackage], error) {
		return replayed(work.UpdatePackage(ctx, project, by, req))
	})
}

func (a *ProjectAccess) CreateWorkItem(ctx context.Context, project domain.ProjectKey, req CreateWorkItemRequest, work *WorkService) (Replayed[domain.WorkItem], error) {
	return workCall(ctx, a, project, work, func(by domain.Principal) (Replayed[domain.WorkItem], error) {
		return replayed(work.CreateItem(ctx, project, by, req))
	})
}

func (a *ProjectAccess) UpdateWorkItem(ctx context.Context, project domain.ProjectKey, req UpdateWorkItemRequest, work *WorkService) (Replayed[domain.WorkItem], error) {
	return workCall(ctx, a, project, work, func(by domain.Principal) (Replayed[domain.WorkItem], error) {
		return replayed(work.UpdateItem(ctx, project, by, req))
	})
}
