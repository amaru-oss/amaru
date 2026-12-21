# Cross-Product Contract Envelope Design

Status: **accepted semantic design under ADR-0091 and ADR-0093**. The initial security envelopes (PlatformSignature, PlatformSigningKey, PlatformTrustKeySet, RuntimeTrustProjection, AuthorizationContext and RevocationEvent) now have JSON Schema v1 definitions in packages/contracts. This document defines logical members and validation obligations for those and the remaining Platform/Runtime contract families; it is not itself schema source. Field names for families without canonical schemas remain descriptive placeholders.

## Scope: Platform-managed and standalone Runtime modes

The Platform→Runtime envelopes in this document (Runtime Trust Projection, Authorization Context, Execution Dispatch, Approval references, Platform ingestion receipts and Platform-owned artifact grants) define the **Platform-managed Runtime integration mode**. They are not prerequisites for standalone Runtime operation.

Standalone Runtime accepts local authenticated operator/API/Trigger requests and uses its local configuration and authority model; it does not require Platform-issued dispatch or authorization envelopes. The Runtime→Execution Host/Worker Assignment contract must preserve one execution lifecycle across local and remote Hosts, but its authority source must be mode-aware.

The current Worker v2 Assignment schema binds Assignment authority to Platform Dispatch and Platform Authorization Context. It therefore does not yet prove that a remote Environment Accepted ADR-0109 establishes that a Worker can be attached to standalone Runtime without Platform, using operator-approved Runtime-local trust. The current v2 The current Worker v2 AssignmentAuthorization binds authority to Platform Dispatch and Authorization Context for Platform-managed mode. Accepted ADR-0110 defines a separately discriminated Runtime-local Assignment authority variant for standalone mode. Q76 is closed as an architecture decision; exact wire encoding, peer authentication/bootstrap, enrollment handshake, credential lifecycle and conformance remain implementation work. Do not claim Platform-free remote Worker operation is implemented or contract-complete until those contracts are tested.

## 1. Design rules

1. Every cross-product message has one producer, one consumer and an explicit domain authority owner; producer and authority may be different products.
2. Scope is explicit. Organization, Project, Work, Workflow, Execution, Step, attempt, Host and plugin identities are not inferred from ambient environment, repository path, labels or caller-supplied names.
3. Trust, authorization, dispatch, execution result and durable capture are separate facts and separate envelopes.
4. Immutable references carry revision/digest identity. A mutable identifier alone is not a reproducible execution input.
5. Every retryable command/report has a stable identity and defined same-payload/conflicting-payload behavior.
6. Runtime source sequence, Host-local ordinal and Platform Project cursor are distinct ordering domains.
7. No Host writes Platform Evidence, Artifact metadata, Usage or Project journal directly.
8. No product reads another product's private database or treats an unversioned in-process struct as a cross-product API.
9. Transport decisions are link-specific: Runtime↔Host uses the accepted WebSocket + Protobuf family under ADR-0029; Platform↔Runtime outbound mTLS gRPC is selected under ADR-0113; exact framing, credentials, replay and conformance remain implementation work under Q76. Peer identity/bootstrap, session authentication, delivery semantics and artifact transfer still require conformance for each link.
10. Contracts owns shape and compatibility; Platform/Runtime remain semantic owners of their domains.

## 2. Logical envelope inventory

### 2.1 Runtime Trust Projection

| Property | Definition |
|---|---|
| Producer / consumer | Platform → Runtime |
| Authority | Platform owns Host/Runtime enrollment, trust, enabled/revoked state and Project restrictions. |
| Required semantics | Runtime identity, Organization/Instance scope, registered Ed25519 key algorithm, raw public-key bytes and SHA-256 fingerprint, trust revision, revocation epoch, allowed Project/Host restrictions, issued/expiry time, audience, issuer and JCS-canonicalized detached Ed25519 signature/key ID under ADR-0092. |
| Validation | Runtime authenticates the Platform source, verifies that each key fingerprint matches its decoded public-key bytes, verifies audience/scope/freshness and fails closed for unknown, disabled, revoked or stale trust. |
| Must not contain | Runtime private key, Host private key, general user session or reusable Organization-wide bearer credential. |
| Idempotency | Same trust revision is idempotent; older revisions cannot roll back a newer revocation/enablement state. |

