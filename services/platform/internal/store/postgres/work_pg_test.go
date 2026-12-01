//go:build pg

package postgres

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports/porttest"
)

func TestWorkStoreConformance(t *testing.T) {
	porttest.WorkStore(t, func(t *testing.T) porttest.WorkHarness {
		db := migratedDB(t)
		exec := func(t *testing.T, q string, args ...any) {
			t.Helper()
			if _, err := db.ExecContext(context.Background(), q, args...); err != nil {
				t.Fatal(err)
			}
		}
		return porttest.WorkHarness{Store: NewWorkStore(db), Stream: NewExecutionStore(db),
			SetPrefixCounter: func(t *testing.T, n int64) { exec(t, `UPDATE work_prefix_counter SET last = $1`, n) },
			SetLastItem: func(t *testing.T, p domain.ProjectKey, n int) {
				exec(t, `UPDATE work_projects SET last_item = $2 WHERE project_key = $1`, string(p), n)
			}}
	})
}

// The schema refuses what the store would never write, so a bug cannot store it either.
func TestWorkSchemaRefusesInconsistentRows(t *testing.T) {
	ctx := context.Background()
	db := migratedDB(t)
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(`INSERT INTO work_projects (project_key, prefix, last_item) VALUES ('a', 'P1', 1), ('b', 'P2', 0)`)
	mustExec(`INSERT INTO work_packages (project_key, id, title, summary, status, version, created_at, updated_at)
		VALUES ('a', '01K00000000000000000000001', 'A', '', 'planned', 1, $1, $1), ('b', '01K00000000000000000000002', 'B', '', 'planned', 1, $1, $1)`, at)
	item := func(project, pkg, key string, number int, status, reason, deps string) error {
		_, err := db.ExecContext(ctx, `INSERT INTO work_items (project_key, id, package_id, number, key, title, intent, status,
			blocked_reason, depends_on, version, created_at, updated_at)
			VALUES ($1, $9, $2, $4, $3, 'T', '', $5, $6, $7::jsonb, 1, $8, $8)`,
			project, pkg, key, number, status, reason, deps, at, fmt.Sprintf("01K%023d", 100+number))
		return err
	}
	if err := item("a", "01K00000000000000000000001", "P1-1", 1, "todo", "", "[]"); err != nil {
		t.Fatal(err)
	}
	for name, err := range map[string]error{
		"Package of another Project": item("a", "01K00000000000000000000002", "P1-2", 2, "todo", "", "[]"),
		"key used twice":             item("b", "01K00000000000000000000002", "P1-1", 3, "todo", "", "[]"),
		"number used twice":          item("a", "01K00000000000000000000001", "P1-4", 1, "todo", "", "[]"),
		"reason while not blocked":   item("a", "01K00000000000000000000001", "P1-5", 5, "todo", "why", "[]"),
		"dependencies not a list":    item("a", "01K00000000000000000000001", "P1-6", 6, "todo", "", `{"a":1}`),
		"unknown status":             item("a", "01K00000000000000000000001", "P1-7", 7, "running", "", "[]"),
	} {
		if err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	for name, q := range map[string]string{
		"prefix reserved twice":     `UPDATE work_projects SET prefix = 'P1' WHERE project_key = 'b'`,
		"items without a prefix":    `INSERT INTO work_projects (project_key, last_item) VALUES ('c', 1)`,
		"prefix counter past range": `UPDATE work_prefix_counter SET last = 101559956668416`,
		"second prefix counter":     `INSERT INTO work_prefix_counter (one, last) VALUES (false, 0)`,
	} {
		if _, err := db.ExecContext(ctx, q); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
