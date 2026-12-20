---
title: Platform Project journal ingests Runtime facts without sharing Execution transactions
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders
deciders:
---

# 0098. Platform Project journal ingests Runtime facts without sharing Execution transactions

## Context

[ADR-0074](0074-project-change-events-for-work-workflows-and-agents.md) defines one per-Project journal cursor and originally commits Execution Event rows in the same transaction as Platform Execution state. That transaction boundary no longer exists after [ADR-0077](0077-multi-product-ecosystem-and-authority-boundaries.md) and [ADR-0087](0087-runtime-owns-durable-execution-and-restart-recovery.md) move durable Execution state to Runtime.

[ADR-0079](0079-runtime-result-handoff-to-platform-evidence-and-project-journal.md) now requires Runtime to commit accepted Execution facts and an outbox in its own transaction, then Platform to ingest them idempotently and atomically commit Platform-owned Evidence, Usage, Artifact metadata, Project journal rows and an ingestion receipt. It explicitly requires the Platform journal schema to be decoupled from Runtime-private Execution Event storage.

ADR-0074 remains accepted and still says that Project journal Execution rows reference execution_events through a foreign key and share the transaction that commits Execution. Read literally, that conflicts with ADR-0079 and would couple Platform storage to Runtime-private tables.

## Decision

Platform remains the sole authority for the Project journal, its per-Project cursor and public Event replay. Runtime remains the authority for operational Execution state and source Event facts. The two products exchange those facts only through the authenticated, idempotent report/receipt handoff in ADR-0079.

### 1. Two producer classes, one Platform journal

- Platform-native mutations (Work, Workflow, Agent, Team and other Platform-owned Project resources) commit their domain mutation and Project journal row in the same Platform transaction. ADR-0074's atomicity rule remains unchanged for these producers.
- Runtime Execution facts are first committed with the accepted Runtime Execution transition and durable outbox in a Runtime-owned transaction. Runtime never writes Platform journal tables or Platform-private stores.
- Platform ingests Runtime reports only after authenticating the registered Runtime, validating scope, source identity/sequence and payload fingerprint, and verifying required Artifact durability under ADR-0079.
- The Platform ingestion transaction commits the accepted Runtime-derived Project journal rows together with applicable Evidence, Usage, Artifact metadata and the durable Ingestion Receipt. It does not include Runtime's Execution transaction and is not a distributed atomic commit.

### 2. Journal storage and identity

- The Project journal stores Platform-native change rows and Runtime-ingested fact rows behind one Platform-owned per-Project cursor.
- Runtime-ingested rows reference stable Runtime source identity, source stream/sequence, report identity/fingerprint and the Runtime Event identity. They do not require a foreign key to Runtime-private Execution Event tables.
- A Runtime source Event envelope is not automatically a public Project Event. Platform must validate and project source facts into the versioned public Event contract; arbitrary Runtime `type`/`data` payloads must not be blindly passed through. The allowlist, per-type mapping, redaction and unknown-type disposition remain open under Q78 and must be decided before ingestion implementation.
- Platform assigns Project cursor values only when the ingestion transaction commits. The Project cursor is not copied from Runtime source sequence, Host-local ordinal, Execution sequence or wall-clock time.
- A duplicate report with the same identity and fingerprint returns the original receipt and Project cursor assignments. A conflicting fingerprint, invalid source order or cross-Project binding is rejected without allocating new Project cursors.
- Source ordering is validated within its declared Runtime stream. For Execution Event facts, `sourceEvents[].executionSequence` is the Runtime-assigned source sequence scoped per Execution (as required by ADR-0071); Platform tracks the next expected sequence for that Execution and does not advance past a missing predecessor. The report-level `sourceSequence` orders reports within `sourceStreamId` only; it is not an Execution Event sequence. Host-local message ordinals and report batch positions are not authoritative source sequences. Report identity, report-stream ordering and per-Execution Event ordering remain separate provenance fields. Cross-Runtime wall-clock order or a global causal order is not implied. Under the proposed per-Execution stream model in ADR-0100, Runtime must serialize both allocators at the same Execution commit boundary: non-empty Event batches in successive reports form successive contiguous Event-sequence ranges. A later report cannot carry an Event predecessor missing from an earlier report; eventless reports do not advance the Event sequence. This producer invariant prevents whole-report pending on an Event gap from blocking the only report that could contain the missing predecessor.
- **Recoverable per-Execution Event gap:** when a report contains an `executionSequence` later than the next expected sequence for its Execution, Platform records the affected Runtime Event facts as pending/retryable (or returns a retryable gap disposition). It does not commit those out-of-order Event rows or represent the affected Evidence Event history as complete. The report remains pending as a whole: Platform must not partially commit its Evidence/Usage/Artifact capture or return a successful Ingestion Receipt while the report's required ordered source facts are unresolved, and it must not allocate a Project cursor for uncommitted Event rows. Runtime retains the outbox entry and retries; arrival of the missing predecessor allows ordered ingestion to resume. The report-level `sourceSequence` gap policy is a separate unresolved question tracked by Q75; it must not be conflated with a per-Execution Event gap.
- **Permanent source conflict/invalidity:** duplicate source identity with a different fingerprint, an impossible or contradictory sequence transition, invalid attestation/scope, or a source identity that conflicts with an already committed fact is rejected with a stable non-retryable failure for operator resolution. It allocates no Project cursor and must not overwrite prior capture. This is distinct from a recoverable gap and must not be used merely because delivery is out of order.
- An exact duplicate of an already committed source identity and fingerprint returns the original receipt/cursor mapping. It is not treated as a gap or as a new journal event.