This projection establishes whether the Runtime identity is trusted. It does not authorize a Work action or replace the separate Authorization Context. Machine-identity challenge/proof purposes and their issuer/verifier split are proposed in ADR-0096; the four distinct purposes are `runtime_enrollment`, `host_enrollment`, `runtime_platform_session` and `host_runtime_session`. Their wire envelopes and fixtures remain a Contracts follow-up.

### 2.2 Authorization Context

| Property | Definition |
|---|---|
| Producer / consumer | Platform → Runtime |
| Authority | Platform owns Policy, Grants, Approval decisions and revocation. Runtime validates/enforces locally. |
| Required semantics | Context identity, issuer/audience, subject principal, human sponsor where applicable, Organization/Project scope, Work/Workflow/operation scope, permitted operations and Capabilities/resources, Policy revision, Grant/Approval references, validity window, revocation epoch and JCS-canonicalized detached Ed25519 signature and key ID under ADR-0092. |
| Validation | Runtime verifies the JCS/Ed25519 signature, trusted key ID, issuer, audience, scope, expiry, Policy revision and operation coverage before use. |
| Attenuation | Runtime narrows authority to one Assignment/Lease or plugin component. Host/plugin-host never receives the full Platform context. |
| Must not contain | Secret values, broad reusable user session, permissions not required by the scoped operation. |
| Idempotency | Context identity and revision are immutable. Renewal/revocation creates a new revision/identity; it does not mutate a previously issued context. |

A valid Runtime Trust Projection is necessary but not sufficient for an action. An Authorization Context is necessary but does not itself prove that an Execution result has been captured by Platform.

### 2.3 Execution Dispatch

Execution Dispatch is the single signed, immutable, idempotent and revocable Platform→Runtime authority envelope under ADR-0093. It has two mutually exclusive plan variants: an immutable Workflow Snapshot, or a direct single-Step Capability/resource plus Execution Input Snapshot. A Work association is optional for either plan and, when present, binds the exact Work Package/Item/version and dependency eligibility. Runtime consumes one dispatch ID at most once. The canonical shape is `ExecutionDispatch.json`; separate Work/Workflow/direct-Step dispatch protocols are intentionally avoided.

| Property | Definition |
|---|---|
| Producer / consumer | Platform → Runtime |
| Authority | Platform validates Project trust and Policy, and validates Work eligibility/dependencies/version when a Work association is present. Runtime coordinates the authorized execution. |
| Required semantics | Dispatch identity, Project, execution-plan variant, optional Work Package/Item/version and dependency snapshot, Workflow Snapshot or single-Step Capability/resource/Input Snapshot, Execution Configuration Snapshot reference/digest, initiating principal/sponsor, Authorization Context reference, permitted operation and validity. |
| Validation | Runtime rejects stale, expired, wrong-Project or mismatched Workflow/configuration bindings. Platform returns a Work version conflict before dispatch when the expected version is stale. |
| Idempotency | Same dispatch identity and payload returns the same dispatch outcome. A conflicting payload for that identity is rejected. |
| Must not contain | Ambient repository paths as authority, mutable latest-Workflow pointers, secret values or a permission to mutate Work outside Platform commands. |

Execution Dispatch is distinct from Runtime Assignment. Platform authorizes the plan and optional Work occurrence; Platform must also select the exact registered Runtime audience (the routing policy remains open under Q77). Runtime then chooses a Host and creates the Assignment/Lease.

### 2.4 Execution Input Snapshot and Artifact Read Grant

