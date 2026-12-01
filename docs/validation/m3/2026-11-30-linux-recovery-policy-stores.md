# Linux: Recovery wires the PostgreSQL Policy stores (2026-11-30)

Refs #191, #18. Closes the first known gap of the
[product composition record](2026-11-22-linux-product-handler-postgres.md).

## Change

`platform.Recovery` builds the shared Coordinator with the PostgreSQL trust, grant, Skill and
context stores (`postgres.NewTrustStore`, `NewGrantStore`, `NewSkillStore`, `NewContextStore`)
over the pool it already acquires. These options come first; caller options run after them, so
the permissive test rules still replace the trust store in tests that pass them. Before this,
default Policy (ADR-0055, fail closed) refused every Step of a Recovery-built Coordinator with
`policy.project_untrusted`, and trust or Grant commands failed with "not configured".

No migration, contract, dependency or public setting changed. The stores and their tables
already existed and are created by `Schema`.

## Evidence

**Integration-tested (PostgreSQL 16.15, actual Lifecycle, Storage, Schema and Recovery owners,
default Policy, no test rules):** `TestPostgresRecoveryWiresPolicyStores`
(`services/platform/internal/platform/recovery_policy_pg_test.go`, build tag `pg`).

- A Step of an untrusted Project is refused with `policy.project_untrusted`.
- A human Maintainer's `TrustContent` and an Owner's `CreateGrant` commit through the
  recovered Coordinator; a later Step is queued.
- `AssembleContext` reaches the Execution lookup instead of "contexts are not configured".
- After stopping and starting fresh owners on the same database, a new Step is still queued
  (trust persisted) and the Grant reads back active.

Negative control: with `recovery.go` reverted, the test fails in round 0 with
`invalid definition: trust is not configured`.

**Not validated:** Skill resolution through Recovery (the store is wired; no Step pins a Skill
here; the Skill suite already runs against PostgreSQL in `store/postgres`); a Worker running a
trusted Step through this composition; a production entrypoint or configured connector;
macOS and Windows.

## Commands and outcomes

Local Linux amd64. These are local results, not CI. PostgreSQL ran in a disposable Podman
container (`docker.io/library/postgres:16-alpine`, 16.15) bound to `127.0.0.1:55492` with a
generated password.

| Command (from `services/platform` unless noted) | Outcome |
|---|---|
| `AMARU_TEST_PG=… go test -race -count=1 -tags pg -run TestPostgresRecoveryWiresPolicyStores ./internal/platform` | PASS |
| Same test with the `recovery.go` change reverted | FAIL (expected) |
| `AMARU_TEST_PG=… go test -race -count=5 -tags pg ./internal/platform` | PASS |
| `AMARU_TEST_PG=… make platform-test-pg` (repository root) | PASS (exit 0) |
| `make check` (repository root) | PASS (exit 0) |
| `git diff --check` | clean |