### 3. Replay and delivery

- [ADR-0075](0075-serve-the-project-event-stream-over-websocket.md) continues to serve committed Platform journal rows in Project cursor order. Its authorization, replay window and ResyncRequired behavior remain the client delivery contract.
- Filtered streams may omit journal rows and therefore show non-contiguous Project cursor values on the wire, as ADR-0075 already specifies. A skipped value is not evidence of lost ingestion.
- Runtime outbox replay and Platform receipt replay are separate from client WebSocket replay. A client cursor never acknowledges a Runtime report.
- Governance Audit remains a separate Platform-owned record family under ADR-0086; a Project Event is not automatically an audit record.

### 4. Relationship to existing ADRs

- **ADR-0074:** refined. Its single Project cursor and atomic Platform-native mutation/Event rule remain. Its Execution-row foreign-key and same-transaction assumptions are superseded for Runtime-produced Execution facts by the ingestion boundary in this ADR and ADR-0079.
- **ADR-0075:** preserved. It serves the Platform-owned committed journal; it does not read Runtime storage directly.
- **ADR-0077/0087:** preserved. Runtime owns durable Execution and operational source facts.
- **ADR-0079:** made explicit for the Project journal schema and source-to-cursor mapping; its outbox, receipt and Platform transaction semantics remain authoritative.
- **ADR-0086:** preserved. Governance Audit and operational/Project Event facts remain distinct.

## Consequences

- Platform's Project journal schema must represent Runtime-ingested facts without foreign keys to Runtime-private Execution tables.
- Platform ingestion must persist source identity, source ordering and receipt-to-cursor mapping so retries cannot allocate duplicate cursor values.
- Runtime outbox and Platform journal have independent durable progress. A Runtime result may be committed while its Project Event/Evidence capture remains pending; clients must not infer Platform capture from Runtime completion.
- Migration/backfill must preserve existing Project cursor identity and replay behavior without pretending legacy Execution rows are owned by Runtime after the boundary moves.
- Required tests cover Runtime crash/retry; an out-of-order report arriving before its predecessor (pending/retryable, no cursor allocation), successful ordered recovery after the predecessor arrives, persistent gaps and operator visibility, duplicate identity with matching and conflicting fingerprints, impossible sequence transitions, cross-Project spoofing, Platform transaction rollback, stable receipt/cursor replay, and WebSocket replay/resync.
- No schema migration, endpoint, implementation code or deployment topology is authorized by this proposal.

## Alternatives considered

- **Keep a foreign key from Platform journal rows to Runtime Execution Event tables:** rejected because it creates a cross-product storage dependency and violates product ownership.
- **Let Runtime assign Project cursor values:** rejected because the cursor is Platform's committed journal order and must include Platform-native mutations.
- **Write Runtime Events directly to Platform before Runtime commits:** rejected because it can publish facts for an uncommitted or fenced result.
- **Use separate public Project streams for Platform and Runtime:** rejected because clients require one authoritative Project cursor and a unified replay boundary.

## Approval

Accepted by: Ricardo Lüders on 2026-12-20 under the product owner's explicit delegation recorded in ADR-0095. Acceptance establishes the stated architecture boundary and invariants; the implementation, conformance and separately identified open contract details remain required work.
