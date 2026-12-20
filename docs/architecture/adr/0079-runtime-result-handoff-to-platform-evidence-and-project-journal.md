---
title: Runtime hands execution results to Platform through an idempotent outbox
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0079. Runtime hands execution results to Platform through an idempotent outbox

## Context

The proposed product boundary moves durable Execution and Step Execution state to Runtime while preserving Platform ownership of Project Work state, the Project journal, Artifact identity/version/storage and durable Evidence capture ([proposed ADR-0077](0077-multi-product-ecosystem-and-authority-boundaries.md)).

Accepted decisions establish important guarantees inside the current Platform boundary:

- [ADR-0017](0017-content-addressed-artifact-store-filesystem-or-s3.md) makes Artifact blobs immutable and content-addressed, with Platform-owned version/provenance metadata.
- [ADR-0033](0033-usage-and-cost-telemetry-model.md) defines Usage provenance and unknown-value semantics.
- [ADR-0036](0036-approvals-bind-to-evidence-and-gate-work.md) binds human Approval to exact Evidence.
- [ADR-0042](0042-durable-execution-with-explicit-restart-semantics.md) and [ADR-0044](0044-restart-semantics-clarifications-from-the-m1-spike.md) require durable restart, fencing and no-unsafe-replay behavior.
- [ADR-0058](0058-command-idempotency-conflicts-and-retention.md) defines durable command idempotency and conflicting-key behavior.
- [ADR-0069](0069-durable-evidence-capture-and-authorized-bundle-reads.md) requires attributable, durable Evidence capture and a transactionally consistent Platform metadata view.
- [ADR-0071](0071-project-scoped-evidence-read-contract.md) defines a bounded, Project-authorized Evidence read.
- [ADR-0074](0074-project-change-events-for-work-workflows-and-agents.md) and [ADR-0075](0075-serve-the-project-event-stream-over-websocket-from-the-committed-journal.md) define the authoritative per-Project journal, cursor and client stream.

Those decisions currently assume Execution state, Evidence capture and Project journal writes can share Platform persistence transactions. That assumption cannot cross a Platform–Runtime product boundary. A direct Host-to-Platform write, a shared database, or a claim of one distributed transaction would violate the intended ownership model.

This ADR defines the handoff semantics only. It does not define public JSON/Protobuf schemas, endpoint paths, cryptographic formats, database technology, retention periods or implementation details.

## Decision

Runtime is the authority for operational Execution state. Platform is the authority for durable Project Evidence, Artifact metadata/storage, Usage capture and the Project journal. Runtime reports accepted execution facts to Platform through a durable, idempotent outbox handoff.

### 1. Trust and authority

1. Execution Hosts report results only to their assigned Runtime through the Assignment/Lease protocol. A Host never writes directly to Platform Evidence, Artifact metadata, Usage or Project journal stores.
2. Runtime authenticates the Host, validates Assignment and Lease identity, applies fencing/restart rules, and decides whether a result is accepted for the current attempt. Host-supplied Organization, Project, Execution or principal fields are selectors/data, never authority.
3. Platform accepts reports only from an enrolled, trusted Runtime identity. It verifies the Runtime audience, registered scope and report provenance, and derives authoritative Organization/Project association from Platform-owned registration and Project state.
4. Runtime identity is distinct from Execution Host identity. A Runtime report is not a forwarded Host credential or a user/Agent authorization context.
5. Platform remains the only writer of its authoritative Evidence, Artifact metadata, Usage and Project journal records. Runtime may retain its own operational state and outbox, but must not create a competing Platform record store.

### 2. Runtime commit and outbox

When Runtime accepts a Host result, it commits the following in one Runtime-owned transaction:

- The accepted result disposition and resulting Execution/Step Execution state transition.
- The immutable result/report identity and payload fingerprint.
- A durable outbox entry containing the facts and references that Platform must capture.
- The source ordering metadata needed to replay the report and its Events deterministically.