| Property | Definition |
|---|---|
| Producer / consumer | Platform → Runtime |
| Authority | Platform captures direct prompt input or resolves a project-relative Artifact selector to one immutable Artifact version. |
| Required semantics | Input Snapshot ID, Project, input kind, exact prompt bytes/content digest or Artifact ID/version/content digest/media type/size, snapshot digest and creation time. Prompt content digest covers exact UTF-8 bytes; snapshot digest covers the JCS-canonicalized payload. Artifact input also binds an Artifact Read Grant ID/digest, where the grant digest covers its JCS payload excluding the detached signature. |
| Artifact Read Grant | Platform-signed grant bound to one Runtime audience, Organization/Instance/Project, one Artifact ID/version/content digest and one Execution Input Snapshot. It is revocable and short-lived; it is not a general storage credential. |
| Validation | Runtime verifies snapshot digest and, for Artifact input, the grant signature, audience, scope, expiry, revocation epoch, input-snapshot identity and exact Artifact digest before retrieval. Host receives only the input through its Runtime Assignment. |
| Must not contain | Mutable Artifact paths as sole authority, broad bucket/storage credentials, secret values or Host-direct Platform access. |
| Deferred | Exact Artifact transfer transport, range/retry behavior and storage endpoint composition remain a separate Contracts/operations decision. |

### 2.5 Execution Configuration Snapshot

| Property | Definition |
|---|---|
| Producer / consumer | Platform → Runtime |
| Authority | Platform resolves Organization/Project configuration and records provenance. Runtime pins the snapshot per Execution. |
| Required semantics | Snapshot identity, schema version, Project Git revision/content digest, Organization config/Policy revision, optional Work Package/Item/version, optional Workflow Snapshot identity/revision/digest, Authorization Context identity/digest, effective execution values, per-key source-scope provenance, locked-key origin, explicit secret references and whole-snapshot digest. |
| Validation | Runtime verifies snapshot digest, Project binding, any present Work/Workflow binding and Authorization Context identity/digest against the Execution Dispatch. |
| Immutability | A change creates a new snapshot for a new dispatch/Execution. An in-flight Execution is not silently reconfigured. |
| Must not contain | User presentation preferences, Runtime infrastructure settings, secret values, private credentials or values that weaken higher-scope Policy. |
| Idempotency | Snapshot identity/digest is immutable; the same digest refers to the same effective values and provenance. |

### 2.6 Approval Request and Decision Reference

| Property | Definition |
|---|---|
| Producer / consumer | Runtime → Platform (`ApprovalRequest`); Platform → Runtime (`ApprovalDecisionReference`) |
| Authority | Platform owns Approval request/decision records, Policy evaluation, approver eligibility and audit. Runtime owns the durable execution gate and wait/resume state. |
| Required semantics | Request ID/idempotency, Runtime/Project/Dispatch/Execution scope, gate kind, exact ApprovalOccurrence, durable Evidence capture ID/digest, bounded Authorization Context reference and requester principal. The signed decision reference binds the Approval/request IDs, Project/Dispatch/Execution, gate/occurrence, Evidence capture/digest, Policy revision, Authorization Context, immutable human decision record/digest, Runtime audience, validity and revocation epoch. |
| Validation | Platform validates request scope, requester/sponsor and durable Evidence before exposing it to a human. Runtime validates the Platform signature and exact Project/Dispatch/Execution/occurrence/Evidence/context binding; only an approved decision can open the gate. |
| Must not contain | Secret values, full Evidence payloads, machine-generated approval, a Work Item acceptance decision delegated to Runtime, or instructions for Runtime to create/modify Platform Approval records. |
| Idempotency | Repeating the same request ID/idempotency key and payload returns the same Approval. A decision reference is immutable; changed occurrence, Evidence digest or authority requires a new applicable Approval. |

`ApprovalRequest.json` is authenticated by the Runtime product channel and carries only Evidence capture references, not Evidence content. Platform returns the existing `Approval` record for the pending request; after a human decides, it issues `ApprovalDecisionReference.json`, signed under ADR-0092. The reference's approver must be a human principal. `work_item_acceptance` remains a Platform-owned Work decision and is not sent to Runtime as an execution-gate reference.

