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

var _ ports.WorkflowStore = (*WorkflowStore)(nil)

// WorkflowStore keeps Workflow revisions (ADR-0074 §3) in workflow_revisions and writes each
// revision's workflow.changed Event to the Project journal in the same transaction.
type WorkflowStore struct{ db *sql.DB }

func NewWorkflowStore(db *sql.DB) *WorkflowStore { return &WorkflowStore{db: db} }

const workflowColumns = `revision, hash, deleted, recorded_at, created_at, definition`

func scanWorkflowVersions(rows *sql.Rows) ([]domain.WorkflowVersion, error) {
	defer rows.Close()
	out := []domain.WorkflowVersion{}
	for rows.Next() {
		var v domain.WorkflowVersion
		var def []byte
		if err := rows.Scan(&v.Revision, &v.Hash, &v.Deleted, &v.RecordedAt, &v.CreatedAt, &def); err != nil {
			return nil, err
		}
		// jsonb normalizes number formatting, so decode rather than compare the stored bytes.
		if err := json.Unmarshal(def, &v.Definition); err != nil {
			return nil, fmt.Errorf("postgres: workflow definition: %w", err)
		}
		v.RecordedAt, v.CreatedAt = v.RecordedAt.UTC(), v.CreatedAt.UTC()
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *WorkflowStore) WorkflowHistory(ctx context.Context, project domain.ProjectKey, id string) ([]domain.WorkflowVersion, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+workflowColumns+` FROM workflow_revisions
		WHERE project_key = $1 AND workflow_id = $2 ORDER BY revision`, string(project), id)
	if err != nil {
		return nil, err
	}
	out, err := scanWorkflowVersions(rows)
	if err == nil && len(out) == 0 {
		err = domain.ErrNotFound
	}
	return out, err
}

func (s *WorkflowStore) WorkflowHeads(ctx context.Context, project domain.ProjectKey) ([]domain.WorkflowVersion, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT ON (workflow_id) `+workflowColumns+` FROM workflow_revisions
		WHERE project_key = $1 ORDER BY workflow_id, revision DESC`, string(project))
	if err != nil {
		return nil, err
	}
	return scanWorkflowVersions(rows)
}

func (s *WorkflowStore) AppendWorkflow(ctx context.Context, project domain.ProjectKey, v domain.WorkflowVersion, change domain.ChangeEvent) error {
	if err := ports.ValidWorkflowAppend(project, v, change); err != nil {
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
	conflict := fmt.Errorf("%w: workflow %s is not at revision %d", domain.ErrConflict, v.Definition.ID, v.Revision-1)
	var head int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(revision), 0) FROM workflow_revisions WHERE project_key = $1 AND workflow_id = $2`,
		string(project), v.Definition.ID).Scan(&head); err != nil {
		return err
	}
	if head != v.Revision-1 {
		return conflict
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO workflow_revisions (project_key, workflow_id, revision, hash, deleted, recorded_at, created_at, definition)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, string(project), v.Definition.ID, v.Revision, v.Hash, v.Deleted, v.RecordedAt.UTC(), v.CreatedAt.UTC(), string(def))
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == uniqueViolation {
		return conflict
	}
	if err != nil {
		return fmt.Errorf("postgres: append workflow revision: %w", err)
	}
	if err := appendProjectChanges(ctx, tx, string(project), []domain.ChangeEvent{change}); err != nil {
		return err
	}
	return tx.Commit()
}
