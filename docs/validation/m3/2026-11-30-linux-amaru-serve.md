# Linux: `amaru serve` runs the compact Platform (2026-11-30)

Refs #18, #92, #170, #191. Implements [ADR-0073](../../architecture/adr/0073-serve-the-compact-platform-from-one-composition-root.md)
and closes the second known gap of the
[product composition record](2026-11-22-linux-product-handler-postgres.md).

## Change

- `platform.NewCompact` (`services/platform/internal/platform/compact.go`) is the one
  composition root. It wires Storage, Schema, Recovery and HTTP with private discovery in
  ADR-0068 stage order, with ADR-0068 default budgets (60 s startup, 30 s shutdown). The
  product handler uses the production `attach.Attacher` inspector. Tests may replace the
  inspector, the Recovery options, the state directory and the budgets.
  `TestPostgresProductHandlerServesDurableState` now builds its process through it.
- `amaru serve` (`services/platform/cmd/amaru/serve_linux.go`):
  - reads `AMARU_DATABASE_URL`;
  - writes JSON operational logs to stderr;
  - drains lifecycle diagnostics with a per-start Instance identity;
  - leaves SIGINT/SIGTERM to Lane;
  - exits 0 after a clean shutdown, 1 after a failure and 2 for a usage error;
  - writes only static messages to stderr.

  On other operating systems the command exits 1.
- Not production-ready, as ADR-0073 states: there is no bundled PostgreSQL child, no
  messaging/outbox, no background consumers and no Execution stage. Accepted Steps stay
  queued.

## Evidence

**Unit-tested (default `make check`, Linux):** `TestServeRefusesWithoutUsableDatabaseSetting`
covers a missing, blank, invalid and unreachable (`127.0.0.1:1`) connection string. Each case
exits 1 with a static message, and the output never contains the password or host.
`TestServeRejectsExtraArguments` checks that `serve extra` exits 2.

**Integration-tested on a real process (PostgreSQL 16.15, Linux, real loopback):**
`TestServeRunsTheCompactPlatform` runs `amaru serve` as a child process with only
`AMARU_DATABASE_URL`, `XDG_STATE_HOME`, `HOME` and `PATH` set. It drives the process only
through discovery and the public HTTP API:

- `/v1/health` returns 200 once discovery is live.
- `GET /v1/projects` answers 401 without credentials, 403 with a hostile Host, and `[]` with
  the native bearer.
- The `amaru open` launch path (`requestLaunchURL`, without the browser handoff) issues a code.
  Exchanging it yields one session cookie, and the session returns a CSRF token.
- A browser `POST /v1/projects` with a missing CSRF token, an invalid one, or a hostile Origin
  answers 403 each time, and the Project list stays `[]`.
- A browser attach of a real Git repository with a valid CSRF token answers 200 through the
  production inspector.
- SIGTERM: the process exits 0 within budget and the discovery publication is removed.
- Restart on the same database: the administrator secret rotates, the old secret answers
  401, and the attached Project is still listed. SIGINT then exits 0.
- Neither run's stderr contains the database password, an administrator secret, the CSRF
  token or the session cookie, or the failure message.

**Not validated:**
- a desktop browser via `xdg-open`;
- the TypeScript SDK and contract fixtures against the served process (closed on 2026-11-30 for the
  served routes: see the [served contract record](2026-11-30-linux-serve-sdk-contract.md));
- the Event stream over the served process;
- `decideApproval` over the served process;
- Steps running, since no Execution stage exists;
- the bundled PostgreSQL child and owner-death reaping;
- an expired startup deadline against a slow database;
- macOS and Windows.

## Commands and outcomes

Local Linux amd64. These are local results, not CI. PostgreSQL ran in a disposable Podman
container (`docker.io/library/postgres:16-alpine`, 16.15) bound to `127.0.0.1:55492` with a
generated password.

| Command (from `services/platform` unless noted) | Outcome |
|---|---|
| `go vet ./cmd/... ./internal/platform/`, with `GOOS=windows` and `GOOS=darwin GOARCH=arm64` for `./cmd/...`, and with `-tags pg` | clean |
| `go test -race -count=1 ./cmd/amaru/` | PASS |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run TestServe -v ./cmd/amaru/` | PASS (`TestServeRunsTheCompactPlatform` 0.72 s; `TestServeChild` skipped as the parent) |
| `AMARU_TEST_PG=… go test -race -count=5 -tags pg ./cmd/amaru/ ./internal/platform/` | PASS |
| `AMARU_TEST_PG=… make platform-test-pg` (repository root) | PASS (exit 0) |
| `make check` (repository root) | PASS (exit 0) |
| `git diff --check` | clean |