### 2.7 Runtime Assignment and Lease

| Property | Definition |
|---|---|
| Producer / consumer | Runtime → Execution Host |
| Authority | Runtime owns Host session, Assignment, Lease, fencing, cancellation and accepted attempt disposition. Platform owns Host enrollment/trust and Policy. |
| Required semantics | Worker v2 Assignment identity, canonical Project, Platform Dispatch, Execution/Step/attempt, exactly one Workflow or direct-input snapshot digest, configuration and resolved-input digests, Host audience, Capability/resources, Lease/fencing, idempotency, bounded Authorization Context reference/digest, repeated Assignment/Project/Dispatch/Execution/Step/attempt/Lease/fencing/Capability binding, Policy revision, operation, expiry and revocation epoch. |
| Validation | Host authenticates the Runtime server endpoint through the selected transport, bound to the exact registered Runtime audience, before sending proof or accepting Assignments/SecretDelivery. It then validates every repeated Assignment/Lease identity field, its own authenticated identity, Project restrictions, audience, plan/configuration/input digests, Lease and attenuated scope. Authorization expiry cannot exceed Lease expiry. Runtime remains authoritative for Host trust, scheduling, fencing and result acceptance. Mutual-authentication bootstrap and transport conformance details remain implementation work under Q76. |
| Must not contain | Full Platform Authorization Context, general Project session, secret values or a Grant ID treated as standalone authority. |
| Idempotency | Assignment delivery/acceptance and Lease transitions have stable identities. Stale Lease/fencing tokens cannot commit results. |

ADR-0094 introduces `amaru.worker.v2` because the existing v1 Assignment lacks canonical Project scope and bounded authority. The v1 schema remains unchanged; v2 has its own Envelope and Assignment, reusing unchanged v1 handshake/Lease/event/result/control messages. Runtime must not downgrade a new Platform-dispatched Assignment to v1. The embedded/local Host follows the same v2 Assignment semantics.

### 2.8 Execution Result Report

| Property | Definition |
|---|---|
| Producer / consumer | Runtime → Platform |
| Authority | Runtime attests accepted Host result, Execution state and attempt disposition. Platform captures durable Evidence, Usage, Artifact metadata and Project Events. |
| Required semantics | `ExecutionResultReport.json`: report ID/fingerprint, authenticated Runtime identity, source stream/sequence, Execution/Step/attempt, dispatch and optional Work references, mutually exclusive Workflow or direct-input snapshot references, configuration/Authorization Context references, accepted disposition, immutable `Execution` snapshot, Artifact upload references, Usage measurements, Evidence inputs, ordered redacted source Event facts and source commit time. |
| Validation | Platform authenticates Runtime, verifies scope/provenance/order/fingerprint and never infers Lease fencing from Host-supplied fields. |
| Idempotency | Same report identity/fingerprint returns the original durable receipt; conflicting fingerprint is rejected. |
| Must not contain | Unredacted secrets, raw credentials, broad authorization context or Host claims treated as authority. |

