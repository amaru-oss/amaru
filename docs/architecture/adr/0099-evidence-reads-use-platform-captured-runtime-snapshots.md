---
title: Evidence reads use Platform-captured Runtime snapshots, not live cross-product joins
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders
deciders:
---

# 0099. Evidence reads use Platform-captured Runtime snapshots, not live cross-product joins

## Context

[ADR-0069](0069-durable-evidence-capture-and-authorized-bundle-reads.md) and [ADR-0071](0071-project-scoped-evidence-read-contract.md) define a bounded, authorized Evidence bundle composed from Execution, Step, Event, Usage, Artifact, Approval and audit metadata. ADR-0071's original evidence was gathered when those records were read from one Platform persistence boundary.

The accepted product split changes that assumption. [ADR-0077](0077-multi-product-ecosystem-and-authority-boundaries.md) and [ADR-0087](0087-runtime-owns-durable-execution-and-restart-recovery.md) make Runtime authoritative for live Execution state and operational Events. [ADR-0079](0079-runtime-result-handoff-to-platform-evidence-and-project-journal.md) requires Platform to capture an immutable Execution summary and accepted result facts through a durable outbox/receipt handoff. It explicitly states that Evidence reads must not fetch mutable live Execution state from Runtime during bundle composition and that ADR-0071 needs a reviewed amendment.

Without a clear read boundary, an Evidence request could imply a distributed snapshot across Runtime and Platform, observe different Execution versions, or make Platform's historical Evidence depend on Runtime availability.

## Decision

The public Evidence read is a Platform-only, Project-authorized read over Platform-captured immutable records. It does not synchronously query Runtime or combine live Runtime state with Platform metadata.

### 1. Captured execution snapshot is the Evidence source

- Platform captures the immutable Execution/Step summary and accepted result facts supplied by Runtime for the exact Execution, attempt and report under ADR-0079.
- Evidence metadata uses that captured snapshot as its historical Execution representation. It does not present it as the current live Runtime Execution state.
- Runtime remains authoritative for current Execution state and operational Event source history. Platform's captured snapshot is authoritative only for the accepted report and Evidence record it committed.
- A newer Runtime transition or report does not mutate a previously captured Evidence snapshot. A new accepted report/capture produces a new historical record/version according to the Evidence contract. Each captured version must retain its originating report/attempt identity and immutable metadata digest. The rule for selecting the response snapshot across retries and later Execution transitions is not inferred from arrival order or Project cursor; it remains open under Q73.

### 2. Event and cursor identities remain separate

- Evidence's public per-Execution Event list preserves ADR-0071's projection exactly: each item is `{seq, kind, at, stepId?}`; it contains no Event payload. `seq` is copied without renumbering from `sourceEvents[].executionSequence` in the Runtime report, ordered and contiguous from 1 for the represented Execution history. The report-level `sourceSequence`, Host-local message ordinal and report array position are not Evidence `seq`. The captured snapshot must preserve the original per-Execution source sequence values; Platform must not renumber, fill gaps, or derive them from ingestion order.
- The Runtime `executionSnapshot` is source material, not the public Evidence DTO. Platform must materialize a versioned, allowlisted projection and must not expose raw source objects by serialization. Optional prompt, Step input, answer/review text and other potentially sensitive fields require explicit field-level review; ADR-0071's exclusion of raw Step inputs remains in force. The public `kind` must come from a stable, approved Event-kind mapping; see Q78. The optional public `stepId` must identify the Workflow Step, not be assumed equal to a `stepExecutionId`; the exact source-to-Step mapping and behavior when it is unavailable remain open under Q73.
- A source-sequence gap or conflicting source history prevents the affected report/snapshot from being represented as a complete accepted Event history. The report remains pending/rejected under ADR-0079/0098 gap and conflict handling until the missing predecessor is ingested or the conflict is resolved. A successful Evidence response must not silently omit a missing sequence or claim contiguity that the captured source facts do not establish.
- The public Project Event stream uses the Platform-assigned Project cursor after ingestion under ADR-0098. That cursor is used only for Project journal replay and is never substituted for Evidence's per-Execution `seq`.
- Host-local ordinals, Runtime stream offsets other than the per-Execution Event sequence, report batch positions and Event payloads are not exposed as Evidence Event sequence or fields.
- Evidence completeness, Project journal ingestion and Runtime Execution terminality are distinct states. A terminal Runtime Execution may have pending Platform capture; the Evidence read must represent that state honestly and must not infer that missing records are complete.
- The read does not join live Runtime Events, Host ordinals or Project journal pages to manufacture a single sequence.

### 3. Bounded Platform snapshot and blob availability

- The metadata transaction covers only Platform-owned captured Execution snapshots, Evidence, Usage, Artifact metadata, Approval and selected Governance Audit records.
- The existing ADR-0071 limits, authorization checks, deterministic public projection and metadata digest apply to this Platform-owned snapshot unless a later ADR changes them.
- Blob availability remains a separate observation outside the metadata snapshot and digest, as ADR-0071 specifies. A hash or captured reference is not a download credential.
- A Runtime outage does not make already captured Evidence unreadable. A missing or pending Platform capture is reported as pending/unavailable according to the completeness contract, not fetched from Runtime during the read.

### 4. Relationship to existing ADRs

- **ADR-0069:** preserved and narrowed. Platform-owned durable Evidence capture, authorized reads, provenance and completeness remain. Its transaction/read boundary covers Platform-owned records only, not live Runtime state.
- **ADR-0071:** refined. The public Evidence projection must use the immutable Execution summary captured by Platform for the accepted Runtime report. Its original same-Platform Execution-state read assumption is no longer applicable.
- **ADR-0077/0087:** preserved. Runtime owns live Execution state and operational source Events.
- **ADR-0079:** made explicit for the Evidence read path and captured Execution snapshot.
- **ADR-0098:** preserved. Project journal cursor is independent of Evidence's per-Execution source Event sequence.

## Consequences

- Platform must persist a versioned immutable Execution summary and its source/report provenance as part of result ingestion.
- Evidence read DTOs must identify captured state as historical and must not imply current live Execution state.
- Runtime availability is not a dependency for reading previously captured Evidence.
- Pending outbox/report ingestion must remain visible as incomplete/pending; it cannot be silently converted into a complete Evidence bundle.
- Required tests cover Runtime result accepted but Platform receipt pending, Platform capture committed while Runtime is offline, later reports, duplicate report replay, preservation of the public `{seq, kind, at, stepId?}` projection and contiguous per-Execution sequence from 1, source gaps and conflicting sequence histories (no false complete snapshot), absence of payload/Host ordinals in the DTO, and Project cursor independence.
- No implementation code, endpoint, schema, migration or deployment topology is authorized by this proposal.

## Alternatives considered

- **Query Runtime live during every Evidence read:** rejected because it creates a cross-product snapshot with no distributed consistency guarantee and makes historical Evidence depend on Runtime availability.
- **Move Evidence ownership to Runtime:** rejected because Platform owns durable Evidence, Artifact metadata, Usage capture, Approvals and Project journal.
- **Reuse Project journal cursor as Evidence Event sequence:** rejected because the Project cursor is assigned at Platform ingestion and includes other Platform/Runtime facts; it is not Runtime's per-Execution sequence.
- **Treat Runtime terminality as Evidence completeness:** rejected because the durable Platform receipt and required captures may still be pending or incomplete.

## Approval

Accepted by: Ricardo Lüders on 2026-12-20 under the product owner's explicit delegation recorded in ADR-0095. Acceptance establishes the stated architecture boundary and invariants; the implementation, conformance and separately identified open contract details remain required work.
