package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
)

var _ ports.EventStream = (*ExecutionStore)(nil)

// reserveProjectSeqs advances the Project counter by n inside tx and returns the first reserved
// cursor. The counter lock is held until commit, so a reader never resumes past a lower
// uncommitted cursor.
func reserveProjectSeqs(ctx context.Context, tx *sql.Tx, project string, n int) (int64, error) {
	if _, err := tx.ExecContext(ctx, `INSERT INTO project_event_counters (project_id) VALUES ($1) ON CONFLICT DO NOTHING`, project); err != nil {
		return 0, err
	}
	var last int64
	if err := tx.QueryRowContext(ctx, `UPDATE project_event_counters SET last_seq = last_seq + $2 WHERE project_id = $1 RETURNING last_seq`, project, n).Scan(&last); err != nil {
		return 0, err
	}
	return last - int64(n) + 1, nil
}

// appendProjectEvents is part of the Execution state transaction.
func appendProjectEvents(ctx context.Context, tx *sql.Tx, execID string, events []domain.ExecutionEvent) error {
	if len(events) == 0 {
		return nil
	}
	var project string
	if err := tx.QueryRowContext(ctx, `SELECT project_id FROM executions WHERE id = $1`, execID).Scan(&project); err != nil {
		return err
	}
	first, err := reserveProjectSeqs(ctx, tx, project, len(events))
	if err != nil {
		return err
	}
	for i, ev := range events {
		if _, err := tx.ExecContext(ctx, `INSERT INTO project_events (project_id, seq, execution_id, execution_seq) VALUES ($1, $2, $3, $4)`,
			project, first+int64(i), execID, ev.Seq); err != nil {
			return err
		}
	}
	return nil
}

// appendProjectChanges records typed changes (ADR-0074) in the transaction that commits the
// changed resource, so a change is visible exactly when that resource is. Producers call it
// from their own store transaction; it never commits.
func appendProjectChanges(ctx context.Context, tx *sql.Tx, project string, changes []domain.ChangeEvent) error {
	if len(changes) == 0 {
		return nil
	}
	if project == "" {
		return fmt.Errorf("%w: change Events need a Project", domain.ErrInvalid)
	}
	for _, c := range changes {
		if err := c.Validate(); err != nil {
			return err
		}
	}
	first, err := reserveProjectSeqs(ctx, tx, project, len(changes))
	if err != nil {
		return err
	}
	for i, c := range changes {
		if _, err := tx.ExecContext(ctx, `INSERT INTO project_events (project_id, seq, type, resource_type, resource_id, correlation_id, occurred_at, data)
			VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, $8)`,
			project, first+int64(i), c.Type, c.ResourceType, c.ResourceID, c.CorrelationID, c.At.UTC(), string(c.Data)); err != nil {
			return err
		}
	}
	return nil
}

func (s *ExecutionStore) ReadEvents(ctx context.Context, q domain.EventQuery, now time.Time, window time.Duration) (domain.EventPage, error) {
	if err := q.Validate(); err != nil {
		return domain.EventPage{}, err
	}
	if now.IsZero() || window <= 0 {
		return domain.EventPage{}, fmt.Errorf("%w: event replay needs a Platform clock and positive window", domain.ErrInvalid)
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return domain.EventPage{}, err
	}
	defer tx.Rollback()
	var last, unavailable, expired int64
	err = tx.QueryRowContext(ctx, `SELECT last_seq, unavailable_through FROM project_event_counters WHERE project_id = $1`, q.ProjectID).Scan(&last, &unavailable)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return domain.EventPage{}, err
	}
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(seq), 0) FROM project_events WHERE project_id = $1 AND recorded_at < $2`, q.ProjectID, now.Add(-window)).Scan(&expired); err != nil {
		return domain.EventPage{}, err
	}
	page := domain.EventPage{Events: []domain.StreamEvent{}, Cursor: last, Last: last, Resync: domain.ReplayResync(q.After, last, unavailable, expired)}
	if page.Resync == nil {
		// Execution rows join their Event; change rows carry their own columns (ADR-0074).
		rows, err := tx.QueryContext(ctx, `SELECT p.seq, e.execution_id, e.seq, e.kind, e.step_id, e.reason, e.at,
				p.type, p.resource_type, p.resource_id, p.correlation_id, p.occurred_at, p.data
			FROM project_events p LEFT JOIN execution_events e ON e.execution_id = p.execution_id AND e.seq = p.execution_seq
			WHERE p.project_id = $1 AND p.seq > $2 AND ($3 = '' OR p.execution_id = $3)
			ORDER BY p.seq LIMIT $4`, q.ProjectID, q.After, q.ExecutionID, q.Limit)
		if err != nil {
			return domain.EventPage{}, err
		}
		for rows.Next() {
			ev := domain.StreamEvent{ProjectID: q.ProjectID}
			var execID, kind, stepID, reason, typ, resType, resID, correlation sql.NullString
			var execSeq sql.NullInt64
			var at, occurred sql.NullTime
			var data []byte
			if err := rows.Scan(&ev.Seq, &execID, &execSeq, &kind, &stepID, &reason, &at,
				&typ, &resType, &resID, &correlation, &occurred, &data); err != nil {
				rows.Close()
				return domain.EventPage{}, err
			}
			if typ.Valid {
				ev.Change = &domain.ChangeEvent{Type: typ.String, ResourceType: resType.String, ResourceID: resID.String,
					CorrelationID: correlation.String, At: occurred.Time.UTC(), Data: data}
			} else {
				ev.Event = domain.ExecutionEvent{ExecutionID: execID.String, Seq: execSeq.Int64, Kind: kind.String,
					StepID: stepID.String, Reason: reason.String, At: at.Time.UTC()}
			}
			page.Events = append(page.Events, ev)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return domain.EventPage{}, err
		}
		if len(page.Events) == q.Limit {
			page.Cursor = page.Events[len(page.Events)-1].Seq
		}
	}
	if err := tx.Commit(); err != nil {
		return domain.EventPage{}, err
	}
	return page, nil
}
