---
title: Runtime reports ordered Execution facts; Platform returns durable ingestion receipts
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0090. Runtime reports ordered Execution facts; Platform returns durable ingestion receipts

## Context

Accepted ADR-0079 establishes the Runtime transactional outbox and Platform ingestion boundary. It deliberately leaves the report envelope, source-ordering fields, receipt contents and Evidence read-model reconciliation to Contracts review.

The current contract set has the Worker-to-Runtime Result, UsageReport, Platform UsageRecord and ExecutionEvidence read bundle, but no canonical Runtime-to-Platform report or Platform ingestion receipt. The Evidence bundle also lacks explicit Runtime report provenance and a Project journal cursor, while StepExecution identity is not consistently represented alongside UsageRecord attribution.

## Decision

### 1. Report unit and identity

A RuntimeExecutionReport represents one committed Runtime transaction for one Execution. It may contain one or more ordered Execution Events and the state snapshot produced by that transaction. An accepted Host result is included when that transaction accepts a result; other Runtime-owned transitions may be reported without an acceptedResult.

Each report carries:
- A stable reportId and payloadFingerprint.
- The authenticated Runtime identity and intended Platform audience.
- Project and Execution selectors, plus a monotonically increasing reportSequence scoped to that Execution.
- The immutable Execution snapshot as it stood after the committed Runtime transaction.
- Optional Work and Workflow snapshot references.
- Optional accepted-result attestation, ordered Events, Usage reports, Artifact upload references, Evidence capture references and capture-completeness observations.

payloadFingerprint is SHA-256 over the canonical report payload with the fingerprint field omitted. A retry reuses the same reportId, reportSequence and payloadFingerprint. The same reportId with a different fingerprint is a conflicting replay.

The report's projectId is a selector, not authority. Platform derives Organization and Project authority from the authenticated Runtime registration and Project association. runtimeId and runtimeAudience must match the authenticated identity and intended Platform instance. Host-supplied identity or scope fields are never an authorization source.

### 2. Ordering and accepted-result attestation

reportSequence is monotonically increasing per Execution for Runtime outbox reports. Platform must not commit a later reportSequence while an earlier report for that Execution is missing or unresolved.

Every source Event has:
- A stable sourceEventId.
- A sourceSequence monotonically increasing per Execution Event stream.
- Its kind, occurrence time and optional public Step ID.

The report's Events array is ordered by sourceSequence. Platform preserves source ordering and deduplicates by sourceEventId/sourceSequence. Project journal cursors are a separate Platform-owned sequence allocated in Platform commit order; they must never be confused with Runtime reportSequence or Event sourceSequence.

When acceptedResult is present, it attests the result Runtime accepted after validating Assignment/Lease fencing. It binds stepExecutionId, stepId, attemptId, Assignment, Lease, fencing token, outcome and acceptance time. Platform trusts the authenticated Runtime attestation; it does not infer result acceptance from Host fields.

The Execution snapshot is immutable historical state, not a live Runtime read. RuntimeExecutionReport snapshots omit raw Step capability inputs and Platform-owned UsageRecord objects. Usage is carried separately as UsageReport captures associated with stepExecutionId and attemptId.

### 3. Usage, Artifact and Evidence references

Runtime reports UsageReport measurements without Platform identity. Platform creates durable UsageRecord identities and capture timestamps when ingesting them. An empty UsageReport list means the accepted result reported no usage; it does not mean zero usage.

Artifact uploads are referenced by opaque uploadRef values scoped to the report/attempt. They are not reusable credentials. The report carries the Host/Runtime claimed digest, role, path and Step/attempt attribution. Platform verifies the uploaded bytes and computes authoritative hash, size and media type before committing Artifact metadata. Runtime/Host claims never substitute for Platform verification.

Evidence capture references identify kind, Step Execution, attempt, content digest, format, item count and capture time. Context may be hash-only (matching ContextRef); diff, log, check and workspace snapshot content uses a scoped uploadRef. Runtime may report captured, pending, unavailable or not-applicable producer status. Platform owns the final Evidence completeness record; retention expiry is Platform-derived and is not asserted by Runtime.

Events and Evidence payloads are redacted before leaving Runtime. Reports contain secret references only, never secret values. Artifact/Evidence upload references are not authorization to read unrelated Project data.

### 4. Platform ingestion and receipt

Platform authenticates the Runtime, verifies audience and Project association, report identity/fingerprint, report and Event ordering, Execution/Step/attempt references, accepted-result attestation and Artifact content before committing.