The transaction must not depend on a synchronous Platform call. Runtime acknowledges the Host only after this Runtime transaction commits. If the acknowledgement is lost, the Host may retry; Runtime returns the original disposition for an identical result and rejects a conflicting payload for the same result identity.

The outbox is durable across Runtime restart. Runtime retains an entry until Platform returns a durable ingestion receipt. Delivery is at least once; exactly-once network delivery is neither required nor claimed. A retry uses the same stable report/event identities and payload fingerprints.

A result accepted by Runtime is not proof that Platform has durably captured its Evidence, Usage or Artifact metadata. Operational completion and Evidence completeness are separate facts.

### 3. Platform ingestion and durable receipt

Platform processes each report through an authenticated application boundary:

1. Verify Runtime identity, Organization/Instance and authorized Project/Execution association.
2. Verify stable report identity, payload fingerprint, source ordering and the authenticated Runtime attestation of its accepted attempt/result disposition. Runtime is authoritative for Lease fencing and attempt acceptance; Platform does not infer that state from Host-supplied fields.
3. Verify that referenced Artifact content is durable and its content hash matches before committing metadata that references it.
4. In one Platform transaction, persist applicable Evidence capture records, completeness states, Usage records, Artifact version/provenance metadata, Project journal rows and the idempotent ingestion receipt.
5. Commit before returning the receipt.

The Platform transaction is atomic for Platform-owned records only. It does not include Runtime's Execution state transaction and must not be described as a distributed atomic commit.

For a repeated report identity:

- Same identity and same payload fingerprint returns the original durable receipt without duplicating Usage, Evidence, Artifact versions or Project Events.
- Same identity with a different payload fingerprint is a conflict. Platform must not overwrite the prior capture or silently accept the changed report.
- Runtime rejects stale Lease/attempt results before creating an outbox entry. Platform rejects reports with invalid Runtime attestation, unauthorized Project scope, invalid source ordering or conflicting replay without creating a successful capture, Usage record, Artifact reference or Project Event.

The receipt is an immutable statement of what Platform committed. It should identify the report and the captured record/event references needed for Runtime reconciliation; its eventual wire shape is a Contracts decision.

Runtime marks the outbox entry delivered only after validating the matching Platform receipt. If Platform is unavailable, the outbox remains pending and retries with bounded backoff. Permanent rejection is retained and surfaced for operator resolution; it is not silently discarded or rewritten as success.

### 4. Artifact transfer

Runtime produces output bytes; Platform owns the ArtifactStore boundary, immutable blob identity, version metadata and provenance.

- Runtime uploads content through an authenticated, bounded Platform Artifact interface or an explicitly delegated upload capability scoped to the report/Assignment.
- Platform verifies the content hash and makes the blob durable before committing an Artifact version reference.
- A failed metadata transaction may leave an orphan blob, but must never leave a committed reference to unavailable or unverified content.
- Retries of the same report/content are idempotent. A different payload cannot replace an immutable version.
- Artifact references are not authorization tokens. Reads and downloads use the existing Project-scoped authorization rules.
- Secret values and unredacted sensitive content must be removed before durable capture according to the Security Model and ADR-0069.

The exact upload transport, size limits, storage lifecycle and cleanup policy remain separate Contracts/storage decisions.

### 5. Evidence and Usage semantics

Runtime supplies attributable execution facts and an immutable execution-result snapshot. Platform validates and persists the authoritative Evidence capture and Usage records.

The captured snapshot is historical Evidence, not a second mutable Execution authority. Runtime remains authoritative for current Execution state; Platform's Evidence bundle records what Runtime reported for a specific accepted result/attempt.

- Capture identities are stable across retries and distinguish report identity, content hash and assembled Evidence digest, as required by ADR-0069.
- The report identifies Execution, Step Execution, attempt, source Runtime and accepted result disposition. Platform derives Project/Organization scope and does not trust Host claims.
- Usage records preserve ADR-0033 provenance, decimal cost and unknown values. Missing Usage remains unknown, never zero.
- Evidence completeness remains explicit per expected kind and applicable attempt. Pending ingestion, producer failure, unavailable content and not-applicable states must not be collapsed into an empty collection or successful completeness.
- A report for an obsolete attempt cannot enrich the current attempt. Runtime must apply fencing before emitting the report; Platform preserves the attested attempt attribution and rejects invalid provenance or conflicting replay. A compromised Runtime remains inside the trust boundary and must be addressed by Runtime identity revocation and incident response.
- Platform commits the capture records and completeness state before issuing its receipt. A report is not considered durably captured merely because it exists in Runtime's outbox.

