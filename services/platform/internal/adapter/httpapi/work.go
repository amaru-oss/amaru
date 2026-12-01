package httpapi

import (
	"errors"
	"net/http"

	"github.com/rluders/amaru/services/platform/internal/adapter/localauth"
	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/domain"
)

var workPatterns = []string{
	"GET /v1/projects/{projectId}/work-packages", "POST /v1/projects/{projectId}/work-packages",
	"GET /v1/projects/{projectId}/work-packages/{id}", "PATCH /v1/projects/{projectId}/work-packages/{id}",
	"GET /v1/projects/{projectId}/work-items", "POST /v1/projects/{projectId}/work-items",
	"GET /v1/projects/{projectId}/work-items/{id}", "PATCH /v1/projects/{projectId}/work-items/{id}",
}

// maxWorkBody bounds a Work request: the largest field is an 8000-character intent.
const maxWorkBody = 64 << 10

type createWorkPackageBody struct {
	IdempotencyKey string `json:"idempotencyKey"`
	Title          string `json:"title"`
	Summary        string `json:"summary"`
}

type updateWorkPackageBody struct {
	IdempotencyKey  string `json:"idempotencyKey"`
	ExpectedVersion *int   `json:"expectedVersion"`
	coordinator.WorkPackagePatch
}

type createWorkItemBody struct {
	IdempotencyKey string            `json:"idempotencyKey"`
	PackageID      string            `json:"packageId"`
	Title          string            `json:"title"`
	Intent         string            `json:"intent"`
	Owner          *domain.WorkOwner `json:"owner"`
	DependsOn      []string          `json:"dependsOn"`
	WorkflowID     string            `json:"workflowId"`
}

type updateWorkItemBody struct {
	IdempotencyKey  string `json:"idempotencyKey"`
	ExpectedVersion *int   `json:"expectedVersion"`
	coordinator.WorkItemPatch
}

