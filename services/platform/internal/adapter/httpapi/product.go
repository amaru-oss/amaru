package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/rluders/amaru/services/platform/internal/adapter/localauth"
	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

// ProductProjects is the authoritative Project store: identity, clone registration and
// settings live in the same Instance state.
type ProductProjects interface {
	ports.ProjectCloneStore
	ports.SettingsStore
}

// ProductConfig names the authoritative Instance dependencies of the served product routes.
// Every dependency must use the same Instance state as Coordinator; ReplayWindow is trusted
// deployment configuration, never client input.
type ProductConfig struct {
	Coordinator  *coordinator.Coordinator
	Projects     ProductProjects
	Inspector    ports.ProjectInspector
	Events       ports.EventStream
	ReplayWindow time.Duration
	// Agents serves the Agent catalog; it must be the instance the Agent rescan uses, so API
	// writes and rescans share one Project lock.
	Agents *coordinator.AgentDefinitions
	// Workflows serves the Workflow catalog; it must be the instance the definition rescan uses.
	Workflows *coordinator.WorkflowDefinitions
	// Work serves Work Packages and Work Items; its Workflow lookup must be Workflows.
	Work *coordinator.WorkService
	// Evidence reads an Execution's Evidence metadata from the same authoritative stores
	// (ADR-0071); Blobs, when set, is checked for the Artifact bytes it references.
	Evidence ports.EvidenceReader
	Blobs    ports.BlobStore
	// Version is the Platform version the event stream's Hello reports.
	Version string
	// Stream bounds the events stream; zero fields take the ADR-0075 defaults.
	Stream StreamOptions
	// AuthorizedProject, when set, is told each Project a request was authorized for, so the
	// request's operational record can name it (OBS-001). It must be quick and never fail.
	AuthorizedProject func(context.Context, domain.ProjectKey)
}

func (c ProductConfig) accessOptions() []coordinator.AccessOption {
	if c.AuthorizedProject == nil {
		return nil
	}
	return []coordinator.AccessOption{coordinator.WithAuthorizedProject(c.AuthorizedProject)}
}

// productRoute pairs a served pattern list with its handler.
type productRoute struct {
	patterns []string
	handler  http.Handler
}

// ProductHandler assembles every served product adapter behind one router bound to auth:
// Projects, settings, Agents, Workflows, Work, Approvals, Executions, Execution Events and the Project event stream. Each adapter keeps its own
// guard and authorized application boundary; one ProjectAccess serves the Project-scoped
// routes. A request matching no served route answers the contract's `not_found`. Health and
// authentication routes are served by the Platform HTTP owner and auth, not here.
func ProductHandler(auth *localauth.Auth, config ProductConfig) (http.Handler, error) {
	if auth == nil || config.Coordinator == nil || config.Projects == nil || config.Inspector == nil || config.Events == nil || config.ReplayWindow <= 0 || config.Agents == nil || config.Workflows == nil || config.Work == nil || config.Evidence == nil || strings.TrimSpace(config.Version) == "" {
		return nil, domain.ErrInvalid
	}
	access, err := coordinator.NewProjectAccess(config.Coordinator, config.Projects, auth.Principal, config.accessOptions()...)
	if err != nil {
		return nil, err
	}
	routes, err := productRoutes(auth, access, config)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	for _, route := range routes {
		for _, pattern := range route.patterns {
			mux.Handle(pattern, route.handler)
		}
	}
	// "/" matches every method, so an unknown path and a known path with another method both
	// answer the contract's error shape instead of net/http's plain-text 404/405.
	mux.Handle("/", auth.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reject(w, http.StatusNotFound, "not_found")
	})))
	return mux, nil
}

func productRoutes(auth *localauth.Auth, access *coordinator.ProjectAccess, config ProductConfig) ([]productRoute, error) {
	projects, err := ProjectsHandler(auth, config.Coordinator, config.Projects, config.Inspector, config.accessOptions()...)
	if err != nil {
		return nil, err
	}
	settings, err := SettingsHandler(auth, access, config.Projects)
	if err != nil {
		return nil, err
	}
	approvals, err := ApprovalsHandler(auth, access)
	if err != nil {
		return nil, err
	}
	executions, err := ExecutionsHandler(auth, access)
	if err != nil {
		return nil, err
	}
	events, err := ExecutionEventsHandler(auth, access, config.Events, config.ReplayWindow)
	if err != nil {
		return nil, err
	}
	agents, err := AgentsHandler(auth, access, config.Agents)
	if err != nil {
		return nil, err
	}
	workflows, err := WorkflowsHandler(auth, access, config.Workflows)
	if err != nil {
		return nil, err
	}
	work, err := WorkHandler(auth, access, config.Work)
	if err != nil {
		return nil, err
	}
	evidence, err := EvidenceHandler(auth, access, config.Evidence, config.Blobs, time.Now)
	if err != nil {
		return nil, err
	}
	stream, err := EventStreamHandler(auth, access, config.Events, config.ReplayWindow, config.Version, config.Stream)
	if err != nil {
		return nil, err
	}
	return []productRoute{
		{projectPatterns, projects},
		{eventStreamPatterns, stream},
		{agentPatterns, agents},
		{workflowPatterns, workflows},
		{workPatterns, work},
		{settingsPatterns, settings},
		{approvalPatterns, approvals},
		{executionPatterns, executions},
		{executionEventPatterns, events},
		{evidencePatterns, evidence},
	}, nil
}
