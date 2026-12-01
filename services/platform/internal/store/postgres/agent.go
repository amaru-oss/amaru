package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

var _ ports.AgentStore = (*AgentStore)(nil)

// AgentStore keeps Agent revisions (ADR-0074 §3) in agent_revisions and writes each revision's
// agent.changed Event to the Project journal in the same transaction.
type AgentStore struct{ db *sql.DB }

func NewAgentStore(db *sql.DB) *AgentStore { return &AgentStore{db: db} }

const agentColumns = `revision, hash, deleted, recorded_at, definition`

func scanAgentVersion(row interface{ Scan(...any) error }) (domain.AgentVersion, error) {
	var v domain.AgentVersion
	var def []byte
	if err := row.Scan(&v.Revision, &v.Hash, &v.Deleted, &v.RecordedAt, &def); err != nil {
		return domain.AgentVersion{}, err
	}
	if err := json.Unmarshal(def, &v.Definition); err != nil {
		return domain.AgentVersion{}, fmt.Errorf("postgres: agent definition: %w", err)
	}
	v.RecordedAt = v.RecordedAt.UTC()
	v.Definition.CreatedAt, v.Definition.UpdatedAt = v.Definition.CreatedAt.UTC(), v.Definition.UpdatedAt.UTC()
	return v, nil
}

func (s *AgentStore) AgentHistory(ctx context.Context, project domain.ProjectKey, id string) ([]domain.AgentVersion, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+agentColumns+` FROM agent_revisions
		WHERE project_key = $1 AND agent_id = $2 ORDER BY revision`, string(project), id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.AgentVersion{}
	for rows.Next() {
		v, err := scanAgentVersion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, domain.ErrNotFound
	}
	return out, nil
}

func (s *AgentStore) AgentHeads(ctx context.Context, project domain.ProjectKey) ([]domain.AgentVersion, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT ON (agent_id) `+agentColumns+` FROM agent_revisions
		WHERE project_key = $1 ORDER BY agent_id, revision DESC`, string(project))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.AgentVersion{}
	for rows.Next() {
		v, err := scanAgentVersion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *AgentStore) AppendAgent(ctx context.Context, project domain.ProjectKey, v domain.AgentVersion, change domain.ChangeEvent) error {
	if err := ports.ValidAgentAppend(project, v, change); err != nil {
		return err
	}
	def, err := json.Marshal(v.Definition)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	conflict := fmt.Errorf("%w: agent %s is not at revision %d", domain.ErrConflict, v.Definition.ID, v.Revision-1)
	var head int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(revision), 0) FROM agent_revisions WHERE project_key = $1 AND agent_id = $2`,
		string(project), v.Definition.ID).Scan(&head); err != nil {
		return err
	}
	if head != v.Revision-1 {
		return conflict
	}
	// A concurrent editor of the same revision loses on the primary key once the winner commits.
	_, err = tx.ExecContext(ctx, `INSERT INTO agent_revisions (project_key, agent_id, revision, hash, deleted, recorded_at, definition)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`, string(project), v.Definition.ID, v.Revision, v.Hash, v.Deleted, v.RecordedAt.UTC(), string(def))
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == uniqueViolation {
		return conflict
	}
	if err != nil {
		return fmt.Errorf("postgres: append agent revision: %w", err)
	}
	if err := appendProjectChanges(ctx, tx, string(project), []domain.ChangeEvent{change}); err != nil {
		return err
	}
	return tx.Commit()
}
