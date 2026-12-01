package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

var _ ports.WorkStore = (*WorkStore)(nil)

// WorkStore keeps Work Packages and Work Items (ADR-0070). Each write locks the Project's
// work_projects row, so the Project's Work is decided on one serialized state, and commits the
// record, the command outcome and the change Event in one transaction (ADR-0070 §5).
type WorkStore struct {
	db       *sql.DB
	commands *ExecutionStore
}

func NewWorkStore(db *sql.DB) *WorkStore { return &WorkStore{db: db, commands: NewExecutionStore(db)} }

func (s *WorkStore) Command(ctx context.Context, name, key string) (domain.CommandRecord, error) {
	return s.commands.Command(ctx, name, key)
}

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func (s *WorkStore) Work(ctx context.Context, project domain.ProjectKey) (ports.WorkState, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return ports.WorkState{}, err
	}
	defer tx.Rollback()
	st, err := readWork(ctx, tx, project)
	if err != nil {
		return ports.WorkState{}, err
	}
	return st, tx.Commit()
}

func readWork(ctx context.Context, q querier, project domain.ProjectKey) (ports.WorkState, error) {
	var st ports.WorkState
	rows, err := q.QueryContext(ctx, `SELECT id, title, summary, status, version, created_at, updated_at
		FROM work_packages WHERE project_key = $1 ORDER BY id`, string(project))
	if err != nil {
		return st, err
	}
	for rows.Next() {
		var p domain.WorkPackage
		if err := rows.Scan(&p.ID, &p.Title, &p.Summary, &p.Status, &p.Version, &p.CreatedAt, &p.UpdatedAt); err != nil {
			rows.Close()
			return st, err
		}
		p.CreatedAt, p.UpdatedAt = p.CreatedAt.UTC(), p.UpdatedAt.UTC()
		st.Packages = append(st.Packages, p)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return st, err
	}
	rows, err = q.QueryContext(ctx, `SELECT id, key, package_id, title, intent, status, blocked_reason, owner_label,
		workflow_id, depends_on, version, created_at, updated_at FROM work_items WHERE project_key = $1 ORDER BY id`, string(project))
	if err != nil {
		return st, err
	}
	defer rows.Close()
	for rows.Next() {
		w := domain.WorkItem{Owner: domain.WorkOwner{Kind: domain.OwnerHuman}}
		var deps []byte
		if err := rows.Scan(&w.ID, &w.Key, &w.PackageID, &w.Title, &w.Intent, &w.Status, &w.BlockedReason, &w.Owner.Label,
			&w.WorkflowID, &deps, &w.Version, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return st, err
		}
		if err := json.Unmarshal(deps, &w.DependsOn); err != nil {
			return st, fmt.Errorf("postgres: work item dependencies: %w", err)
		}
		if len(w.DependsOn) == 0 {
			w.DependsOn = nil
		}
		w.CreatedAt, w.UpdatedAt = w.CreatedAt.UTC(), w.UpdatedAt.UTC()
		st.Items = append(st.Items, w)
	}
	return st, rows.Err()
}

func (s *WorkStore) MutateWork(ctx context.Context, project domain.ProjectKey, allocate bool, decide func(ports.WorkState) (ports.WorkWrite, error)) error {
	if !project.Valid() {
		return fmt.Errorf("%w: work needs a Project", domain.ErrInvalid)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO work_projects (project_key) VALUES ($1) ON CONFLICT DO NOTHING`, string(project)); err != nil {
		return fmt.Errorf("postgres: work project: %w", err)
	}
	var prefix sql.NullString
	var last int
	if err := tx.QueryRowContext(ctx, `SELECT prefix, last_item FROM work_projects WHERE project_key = $1 FOR UPDATE`, string(project)).
		Scan(&prefix, &last); err != nil {
		return fmt.Errorf("postgres: lock work project: %w", err)
	}
	state, err := readWork(ctx, tx, project)
	if err != nil {
		return err
	}
	reserved := false
	if allocate {
		if !prefix.Valid {
			var counter int64
			if err := tx.QueryRowContext(ctx, `SELECT last FROM work_prefix_counter FOR UPDATE`).Scan(&counter); err != nil {
				return fmt.Errorf("postgres: work prefix counter: %w", err)
			}
			if prefix.String, err = domain.WorkPrefix(counter + 1); err != nil {
				return err
			}
			prefix.Valid, reserved = true, true
		}
		if last >= domain.MaxWorkItemNumber {
			return fmt.Errorf("%w: work item numbers of the Project", domain.ErrExhausted)
		}
		if state.NextKey, err = domain.NewWorkKey(prefix.String, last+1); err != nil {
			return err
		}
	}
	w, err := decide(state)
	if err != nil {
		return err
	}
	if _, err := ports.CheckWorkWrite(project, state, allocate, w); err != nil {
		return err
	}
	if err := insertCommand(ctx, tx, w.Command); err != nil {
		return err
	}
	switch {
	case w.Package != nil:
		err = writePackage(ctx, tx, project, *w.Package)
	case allocate:
		if reserved {
			if _, err := tx.ExecContext(ctx, `UPDATE work_prefix_counter SET last = last + 1`); err != nil {
				return fmt.Errorf("postgres: work prefix counter: %w", err)
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE work_projects SET prefix = $2, last_item = $3 WHERE project_key = $1`,
			string(project), prefix.String, last+1); err != nil {
			return fmt.Errorf("postgres: allocate work key: %w", err)
		}
		err = writeItem(ctx, tx, project, last+1, *w.Item)
	default:
		err = writeItem(ctx, tx, project, 0, *w.Item)
	}
	if err != nil {
		return err
	}
	if err := appendProjectChanges(ctx, tx, string(project), []domain.ChangeEvent{w.Change}); err != nil {
		return err
	}
	return tx.Commit()
}

