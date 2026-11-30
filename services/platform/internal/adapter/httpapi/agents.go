package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/rluders/amaru/services/platform/internal/adapter/localauth"
	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/domain"
)

var agentPatterns = []string{
	"GET /v1/projects/{projectId}/agents", "POST /v1/projects/{projectId}/agents",
	"GET /v1/projects/{projectId}/agents/{id}", "PATCH /v1/projects/{projectId}/agents/{id}",
	"DELETE /v1/projects/{projectId}/agents/{id}",
}

// maxAgentBody bounds an Agent request: 16000 instructions characters of up to 4 bytes each,
// plus the other bounded fields.
const maxAgentBody = 128 << 10

// wireAgent is the Agent contract: the definition plus its Platform-recorded revision and hash.
type wireAgent struct {
	domain.Agent
	Revision int    `json:"revision"`
	Hash     string `json:"hash"`
}

func toWireAgent(v domain.AgentVersion) wireAgent {
	a := v.Definition
	if a.RequestedCapabilities == nil {
		a.RequestedCapabilities = []domain.Capability{}
	}
	if a.ProviderPreference == nil {
		a.ProviderPreference = []string{}
	}
	a.CreatedAt, a.UpdatedAt = a.CreatedAt.UTC(), a.UpdatedAt.UTC()
	return wireAgent{Agent: a, Revision: v.Revision, Hash: v.Hash}
}

// createAgentBody is the CreateAgent contract.
type createAgentBody struct {
	ID                    string            `json:"id"`
	Name                  string            `json:"name"`
	Role                  string            `json:"role"`
	Instructions          string            `json:"instructions"`
	RequestedCapabilities []string          `json:"requestedCapabilities"`
	ProviderPreference    []string          `json:"providerPreference"`
	Model                 string            `json:"model"`
	Models                map[string]string `json:"models"`
	WorktreeWrite         bool              `json:"worktreeWrite"`
	WorktreeCommands      []string          `json:"worktreeCommands"`
	Status                string            `json:"status"`
}

// updateAgentBody is the UpdateAgent contract: a patch plus the revision the caller read.
type updateAgentBody struct {
	domain.AgentPatch
	ExpectedRevision *int `json:"expectedRevision"`
}

// decodeStrictBody reads one JSON object of at most limit bytes strictly: a JSON media type, no
// unknown field, no null member and nothing after the object.
func decodeStrictBody(w http.ResponseWriter, r *http.Request, into any, limit int64) error {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		return domain.ErrInvalid
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	if err != nil {
		return domain.ErrInvalid
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(data, &members); err != nil || members == nil {
		return domain.ErrInvalid
	}
	for _, v := range members {
		if bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return domain.ErrInvalid
		}
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return domain.ErrInvalid
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return domain.ErrInvalid
	}
	return nil
}

// AgentsHandler serves the Agent catalog of a Project ([ADR-0074]): definitions live in
// .amaru/agents of the active clone, revisions and change Events in the Platform. It includes the
// compact Host/Origin/session/CSRF guard; access and defs must use this Auth instance and the same
// authoritative Instance stores.
func AgentsHandler(auth *localauth.Auth, access *coordinator.ProjectAccess, defs *coordinator.AgentDefinitions) (http.Handler, error) {
	if auth == nil || access == nil || defs == nil {
		return nil, domain.ErrInvalid
	}
	mux := http.NewServeMux()
	project := func(r *http.Request) domain.ProjectKey { return domain.ProjectKey(r.PathValue("projectId")) }
	mux.HandleFunc("GET /v1/projects/{projectId}/agents", func(w http.ResponseWriter, r *http.Request) {
		list, err := access.Agents(r.Context(), project(r), defs)
		if err != nil {
			agentError(w, err)
			return
		}
		out := make([]wireAgent, 0, len(list))
		for _, v := range list {
			out = append(out, toWireAgent(v))
		}
		respond(w, http.StatusOK, out)
	})
	mux.HandleFunc("POST /v1/projects/{projectId}/agents", func(w http.ResponseWriter, r *http.Request) {
		var body createAgentBody
		if err := decodeStrictBody(w, r, &body, maxAgentBody); err != nil {
			agentError(w, err)
			return
		}
		a := domain.Agent{ID: body.ID, Name: body.Name, Role: body.Role, Instructions: body.Instructions,
			ProviderPreference: body.ProviderPreference, Model: body.Model, Models: body.Models,
			WorktreeWrite: body.WorktreeWrite, WorktreeCommands: body.WorktreeCommands, Status: domain.AgentStatus(body.Status)}
		for _, c := range body.RequestedCapabilities {
			a.RequestedCapabilities = append(a.RequestedCapabilities, domain.Capability(c))
		}
		v, err := access.CreateAgent(r.Context(), project(r), a, defs)
		if err != nil {
			agentError(w, err)
			return
		}
		respond(w, http.StatusCreated, toWireAgent(v))
	})
	mux.HandleFunc("GET /v1/projects/{projectId}/agents/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, err := access.Agent(r.Context(), project(r), r.PathValue("id"), defs)
		if err != nil {
			agentError(w, err)
			return
		}
		respond(w, http.StatusOK, toWireAgent(v))
	})
	mux.HandleFunc("PATCH /v1/projects/{projectId}/agents/{id}", func(w http.ResponseWriter, r *http.Request) {
		var body updateAgentBody
		if err := decodeStrictBody(w, r, &body, maxAgentBody); err != nil || body.ExpectedRevision == nil || *body.ExpectedRevision < 1 || body.AgentPatch.Empty() {
			agentError(w, domain.ErrInvalid)
			return
		}
		v, err := access.UpdateAgent(r.Context(), project(r), r.PathValue("id"), *body.ExpectedRevision, body.AgentPatch, defs)
		if err != nil {
			agentError(w, err)
			return
		}
		respond(w, http.StatusOK, toWireAgent(v))
	})
	mux.HandleFunc("DELETE /v1/projects/{projectId}/agents/{id}", func(w http.ResponseWriter, r *http.Request) {
		values := r.URL.Query()["expectedRevision"]
		expected, err := 0, error(nil)
		if len(values) == 1 {
			expected, err = strconv.Atoi(values[0])
		}
		if len(values) != 1 || err != nil || expected < 1 {
			agentError(w, domain.ErrInvalid)
			return
		}
		if err := access.DeleteAgent(r.Context(), project(r), r.PathValue("id"), expected, defs); err != nil {
			agentError(w, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNoContent)
	})
	return auth.Handler(mux), nil
}

func agentError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotPermitted):
		reject(w, 403, "forbidden")
	case errors.Is(err, domain.ErrNotFound):
		reject(w, 404, "not_found")
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrExists), errors.Is(err, domain.ErrDeleted):
		reject(w, 409, "conflict")
	case errors.Is(err, domain.ErrInvalid):
		reject(w, 400, "invalid_request")
	default:
		reject(w, 500, "internal")
	}
}