`ExecutionResultReport.json` defines the v1 envelope. Its `executionSnapshot` is authenticated Runtime source material, not an Evidence response DTO; accepted ADR-0099 requires Platform to build a separate immutable, allowlisted historical projection. Accepted ADR-0111 resolves the schema reuse risk: Evidence uses a dedicated default-deny DTO rather than general-purpose `Execution.json`/`StepExecution.json`, which permit prompt/input/answer/review text. The authenticated Runtime transport identifies the producer; the report is not a Host-signed statement. `payloadFingerprint` is SHA-256 over the JCS-canonicalized payload excluding that field. It carries the dispatch and snapshot references, optional Work association, immutable `Execution` snapshot, accepted attempt identity/disposition, Usage measurements, Artifact Upload Grant references, Evidence inputs and ordered source Events. `sourceSequence` orders reports within a Runtime report stream; it is not an Event sequence. Accepted ADR-0100 establishes a durable per-Execution report stream so one missing report cannot block unrelated Executions; Q75 is closed. Report-stream transport, retention, retry/backoff and conformance remain implementation work. Each nested source Event has a stable ID and `executionSequence`, assigned by Runtime within the enclosing Execution and contiguous from 1 across that Execution's accepted Event history. Host-local message ordinals are deduplication metadata only and are not promoted to this sequence. Platform validates both report-stream order and per-Execution Event order independently, then assigns its own Project cursor at ingestion. The report is emitted only after Runtime has committed the accepted result, Execution transition and outbox entry in one Runtime transaction. An empty Usage report list means no Usage was reported; it never means zero. Event data is bounded and redacted: no secret values, credentials, raw Authorization Contexts or unredacted sensitive content. Platform verifies the report's Runtime identity against the authenticated channel and registered trust/scope; the payload's Runtime ID is not authority by itself. Runtime source Event types/data are not automatically public Project Events: the source-to-public Event allowlist, per-type projection, redaction and unknown-type disposition remain open under Q78.

### 2.9 Platform Ingestion Receipt

| Property | Definition |
|---|---|
| Producer / consumer | Platform → Runtime |
| Authority | Platform attests which Platform-owned records were durably committed. |
| Required semantics | `PlatformIngestionReceipt.json`: receipt/report identity and fingerprint, Platform-derived Organization/Instance/Project scope, Evidence capture ID/metadata digest, Usage record IDs, Artifact version references correlated to upload/grant IDs, source-to-Project Event ID/cursor mappings, per-kind Evidence completeness and Platform commit time. |
| Validation | Runtime verifies the receipt matches the pending outbox report and fingerprint before marking it delivered. |
| Idempotency | Duplicate report returns the same original receipt; no second Usage record, Evidence capture or Project cursor allocation. |
| Must not claim | Runtime's live Execution state is owned by Platform or that one transaction spans both products. |

`PlatformIngestionReceipt.json` defines the v1 receipt. It binds the report ID and fingerprint to the Platform-derived Organization/Instance/Project scope, capture identity/digest, captured Usage IDs, Artifact versions, Project Event IDs/cursors, Evidence completeness and Platform commit time. The authenticated Platform channel identifies the issuer; the receipt is not an authorization grant. A successful receipt is returned only after the Platform-owned transaction commits. A permanent rejection is a structured ingestion result, not a successful durable receipt. Runtime retains the report and exposes the rejection for operator resolution.

### 2.10 Artifact Upload Grant

| Property | Definition |
|---|---|
| Producer / consumer | Platform → Runtime |
| Authority | Platform owns ArtifactStore, content verification, immutable version metadata and retention Policy. Runtime mediates Host output. |
| Required semantics | `ArtifactUploadGrant.json`: signed grant/upload IDs, Organization/Instance/Project, Runtime audience, dispatch/Execution/Step/attempt/Assignment, exact expected SHA-256 digest, size/media type, optional target Artifact identity, issue/expiry and revocation epoch. |
| Validation | Platform verifies uploaded bytes against the declared hash and makes content durable before committing Artifact metadata. |
| Must not allow | Host direct writes to Platform Artifact/Evidence endpoints or reuse of an upload grant for another Project/Execution. |
| Idempotency | `uploadId` is stable for retries. Same upload ID and exact bytes are idempotent; different bytes for the same upload ID are a conflict and cannot replace an immutable Artifact version. |

`ArtifactUploadGrant.json` defines the signed v1 grant. It binds one Runtime audience and one Organization/Instance/Project, dispatch, Execution, Step, attempt and Assignment to an upload ID, expected SHA-256 digest, exact size/media type, optional target Artifact identity, expiry and revocation epoch. The grant is signed using the Platform JCS/Ed25519 mechanism under ADR-0092. `RevocationEvent.revokedArtifactUploadGrantIds` can revoke an unconsumed grant; Runtime must reject a known-revoked grant or obsolete epoch before upload. It is not a storage URL or Host credential; Runtime mediates the upload and Platform verifies bytes and durability before metadata commit. An orphan blob after failed metadata commit is reconcilable; a committed dangling reference is not acceptable.