// WorkHandler serves Work Packages and Work Items (ADR-0070, ADR-0076). Every mutation carries an
// idempotency key and, for updates, the version the caller read; a replay answers the original
// outcome with the same status. It includes the compact guard; access and work must use this Auth
// instance and the same authoritative Instance stores.
func WorkHandler(auth *localauth.Auth, access *coordinator.ProjectAccess, work *coordinator.WorkService) (http.Handler, error) {
	if auth == nil || access == nil || work == nil {
		return nil, domain.ErrInvalid
	}
	mux := http.NewServeMux()
	project := func(r *http.Request) domain.ProjectKey { return domain.ProjectKey(r.PathValue("projectId")) }
	noQuery := func(w http.ResponseWriter, r *http.Request) bool {
		if len(r.URL.RawQuery) > 0 {
			reject(w, 400, "invalid_request")
			return false
		}
		return true
	}
	mux.HandleFunc(workPatterns[0], func(w http.ResponseWriter, r *http.Request) {
		if !noQuery(w, r) {
			return
		}
		list, err := access.WorkPackages(r.Context(), project(r), work)
		if err != nil {
			workError(w, err)
			return
		}
		respond(w, http.StatusOK, list)
	})
	mux.HandleFunc(workPatterns[1], func(w http.ResponseWriter, r *http.Request) {
		var body createWorkPackageBody
		if !noQuery(w, r) {
			return
		}
		if err := decodeStrictBody(w, r, &body, maxWorkBody); err != nil {
			workError(w, err)
			return
		}
		out, err := access.CreateWorkPackage(r.Context(), project(r), coordinator.CreateWorkPackageRequest{Key: body.IdempotencyKey, Title: body.Title, Summary: body.Summary}, work)
		if err != nil {
			workError(w, err)
			return
		}
		respond(w, http.StatusCreated, out.Value)
	})
	mux.HandleFunc(workPatterns[2], func(w http.ResponseWriter, r *http.Request) {
		if !noQuery(w, r) {
			return
		}
		p, err := access.WorkPackage(r.Context(), project(r), r.PathValue("id"), work)
		if err != nil {
			workError(w, err)
			return
		}
		respond(w, http.StatusOK, p)
	})
	mux.HandleFunc(workPatterns[3], func(w http.ResponseWriter, r *http.Request) {
		var body updateWorkPackageBody
		if !noQuery(w, r) {
			return
		}
		if err := decodeStrictBody(w, r, &body, maxWorkBody); err != nil || body.ExpectedVersion == nil {
			workError(w, domain.ErrInvalid)
			return
		}
		out, err := access.UpdateWorkPackage(r.Context(), project(r), coordinator.UpdateWorkPackageRequest{Key: body.IdempotencyKey,
			ID: r.PathValue("id"), ExpectedVersion: *body.ExpectedVersion, Patch: body.WorkPackagePatch}, work)
		if err != nil {
			workError(w, err)
			return
		}
		respond(w, http.StatusOK, out.Value)
	})
	mux.HandleFunc(workPatterns[4], func(w http.ResponseWriter, r *http.Request) {
		// The only parameter is one non-empty packageId.
		q := r.URL.Query()
		ids, packageID := q["packageId"], ""
		if len(ids) == 1 {
			packageID = ids[0]
		}
		if len(q) > len(ids) || len(ids) > 1 || (len(ids) == 1 && packageID == "") {
			reject(w, 400, "invalid_request")
			return
		}
		list, err := access.WorkItems(r.Context(), project(r), packageID, work)
		if err != nil {
			workError(w, err)
			return
		}
		respond(w, http.StatusOK, list)
	})
	mux.HandleFunc(workPatterns[5], func(w http.ResponseWriter, r *http.Request) {
		var body createWorkItemBody
		if !noQuery(w, r) {
			return
		}
		if err := decodeStrictBody(w, r, &body, maxWorkBody); err != nil {
			workError(w, err)
			return
		}
		out, err := access.CreateWorkItem(r.Context(), project(r), coordinator.CreateWorkItemRequest{Key: body.IdempotencyKey, PackageID: body.PackageID,
			Title: body.Title, Intent: body.Intent, Owner: body.Owner, DependsOn: body.DependsOn, WorkflowID: body.WorkflowID}, work)
		if err != nil {
			workError(w, err)
			return
		}
		respond(w, http.StatusCreated, out.Value)
	})
	mux.HandleFunc(workPatterns[6], func(w http.ResponseWriter, r *http.Request) {
		if !noQuery(w, r) {
			return
		}
		it, err := access.WorkItem(r.Context(), project(r), r.PathValue("id"), work)
		if err != nil {
			workError(w, err)
			return
		}
		respond(w, http.StatusOK, it)
	})
	mux.HandleFunc(workPatterns[7], func(w http.ResponseWriter, r *http.Request) {
		var body updateWorkItemBody
		if !noQuery(w, r) {
			return
		}
		if err := decodeStrictBody(w, r, &body, maxWorkBody); err != nil || body.ExpectedVersion == nil {
			workError(w, domain.ErrInvalid)
			return
		}
		out, err := access.UpdateWorkItem(r.Context(), project(r), coordinator.UpdateWorkItemRequest{Key: body.IdempotencyKey,
			ID: r.PathValue("id"), ExpectedVersion: *body.ExpectedVersion, Patch: body.WorkItemPatch}, work)
		if err != nil {
			workError(w, err)
			return
		}
		respond(w, http.StatusOK, out.Value)
	})
	return auth.Handler(mux), nil
}

// workError maps Work command errors to the contract: a stale version, a reused key, a refused
// transition, an unmet dependency or a used-up key range is conflict; a malformed request, a cycle
// or an unknown workflowId is invalid_request.
func workError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotPermitted):
		reject(w, 403, "forbidden")
	case errors.Is(err, domain.ErrNotFound):
		reject(w, 404, "not_found")
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrKeyReused), errors.Is(err, domain.ErrInvalidTransition),
		errors.Is(err, domain.ErrDependenciesNotDone), errors.Is(err, domain.ErrExhausted), errors.Is(err, domain.ErrExists):
		reject(w, 409, "conflict")
	case errors.Is(err, domain.ErrInvalid):
		reject(w, 400, "invalid_request")
	default:
		reject(w, 500, "internal")
	}
}
