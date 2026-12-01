# Linux: the Work API (2026-12-01)

Refs #219, #191, #18. Second half of ADR-0074 slice 4: accepted [ADR-0070](../../architecture/adr/0070-project-scoped-work-command-contract.md) commands with the mappings of accepted [ADR-0076](../../architecture/adr/0076-map-work-workflow-links-delivery-loop-and-dependency-regression.md), over the store of the [Work store record](2026-12-01-linux-work-store.md).

## Change

- **Contract** (pre-v1.0, changed directly):
  - `CreateWorkPackage` and `CreateWorkItem` require `idempotencyKey`.
  - `UpdateWorkPackage` and `UpdateWorkItem` require `idempotencyKey`, `expectedVersion` and at least one field.
  - `UpdateWorkItem` gains `reopenReason`.
  - `WorkPackage` and `WorkItem` gain a required `version`.
  - `deliveryLoop` and `DeliveryLoopPolicy.json` are removed (ADR-0076 §1).
  - `workflowId` and `external` describe ADR-0076 §2–3.
  - `WorkChanged` data is now `{id, packageId (Items only), change, version, status, previousStatus?, reopenReason?, regressedDependents?, actor {kind: human, label?}}` (ADR-0074 §2, ADR-0076 §4). `reopenReason` and `regressedDependents` appear only on `done → in_progress`, never on a package, and `executionId` is forbidden.
  - Fixtures, the manifest, the OpenAPI operation text and the SDK types are updated.
- **Application:**
  - `coordinator.WorkService` runs the four commands and the reads.
  - `ProjectAccess` gains `WorkPackages`, `WorkPackage`, `WorkItems`, `WorkItem`, `CreateWorkPackage`, `UpdateWorkPackage`, `CreateWorkItem` and `UpdateWorkItem`. Each authorizes before and after, as the definition calls do.
  - Each command follows this order:
    1. Authorize the Project.
    2. Validate and normalize the request, and compute its fingerprint (actor, Project, target, expected version, every field).
    3. Check that the target is in the Project.
    4. Replay a recorded outcome, or return a key-reuse conflict.
    5. Check `workflowId` against the live Workflow (rescan-then-read).
    6. Check the version, transition and graph on the locked state, then commit the record, the outcome and one Event.
  - Dependencies change before a status. A reopen needs a trimmed reason and lists the in-progress dependents without changing them.
- **HTTP:** `httpapi.WorkHandler` serves the eight Work routes. `ProductHandler` requires `Work`, and `amaru serve` composes it with the PostgreSQL `WorkStore` and the rescanned Workflow definitions. The route inventory no longer lists Work as pending.

## Evidence

**Unit and integration with fakes:**
- `TestWorkCommandsCreateKeysAndReplay`:
  - **Replay:** a package create replays. The same key with another title is `ErrKeyReused`, and so is the same key with the same body in Project B.
  - **Owner normalization:** an explicit `{kind: human}` owner replays the omitted-owner create; a labelled owner is `ErrKeyReused`.
  - **Keys:** `P1-1`, `P2-1`, `P1-2` across two Projects; a retry of the first create returns `P1-1`.
  - **Project isolation:** a foreign Package, a foreign Item read, a foreign list filter, and Project B's key and body sent through A are `ErrNotFound`.
  - **Events:** one per commit, with `actor`, `change` and `correlationId`.
- `TestWorkCommandsWorkflowLinks`:
  - a live Workflow links;
  - unknown, foreign and malformed ids are `ErrInvalid`;
  - relinking and clearing work;
  - after the Workflow is deleted, the Item keeps the id, and setting the deleted id again is `ErrInvalid`.
- `TestWorkCommandsVersionsStatusAndReopen`:
  - **Refused with no Event:** metadata only, a stale version, starting with an unmet dependency, a cycle, a missing dependency, a blocked reason while not blocked, a reopen reason without a reopen, a blank reopen reason, `todo → done`, an unknown Item, and a reopen without a reason.
  - **Same value:** a same-value update still increments the version.
  - **Reopen:** returns version 5. Its Event carries `previousStatus: done`, the trimmed `reopenReason` and `regressedDependents: [y]`, and y is unchanged.
  - **Replay after later edits:** the reopen replays its version-5 outcome after a later edit; the same key with another expected version is `ErrKeyReused`.
  - **Package status:** moves along its edges; a move back to `planned` is `ErrInvalidTransition`, and the Event has `previousStatus`.
- `TestWorkCommandsAuthorityAndRaces`:
  - revoked authority refuses a write and a read, with nothing written;
  - an unknown Project is `ErrNotFound`;
  - 8 concurrent edits of one version (4 sharing one key) produce exactly one committed Event.
