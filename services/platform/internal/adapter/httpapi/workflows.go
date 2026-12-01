package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/rluders/amaru/services/platform/internal/adapter/localauth"
	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/domain"
)

var workflowPatterns = []string{
	"GET /v1/projects/{projectId}/workflows", "POST /v1/projects/{projectId}/workflows",
	"GET /v1/projects/{projectId}/workflows/{id}", "PATCH /v1/projects/{projectId}/workflows/{id}",
	"DELETE /v1/projects/{projectId}/workflows/{id}", "GET /v1/projects/{projectId}/workflows/{id}/source",
}

// maxWorkflowBody bounds a Workflow request; the YAML file form is capped at 512 KiB and the JSON
// form of the same definition is somewhat larger.
const maxWorkflowBody = 1 << 20

// wireWorkflow is the Workflow contract: the definition plus its Platform-recorded fields.
type wireWorkflow struct {
	ID          string                    `json:"id"`
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	Status      domain.WorkflowStatus     `json:"status"`
	Type        domain.WorkflowType       `json:"type"`
	Steps       []domain.WorkflowStep     `json:"steps"`
	Variables   []domain.WorkflowVariable `json:"variables"`
	Edges       []domain.WorkflowEdge     `json:"edges,omitempty"`
	Layout      *domain.WorkflowLayout    `json:"layout,omitempty"`
	CreatedAt   time.Time                 `json:"createdAt"`
	UpdatedAt   time.Time                 `json:"updatedAt"`
	Revision    int                       `json:"revision"`
	Hash        string                    `json:"hash"`
}

func toWireWorkflow(v domain.WorkflowVersion) wireWorkflow {
	w := v.Definition
	out := wireWorkflow{ID: w.ID, Name: w.Name, Description: w.Description, Status: w.Status, Type: w.Type,
		Steps: w.Steps, Variables: w.Variables, Edges: w.Edges, Layout: w.Layout,
		CreatedAt: v.CreatedAt.UTC(), UpdatedAt: v.RecordedAt.UTC(), Revision: v.Revision, Hash: v.Hash}
	if out.Type == "" {
		out.Type = domain.WorkflowPipeline
	}
	if out.Steps == nil {
		out.Steps = []domain.WorkflowStep{}
	}
	if out.Variables == nil {
		out.Variables = []domain.WorkflowVariable{}
	}
	return out
}

// createWorkflowBody is the CreateWorkflow contract.
type createWorkflowBody struct {
	ID          string                    `json:"id"`
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	Status      domain.WorkflowStatus     `json:"status"`
	Type        domain.WorkflowType       `json:"type"`
	Steps       []domain.WorkflowStep     `json:"steps"`
	Variables   []domain.WorkflowVariable `json:"variables"`
	Edges       []domain.WorkflowEdge     `json:"edges"`
	Layout      *domain.WorkflowLayout    `json:"layout"`
}

// updateWorkflowBody is the UpdateWorkflow contract: a patch plus the revision the caller read.
type updateWorkflowBody struct {
	domain.WorkflowPatch
	ExpectedRevision *int `json:"expectedRevision"`
}

// WorkflowsHandler serves the Workflow catalog of a Project (ADR-0074): definitions live in
// .amaru/workflows of the active clone, revisions and change Events in the Platform. Runs are not
// served here and keep pinning committed definitions. It includes the compact guard; access and
// defs must use this Auth instance and the same authoritative Instance stores.
func WorkflowsHandler(auth *localauth.Auth, access *coordinator.ProjectAccess, defs *coordinator.WorkflowDefinitions) (http.Handler, error) {
	if auth == nil || access == nil || defs == nil {
		return nil, domain.ErrInvalid
	}
	mux := http.NewServeMux()
	project := func(r *http.Request) domain.ProjectKey { return domain.ProjectKey(r.PathValue("projectId")) }
	mux.HandleFunc("GET /v1/projects/{projectId}/workflows", func(w http.ResponseWriter, r *http.Request) {
		list, err := access.Workflows(r.Context(), project(r), defs)
		if err != nil {
			agentError(w, err)
			return
		}
		out := make([]wireWorkflow, 0, len(list))
		for _, v := range list {
			out = append(out, toWireWorkflow(v))
		}
		respond(w, http.StatusOK, out)
	})
	mux.HandleFunc("POST /v1/projects/{projectId}/workflows", func(w http.ResponseWriter, r *http.Request) {
		var body createWorkflowBody
		if err := decodeStrictBody(w, r, &body, maxWorkflowBody); err != nil {
			agentError(w, err)
			return
		}
		def := domain.Workflow{ID: body.ID, Name: body.Name, Description: body.Description, Status: body.Status, Type: body.Type,
			Steps: body.Steps, Variables: body.Variables, Edges: body.Edges, Layout: body.Layout}
		v, err := access.CreateWorkflow(r.Context(), project(r), def, defs)
		if err != nil {
			agentError(w, err)
			return
		}
		respond(w, http.StatusCreated, toWireWorkflow(v))
	})
	mux.HandleFunc("GET /v1/projects/{projectId}/workflows/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, err := access.WorkflowDefinition(r.Context(), project(r), r.PathValue("id"), defs)
		if err != nil {
			agentError(w, err)
			return
		}
		respond(w, http.StatusOK, toWireWorkflow(v))
	})
	mux.HandleFunc("GET /v1/projects/{projectId}/workflows/{id}/source", func(w http.ResponseWriter, r *http.Request) {
		src, err := access.WorkflowSource(r.Context(), project(r), r.PathValue("id"), defs)
		if err != nil {
			agentError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/yaml")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(src)
	})
	mux.HandleFunc("PATCH /v1/projects/{projectId}/workflows/{id}", func(w http.ResponseWriter, r *http.Request) {
		var body updateWorkflowBody
		if err := decodeStrictBody(w, r, &body, maxWorkflowBody); err != nil || body.ExpectedRevision == nil || *body.ExpectedRevision < 1 || body.WorkflowPatch.Empty() {
			agentError(w, domain.ErrInvalid)
			return
		}
		v, err := access.UpdateWorkflow(r.Context(), project(r), r.PathValue("id"), *body.ExpectedRevision, body.WorkflowPatch, defs)
		if err != nil {
			agentError(w, err)
			return
		}
		respond(w, http.StatusOK, toWireWorkflow(v))
	})
	mux.HandleFunc("DELETE /v1/projects/{projectId}/workflows/{id}", func(w http.ResponseWriter, r *http.Request) {
		values := r.URL.Query()["expectedRevision"]
		expected, err := 0, error(nil)
		if len(values) == 1 {
			expected, err = strconv.Atoi(values[0])
		}
		if len(values) != 1 || err != nil || expected < 1 {
			agentError(w, domain.ErrInvalid)
			return
		}
		if err := access.DeleteWorkflow(r.Context(), project(r), r.PathValue("id"), expected, defs); err != nil {
			agentError(w, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNoContent)
	})
	return auth.Handler(mux), nil
}
