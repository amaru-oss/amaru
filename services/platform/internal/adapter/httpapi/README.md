# Project HTTP adapters (settings, Agents, Workflows, Work, Approvals, Executions, Execution Events, event stream)

Owned by WP-M3-06 (#18), Project isolation #191. `SettingsHandler` serves the existing Project settings GET/PATCH resource through compact authentication and the authorized application boundary. [ADR-0059](../../../../../docs/architecture/adr/0059-adapt-the-prototype-http-handlers-to-the-platform-public-api.md) permits fresh handlers where Amaru contracts differ; this code is written fresh, with no predecessor material copied. ADR-0062 and ADR-0064 define access and preference semantics.

Trusted composition supplies one Auth instance, ProjectAccess using its Principal callback, and the same Instance's SettingsStore. The returned handler includes authentication; do not wrap it in another Auth instance. Production startup and other resources are not implemented here. Settings PATCH never reads or writes Project files, starts a Worker, grants trust or performs Skill discovery.

From the repository root, `make platform-test` runs these tests and `make check` runs the full checks. For focused race verification, from `services/platform`, run `go test -race -count=10 ./internal/adapter/httpapi`. Tests use fake stores, real compact authentication and a temporary loopback listener; no paid APIs or real agents. The generated SDK also exercises these handlers in the test-only auth fixture via `make sdk-ts`; actual browser SDK and full product acceptance remain separate.

See the [operation inventory and limits](../../../../../docs/engineering/project-access.md#guarded-settings-http-adapter).

`ApprovalsHandler` serves the Approval list, read and decision operations on the same terms: one Auth instance, the authorized `ProjectAccess` boundary and no production startup. See the [Approval adapter notes](../../../../../docs/engineering/project-access.md#guarded-approval-http-adapter).

`ExecutionsHandler` serves the Execution list, read and cancel operations on the same terms. See the [Execution adapter notes](../../../../../docs/engineering/project-access.md#guarded-execution-http-adapter). `ExecutionEventsHandler` serves one Execution's persisted Events (`listExecutionEvents`) on the same terms, with a trusted Event stream and replay window. See the [Event replay notes](../../../../../docs/engineering/project-access.md#execution-event-replay-over-http).

`AgentsHandler` serves the Agent catalog (list, create, read, update, delete) over `coordinator.AgentDefinitions`, on the same terms. See the [Agent adapter notes](../../../../../docs/engineering/project-access.md#guarded-agent-http-adapter).

`WorkflowsHandler` serves the Workflow catalog and the stored YAML source on the same terms. See the [Workflow adapter notes](../../../../../docs/engineering/project-access.md#guarded-workflow-http-adapter).

`WorkHandler` serves Work Packages and Work Items with idempotency keys, versions and replay (ADR-0070, ADR-0076). See the [Work adapter notes](../../../../../docs/engineering/project-access.md#guarded-work-http-adapter).

`EventStreamHandler` serves the Project event stream (`events`) over WebSocket from the committed journal ([ADR-0075](../../../../../docs/architecture/adr/0075-serve-the-project-event-stream-over-websocket.md)), on the same terms plus stream limits and a trusted Platform version for `Hello`. Its tests run on a real loopback listener with `coder/websocket` clients. See the [stream notes](../../../../../docs/engineering/event-stream.md#websocket-delivery-adr-0075).

`ProductHandler` assembles all of the above behind one router for the Platform HTTP owner, with one `ProjectAccess`; unserved routes answer `not_found`. See the [assembly notes](../../../../../docs/engineering/project-access.md#product-handler-assembly).

`EvidenceHandler` serves `getExecutionEvidence` (`GET /v1/projects/{projectId}/executions/{id}/evidence`, [ADR-0071](../../../../../docs/architecture/adr/0071-project-scoped-evidence-read-contract.md)). It reads the bundle through `ProjectAccess.Evidence`, which checks the administrator before and after the read and the Execution's Project inside the bundle. It projects the bundle to the public `ExecutionEvidence` shape: the public Execution and Approval shapes, kind-only journal Events, audit entries, hashes instead of raw inputs or context documents, and completeness per Step and attempt. `metadataDigest` is the SHA-256 of the encoded metadata. Artifact availability is checked against the blob store when one is composed (`amaru serve` composes none, so it reports `not_checked`). Over 10,000 records or 16 MiB is `409` with `details.reason: evidence_query_limit`; an inconsistent bundle is the same `404` as a foreign one. See the [Evidence record](../../../../../docs/validation/m3/2026-12-01-linux-art-002-evidence-api.md).