### 2.11 Project Event Envelope and Governance Audit Reference

| Property | Definition |
|---|---|
| Runtime source Event | Runtime emits stable event identity, source Runtime/stream, source sequence, Execution/Step/attempt refs, correlation/causation and occurrence/commit times. |
| Platform Project Event | Platform validates the source, commits the authorized Project journal row and assigns the Project cursor. |
| Governance Audit | Platform records actor/sponsor, governance action/decision, scope, Policy revision and authoritative record references. |
| Ordering | Runtime source sequence, Host ordinal and Platform Project cursor are separate. Wall-clock timestamps do not establish cross-source causality. |
| Access | Project Event stream is Project-authorized; Governance Audit is a separate authorized read surface. Neither exposes secret values or private authorization context. |

### 2.12 Plugin Desired-State Snapshot

| Property | Definition |
|---|---|
| Producer / consumer | Platform → Runtime |
| Authority | Platform owns package/publisher trust, installation, enablement, Grants and secret authorization. Runtime owns non-UI execution and plugin-host state. |
| Required semantics | Organization/Project, package/version/digest, component identity/target, enabled state, allowed host functions/Capabilities, Policy revision, secret references, per-plugin-instance identity/audience (distinct from the per-Organization supervisor process) and validity/revocation context. |
| Validation | Runtime starts only enabled, compatible components with valid trust and bounded authority. |
| Must not allow | Plugin code to create Grants/Approvals, change its own trust, write Work directly or emit authoritative Project Events. |
| Idempotency | Desired-state revision is monotonic; stale snapshots cannot re-enable revoked components. |

### 2.13 Delivery Loop Control and Report

Platform owns Work Package opt-in, policy, sponsor, Approval and governance ledger. Runtime owns the controller, item phases, scheduling, recovery and action intents. The Platform ledger is a governance projection: Work Items remain Platform-authoritative and Execution records remain Runtime-authoritative. Runtime restart-recovery counters describe Runtime controller recovery; any ceiling is an effective Platform Policy value, never a hard-coded schema constant.

A control command identifies loop/Work Package, expected Platform version, requested operation (enable/pause/resume/cancel), sponsor, Policy revision, Authorization Context, command identity and validity. Runtime acknowledges the operational application of the command; Platform distinguishes requested from applied state.

Runtime phase/report events identify the loop, Work Item/version, phase, Execution refs, attempt/budget counters, side-effect identity, source sequence and policy snapshot. Q80 must decide how the effective Policy revision and attempt/restart ceilings are retained in the ledger/report so a recovery count is auditable and no hard-coded default is implied. Platform stores a governance projection, not the authoritative Runtime phase machine. The existing DeliveryLoopLedger GET contract remains the Platform read model.

## 3. Error and outcome vocabulary

Exact enum names remain Contracts work, but producer/consumer behavior must distinguish:

| Condition | Authority | Required outcome |
|---|---|---|
| Unknown/disabled/revoked Runtime or Host identity | Platform trust / Runtime validation | Reject before Assignment or consequential action; fail closed. |
| Expired or insufficient Authorization Context | Platform authority / Runtime enforcement | No action; reacquire or refresh authorized context. |
| Explicit Policy deny | Platform | Refuse; do not park indefinitely as a missing Grant. |
| Missing Grant | Platform | Mark the affected Work Item needs_grant; spend no implementation attempt. |
| Approval pending | Platform decision | Runtime parks only the affected occurrence at its durable gate. |
| Stale Work version/dependency state | Platform Work authority | Conflict before dispatch/transition; no Runtime execution against a different version. |
| Stale Lease/fencing token | Runtime | Reject Host result; never overwrite current attempt. |
| Identical duplicate command/report | Owning producer/consumer | Return original outcome/receipt; do not duplicate state or side effects. |
| Conflicting identity/fingerprint | Owning consumer | Reject conflict; preserve original accepted fact. |
| Artifact upload pending/unavailable | Platform ArtifactStore | Keep dependent action/Evidence state pending; do not publish a durable reference prematurely. |
| Runtime outbox pending / Platform unavailable | Runtime | Retain report and retry; no fire-and-forget loss. |
| Source sequence gap | Runtime source / Platform ingestion | Hold/retry or surface explicit ingestion failure; never silently skip. |

