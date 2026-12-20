---
title: Runtime result reports use enrolled signatures and monotonic source ordering
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0094. Runtime result reports use enrolled signatures and monotonic source ordering

## Context

[ADR-0079](0079-runtime-result-handoff-to-platform-evidence-and-project-journal.md) establishes the Runtime transactional outbox, authenticated Runtime-to-Platform handoff, durable Platform ingestion receipt, source ordering, and Platform-owned Evidence/Usage/Artifact/Project journal capture. It deliberately leaves the public report/receipt schemas and cryptographic proof format open.

[ADR-0092](0092-platform-authorization-contexts-use-ed25519-and-revocable-records.md) specifies JCS/Ed25519 for Platform-issued trust and authorization envelopes. [ADR-0093](0093-platform-work-dispatch-binds-immutable-execution-inputs.md) establishes that Platform signs dispatch authority while Runtime owns the accepted Execution state machine. The Runtime's registered signing-key fingerprint is already part of its Platform-issued Runtime Trust Projection.

The handoff needs independently verifiable Runtime provenance after a report has been persisted in the outbox and replayed across network failures. TLS or an authenticated API session protects a live connection but does not, by itself, make the queued report payload independently verifiable. Platform must also distinguish Runtime report ordering from its own Project cursor.

## Decision

Runtime signs each immutable Execution Result Report with a dedicated enrolled Runtime identity key. Platform verifies the signature and source ordering before capturing any Platform-owned records. Platform returns a signed, durable Ingestion Receipt only after its own transaction commits.

### 1. Runtime report signing

- Each Runtime has a dedicated Ed25519 signing key pair enrolled with Platform. The private key is protected by the Runtime deployment and is never shared with an Execution Host, Agent, Plugin or Platform.
- The Runtime public key is registered in Platform's Runtime enrollment record. Its SHA-256 fingerprint is exposed in the signed Runtime Trust Projection as `runtimeKeyFingerprint` (ADR-0092).
- A Runtime Result Report includes a detached Runtime Signature containing the fixed algorithm (`Ed25519`), canonicalization (`RFC8785`), registered key fingerprint and unpadded base64url signature.
- The signing input is domain-separated and binds envelope type, schema version, canonicalization version, key fingerprint and the SHA-256 digest of the JCS-canonicalized report payload. The payload digest excludes its own digest field and the detached signature.
- The Runtime signature proves that the enrolled Runtime attests to the accepted result disposition and report payload. It is not a Host signature, a user/Agent Authorization Context or a Platform authorization decision.
- Platform also authenticates the Runtime connection. It compares the signed Runtime identity and key fingerprint with the authenticated connection, registered Organization/Instance scope and current/eligible Runtime key record. A report-supplied Project or Organization is a claim to verify, never authority.
- Runtime report keys are distinct from Platform signing keys and Host/Worker identity keys. Key rotation updates the Runtime enrollment/trust projection; previously signed pending outbox reports may be verified with a retired key during the bounded drain period. Emergency key compromise revokes the key immediately. Numeric drain periods and key-store integration remain operational settings.

### 2. Stable report identity and source ordering

- Each accepted Runtime result creates one immutable report with a stable ULID report ID and a payload digest. The Runtime persists the report ID, digest, signature and outbox entry in the same Runtime transaction as the accepted Execution/Step Execution transition.
- Report identity is `(runtimeId, reportId)`. Re-delivery with the same identity and digest returns the original receipt. Reuse of the same report ID with a different digest is a conflict; Platform never overwrites the earlier capture.
- Each report carries a strictly increasing `reportSequence` within the source stream `(runtimeId, executionId)`. Runtime allocates the sequence durably in the same transaction as the report/outbox entry. The sequence is not a Project cursor.
- Each source Event carries a stable source Event ID and a strictly increasing `eventSequence` within its Execution stream. Events within a report are ordered by that sequence. A repeated source Event ID with a different payload digest is a conflict.
- Platform accepts reports in source order for each `(runtimeId, executionId)` stream. A later report cannot be committed ahead of an earlier missing sequence in the same stream. A gap remains pending/retryable or becomes an explicit ingestion failure; it is never silently skipped.
- Platform allocates the Project journal cursor only when it commits the report. Project cursor order is Platform commit order, not a global wall-clock order across independent Runtimes or Executions. No cross-Runtime causal ordering is promised.