func writePackage(ctx context.Context, tx *sql.Tx, project domain.ProjectKey, p domain.WorkPackage) error {
	if p.Version == 1 {
		_, err := tx.ExecContext(ctx, `INSERT INTO work_packages (project_key, id, title, summary, status, version, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, 1, $6, $7)`, string(project), p.ID, p.Title, p.Summary, string(p.Status), p.CreatedAt.UTC(), p.UpdatedAt.UTC())
		return mapWorkInsert(err, "work package", p.ID)
	}
	res, err := tx.ExecContext(ctx, `UPDATE work_packages SET title = $3, summary = $4, status = $5, version = $6, updated_at = $7
		WHERE project_key = $1 AND id = $2 AND version = $6 - 1`, string(project), p.ID, p.Title, p.Summary, string(p.Status), p.Version, p.UpdatedAt.UTC())
	return updated(res, err, "work package", p.ID)
}

// writeItem inserts the Item with number when number > 0, and otherwise updates it.
func writeItem(ctx context.Context, tx *sql.Tx, project domain.ProjectKey, number int, w domain.WorkItem) error {
	deps := w.DependsOn
	if deps == nil {
		deps = []string{}
	}
	depsJSON, err := json.Marshal(deps)
	if err != nil {
		return err
	}
	if number > 0 {
		if string(w.Key) != w.Key.Prefix()+"-"+strconv.Itoa(number) {
			return fmt.Errorf("%w: work item key %s is not number %d", domain.ErrInvalid, w.Key, number)
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO work_items (project_key, id, package_id, number, key, title, intent, status,
			blocked_reason, owner_label, workflow_id, depends_on, version, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, 1, $13, $14)`,
			string(project), w.ID, w.PackageID, number, string(w.Key), w.Title, w.Intent, string(w.Status), w.BlockedReason,
			w.Owner.Label, w.WorkflowID, string(depsJSON), w.CreatedAt.UTC(), w.UpdatedAt.UTC())
		return mapWorkInsert(err, "work item", w.ID)
	}
	res, err := tx.ExecContext(ctx, `UPDATE work_items SET title = $3, intent = $4, status = $5, blocked_reason = $6, owner_label = $7,
		workflow_id = $8, depends_on = $9, version = $10, updated_at = $11
		WHERE project_key = $1 AND id = $2 AND version = $10 - 1`, string(project), w.ID, w.Title, w.Intent, string(w.Status),
		w.BlockedReason, w.Owner.Label, w.WorkflowID, string(depsJSON), w.Version, w.UpdatedAt.UTC())
	return updated(res, err, "work item", w.ID)
}

// mapWorkInsert maps an id already used by another Project to ErrExists; CheckWorkWrite has
// already refused one used in this Project.
func mapWorkInsert(err error, what, id string) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == uniqueViolation {
		return fmt.Errorf("%w: %s %s", domain.ErrExists, what, id)
	}
	if err != nil {
		return fmt.Errorf("postgres: insert %s: %w", what, err)
	}
	return nil
}

// updated checks that the update matched its row. CheckWorkWrite ran against the locked state,
// so a miss means the store changed under the lock, which is a conflict, never a silent write.
func updated(res sql.Result, err error, what, id string) error {
	if err != nil {
		return fmt.Errorf("postgres: update %s: %w", what, err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return errors.Join(fmt.Errorf("%w: %s %s", domain.ErrConflict, what, id), err)
	}
	return nil
}