For a captured report, Platform atomically persists the Platform-owned Evidence records, Usage records, Artifact metadata, Project journal rows and the ingestion receipt. Artifact blob transfer/verification may precede this metadata transaction; an orphan blob is reconciled under ADR-0079.

PlatformIngestionReceipt is an immutable statement of the ingestion outcome. It identifies reportId, payloadFingerprint, Runtime, Project, Execution and reportSequence. A captured receipt additionally identifies capture time, the Project journal cursor watermark, source-Event-to-Project-cursor mappings, Evidence record IDs, Usage record IDs and verified Artifact version references.

A rejected receipt carries a stable rejection code and no capture references. Permanent rejection is retained and surfaced; Runtime does not mark the outbox entry delivered. A duplicate report with the same identity and fingerprint returns the same logical receipt. A conflicting replay is rejected.

Runtime marks an outbox entry delivered only after receiving and validating the matching captured receipt. Receipt persistence and all referenced Platform records are atomic within Platform; no cross-product transaction is implied.

### 5. Evidence read-model provenance

The ExecutionEvidence bundle is a historical Platform snapshot assembled from captured Runtime reports, not a live Runtime query.

Its metadata includes:
- runtimeReports: report identity, Runtime identity, reportSequence, payloadFingerprint and capture time for the reports represented.
- projectJournalCursor: the Platform Project journal cursor watermark at the metadata snapshot.
- The exact Work Package/Item versions and Workflow snapshot ID/revision/hash, when the Execution is Work/Workflow-backed.
- Execution Events with their per-Execution source sequence and sourceEventId, distinct from the Project journal cursor.
- stepExecutionId and attemptId where Step Evidence and Usage are attributed.

metadataDigest covers these provenance fields and the deterministic metadata projection. Blob availability remains outside metadataDigest. Platform may return pending/unavailable completeness while required capture is outstanding; it may report expired when retention has elapsed. Runtime does not author Platform retention state.

### 6. Ownership

- Runtime owns Execution/Step Execution state, report sequencing, accepted-result attestation, report outbox and retry.
- Platform owns authenticated Runtime association, durable Evidence/Usage/Artifact metadata, Project journal cursor, ingestion receipt, completeness and Evidence read bundle.
- Contracts owns the canonical schemas and compatibility rules.
- Experience presents the captured state and completeness; it cannot reinterpret a receipt as Work acceptance.
- Work Item acceptance remains Platform-owned under ADR-0070/0080.

## Consequences

- Contracts adds RuntimeExecutionReport and PlatformIngestionReceipt schemas and fixtures.
- StepExecution and StepEvidence expose optional stepExecutionId/attemptId fields so UsageRecord attribution is unambiguous.
- ExecutionEvidence metadata exposes Runtime report provenance and the separate Project journal cursor.
- Runtime report snapshots omit raw Step inputs and Platform-owned UsageRecord objects; UsageReport captures are separate.
- Platform and Runtime conformance tests must cover report ordering, duplicate delivery, conflicting replay, missing source sequence, stale/fenced result, Artifact hash mismatch, partial Evidence, receipt loss/replay and outbox recovery.
- The existing Worker Result remains Host→Runtime. This ADR defines Runtime→Platform reporting and does not make the Host a Platform writer.
- No shared database, cross-product transaction or synchronous Platform authorization proxy is introduced.

## Alternatives considered

- Platform queries live Runtime state when serving Evidence. Rejected because it makes Evidence availability depend on Runtime and cannot reproduce a stable historical snapshot.
- Platform treats the Project journal cursor as the Runtime source sequence. Rejected because Project commit order and Runtime source order are distinct.
- Runtime sends Platform UsageRecord identities. Rejected because Platform owns durable Usage capture and attribution.
- Runtime reports only the Host Result without the resulting Execution snapshot and source Events. Rejected because Platform cannot reconstruct the accepted state transition or provide a coherent Evidence bundle.
- Platform acknowledges receipt before Artifact verification and durable metadata commit. Rejected because Runtime could discard the only durable outbox copy before Platform capture.
- Host writes directly to Platform Evidence/Artifact endpoints. Rejected because Runtime owns the accepted-result boundary and Platform trusts authenticated Runtime reports, not Host claims.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19, under the product owner's explicit delegation to review, accept or amend proposed ADRs and continue the architecture work. Acceptance covers Runtime report granularity and ordering, report/receipt identity, Platform capture references and Evidence read-model provenance. Transport endpoint selection, production implementation and conformance validation remain separate reviewed work.