### 3. Runtime Result Report contents

A Runtime Result Report represents one accepted result/attempt and includes:

- Report ID, report sequence, Runtime identity, source commit time, Organization/Instance/Project claims, Execution/Step Execution/attempt identities and accepted-attempt disposition.
- An immutable Execution snapshot and the corresponding Step Execution snapshot, each with an explicit digest. The snapshots are historical Evidence, not a mutable Platform mirror of Runtime state.
- The accepted Assignment/Lease/Host attribution and Runtime acceptance time needed to explain the accepted attempt. Host-supplied identity fields remain data; the Runtime signature attests that Runtime performed fencing and accepted the attempt.
- The Workflow and Execution Configuration Snapshot identities/digests used by the Execution.
- Usage measurements as UsageReport values, preserving ADR-0033 source/unknown semantics; absence is not zero.
- Evidence completeness inputs for expected kinds and applicable attempts, preserving pending, producer failure, unavailable and not-applicable states.
- Stable ordered Runtime source Events, without a Platform Project cursor.
- References to Artifact Upload Grants and exact Artifact content hashes for outputs that Platform must capture.

The report does not authorize Work acceptance, Approval, or a new Execution. Execution success remains distinct from Platform Evidence capture and Work acceptance.

### 4. Platform Ingestion Receipt

- Platform creates one immutable Ingestion Receipt in the same Platform transaction that commits the accepted Evidence capture, completeness state, Usage records, Artifact version metadata, Project journal rows and receipt record.
- The receipt is signed by Platform using the Platform Signature mechanism in ADR-0092. It identifies the exact Runtime audience, report ID/digest, Runtime/Execution/report sequence, capture time, Project cursor/watermark, Evidence capture ID/digest and the Usage, Artifact-version and Project-event references committed by that transaction.
- The receipt means only that the listed Platform-owned records were durably committed. It does not claim that Runtime's Execution state and Platform capture participated in one transaction.
- A successful receipt is returned only after commit. A permanent rejection is a stable error, not a success receipt; the original Runtime outbox entry remains available for operator resolution.
- Runtime validates the Platform signature and checks receipt issuer, audience, Runtime identity, report ID/digest and report sequence before marking the matching outbox entry delivered. An unrelated or mismatched receipt cannot acknowledge the report.

### 5. Artifact Upload Grant

- Platform issues a signed, short-lived Artifact Upload Grant for one Runtime, one report, one Execution/Step/attempt, one Artifact ID/version and one exact content digest, media type and byte size.
- The grant reserves the Platform-owned Artifact version and is idempotent for the same Runtime/report/artifact/content identity. A retry of identical bytes is safe; different bytes for the reserved identity are rejected.
- Runtime uploads the bytes through the authenticated Platform Artifact boundary or a delegated upload capability. The grant is not a general storage credential and does not authorize arbitrary paths, buckets or Projects.
- Platform verifies byte count and content digest and makes the blob durable before committing Artifact metadata. A failed metadata transaction may leave an orphan blob, never a dangling committed reference.
- The Runtime Result Report references the grant identity/digest and exact content descriptor. Platform verifies the grant and durable uploaded content before including the Artifact version in the receipt.
- Artifact Upload Grants are revocable. Their exact transport, range/retry behavior, size limits and orphan cleanup remain separate Contracts/storage decisions.

### 6. Failure and replay invariants

