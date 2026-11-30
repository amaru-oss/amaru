---
title: Record Work, Workflow and Agent changes as typed Events in the Project journal
status: accepted
date: 2026-11-30
deciders: Ricardo Lüders
---

# 0074. Record Work, Workflow and Agent changes as typed Events in the Project journal

## Context

[#219](https://github.com/rluders/amaru/issues/219) (FEAT-WRK-003, under [#18](https://github.com/rluders/amaru/issues/18)) requires two things:

- every Work, Workflow and Agent mutation emits a typed change Event with a Project cursor;
- edits by other clients or by files on disk are detected, revalidated and published, without silently overwriting newer unrelated input.

Its verification asks for two-client cases: API edit, file change, duplicate Event, conflict during an open edit, and an invalid external definition.

Source inspection at integration commit `74f8f3a` (2026-11-30) found the following.

| Area | Verified state | Gap for #219 |
|---|---|---|
| Event contracts | [WorkChanged](../../../packages/contracts/schemas/events/WorkChanged.json) defines `work.package.changed` and `work.item.changed` with strict data `{id, packageId?, status}`. [CatalogChanged](../../../packages/contracts/schemas/events/CatalogChanged.json) defines `agent.changed` and `team.changed` with `{ids}`, and describes only edits made outside the Platform. [EventBase](../../../packages/contracts/schemas/events/EventBase.json) requires a gap-free per-Project `seq`. | No Workflow change type. WorkChanged cannot carry the version, actor, previous status or reopen reason that accepted [ADR-0070](0070-project-scoped-work-command-contract.md) §3 requires. |
| Project journal | [`project_events`](../../../services/platform/internal/store/migrations/sql/20261112160000_project_event_stream.sql) uses one per-Project counter, `project_event_counters`, which `appendProjectEvents` increments inside the Execution transaction. Each row has a NOT NULL foreign key to `execution_events`. | The journal can hold only Execution Events. |
| Mutation paths | `domain/work.go` has pure Work rules; nothing calls them. `domain/agent_history.go` has revisions, a stale-revision guard (`ErrConflict`) and same-hash no-op replacement; it is unit-tested only ([stale-edit record](../../validation/m3/2026-11-14-linux-wrk-003-stale-edit.md)). | There is no Work, Workflow or Agent store, application command or HTTP route. Every Work, Workflow and Agent route is still pending in `httpapi/product_test.go`. |
| Concurrency contract | [Agent](../../../packages/contracts/schemas/Agent.json) has `revision`; [UpdateAgent](../../../packages/contracts/schemas/UpdateAgent.json) and `deleteAgent` require `expectedRevision`. ADR-0070 §4 approves `version` and `expectedVersion` for Work; these are not yet in the contracts. | [Workflow](../../../packages/contracts/schemas/Workflow.json) and [UpdateWorkflow](../../../packages/contracts/schemas/UpdateWorkflow.json) have no revision. |
| Definitions on disk | [ADR-0043](0043-project-definitions-in-git-teams-and-operational-state-in-platform.md) commits Workflows and Agents under `.amaru/`; a local Platform reads the working tree. OpenAPI persists API edits as `.amaru/workflows/…` and `.amaru/agents/<id>.json`; its text spells the directory `.Amaru`, which is a typo. `attach.WorkflowReader` reads a Workflow at a commit through hardened Git. | There is no Agent file reader and no watcher or rescan. |
| Public delivery | OpenAPI serves Project Events only as a WebSocket (`GET /projects/{projectId}/events`). The Platform module has no WebSocket implementation or dependency. | Delivering Events to clients is a separate transport decision. |

The [log-sink record](../../validation/m3/2026-11-13-linux-log-sink-panic.md#219-comparison-and-unresolved-semantics) leaves three product decisions to humans:
- the Workflow change payload and identity;
- whether a file change is accepted or rejected, and how clients are told;
- the version and refetch contract that connects file edits with API edits.

[ADR-0059](0059-adapt-the-prototype-http-handlers-to-the-platform-public-api.md) items 4–6 require:
- publish only committed changes;
- reject stale writes at the mutation boundary;
- an invalid external file keeps the last valid authoritative state.

[DATA_ARCHITECTURE §4](../DATA_ARCHITECTURE.md) and the [`.amaru/` contract](../AMARU_DIRECTORY.md) promise a change Event for edits made outside the Platform.

## Decision

**Accepted by the product owner on 2026-11-30.**

### 1. One Project journal for every change

The per-Project cursor stays a single gap-free sequence. A new forward migration generalizes `project_events`:
- **Execution rows** keep their reference to `execution_events`.
- **Change rows** carry:
  - `type` (the public Event type);
  - `resource_type` and `resource_id`;
  - `occurred_at`;
  - a strict JSON `data` payload.

A CHECK constraint requires exactly one of the two forms. Change rows take their `seq` from the same `project_event_counters` row lock as Execution rows, inside the transaction that commits the change. That transaction also commits the command outcome and, under ADR-0070 §5, the Work rows, version and allocations. A failed Event write rolls back the mutation, and no change is published before it commits.

`ReadEvents` returns both forms in cursor order with the existing replay window and resync rules. The public `id` is derived as it is today (`eventID`: Project and `seq`), so a redelivered Event keeps its identity. No new table family, broker or outbox is introduced. When NATS arrives ([ADR-0016](0016-nats-jetstream-message-bus-embedded-in-compact-installs.md)), publication still reads committed journal rows.

### 2. Event types and payloads

Types are documented here, so none is invented at implementation time. The contracts change directly, under the pre-v1.0 rule.

- **Work.** `work.package.changed` and `work.item.changed` keep their names. Data:
  - `id` (required);
  - `packageId` (Item only);
  - `change`: `created`, `updated` or `deleted` (required);
  - `version` (required): the resulting ADR-0070 version, or for `deleted` the last version;
  - `status` (required);
  - `previousStatus`: present only when the status changed;
  - `reopenReason`: present only for `done → in_progress`;
  - `actor`: the authenticated human principal kind and, when available, a label, never a credential.

  How a dependency regression appears stays open in [Q68](../OPEN_QUESTIONS.md#q68-project-scoped-work-contract-and-unresolved-mappings).
- **Agents and Workflows.** `agent.changed` stays and a new `workflow.changed` is added. Both use the existing CatalogChanged shape `{ids}`, ordered and deduplicated, and both forbid `executionId`. Clients refetch, so no definition content, path or secret enters the journal. The same type covers an API edit and an edit to a file on disk. CatalogChanged's description changes from "outside the Platform" to "changed through the API or on disk". `team.changed` is unchanged; Teams live in PostgreSQL and are outside #219.
- **Envelope.** The `resource` is `{type: "project", id: <projectId>}`, as in the existing fixtures. `correlationId` carries the command's idempotency key for API mutations, and is omitted for changes detected on disk.

### 3. Definition revisions and stale writes

- **Recorded revisions.** The Platform records Workflow and Agent revisions in PostgreSQL, keyed by Project, kind and id: `revision` (a positive integer, monotonic per definition), content `hash`, `recorded_at` and a `deleted` tombstone. This follows `domain.AgentHistory`. The working-tree file remains the definition; the record is the authoritative revision index and history ("recorded revisions are kept").
- **Workflow contract.** Workflow gains the same contract Agent already has: required `revision` on Workflow, required `expectedRevision` on UpdateWorkflow, and on the Workflow `PUT` and `DELETE` routes. `RunWorkflow` keeps pinning the commit SHA and hash; the revision is not the Git commit.
- **API edits** run under the Project write lock:
  1. Authorize.
  2. Validate the body.
  3. Rescan that one definition (§4).
  4. Return `conflict`, with nothing written and no Event, if `expectedRevision` is not the recorded head.
  5. Return `conflict` if the file on disk no longer hashes to the head; that is an unrecorded edit on disk.
  6. Write the file atomically (temporary file, fsync, rename inside `.amaru/<kind>/`, with no symlink following).
  7. Commit the new revision, the command outcome and the change Event.

  If the process dies after the rename and before the commit, the next rescan records the file as a disk change (one revision, one Event). No edit is lost or applied twice.
- **No silent overwrite.** A stale full-definition edit or patch is a conflict. The client refetches, reapplies only its own fields and retries with a fresh key. This answers F-7: the domain test already shows this for `worktreeWrite`; the public path must show it again.

### 4. Detecting edits on disk (compact, local)

- **Rescan.** The compact Platform rescans `.amaru/workflows/` and `.amaru/agents/` in each attached Project's active clone working tree:
  - on a bounded periodic schedule owned by the Background stage ([ADR-0068](0068-platform-process-readiness-and-bounded-shutdown.md)), default 2 s;
  - before every definition read, so a client that acts sees the current state.

  It uses the standard library only (stat, then hash on a size or mtime change), with no filesystem-notification dependency. Reads are bounded by the existing `workflowdef` size cap, reject symlinks and files outside the root, and never run Git hooks or follow network remotes.
- **Valid changed file.** It is parsed and validated strictly, then recorded as a new revision with one Event.
- **Unchanged content.** A same-hash file is a no-op: no revision and no Event, which covers duplicate detection and touch-only edits.
- **Removed file.** A removed file records a tombstone with one Event.
- **Invalid file.** It records nothing and emits no Event. The last valid revision stays authoritative for reads and new Executions. The Platform writes one redacted operational warning (Project, kind, id, reason code; no content or path outside the Project) per distinct invalid hash. Exposing an invalid-definition state in the public contract is deferred to a separate contract change.
- **Other deployments.** Remote and Cloud Platforms fetch at a commit (ADR-0043), and their detection is part of that design, not this one.

### 5. Delivery and sequencing

This decision covers producers and the journal. Public delivery uses the existing WebSocket contract. Its transport implementation, and any dependency it needs, require their own proposed ADR before code. Until then, #219 tests read the journal through `ports.EventStream` and the existing HTTP page routes.

Implementation lands as separate PRs into `feat/18-wp-m3-06-public-api-events`, each with its tests and docs:
1. The journal migration and change-row port, with fakes and PostgreSQL conformance.
2. Agents: the revision store, rescan, API routes and `agent.changed`.
3. Workflows: the revision contract, routes and `workflow.changed`.
4. Work: the ADR-0070 commands, store and routes, plus `work.*.changed`; gated by Q68 where it applies.
5. The WebSocket transport, after its ADR.

## Consequences

- **Easier:**
  - One cursor orders every change in a Project, so reconnect and replay need no merge across streams.
  - Clients have one rule: refetch on a catalog change, apply versioned Work data.
  - File edits and API edits converge on one revision history.
- **Harder or costlier:**
  - The journal migration touches the Execution hot path's table and must keep the #135 conformance suite green.
  - Periodic rescans cost I/O that grows with definition count. Revisit with measurements, or if a notification dependency is later justified.
  - API definition writes now touch the working tree, so an editor holding the same file can race them. The hash check turns that race into a conflict rather than a lost edit.
- **Follow-up:**
  - contract changes (WorkChanged, CatalogChanged and its `workflow.changed` member, the Workflow revision fields) with fixtures and Go/TypeScript parity;
  - the OpenAPI `.Amaru` spelling fix;
  - Q68 for dependency regression;
  - an ADR for the WebSocket transport;
  - a public invalid-definition state.
- **Not decided here:** Team change production; remote or Cloud detection; Organization-scoped definitions.

## Alternatives considered

- **A separate change table with its own cursor.** Rejected: EventBase promises one gap-free per-Project `seq`, and two sequences would need a merge on every replay.
- **Per-field Agent and Workflow Event payloads.** Rejected: they duplicate definition content in a durable log, risk carrying secrets or paths, and make the schema grow with every definition field. Refetch keeps the definition authoritative in one place.
- **A distinct type for edits on disk (for example `agent.file_changed`).** Rejected: clients react the same way, and the cause is already visible from the absent `correlationId`.
- **Last-writer-wins for API and file edits.** Rejected by ADR-0059 and F-7: it silently drops newer unrelated fields.
- **Treating an invalid file as a deletion, or emitting an Event for it.** Rejected: an invalid file must not change the authoritative state (ADR-0059). An Event would make every client refetch an unchanged definition.
- **A filesystem-notification dependency (inotify/fsnotify).** Not chosen now: it adds a dependency and per-OS behavior, and still needs a rescan to catch missed or coalesced notifications. Polling plus rescan-on-read meets the acceptance criteria with the standard library.
- **Detecting only committed Git changes.** Rejected for compact installs: ADR-0043 has the local Platform read the working tree, and a user's uncommitted edit would stay invisible.

## Approval
Proposed by: Claude Code (Opus 5.5). Approved by: Ricardo Lüders on 2026-11-30 in the #18/#219 continuation conversation ("ADR approved"), recorded in PR #494.