- `TestWorkHandlerLifecycle` and `TestWorkHandlerRefusals` (HTTP):
  - the lifecycle over all eight routes, with replay answering the same status and body;
  - 21 refusals with the contract code and no Work Event (including `deliveryLoop`, `null`, query parameters and foreign Projects);
  - a browser write without CSRF is 403 and writes nothing; with CSRF it is 201.
- `TestProductHandlerInventoryMatchesOpenAPI` and `TestProductHandlerRequiresEveryDependency` include the Work routes and the `Work` dependency.
- Contract fixtures: Go and TypeScript suites. The new invalid fixtures are a missing key, a missing expected version, a metadata-only update, `deliveryLoop`, a package with a reopen reason, a missing version, `regressedDependents` without a reopen, and `executionId` on a Work Event.

**Integration on a real process (PostgreSQL 16.15, Linux, real loopback, Node 25.7.0):** `TestServeAnswersTheSDKWithinTheContract`.
- **Write phase, two SDK clients:**
  - A package create replays from the other client with the same body.
  - Items get `P1-1` (linked to `release-check`) and `P1-2` (depending on it). An unknown `workflowId` is 400, and Project B reading A's Item is 404.
  - The other client's rename wins and this client's stale edit is 409. Starting the dependent early is 409.
  - x starts and finishes, y starts, then x reopens with a reason. y keeps version 2.
  - Both event-stream followers see the same frames in order, ending with the reopen whose `regressedDependents` is `[y]`.
- **Read phase, after a restart:**
  - Packages and Items are unchanged.
  - The first create's retry returns `P1-1` at version 1.
  - A new Item gets `P1-3`.
  - Replay from cursor 0 and a resume from the saved cursor both see the new Work Event.
- Every response and frame is validated against the contract. The Go test checks that `work.package.changed`, `work.item.changed` and `regressedDependents` frames were captured.

**Negative controls (each failed as intended, then restored):**
- `regressedDependents` never filled: the coordinator reopen test fails.
- The Project left out of the create-package fingerprint: Project B's create with A's key and body returns A's recorded outcome instead of a conflict. This is the cross-Project disclosure ADR-0070 §4 forbids, and the test fails.
- The `workflowId` check skipped: the unknown, foreign and deleted Workflow cases fail.
- `WorkChanged.json` without the `executionId` and package rules: the two matching invalid fixtures become valid and the fixture test fails.
- Work Events emitted with actor kind `person`: the served contract check rejects 27 recorded stream frames.

**Found and fixed while validating:** the first full `make platform-test-pg` failed `TestWorkHandlerLifecycle`, which assumed a list in creation order. Lists are ordered by id, and two random ULIDs made in one millisecond may sort either way; the HTTP test and the SDK fixture now check by id and by key. The TypeScript fixture suite reports a different error id than Go for the `executionId` fixture's union failure, so its manifest error is `enum@/type`, which both report, as for the existing hook fixture.

**Not validated:**
- a browser against `amaru serve`;
- crash injection between the record, outcome and Event writes; restart replay is shown only after a clean stop;
- principal-linked owners (Q68), Work delete, the delivery-loop ledger route, `external`;
- the cost of reading a Project's whole Work on every command with many Items;
- Node 22, macOS, Windows and CI.

## Commands and outcomes

Local Linux amd64, Go 1.27.0, Node 25.7.0. These are local results, not CI. PostgreSQL ran in a disposable Podman container (`docker.io/library/postgres:16-alpine`, 16.15) on `127.0.0.1:55492`.

| Command (from `services/platform` unless noted) | Outcome |
|---|---|
| `go test -count=1 -race -run TestWorkCommands ./internal/coordinator/` | PASS (4 tests) |
| `go test -count=1 -race ./internal/adapter/httpapi/` | PASS |
| `go test -count=1 ./` (`packages/contracts`) | PASS |
| `pnpm run generate`, `typecheck` (`packages/sdk`) | regenerated; clean |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run TestServe -v ./cmd/amaru/` | PASS |
| Negative controls above | FAIL as intended; restored |
| `go test -race -count=3` on coordinator, httpapi, ports and domain | PASS |
| `go test -count=50 -run TestWorkHandlerLifecycle ./internal/adapter/httpapi/` | PASS |
| `AMARU_TEST_PG=… go test -race -count=2 -timeout 20m -tags pg ./internal/platform/ ./cmd/amaru/` | PASS |
| `AMARU_TEST_PG=… make platform-test-pg` (repository root) | PASS (exit 0) |
| `make check` (repository root) | PASS (exit 0) |
