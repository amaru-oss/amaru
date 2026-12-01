package ports

import (
	"context"

	"github.com/rluders/amaru/services/platform/internal/domain"
)

// AgentStore keeps the Platform-recorded revision history of each Project Agent (ADR-0074 §3).
// The working-tree file is the definition; this record is the authoritative revision index. The
// caller authorizes the Project and applies domain.AgentHistory rules before appending.
type AgentStore interface {
	// AgentHistory returns every recorded revision of one Agent, oldest first, or ErrNotFound.
	AgentHistory(ctx context.Context, project domain.ProjectKey, id string) ([]domain.AgentVersion, error)
	// AgentHeads returns the latest revision of every Agent recorded in the Project, tombstones
	// included, ordered by id.
	AgentHeads(ctx context.Context, project domain.ProjectKey) ([]domain.AgentVersion, error)
	// AppendAgent records v as the next revision together with its agent.changed Event, in one
	// transaction. v.Revision must be exactly one past the recorded head (1 for a new id),
	// otherwise ErrConflict and nothing is written. An invalid version or change is ErrInvalid.
	// The store does not check that the Project is attached; ProjectAccess does.
	AppendAgent(ctx context.Context, project domain.ProjectKey, v domain.AgentVersion, change domain.ChangeEvent) error
}

// ValidAgentAppend checks the shape every AgentStore requires, before any write.
func ValidAgentAppend(project domain.ProjectKey, v domain.AgentVersion, change domain.ChangeEvent) error {
	if !project.Valid() || v.Revision < 1 || v.RecordedAt.IsZero() || v.Hash != domain.HashAgent(v.Definition) {
		return domain.ErrInvalid
	}
	if err := v.Definition.Validate(); err != nil {
		return err
	}
	if err := change.Validate(); err != nil {
		return err
	}
	if change.Type != domain.ChangeAgent || change.ResourceType != "agent" || change.ResourceID != v.Definition.ID {
		return domain.ErrInvalid
	}
	return nil
}

// AgentFile is one .amaru/agents/<id>.yaml entry of a Project working tree. Err is set when the
// entry is present but is not a valid definition (unreadable, not a regular file, not strict
// YAML, a different id, or an invalid Agent); Agent is meaningful only when Err is nil. Hash
// identifies the entry's bytes, so an invalid file is reported once per distinct content.
type AgentFile struct {
	ID    string
	Agent domain.Agent
	Hash  string
	Err   error
}

// AgentFiles reads and writes Agent definition files under a canonical clone root (ADR-0074
// §3–§4). Entries whose name is not <valid-id>.yaml are ignored. A missing directory has no
// entries; any other failure to list is an error, never an empty result, so a read fault cannot
// look like a deletion. Paths never leave root and symbolic links are never followed.
type AgentFiles interface {
	// ReadAgents returns every entry, ordered by id.
	ReadAgents(ctx context.Context, root string) ([]AgentFile, error)
	// ReadAgent returns one entry and whether it exists.
	ReadAgent(ctx context.Context, root, id string) (AgentFile, bool, error)
	// WriteAgent replaces the file atomically with a's encoded definition.
	WriteAgent(ctx context.Context, root string, a domain.Agent) error
	// RemoveAgent removes the file; an absent file is not an error.
	RemoveAgent(ctx context.Context, root, id string) error
	// AgentReferences returns, ordered, the ids of valid Workflow definitions under
	// .amaru/workflows whose steps name the Agent. Invalid Workflow files cannot run and are
	// not counted.
	AgentReferences(ctx context.Context, root, id string) ([]string, error)
}