- Runtime crash before its result/outbox transaction commits: no accepted report exists; Host retry remains safe.
- Runtime commit succeeds but Host acknowledgement is lost: the same Host result returns the original Runtime disposition and report identity.
- Platform outage: Runtime retains the signed outbox report and retries it without changing identity, sequence, digest or signature.
- Platform commit succeeds but receipt is lost: the same report retry returns the original signed receipt without duplicate Evidence, Usage, Artifact versions or Project cursor allocation.
- Blob upload succeeds but metadata commit fails: reconcile orphan content; do not publish an Artifact reference.
- Stale Lease/attempt result: Runtime rejects before creating a report/outbox entry.
- Invalid Runtime signature, revoked key, scope mismatch, source-order gap or conflicting replay: Platform does not create a successful capture, Usage record, Artifact reference or Project Event.
- Permanent rejection: retain the original report and surface a stable operator-visible failure; never rewrite it as success or discard it.
- Evidence-dependent Approval or Work acceptance remains blocked until Platform returns the authoritative receipt and the applicable human Approval is valid.

### 7. Relationship to prior ADRs

- **ADR-0079:** specified. Runtime report attestation, report/event source ordering, signed Platform receipt and Artifact Upload Grant semantics are now explicit.
- **ADR-0092:** reused. Platform receipts and Artifact Upload Grants use PlatformSignature; Runtime reports use a distinct RuntimeSignature with the same JCS/Ed25519 construction and a different enrolled key domain.
- **ADR-0024/0028:** preserved. Host identity remains separate; Runtime uses an enrolled revocable machine identity. No long-lived bearer JWT is introduced.
- **ADR-0069/0071/0074/0075:** preserved. Platform capture transaction, historical Evidence snapshot and Project journal cursor/replay remain Platform-owned.
- **ADR-0033/0058:** preserved. Usage unknown-value semantics and durable idempotency/conflict behavior remain unchanged.

No prior ADR is wholly superseded.

## Consequences

- Contracts needs RuntimeSignature, RuntimeResultReport, PlatformIngestionReceipt and ArtifactUploadGrant schemas plus positive/negative fixtures.
- Platform needs Runtime public-key enrollment/history, signature verification, per-Execution source-sequence tracking, idempotent receipt persistence and an Artifact version reservation/upload boundary.
- Runtime needs a dedicated signing key, durable per-Execution report sequence, signed outbox records, receipt verification and a retry/reconciliation worker.
- Project journal Events must retain source Runtime/Event identity and source sequence separately from Platform-assigned Project cursor.
- Required conformance tests include signature tampering, wrong Runtime/key fingerprint, retired/compromised key, report replay/conflict, source-sequence gaps, duplicate Events, receipt loss/replay, mismatched receipt, Artifact digest/size mismatch, upload retry, orphan blob, Runtime restart and cross-Project spoofing.
- Exact endpoint paths, upload transport, retry intervals, retention periods, numeric TTLs and key-store implementation remain deferred. No implementation, migration or runtime behavior is changed by this ADR.

## Alternatives considered

- **Rely only on TLS or an opaque API token for report authenticity.** Rejected as the sole proof because an outbox report is durable and replayed after its original connection; message-level Runtime attestation protects the persisted payload.
- **Let the Host sign the report.** Rejected because Host is not authoritative for Lease fencing, attempt acceptance, Project scope or Evidence capture.
- **Reuse PlatformSignature for Runtime reports.** Rejected because it would blur authority and key domains: Runtime attests accepted execution facts; Platform signs authorization and durable capture receipts.
- **Let Platform infer accepted attempt state from Host fields.** Rejected because Runtime alone validates Assignment/Lease fencing and accepts the attempt.
- **Use one global Project cursor as Runtime source sequence.** Rejected because only Platform can allocate Project journal order, and independent Runtimes have no globally synchronized causal clock.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19 under the explicit instruction to continue reviewing, accepting or amending architecture decisions. Acceptance covers Runtime-key-signed result reports, per-Execution report/Event source ordering, Platform-signed ingestion receipts and scoped Artifact Upload Grants. Exact schemas, transport and numeric operational limits remain deferred.
