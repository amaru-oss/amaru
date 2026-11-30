# Linux: the Workflow API and contract (2026-11-30)

Refs #219, #18. ADR-0074 slice 3b, after the [Workflow definitions record](2026-11-30-linux-workflow-definitions.md).

## Owner decisions (2026-11-30)

- **Step shape:** the Workflow step contract follows the implemented domain and `workflowdef`.
  - Step ids are required, author-chosen slugs.
  - `reviews` names a step id.
  - `timeoutSeconds` is added.
  - The `tool` display label is removed.
  - `trigger` stays in the shared `StepType` because StepExecution uses it, but a Workflow step refuses it.
- **Empty drafts:** a `draft` Workflow may have no steps, so an editor can create it first. An `active` or `archived` Workflow needs at least one step. Only an active Workflow can run.

These add to the decisions in the definitions record: slug Workflow ids, `type` and `layout` in the file, delete without PUT, and runs on committed definitions.

## Change

- **Contracts:**
  - `WorkflowId` uses the slug pattern.
  - `WorkflowStep` changes as decided above.
  - `Workflow` requires `revision` and `hash`.
  - `CreateWorkflow` takes an optional `id`.
  - `UpdateWorkflow` requires `expectedRevision`.
  - OpenAPI adds `deleteWorkflow` (required `expectedRevision` query) and updates the create, update and source descriptions.
  - `CatalogChanged` adds `workflow.changed`.
  - `Workflow.steps` items are now a plain `$ref`. The redundant `allOf` that made the generated TypeScript step type unusable (`& Record<string, never>`) is gone.
- **Fixtures:**
  - `WF-NNN` ids became slugs across the corpus.
  - The `tool` labels were removed.
  - The `trigger` step in a Workflow fixture became a `system` step.
  - Valid Workflow fixtures gained `revision` and `hash`; valid UpdateWorkflow fixtures gained `expectedRevision`.
  - The `Execution` invalid workflow-id fixture now uses `WF-001`.
  - New fixtures: `valid-workflow-changed`, `WorkflowStep/invalid-trigger`, `WorkflowStep/invalid-tool-label`, `UpdateWorkflow/invalid-no-expected-revision` and `Workflow/invalid-legacy-id`.
  - The SDK types were regenerated.
- **Domain:** empty drafts are accepted; `Pin` still refuses every non-active Workflow.
- **Coordinator:**
  - `WorkflowDefinitions` gains list, get, source, create, update and delete, with the Agent API rules.
  - `ProjectAccess` gains the Workflow wrappers. The Agent and Workflow wrappers now share `definitionCall`.
- **HTTP:**
  - `httpapi.WorkflowsHandler` serves the six operations. The source answers `application/yaml` with `no-store` and `nosniff`.
  - `decodeStrictBody` is shared with Agents, with a 1 MiB limit for Workflows.
  - `ProductHandler` requires `Workflows`, and `NewCompact` passes the rescan owner's instance.
  - The stale pending entries for Workflow `PUT`, `DELETE` and the five served operations were removed. `runWorkflow` stays pending.
- **SDK fixture:** `serve.fixture.ts` now covers Workflows.
- **Unavailable clone:** for Agents and Workflows, a clone whose definitions cannot be listed answers `conflict`, as Project reads do. It was `internal` before. The first full validation run found this: `TestPostgresProductHandlerServesDurableState` uses clone roots that do not exist on disk and expected `/workflows` to be unserved. That test now checks 404 on `/teams` and 409 on `/agents` and `/workflows`. `TestWorkflowsHandlerUnavailableClone` covers the same case with the fake.

## Evidence

**Unit-tested (default `make check`):**
- **Contracts:** Go fixtures and Go/TypeScript parity (`make contracts-ts`).
- **Domain and `workflowdef`:** `TestWorkflowEmptyDraft`; an empty draft is parsed and round-tripped; an active Workflow with no steps is refused.
- **`TestWorkflowAPI`:**
  - an empty active Workflow refused; a draft created with a derived id and default type;
  - duplicate; stale and good updates (CreatedAt kept);
  - an invalid file on disk blocks updates and is never overwritten, while its source stays readable and the last valid revision is served;
  - stale delete, then delete; deleted get, deleted source and update of a deleted Workflow;
  - recreate at revision 4; exactly four Events.
- **HTTP:**
  - lifecycle: the wire shape, conflicts, the YAML source headers, 204 on delete, isolation and three Events;
  - eight malformed creates (unknown field, `tool`, `trigger`, `WF-001`, `null`, trailing data, an unknown layout step, an unknown type), four malformed patches and three malformed deletes, with no files changed;
  - a browser create without CSRF answers 403 and writes nothing.
- **Product inventory:** all served routes accounted for.

**Integration-tested on a real process (PostgreSQL 16.15, Linux, real loopback):** `TestServeAnswersTheSDKWithinTheContract`.
- `write` phase:
  - an empty draft is created;
  - client B fills it and activates it at revision 1;
  - client A's stale edit gets 409, and after a refetch A's rename keeps B's steps (revision 3);
  - the YAML source shows the rename;
  - a file added on disk appears;
  - an invalid on-disk edit keeps revision 3, stays readable through `/source`, and an API edit over it gets 409.
- `read` phase, after a restart: the Workflow list is identical; client B deletes `hotfix` (204), and it then answers 404.
- Every captured JSON response validates against OpenAPI.

**Negative control:** with the wire `description` marked `omitempty`, the served contract check fails on the Workflow responses. Restored.

**Not validated:**
- `runWorkflow` over HTTP;
- working-tree runs;
- `triggers[]`;
- public Event delivery;
- macOS and Windows; CI.

## Commands and outcomes

Local Linux amd64, Go 1.27.0. These are local results, not CI. PostgreSQL ran in a disposable Podman container (`docker.io/library/postgres:16-alpine`, 16.15) on `127.0.0.1:55492`.

| Command (from `services/platform` unless noted) | Outcome |
|---|---|
| `go test -count=1 ./` (`packages/contracts`); `make contracts-ts` (repository root) | PASS |
| `pnpm run generate`, `check:generated`, `typecheck` (`packages/sdk`) | up to date; clean |
| `go test -count=1 ./internal/domain/ ./internal/workflowdef/ ./internal/coordinator/ ./internal/adapter/httpapi/ ./internal/ports/... ./internal/arch/` | PASS |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run TestServe -v ./cmd/amaru/` | PASS |
| Negative control above | FAIL as intended; restored |
| `go test -race -count=3` on domain, workflowdef, coordinator, adapters and ports | PASS |
| `AMARU_TEST_PG=… go test -race -count=2 -timeout 20m -tags pg ./internal/platform/ ./cmd/amaru/` | PASS (after the unavailable-clone fix; the first run failed in the product test, as described above) |
| `AMARU_TEST_PG=… make platform-test-pg` (repository root) | PASS (exit 0) |
| `make check` (repository root) | PASS (exit 0) |
| `make docs-check`; `git diff --check` | PASS; clean |
