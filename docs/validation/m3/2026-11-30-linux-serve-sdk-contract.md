# Linux: the SDK and contract schemas against `amaru serve` (2026-11-30)

Refs #18, #92, #191. Closes, for the served routes, the "TypeScript SDK and contract fixtures
against the served process" gap of the [serve record](2026-11-30-linux-amaru-serve.md). Part of
#18's acceptance: contract tests against the running server.

## Change

Test-only. No Platform, contract, schema or dependency change.

- `packages/sdk/test/serve.fixture.ts` drives a running Platform through the generated TypeScript
  SDK (native bearer client). It appends every response to a capture file, one JSON line
  `{method, path, status, body}` per response, with `path` as the OpenAPI template.
  - Phase `write`: the Project list starts empty. A relative root is refused with
    `invalid_request`. Two real Git repositories attach as two distinct Projects. One Project's
    `importClaudeSkills` setting changes to true.
  - Phase `read` runs after a restart with the new administrator secret.
  - Both phases check:
    - health;
    - the 401 error shape without credentials;
    - the list holds the two Projects;
    - detail equals the attach result;
    - settings `true`/`false`;
    - an unknown Project answers `not_found`;
    - per Project, the Approval and Execution lists are empty;
    - per Project, an unknown Execution answers `not_found` on detail, Event page and cancel.
- `packages/contracts/served_test.go` (`TestServedResponsesMatchTheContract`) reads the capture
  file named by `AMARU_CONTRACT_CAPTURES` and resolves each line to its schema:
  - the OpenAPI path and method;
  - the exact status, or else `default`, which follows `#/components/responses/Error`;
  - the `../schemas/<Name>.json` reference.

  It validates the body with the same Draft 2020-12 compiler and format assertion as the fixture
  corpus. An undocumented path, method or status fails the test. Without the variable the test
  skips, so `make check` is unchanged.
- `services/platform/cmd/amaru/serve_pg_linux_test.go` (`TestServeAnswersTheSDKWithinTheContract`):
  1. starts `amaru serve` as a child process;
  2. runs the `write` phase, then SIGTERM;
  3. restarts, runs the `read` phase, then SIGINT;
  4. requires a rotated administrator secret;
  5. runs the contracts check over the captures;
  6. requires that neither the captures nor stderr contain the database password or either
     administrator secret.

## Evidence

**Integration-tested on a real process (PostgreSQL 16.15, Linux, real loopback):** the test
above passes. Both phases complete with every status and value assertion, and every captured body
matches its OpenAPI schema. The captures cover these operations:
- `getHealth`
- `listProjects` (200, 401)
- `attachProject` (200, 400)
- `getProject` (200, 404)
- `getSettings`, `updateSettings`
- `listApprovals`
- `listExecutions`
- `getExecution` (404)
- `listExecutionEvents` (404)
- `cancelExecution` (404)

**Negative control (local):** `TestServedResponsesMatchTheContract` was run over a hand-written
capture file with four wrong lines, and it reported all four:
- a settings body with a string instead of a boolean;
- a 401 body with an unknown error code;
- a path that is not in OpenAPI;
- a health body that is missing required fields.

**Not validated:**
- populated Approval, Execution or Event responses through the served process: no Execution
  stage runs Steps yet, and `createExecution` is pending;
- browser-session SDK clients against the served process;
- the WebSocket event stream, which is not served;
- `decideApproval`, `getApproval`, the launch-code and session operations through this capture
  check; the serve record covers their status codes but not their schemas;
- macOS and Windows; CI.

## Commands and outcomes

Local Linux amd64. These are local results, not CI. PostgreSQL ran in a disposable Podman
container (`docker.io/library/postgres:16-alpine`, 16.15) bound to `127.0.0.1:55492` with a
generated password.

| Command (from `services/platform` unless noted) | Outcome |
|---|---|
| `pnpm run typecheck` (`packages/sdk`) | clean |
| `go vet -tags pg ./cmd/amaru/`; `go vet ./` (`packages/contracts`) | clean |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run TestServeAnswersTheSDKWithinTheContract -v ./cmd/amaru/` | PASS (3.05 s) |
| `AMARU_CONTRACT_CAPTURES=<bad file> go test -run TestServedResponsesMatchTheContract ./` (`packages/contracts`) | FAIL as intended, 4 of 4 lines reported |
| `AMARU_TEST_PG=… go test -race -count=3 -tags pg ./cmd/amaru/` | PASS |
| `AMARU_TEST_PG=… make platform-test-pg` (repository root) | PASS (exit 0) |
| `make check` (repository root) | PASS (exit 0) |
| `git diff --check` | clean |