Approval remains bound to the exact Evidence digest under ADR-0036/0048. Runtime must not release an action that requires captured Evidence or a human Approval until Platform has returned the authoritative receipt and the applicable Approval is valid. A changed Evidence digest requires a new Approval; the prior decision remains immutable history.

### 6. Project journal and Event ordering

Platform remains the authority for the per-Project journal, Project cursor and public Event replay. Runtime produces execution facts; Platform assigns the Project journal sequence when it commits an accepted report.

- Every source Event has a stable source identity, source Runtime identity, Execution/Step attribution and per-source ordering metadata.
- Platform deduplicates by source identity and payload fingerprint before assigning a Project cursor.
- Platform preserves source order for Events from the same Execution/report stream. A later source sequence cannot be committed ahead of an earlier missing sequence for that stream; gaps are retried or surfaced as an explicit ingestion failure, never silently skipped.
- The Platform Project cursor is assigned in Platform commit order. It is a Project journal order, not a claim of globally synchronized wall-clock order across independent Runtimes.
- A report may contain multiple ordered Events. Platform commits the accepted Event rows and receipt in the same transaction. Replaying the report does not allocate new Project cursor values.
- The journal must no longer require a foreign key to a Runtime-private Execution Event row. It stores the accepted, versioned Event envelope and source provenance needed for replay and audit.
- The existing public Project stream remains served by Platform under ADR-0075. Client cursor/replay semantics remain Platform-owned.

This preserves one authoritative Project cursor without requiring Runtime to write Platform tables or Platform to own the Runtime state machine. Cross-Runtime causal ordering beyond one source stream is not promised by this ADR.

### 7. Evidence read consistency

The Evidence read remains Platform-authorized and Platform-composed under ADR-0069/0071. It must not imply that a single PostgreSQL transaction atomically observes both Runtime's live state and Platform's captured records.

The Evidence bundle uses the immutable execution-result snapshot captured by Platform for the accepted report/attempt. It does not fetch a mutable live Execution from Runtime during bundle composition. Platform's metadata transaction composes that pinned snapshot with its own Evidence, Usage, Approval, Artifact and Project journal records.

The response must distinguish:

- The captured Runtime result/attempt identity and source revision.
- The Platform metadata snapshot/digest and Project journal cursor/watermark.
- Evidence completeness and Artifact byte availability.
- Any pending or rejected report that prevents the expected Evidence set from being complete.

The metadata digest identifies the exact returned representation; it does not claim a globally atomic Platform–Runtime snapshot or perpetual blob availability. A missing Runtime report remains pending/unknown; Platform must not fabricate a terminal result. A failed or unauthorized read returns no successful partial bundle.

ADR-0071's public contract must be amended to describe the captured Execution snapshot as historical Evidence, not a live Runtime resource. The exact response fields and consistency vocabulary require a Contracts review before exposure.

### 8. Failure and progress behavior

- **Runtime crash before its result/outbox transaction commits:** Host retry is safe; no accepted Runtime result or Platform capture is inferred.
- **Runtime commit succeeds, Host acknowledgement is lost:** Host retry returns the original result disposition; no second outbox identity is created.
- **Platform outage after Runtime commit:** Runtime retains and retries the outbox. Unrelated executions may continue within valid authorization and capacity limits.
- **Evidence-dependent Approval or Work acceptance:** remains blocked until the required Platform capture receipt and valid human decision exist. A missing receipt is not implicit approval or acceptance.
- **Artifact required by a dependent execution:** that dependent Assignment waits until the required Artifact is durably available and authorized. Runtime must not substitute a local-only artifact reference as if it were Platform-durable.
- **Platform commit succeeds, receipt is lost:** Runtime retries the same report; Platform returns the original receipt without duplicate records or cursor allocation.
- **Conflicting duplicate, stale attempt or scope mismatch:** reject without overwriting prior Evidence or exposing foreign Project data.
- **Blob upload succeeds, metadata commit fails:** retain/reconcile orphan content; never publish a dangling Artifact reference.
- **Permanent ingestion rejection:** preserve the Runtime outbox and expose a stable failure for operator resolution; do not delete or mutate the original accepted Runtime result.

