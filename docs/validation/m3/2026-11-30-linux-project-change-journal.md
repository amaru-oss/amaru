# Linux: typed change rows in the Project journal (2026-11-30)

Refs #219, #18. First implementation slice of accepted
[ADR-0074](../../architecture/adr/0074-project-change-events-for-work-workflows-and-agents.md) §1 and §5.1.

## Change

- **Migration** `20261130120000_project_change_events.sql`, a forward migration that preserves existing rows:
  - `project_events.execution_id` and `execution_seq` become nullable;
  - adds `type`, `resource_type`, `resource_id`, `correlation_id`, `occurred_at` and `data jsonb`;
  - CHECK `project_events_one_form` requires either an Execution Event reference or a complete typed change. The type must be one of the four ADR-0074 types, the payload must be an object and the correlation id must be 1–200 characters.
- **Domain:** `domain.ChangeEvent` and its four type constants. `Validate` checks the type, the resource, the time, the correlation id length and that the payload is one JSON object. `StreamEvent.Change` marks a change row.
- **PostgreSQL:**
  - `reserveProjectSeqs` is shared by Execution rows and change rows;
  - `appendProjectChanges` writes changes inside the caller's transaction;
  - `ReadEvents` left-joins Execution Events and returns both forms in cursor order.

No contract, HTTP, fake or dependency change. No store calls `appendProjectChanges` yet; the Agent producer is the next slice.

## Evidence

**Unit-tested (default `make check`):** `TestChangeEventValidate` accepts each of the four types and a 200-byte correlation id. It refuses:
- the `team.changed` and Execution types;
- a missing resource type, resource id or time;
- a 201-byte correlation id;
- an array, missing, truncated or trailing-data payload.

**Integration-tested (PostgreSQL 16.15, Linux):** `TestProjectChangesShareTheCursor`:
- A change rolled back with its transaction is invisible and consumes no cursor.
- One Execution Event, one change and another Execution Event get cursors 1, 2 and 3 in commit order.
- A fresh store reads the change back with its type, resource, correlation id and time unchanged, and an equal payload.
- An Execution-filtered read returns only the two Execution rows and advances to cursor 3.
- A change in another Project, without a correlation id, stays isolated at that Project's cursor 1.
- Six invalid changes and a missing Project are refused with `ErrInvalid` before the counter moves.
- The table refuses four bad rows inserted directly: mixed form, `team.changed`, an array payload, and neither form.

The existing `porttest.EventStream` suite still passes over PostgreSQL. It covers:
- visibility and restart;
- journal failure rollback;
- retained suffixes;
- concurrent migration;
- failed-migration retry.

**Negative control:** with `ReadEvents` changed back to an inner join, `TestProjectChangesShareTheCursor` fails at the three-row journal read. The change was restored.

**Not validated:**
- a production producer, meaning a store that writes a change in its mutation transaction;
- fake-store parity and `porttest` conformance for change rows;
- the public Event envelope for change rows and Project-wide delivery;
- an upgrade from a database that already has journal rows. The CHECK constraint applies to existing Execution rows, which have the Execution form, but no upgrade fixture was run; fresh installs are validated;
- macOS and Windows; CI.

## Commands and outcomes

Local Linux amd64. These are local results, not CI. PostgreSQL ran in a disposable Podman container (`docker.io/library/postgres:16-alpine`, 16.15) on `127.0.0.1:55492`.

| Command (from `services/platform` unless noted) | Outcome |
|---|---|
| `go test -count=1 -run TestChangeEventValidate ./internal/domain/` | PASS |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run 'TestProjectChangesShareTheCursor\|TestEventStream\|Migrat' ./internal/store/postgres/ ./internal/store/migrations/` | PASS |
| Same test with `ReadEvents` changed back to an inner join | FAIL as intended; restored |
| `AMARU_TEST_PG=… go test -race -count=1 -tags pg ./internal/store/postgres/ ./internal/domain/` | PASS (store package 378 s under the race detector) |
| `AMARU_TEST_PG=… go test -race -count=5 -tags pg -run 'TestProjectChangesShareTheCursor\|TestEventStream' ./internal/store/postgres/` | PASS |
| `AMARU_TEST_PG=… make platform-test-pg` (repository root) | PASS (exit 0) |
| `make check` (repository root) | PASS (exit 0) |
| `git diff --check` | clean |

A first attempt with `-race -count=3` over the whole store package exited non-zero, and its output was discarded. One race-detector pass takes 378 s, so three passes exceed Go's default 10-minute test timeout; that is the likely cause, but it was not confirmed. The single full pass and the five targeted passes above found no data race.
