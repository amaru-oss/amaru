# Linux: Agent definition files, revisions and `agent.changed` (2026-11-30)

Refs #219, #18. ADR-0074 slice 2a (§2–§4 for Agents, without HTTP). Owner decision on 2026-11-30: Agent files are YAML at `.amaru/agents/<id>.yaml`, with `schemaVersion: 1` and the Agent API field names.

## Change

- **`internal/agentdef`:** strict YAML `Parse` and `Encode`.
  - Refused: unknown fields, a second document, anchors and aliases, more than 128 KiB, and any other `schemaVersion`.
  - `status` defaults to `active`.
  - No revision, hash or timestamps in the file.
- **`ports.AgentStore`, the fake and PostgreSQL** (`agent_revisions`, migration `20261130130000`, append-only by trigger):
  - Revisions are gap-free.
  - A stale or skipped revision is `ErrConflict`, and nothing is written.
  - Each revision commits with one `agent.changed` journal row in the same transaction.
  - Conformance: shared `porttest.AgentStore`.
  - The fake writes to the fake journal; `ReadEvents` excludes change rows from Execution-filtered reads.
- **`domain.RestoreAgentHistory`** refuses a gap, a changed id, a hash mismatch or an invalid definition.
- **`ports.AgentFiles` and `adapter/projectfiles.Agents`:** reads and writes through `os.Root` at the clone root.
  - Symbolic links and misplaced directories are refused, never followed.
  - A present but unreadable or invalid entry is reported on the entry, never as a deletion.
  - Writes are atomic: temporary file, fsync, rename, directory fsync.
- **`coordinator.AgentDefinitions`:** a per-Project serialized rescan.
  - A new file records revision 1; an edit records the next revision.
  - Same content records nothing.
  - A removed file records a tombstone; a returning file records a recreation.
  - An invalid file records nothing, keeps the last valid revision, and is reported once per distinct content (Project and id only).
  - A read failure records nothing.
  - A lost revision race is not an error.
  - `RescanAll` isolates Projects.
- **`platform.AgentRescan`:** Background-stage Lane owner between Recovery and HTTP, default interval 2 s.
  - Diagnostics `agent.definitions` with `invalid_definition`, or `rescan_failed` once until a pass succeeds.
  - No Project, path or content in diagnostics.
- **Docs:** `AMARU_DIRECTORY.md` §3.3 (implemented Agent fields), the `services/platform` and `internal/platform` READMEs, and `event-stream.md`.

## Evidence

**Unit-tested (default `make check`):**
- `agentdef`: round trip by content hash; status default; 11 refusals, each against a valid baseline.
- `RestoreAgentHistory`.
- `projectfiles`: write, read and remove; invalid entries reported (broken, wrong id, oversize, symlink, directory); other names ignored; a write over a symlink refused with the target unchanged; a linked `.amaru` and a file at `.amaru/agents` refused; a missing root is an error.
- `fakes.AgentStore` against `porttest.AgentStore`.
- `AgentDefinitions`:
  - create, edit, unchanged, delete, tombstone once, recreate (new CreatedAt), one Event per revision;
  - invalid content: last valid revision kept, reported once per content, reported again after a fix and re-break;
  - a read failure keeps the Agent;
  - Project isolation and the no-clone case;
  - 8 concurrent rescans record once;
  - a lost race is tolerated.

**Integration-tested (PostgreSQL 16.15, Linux):**
- **`TestAgentStoreConformance`:**
  - gap-free history with one journal row per revision;
  - stale, skipped and invalid appends write nothing;
  - Project isolation;
  - 8 concurrent editors of one revision: exactly one commits.
- **`TestAgentRevisionsAreAppendOnly`:** UPDATE and DELETE are refused.
- **`TestPostgresAgentRescanFollowsFiles`:** the production `NewCompact` composition with a 25 ms interval, while files are edited on disk:
  - create records revision 1;
  - an edit records revision 2;
  - an invalid edit (`workspaceWrite`) sends an `invalid_definition` diagnostic and keeps revision 2;
  - deletion records a tombstone (revision 3);
  - a restart records nothing for unchanged files;
  - the journal holds exactly one `agent.changed` Event per revision.

**Negative controls:**
- With the rescan pass replaced by a no-op, `TestPostgresAgentRescanFollowsFiles` fails waiting for revision 1. Restored.
- With the runner removed from the stage list, the test fails at readiness. This is a weaker control. Restored.

**Not validated:**
- Agent HTTP routes and API edits (create, update, delete), with the expected-revision and on-disk hash checks and the crash-after-rename recovery (next slice).
- Two clients over the public API, and the public Event envelope and delivery.
- Unknown-field tolerance. The parser refuses unknown fields; AMARU_DIRECTORY §4's "warn and ignore" for non-strict loads is not implemented, as in `workflowdef`.
- The OpenAPI `.Amaru/agents/<id>.json` text, which still needs its correction to `.amaru/agents/<id>.yaml` in the contract slice.
- macOS and Windows filesystems; CI.

## Commands and outcomes

Local Linux amd64, Go 1.27.0. These are local results, not CI. PostgreSQL ran in a disposable Podman container (`docker.io/library/postgres:16-alpine`, 16.15) on `127.0.0.1:55492`.

| Command (from `services/platform` unless noted) | Outcome |
|---|---|
| `go test -count=1 ./internal/agentdef/ ./internal/adapter/projectfiles/` and the `TestAgentRescan*` coordinator tests | PASS |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run 'TestAgent\|TestProjectChanges\|TestEventStream' ./internal/store/postgres/` | PASS |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run 'TestPostgresAgentRescanFollowsFiles\|TestPostgresProductHandler' ./internal/platform/` | PASS |
| Negative controls above | FAIL as intended; restored |
| `go test -race -count=3 ./internal/agentdef/ ./internal/adapter/projectfiles/ ./internal/coordinator/ ./internal/ports/... ./internal/domain/` | PASS |
| `AMARU_TEST_PG=… go test -race -count=3 -timeout 20m -tags pg -run 'TestAgent\|TestProjectChanges\|TestEventStream\|TestPostgresAgentRescan\|TestPostgresProductHandler' ./internal/store/postgres/ ./internal/platform/` | PASS |
| `AMARU_TEST_PG=… make platform-test-pg` (repository root) | PASS (exit 0) |
| `make check` (repository root) | PASS (exit 0) |
| `git diff --check` | clean |