No shared database, cross-product transaction, direct cross-product table access or synchronous Platform authorization call on every Runtime transition is introduced.

## Consequences

- Runtime needs a durable transactional outbox and replay worker tied to its Execution state transaction.
- Platform needs authenticated ingestion, idempotent capture identities, durable receipts, source-order validation and an atomic Platform transaction for Evidence/Usage/Artifact metadata/Project journal records.
- The Platform Project journal schema and ingestion port must be decoupled from Runtime-private Execution Event storage while preserving the accepted Project cursor and replay contract.
- Evidence bundles become historical snapshots of accepted Runtime results, not live Runtime queries. ADR-0071 and its public response contract require a reviewed amendment.
- ADR-0069's Platform-owned capture, Usage and metadata-read guarantees remain, but its atomicity boundary is narrowed to Platform-owned records; Runtime completion is committed separately through the outbox.
- The exact retry policy, outbox retention, upload protocol, receipt schema, source sequence scope, event payload mapping and numeric limits remain to be specified in Contracts and implementation ADRs.
- Required tests include crash injection on both sides of the handoff, duplicate/conflicting reports, lost receipts, stale Lease/attempt results, source-order gaps, cross-Project spoofing, blob orphaning, Usage replay, Evidence completeness, Approval gating, Runtime restart and Project cursor replay.
- No implementation code or schema is authorized by this ADR. It establishes required semantics for later reviewed contracts and implementation PRs.

## Alternatives considered

- **One shared database and transaction across Platform and Runtime.** Rejected because it couples product availability and storage internals, defeats independent lifecycle and violates the no-private-database boundary.
- **Runtime writes Platform tables directly.** Rejected because it bypasses Platform authorization, data ownership and capture validation.
- **Host writes Evidence and Artifacts directly to Platform.** Rejected because Host is not the organizational authority and must not choose Project scope or bypass Runtime's Assignment/Lease fencing.
- **Synchronous Platform commit before Runtime accepts a Host result.** Rejected as the default because Platform availability would become part of every Runtime result transaction. The durable outbox preserves the result while keeping evidence-dependent gates blocked until capture.
- **Best-effort fire-and-forget Events without a durable outbox/receipt.** Rejected because a crash or network partition could permanently lose Evidence, Usage and Project journal facts while Runtime reports success.
- **Move Evidence, Artifact storage and Project journal wholesale into Runtime.** Rejected because it conflicts with accepted Platform authority and would require separate human approval and migration decisions.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19, under the product owner's explicit delegation in the architecture continuation: "revise as proposed ADRs, accept them, or make changes and continue". Acceptance covers the authority boundaries and semantics in this ADR; implementation, public schemas and deployment changes remain subject to subsequent reviewed work.



## Amendment 2026-12-19: report and receipt contract

[ADR-0090](0090-runtime-execution-report-and-platform-ingestion-receipt-contract.md) resolves the deferred report unit and sequence semantics: one RuntimeExecutionReport per committed Runtime transaction for one Execution, monotonic reportSequence per Execution, stable sourceEventId and per-Execution sourceSequence for each Event, and a payload fingerprint for idempotent replay. PlatformIngestionReceipt now has a canonical captured/rejected shape and identifies the report fingerprint, Project cursor watermark, source-Event cursor mappings and captured Evidence/Usage/Artifact references.

The same amendment defines the provenance fields added to the ADR-0071 Evidence read bundle. It does not change ADR-0079's ownership, outbox, verification, transaction or retry boundaries.
