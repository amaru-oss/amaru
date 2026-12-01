# Linux: operational records of `amaru serve` (2026-12-01)

Refs #170, #18. The first #170 evidence on the real process. Earlier records cover the adapter with fakes: the [first OBS-001 record](2026-11-12-linux-obs-001.md) and its follow-ups.

## Change

- `coordinator.WithAuthorizedProject` is an option of `NewProjectAccess`. `ProjectAccess` calls it with the request context after a call has authorized a Project, at the end of `authorize` and in Project detail. It is never called for an unknown or invalid key, a refused principal or another Project's resource.
- `operational.HTTP` installs a per-request scope. `operational.NoteProject` fills it with the first authorized Project, and `Logger.Write` uses it when the identity has no Project. The request target and headers never set it.
- `httpapi.ProductConfig.AuthorizedProject` passes the hook to both `ProjectAccess` instances (product routes and Project routes). `platform.NewCompact` wires it to `operational.NoteProject`.

## Evidence

**Unit:**
- `TestHTTPRecordNamesTheAuthorizedProject`:
  - no authorization gives no `projectId`, even on a Project path;
  - the first authorized Project wins;
  - an empty key is ignored;
  - outside a request scope, `NoteProject` does nothing;
  - explicit identity is not overridden.
- `TestProjectAccessReportsOnlyAuthorizedProjects`: an authorized Project is reported; unknown and invalid keys and a revoked principal report nothing.

**Integration on a real process (PostgreSQL 16.15, Linux, Node 25.7.0):** `TestServeAnswersTheSDKWithinTheContract` now also runs these steps:
- The SDK fixture sends a random secret fixture as a wrong bearer token (401) and as a query token (refused).
- In each phase, the Go test parses every stderr line as one JSON record. Every record carries the phase's single Instance id and a correlation id.
- Every `http.request` record has a unique correlation id. More than 50 requests were seen per phase; the negative control run counted 180 in phase 0.
- Any `projectId` belongs to an attached Project, and records name both Projects.
- The secret fixture, both administrator secrets and the database password appear in no stderr line and no captured response or frame.

**Negative control (failed as intended, then restored):** with the `AuthorizedProject` wiring removed, the serve test fails with `phase 0: 180 requests, Projects named map[]`.

**Not validated / still open for #170:**
- command records for the API mutations (Work, Agents, Workflows, settings): the request record carries their outcome and Project, but there is no separate command record;
- Provider failure and cancellation records through the process: the runner diagnostics are tested with fakes, and the process has no Execution stage until #17;
- Execution and Step ids on HTTP records;
- macOS, Windows and CI.

## Commands and outcomes

Local Linux amd64, Go 1.27.0, Node 25.7.0. These are local results, not CI. PostgreSQL ran in a disposable Podman container (`docker.io/library/postgres:16-alpine`, 16.15) on `127.0.0.1:55492`.

| Command (from `services/platform` unless noted) | Outcome |
|---|---|
| `go test -count=1 -race -run TestHTTPRecordNamesTheAuthorizedProject ./internal/adapter/operational/` | PASS |
| `go test -count=1 -race -run TestProjectAccessReportsOnlyAuthorizedProjects ./internal/coordinator/` | PASS |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run TestServeAnswersTheSDKWithinTheContract ./cmd/amaru/` | PASS |
| Negative control above | FAIL as intended; restored |
| `AMARU_TEST_PG=… make platform-test-pg` (repository root) | PASS (exit 0) |
| `make check` (repository root) | PASS (exit 0) |
