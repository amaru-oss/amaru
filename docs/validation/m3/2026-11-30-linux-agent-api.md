# Linux: the Agent API over files, revisions and `agent.changed` (2026-11-30)

Refs #219, #18. ADR-0074 slice 2b, the second half of the Agent slice, after the [definitions record](2026-11-30-linux-agent-definitions.md).

## Change

- **`coordinator.AgentDefinitions`:** `ListAgents`, `GetAgent`, `CreateAgent`, `UpdateAgent` and `DeleteAgent`.
  - Each runs under the Project's Agent lock, after a rescan of the active clone.
  - A write renames the file, then records the revision and its `agent.changed` Event.
  - Conflicts, with no file write and no Event:
    - a stale expected revision;
    - an edit of a deleted Agent;
    - a file that no longer holds the recorded head (an unrecorded or invalid edit on disk);
    - a duplicate id or an unrecorded present file;
    - a delete of an Agent that a valid Workflow still names.
  - A no-op patch returns the head without an Event.
- **`ProjectAccess`:** Agent wrappers authorize the Project before the call and again after it.
- **`ports.AgentFiles.AgentReferences`:** returns the valid `.amaru/workflows` definitions whose steps name an Agent. Invalid files and symbolic links are not counted.
- **`httpapi.AgentsHandler`:** serves the five contract operations behind the compact guard. Bodies are strict JSON of at most 128 KiB, with no unknown fields, no `null` and nothing after the object. Errors are `invalid_request`, `not_found` or `conflict`. Create answers 201 and delete answers 204.
- **Composition:** `ProductHandler` requires `Agents`. `NewCompact` passes the rescan owner's `AgentDefinitions`, so API writes and rescans share one lock.
- **Contracts:** OpenAPI and `Agent.json` now say `.amaru/agents/<id>.yaml`, and the Workflow paths now say `.amaru/workflows/`. The SDK types were regenerated. The stale `PUT /agents/{id}` entry was removed from the pending route list; OpenAPI has no such operation. The Teams text `.Amaru/teams/<id>.json` is unchanged, because Teams live in PostgreSQL (ADR-0043); it is Team work.
- **SDK fixture:** `packages/sdk/test/serve.fixture.ts` now covers Agents.

## Evidence

**Unit-tested (default `make check`):**
- **Coordinator:**
  - create with an id derived from the name; duplicate;
  - stale, good, no-op and empty patches;
  - a referenced delete, a stale delete, then delete;
  - get and update of a deleted Agent; recreate at revision 4;
  - exactly four Events.
- **F-7:**
  - a stale full-field edit is a conflict;
  - after a refetch, an edit keeps the other client's `worktreeWrite` and `worktreeCommands`.
- **Disk edits:**
  - a valid edit on disk is recorded first and makes the API edit stale;
  - an invalid file blocks update and delete and is never overwritten;
  - create over an unrecorded file is a conflict.
- **HTTP:**
  - **lifecycle:** status codes, `revision`/`hash`/`createdAt` in the body, isolation across two Projects and an unknown Project;
  - **refusals:** 9 malformed create bodies, the wrong media type, 6 malformed patches and 3 malformed delete queries, with no file and no Event;
  - **browser guard:** a missing CSRF token, a wrong one or a foreign Origin answers 403 and writes nothing; a valid browser session creates.
- **`AgentReferences`:** counts only valid Workflows; invalid files and symbolic links are ignored.
- **Product inventory:** the Agent routes are served; the remaining contract operations are still accounted for.

**Integration-tested on a real process (PostgreSQL 16.15, Linux, real loopback):** `TestServeAnswersTheSDKWithinTheContract` runs `amaru serve` and drives it with two SDK clients and real files in Project A's working tree.
- `write` phase:
  - list empty; create 201; duplicate 409;
  - client B enables worktree writes at revision 1;
  - client A's stale revision-1 edit gets 409;
  - after a refetch, A's edit records revision 3 and keeps B's field;
  - a file added on disk appears on the next read at revision 1;
  - an invalid on-disk edit keeps revision 3, and an API edit over it gets 409.
- `read` phase, after a restart:
  - the Agent list is byte-identical;
  - client B deletes the disk Agent (204);
  - it then answers 404 and leaves the list.
- Every captured response, including every Agent body, validates against its OpenAPI schema.

**Negative control:** with the wire field `hash` renamed to `contentHash`, the served contract check fails on the Agent responses (`does not match …/Agent.json`). Restored.

**Not validated:**
- the public Event envelope for `agent.changed` and its delivery; the WebSocket is not served;
- Organization Agents; Skill, Playbook and MCP fields;
- recovery from a crash between the file rename and the revision commit, which is designed but not injected in a test;
- two Platform processes on one clone;
- macOS and Windows; CI.

## Commands and outcomes

Local Linux amd64, Go 1.27.0. These are local results, not CI. PostgreSQL ran in a disposable Podman container (`docker.io/library/postgres:16-alpine`, 16.15) on `127.0.0.1:55492`.

| Command (from `services/platform` unless noted) | Outcome |
|---|---|
| `go test -race -count=1 -run 'TestAgentAPI\|TestAgentRescan' ./internal/coordinator/` | PASS |
| `go test -count=1 -run 'TestAgents\|TestProductHandler' ./internal/adapter/httpapi/` | PASS |
| `go test -count=1 ./internal/adapter/projectfiles/` | PASS |
| `pnpm run generate`, `pnpm run check:generated`, `pnpm run typecheck` (`packages/sdk`) | up to date; clean |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run TestServe -v ./cmd/amaru/` | PASS |
| Negative control above | FAIL as intended; restored |
| `go test -race -count=3 ./internal/coordinator/ ./internal/adapter/... ./internal/ports/...` | PASS |
| `AMARU_TEST_PG=… go test -race -count=2 -timeout 20m -tags pg ./cmd/amaru/ ./internal/platform/` | PASS |
| `AMARU_TEST_PG=… make platform-test-pg` (repository root) | PASS (exit 0) |
| `make check` (repository root) | PASS (exit 0) |
| `make docs-check`; `git diff --check` | PASS; clean |