A transport-level HTTP status or gRPC status does not replace the domain outcome. Each contract maps domain errors to transport responses without leaking unauthorized resource existence.

## 4. Identity, ordering and idempotency

Keep these identities separate:

- Human principal and initiating sponsor.
- Agent principal/sponsor attribution.
- Runtime service identity.
- Execution Host identity.
- Plugin-host identity.
- Work/dispatch identity.
- Execution/Step/attempt identity.
- Assignment/Lease/fencing identity.
- Runtime report/source-event identity.
- Platform receipt/Project cursor identity.
- Artifact content hash, Artifact version and Evidence digest.

Keep these clocks/orderings separate:

- Host-local ordinal: message deduplication only.
- Runtime source sequence: order within a Runtime source stream/Execution.
- Platform Project cursor: Project journal commit/replay order.
- Occurred-at, Runtime committed-at and Platform ingested-at: different timestamps.

Idempotency is scoped to the operation. A Work command key is not an Execution result identity; an Artifact hash is not an Approval identity; a Project cursor is not a Runtime source sequence.

## 5. Security and compatibility

- All product-to-product and Host-to-Runtime messages authenticate the source and audience.
- Scope is explicit and minimally attenuated.
- No secret values, private keys or access tokens appear in schemas or fixtures. Raw Authorization Contexts are not embedded in unrelated Events, logs or Evidence; those surfaces carry only the minimum authorized reference/digest.
- Unknown-field and enum handling is direction-specific and documented; Protobuf parser behavior alone is not the compatibility policy.
- Major-version and additive-change rules from ADR-0025/0083 apply. Package 0.x does not permit a breaking change within wire v1.
- Shared positive/negative/compatibility fixtures are consumed by every producer/consumer language. Stateful behavior also requires integration/fault tests.
- Exact transport, expiry/refresh values, retry intervals and payload size limits remain separate decisions. Signature/key lifecycle is specified in ADR-0092.

## 6. Contract authoring order

1. Trust Projection and Authorization Context.
2. Execution Dispatch, Execution Input Snapshot, Artifact Read Grant and Execution Configuration Snapshot.
3. `ExecutionResultReport`, `PlatformIngestionReceipt` and `ArtifactUploadGrant` (now schema-defined; semantic conformance remains).
4. Approval Request/Decision Reference and Worker v2 Assignment/Lease (now schema-defined; semantic conformance remains).
5. Event Envelope and Project journal ingestion.
6. Plugin Desired-State Snapshot and event subscription.
7. Delivery Loop control/report and ledger projection.
8. Governance Audit read contract.

The Platform trust/authorization, Execution Dispatch, Workflow/Execution Input/Configuration Snapshot, Artifact Read Grant, Runtime Result Report, Platform Ingestion Receipt, Artifact Upload Grant, Approval Request/Decision Reference and Worker v2 Assignment shapes are now defined in `packages/contracts`. Runtime report authentication, cross-envelope identity/digest checks, report/outbox replay, Platform receipt matching, Artifact byte verification, Approval decision enforcement and Assignment/Lease scope checks remain semantic conformance work. Runtime Event source-envelope refinements (Q78), plugin desired-state/host identity/host-function/event-subscription contracts (Q79), Delivery Loop control/report contracts (Q80) and Governance Audit read/retention contracts (Q81) remain subsequent Contracts work.
