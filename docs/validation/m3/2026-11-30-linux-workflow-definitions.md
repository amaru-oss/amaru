# Linux: Workflow definition revisions and `workflow.changed` (2026-11-30)

Refs #219, #18. ADR-0074 slice 3a for Workflows, without contract or HTTP changes. It follows the Agent slices ([definitions](2026-11-30-linux-agent-definitions.md), [API](2026-11-30-linux-agent-api.md)).

## Owner decisions (2026-11-30)

1. Workflow ids are lowercase slugs, as for Agents. `WorkflowId` and its fixtures change to the slug pattern in slice 3b. `createWorkflow` takes an optional id or derives one from the name.
2. `type` (`pipeline` or `task`) and `layout` (editor node positions) become part of the YAML file and the domain definition, and so part of its hash.
3. Workflows get `deleteWorkflow` with a required `expectedRevision`, and no PUT. The pending `PUT`/`DELETE` entries and ADR-0074 §3's mention of a Workflow `PUT` are superseded by this decision; no PUT will be added.
4. Runs keep pinning committed definitions. Working-tree runs (ADR-0043's "dirty edits flagged in Evidence") are decided separately.

## Change

- **Domain:**
  - `Workflow.Type` and `Workflow.Layout`, with validation: the type must be known, layout keys must be existing step ids, at most 50 nodes, finite coordinates.
  - `WorkflowVersion`, `HashWorkflow`, `WorkflowPatch` and `WorkflowHistory`, with the Agent rules. `CreatedAt` is recorded per life of the id.
- **`workflowdef`:**
  - Parses `type` (default `pipeline`) and `layout`.
  - New `Encode`, which writes a stable YAML form; `Parse(Encode(w))` keeps the hash.
- **Store:** `ports.WorkflowStore` and `ports.WorkflowFiles`, with fakes and the shared `porttest.WorkflowStore` suite. PostgreSQL `workflow_revisions` (migration `20261130140000`, append-only by trigger) writes one `workflow.changed` journal row with each revision.
- **Files:** `projectfiles.Workflows`, with the Agent adapter's safety rules. `WorkflowFile.Source` keeps the file bytes for the later source route.
- **Rescan:** `coordinator.WorkflowDefinitions`, with the Agent rescan rules.
- **Runner:** `platform.AgentRescan` became `DefinitionRescan`, which reconciles Agents and Workflows in each pass.
  - Config field: `DefinitionRescanInterval`.
  - Accessors: `Agents(ctx)` and `Workflows(ctx)`.
  - Diagnostics: `definitions`/`rescan_failed`, and `agent.definitions` or `workflow.definitions` with `invalid_definition`.

## Evidence

**Unit-tested (default `make check`):**
- **`TestWorkflowHistory`:**
  - stale, good, no-op and empty patches;
  - layout naming an unknown step;
  - delete, then update of the deleted Workflow;
  - recreate with a new `CreatedAt`;
  - restore, and tampered or gapped histories refused;
  - an unknown type refused.
- **`workflowdef`:**
  - the default type, and a round trip with `task` and a layout;
  - refusals: unknown type, layout naming an unknown step, a layout field other than x/y, and a `.nan` coordinate.
- **`projectfiles.Workflows`:**
  - write, read and remove, leaving no temporary files;
  - broken, mismatched-id and symlinked entries reported as invalid;
  - non-slug names ignored;
  - a write over a symbolic link refused.
- **`porttest.WorkflowStore` against the fake.**
- **`TestWorkflowRescanRecordsFileChanges`:**
  - create, unchanged, edit;
  - an invalid file, reported once, keeping the last revision;
  - delete and recreate;
  - exactly four Events with `{"ids":["release"]}`;
  - a read failure records nothing.

**Integration-tested (PostgreSQL 16.15, Linux):**
- **`TestWorkflowStoreConformance`:** includes 8 concurrent editors, exactly one of which commits.
- **`TestPostgresDefinitionRescanFollowsWorkflowFiles`:** the production composition with real files:
  - create, with the type defaulted to `pipeline` and the layout `10.5`/`-3` preserved through jsonb;
  - edit;
  - an invalid edit, which sends a `workflow.definitions`/`invalid_definition` diagnostic and keeps revision 2;
  - delete;
  - exactly one `workflow.changed` Event per revision.
- **`TestPostgresAgentRescanFollowsFiles`:** still passes under the renamed runner.

**Negative control:** with the Workflow rescan removed from the runner's pass, `TestPostgresDefinitionRescanFollowsWorkflowFiles` fails waiting for revision 1. Restored.

**Not validated:**
- the Workflow API and contract changes (slice 3b);
- working-tree runs;
- `triggers[]`, which is not parsed;
- existing `WF-NNN` files, which are now ignored as non-slug names; no such files are known;
- public Event delivery;
- macOS and Windows; CI.

## Commands and outcomes

Local Linux amd64, Go 1.27.0. These are local results, not CI. PostgreSQL ran in a disposable Podman container (`docker.io/library/postgres:16-alpine`, 16.15) on `127.0.0.1:55492`.

| Command (from `services/platform` unless noted) | Outcome |
|---|---|
| `go test -count=1 ./internal/domain/ ./internal/workflowdef/ ./internal/adapter/projectfiles/` | PASS |
| `go test -race -count=1 -run 'TestWorkflowRescan\|TestAgent' ./internal/coordinator/`; `-run TestFakeWorkflowStore ./internal/ports/fakes/` | PASS |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run 'TestWorkflowStore\|TestAgentStore' ./internal/store/postgres/` | PASS |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run 'TestPostgresDefinitionRescan\|TestPostgresAgentRescan\|TestPostgresProductHandler' ./internal/platform/` | PASS |
| Negative control above | FAIL as intended; restored |
| `go test -race -count=3` on domain, workflowdef, coordinator, projectfiles and ports | PASS |
| `AMARU_TEST_PG=… go test -race -count=2 -tags pg` on the store journal and revision tests, `./internal/platform/` and `./cmd/amaru/` | PASS |
| `AMARU_TEST_PG=… make platform-test-pg` (repository root) | PASS (exit 0) |
| `make check` (repository root) | PASS (exit 0) |
| `make docs-check`; `git diff --check` | PASS; clean |
