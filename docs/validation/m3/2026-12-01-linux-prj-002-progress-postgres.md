# Linux: two Projects progress independently on PostgreSQL (2026-12-01)

Refs #191, #18. Slice B of the #191 gap audit. Earlier independent-progress evidence ([progress record](2026-11-12-linux-prj-002-progress.md), [slot saturation record](2026-11-14-linux-prj-002-slot-isolation.md)) used fake storage. This test uses PostgreSQL and the real process owners. No Platform code changed.

## What the test does

`TestPostgresProjectsProgressIndependently` (`services/platform/internal/platform/progress_pg_test.go`, build tag `pg`) runs the real `Storage`, `Schema`, `Recovery`, `Session` and `EmbeddedWorker` owners under `Lifecycle` on PostgreSQL. A test Runner stands in for Providers, because no production Provider or Step runner exists before #17. Setup:
- Project trust is a test precondition. The default Policy still requires an Approval for `git.push`.
- The coordinator allows one Step slot per Project (`Limits{PerProject: 1}`).
- The embedded Worker has four slots, so only the Project limit can hold Steps back.

Two Projects with the same name are created, and each Execution uses the same Step name.

**First run:**
- **Project A:**
  - a `git.push` Step waits for its Approval;
  - a Step whose fake Provider is unavailable fails with `provider_unavailable`;
  - a third Step holds Project A's only slot and never finishes;
  - a fourth Step stays queued with reason `limit:project` and no attempt.
- **Project B:** a Step completes while all of that holds.
- **Isolation:**
  - `ProjectAccess.Executions` lists exactly each Project's own Executions;
  - Project A's Execution read through Project B is `ErrNotFound`;
  - Project A's command key sent through Project B is `ErrKeyReused`.
- The waiting, failed and completed Executions are snapshotted (Execution, Steps, Events, Approvals), then the process stops.

**Second run, on the same database:**
- The stuck Step is `interrupted` by the shutdown, which frees Project A's slot, and Project A's queued Step then succeeds.
- Project B completes another Step.
- The three snapshots are unchanged.
- Project B lists exactly its two Executions.

## Evidence

**Integration on PostgreSQL 16.15** (Linux, real process owners, test Runner): PASS.

**Negative control (failed as intended, then restored):** with a global limit of one slot (`Limits{Global: 1}`) in place of the per-Project limit, Project A's queued Step waits with `limit:global` instead of `limit:project`, and the test fails. The control shows that the test tells a per-Project limit from a global one. It does not run Project B against the blocked slot.

**Not validated:**
- real Providers and real Provider unavailability (#17);
- `amaru serve` running Executions: ADR-0073 composes no Execution stage until #17;
- the public `createExecution` and `runWorkflow` routes, which remain pending;
- crash injection, as opposed to a graceful stop;
- macOS, Windows and CI.

## Commands and outcomes

Local Linux amd64, Go 1.27.0. These are local results, not CI. PostgreSQL ran in a disposable Podman container (`docker.io/library/postgres:16-alpine`, 16.15) on `127.0.0.1:55492`.

| Command (from `services/platform` unless noted) | Outcome |
|---|---|
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run TestPostgresProjectsProgressIndependently -v ./internal/platform/` | PASS |
| Negative control above | FAIL as intended; restored |
| `AMARU_TEST_PG=… go test -race -count=5 -tags pg -run TestPostgresProjectsProgressIndependently ./internal/platform/` | PASS |
| `AMARU_TEST_PG=… make platform-test-pg` (repository root) | PASS (exit 0) |
| `make check` (repository root) | PASS (exit 0) |
