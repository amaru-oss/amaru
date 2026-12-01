# Linux: the Work store (2026-12-01)

Refs #219, #191, #18. First half of ADR-0074 slice 4: the storage that accepted [ADR-0070](../../architecture/adr/0070-project-scoped-work-command-contract.md) §1, §2 and §5 require, with the fields mapped by accepted [ADR-0076](../../architecture/adr/0076-map-work-workflow-links-delivery-loop-and-dependency-regression.md). It follows the [event stream record](2026-11-30-linux-event-stream.md).

## Change

- **Domain:**
  - `WorkPackage.Version` and `WorkItem.Version` hold the ADR-0070 §4 revision;
  - `WorkItem.WorkflowID` is an optional Workflow id, and `Validate` refuses a malformed one;
  - `WorkPrefix(n)` formats the Instance prefix `P` + base 36 (`P1`, `PA`, `P10`), with `MaxWorkPrefixCounter` (36⁹−1) and `MaxWorkItemNumber` (999999999);
  - `ErrExhausted` reports a used-up range.
- **Port:** `ports.WorkStore`:
  - `Work` reads a committed snapshot of one Project;
  - `MutateWork(project, allocate, decide)` locks the Project's Work, passes the state (and, when `allocate`, the next key) to `decide`, and commits the returned `WorkWrite` together with its command record and change Event. Command records share the Instance namespace, so `Command` reads the same records as the ExecutionStore.
  - `ports.CheckWorkWrite` is the shared storage check both stores run before writing: one record per write, version 1 creates and N updates N−1, ids, keys, Packages and creation times never change, a created Item takes the allocated key, the Package and every dependency belong to the same Project, and the graph stays acyclic.
- **Fake:** `fakes.WorkStore` writes outcomes and Events to the fake journal under one lock.
- **PostgreSQL:** migration `20261201120000_work.sql` adds `work_prefix_counter`, `work_projects`, `work_packages` and `work_items`, and `postgres.WorkStore` implements the port.
  - The `work_projects` row lock serializes each Project's writes.
  - A prefix is reserved from the counter only in the transaction that creates the Project's first Item, so a refused creation keeps nothing.
  - Constraints enforce a unique prefix, a unique key, a unique number per Project, an Item's Package being in its Project (composite foreign key), a blocked reason only while blocked, and at most 20 dependencies.
- **Not in this change:** the Work commands (fingerprints, replay, status and reopen rules, `workflowId` checks, Event payloads), routes, contracts and SDK. These are slice 4b. Nothing outside the tests calls the store yet.

## Evidence

**Unit:** `TestWorkPrefix` (base-36 prefixes up to `PZZZZZZZZZ`, refusal outside the range, and keys at the last number); `TestWorkItemValidate` (a malformed `workflowId` is refused, a valid one is accepted).

**Integration with fakes, and with PostgreSQL 16.15:** `porttest.WorkStore`, run by `TestFakeWorkStore` and `TestWorkStoreConformance`:
- An unknown Project has no Work.
- A Package create, a Package update and an Item create commit:
  - the records, with every field read back;
  - three change Events with the right type, resource and correlation id;
  - the command outcome.
  Project B sees none of it.
- Keys: Projects A and B get `P1-1`, `P2-1`, `P1-2` and `P2-2`. A Project with only Packages reserves no prefix, so the next Project to create an Item gets `P3-1`.
- A refused write keeps nothing:
  - an error from `decide`;
  - a duplicate command key;
  - a key other than the allocated one;
  - an unknown Package, or a Package of another Project;
  - allocation that does not match the write;
  - an existing id;
  - an invalid Item;
  - a missing command;
  - an Event for another record, or of the other type;
  - both records in one write;
  - a missing dependency.
  The Work, the journal and the command namespace are unchanged. The next creation reuses the same key, and the refused Project's prefix is not kept.
- Updates are refused for:
  - a stale or skipped version (`ErrConflict`);
  - a version-1 write of an existing record (`ErrExists`);
  - an unknown record (`ErrNotFound`);
  - a changed key, Package or creation time (`ErrInvalid`).
  Nothing is written.
- Dependencies:
  - an edge across two Packages of one Project commits;
  - the reverse edge is `ErrDependencyCycle`;
  - an edge to an Item of Project B is refused.
  The stored graph is unchanged.
- Concurrency:
  - 8 concurrent creations in each of two Projects get keys 1–8 under one prefix per Project;
  - 4 concurrent edits of the same version give exactly one commit and three `ErrConflict`.
- Allocation never wraps:
  - after `P1-999999999`, the next creation is `ErrExhausted` before `decide` runs;
  - with the prefix counter at its maximum, a new Project's first creation is `ErrExhausted`;
  - a Package still commits.

**PostgreSQL schema:** `TestWorkSchemaRefusesInconsistentRows` inserts rows directly. The schema refuses all of these:
- an Item whose Package is in another Project;
- a reused key or number;
- a blocked reason while not blocked;
- dependencies that are not a list;
- an unknown status;
- a prefix reserved twice;
- Items without a prefix;
- a prefix counter past its range, or a second counter row.

**Negative controls (each failed as intended, then restored):**
- `FOR UPDATE` removed from the `work_projects` lock: the concurrency case fails on PostgreSQL.
- `ValidateDependencies` removed from `CheckWorkWrite`: the missing-dependency case fails (fake).
- The fake keeping the prefix counter before `decide`: the reservation-reuse case fails.

**Not validated:**
- the Work commands, routes, contracts, SDK and Event payloads (slice 4b);
- the ADR-0070 command and replay checks (actor, fingerprint, replay after later edits, authority revocation), and restart replay through a real process;
- crash injection between the record, outcome and Event writes; atomicity rests on one PostgreSQL transaction and on the fake's single lock;
- reading a Project's whole Work on every write: its cost with many Items is not measured;
- macOS, Windows and CI.

## Commands and outcomes

Local Linux amd64, Go 1.27.0. These are local results, not CI. PostgreSQL ran in a disposable Podman container (`docker.io/library/postgres:16-alpine`, 16.15) on `127.0.0.1:55492`.

| Command (from `services/platform` unless noted) | Outcome |
|---|---|
| `go test -count=1 ./internal/domain/ ./internal/ports/...` | PASS |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run TestWork -v ./internal/store/postgres/` | PASS (`TestWorkStoreConformance`, `TestWorkSchemaRefusesInconsistentRows`) |
| `AMARU_TEST_PG=… go test -race -count=3 -tags pg -run TestWork ./internal/store/postgres/` | PASS |
| `go test -race -count=10 -run TestFakeWorkStore ./internal/ports/fakes/` | PASS |
| `AMARU_TEST_PG=… go test -race -count=1 -tags pg ./internal/store/... ./internal/ports/... ./internal/domain/` | PASS |
| Negative controls above | FAIL as intended; restored |
| `AMARU_TEST_PG=… make platform-test-pg` (repository root) | PASS (exit 0) |
| `make check` (repository root) | PASS (exit 0) |
