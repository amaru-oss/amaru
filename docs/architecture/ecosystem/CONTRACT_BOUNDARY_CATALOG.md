# Amaru Cross-Product Contract Boundary Catalog

Status: **architecture inventory maintained under ADR-0083**. This document records the current contract artifacts and the gaps created or exposed by the Platform/Runtime split. It is not a wire-schema specification and does not authorize implementation.

## 1. Purpose and authority

The canonical contract source remains `packages/contracts` in the current Amaru monorepo. Contracts is the logical owner of schema shape, protocol definitions, compatibility policy, fixtures and release governance. The product that owns a domain remains authoritative for its meaning and behavior.

Apply the accepted boundaries:

- **Platform:** Organization/Project identity, Runtime and Host administrative registration/trust, Policy, Grants, Approval decisions, Work, Project journal/cursors, governance audit, Usage accounting, Artifact metadata/storage and durable Evidence capture.
- **Runtime:** Workflow execution, Execution/Step Execution state, Assignment/Lease, Execution Host sessions, Provider invocation, operational event facts and Delivery Loop orchestration.
- **Contracts:** canonical interface shapes, versioning, compatibility declarations, fixtures and conformance rules; no business logic or independent domain authority.
- **Experience/Brain:** consumers/advisors; neither creates authoritative domain state or authorization.

A contract's presence in `packages/contracts` does not prove that its endpoint is served, that a producer implements it, or that a consumer enforces its semantics. The package README currently states that there is no composed Platform public API and that the route guard has not been run against a real router.

## 2. Current contract formats and maturity

| Surface | Current canonical location | Current state |
|---|---|---|
| Platform HTTP API | `packages/contracts/openapi/openapi.yaml` | OpenAPI 3.1, `/v1`, 29 paths and 44 operations according to the package README. |
| Shared JSON shapes | `packages/contracts/schemas/*.json` | JSON Schema 2020-12, strict objects where `additionalProperties: false` is declared. |
| Project event stream | `packages/contracts/schemas/events/*.json` | Event frames and typed event union; `seq` is the Platform Project cursor. |
| Worker / Execution Host protocol | `packages/contracts/proto/amaru/worker/v1/worker.proto` | Protobuf `amaru.worker.v1` over WebSocket for remote Hosts and equivalent in-process transport for the embedded Host. |
| Provider protocol | `packages/contracts/schemas/provider/*.json` | `amaru.provider/v1`, JSON messages over stdio. Runtime is the semantic owner of Provider execution. |
| Shared fixtures | `packages/contracts/fixtures/` | Manifest-driven API, Event, Provider and Worker corpus; Go and TypeScript consumers validate the same fixtures. |
| Protobuf compatibility | `packages/contracts/buf.yaml`, `packages/contracts/baseline/worker-v1.binpb` | Buf v2, STANDARD lint and FILE breaking checks are present. The committed baseline is a draft snapshot until the first stable release. |

The package is currently versioned `0.x`. The package version is a maturity/release signal; it is not the wire major. The public HTTP and named schema families already use `v1`, and the Worker package is `amaru.worker.v1`.

## 3. Contract family inventory

| Contract family | Semantic owner | Existing artifacts | Boundary status and required work |
|---|---|---|---|
| Organization, Project and principals | Platform | `Project`, `ProjectList`, `Principal`, `Role`, Team schemas and Platform OpenAPI routes | Existing Platform domain/API shapes. Runtime must receive explicit canonical scope, never infer it from repository paths, labels or ambient configuration. |
| Policy, Grants and bounded authorization | Platform | `PolicyRequest`, `PolicyDecision`, `PolicyResource`, `Grant`, `GrantList`, `Principal`, `AuthorizationContext`, `AuthorizationRevocation`, `AssignmentAuthorization`, `PrincipalReference`, Policy/Grant Events | The logical context, revocation and Host attenuation schemas now exist under ADR-0088. Authenticated issuance/delivery, revocation-stream producer/recovery, signature/key profile and Runtime enforcement conformance remain. |
| Approval and execution gates | Platform decisions; Runtime gate state | `Approval`, `ApprovalDecisionRecord`, `ApprovalOccurrence`, `ApprovalGate`, `ApprovalRequirement`, `DecideApproval`, Approval Events | Human decision shapes exist. Define the cross-product Approval decision reference and exact occurrence/Evidence binding carried into Runtime. Runtime wait/resume remains Runtime state; it cannot create or edit Approval decisions. |
| Project Work | Platform | `WorkPackage`, `WorkItem`, Create/Update schemas, Work keys/owners/status, WorkChanged Event, `WorkDispatch`, `WorkDispatchReceipt` | Work identity, versions, commands and Project ownership remain Platform semantics. WorkDispatch now carries immutable Work Package/Item snapshots and versions plus an Authorization Context; Runtime returns a durable receipt. Runtime never writes Work state. |
| Workflow definition and immutable snapshot | Project definition source in Git; Platform resolves/trusts; Runtime executes | `Workflow`, `WorkflowId`, `WorkflowStep`, `WorkflowEdge`, `WorkflowSnapshot`, `CreateWorkflow`, `UpdateWorkflow`, `RunWorkflow`, `CreateExecution` | WorkflowSnapshot now pins Workflow ID/revision/definition hash, exact source content digest and clean/dirty/remote Git provenance. WorkDispatch carries the full snapshot; Runtime persists it and never re-resolves a mutable branch. WorkflowSnapshot enforces an active definition with at least one Step at dispatch; edge endpoints use the same slug grammar as Step IDs. |
| Execution and Step Execution | Runtime | `Execution`, `ExecutionList`, `ExecutionState`, `StepExecution`, `StepState`, `ExecutionError`, `ExecutionEvidence`, `RuntimeExecutionReport`, `PlatformIngestionReceipt`, `CancelExecution` and related Events | Runtime is authoritative for live lifecycle and attempts. StepExecution identity/attempt fields now link accepted Runtime reports to Platform Usage and Evidence. Platform keeps accepted report references and immutable historical snapshots, not a mutable mirror of Runtime state. |
| Execution Host, Assignment and Lease | Platform enrollment/trust; Runtime operations | `worker.proto`: Hello/Welcome/challenge, Manifest, Offer, Assignment with AssignmentAuthorization, Accept/RejectAttempt, Lease/Renew/Release/Revoked, StepEvents, Result/ResultAck, Cancel, SecretDelivery | ADR-0082 moves the operational endpoint, session, Assignment, Lease, fencing and result disposition to Runtime. ADR-0088's AssignmentAuthorization now maps to Protobuf Assignment fields 13–15, including explicit Project and Assignment identities. Required-presence, cross-field equality, expiry and Lease-fencing enforcement remain Runtime/Host conformance work. |
| Provider execution | Runtime | `schemas/provider/{Describe,DescribeRequest,Manifest,Message,Request,RunRequest}.json`, `Provider` schemas | Provider protocol shape exists. Runtime owns invocation lifecycle and negotiation. Contracts must clarify capability negotiation, failure/replay semantics and how Provider output becomes a Runtime-validated result. |
| Artifact and Evidence | Platform capture/storage; Runtime produces inputs | `Artifact`, `ArtifactId`, `ExecutionEvidence`, `EvidenceItem`, Worker `OutputRef`, `RuntimeExecutionReport`, `PlatformIngestionReceipt` | Runtime reports scoped upload references, claimed digests and Evidence completeness; Platform verifies bytes and commits Artifact/Evidence metadata before issuing a receipt. A Host must not write Platform Evidence, Artifact metadata or Project Events directly. |
| Usage | Platform accounting; Runtime/Host measurements | `UsageRecord`, `UsageReport`, `UsageSource`, `UsageRecorded`, Runtime report UsageCapture | Runtime carries UsageReport measurements with StepExecution/attempt attribution; Platform creates authoritative UsageRecord IDs and capture timestamps. UsageRecord objects are not authored by Runtime. Unknown measurement is not zero. |
| Project journal and operational events | Runtime produces operational facts; Platform owns Project journal/cursor | `EventBase`, `Event`, `EventList`, typed Events, `Frame`, Worker `StepEvents`, RuntimeExecutionReport, PlatformIngestionReceipt | Contracts now distinguish Runtime reportSequence, per-Execution Event sourceSequence/sourceEventId and Platform Project cursor. Receipt maps source Events to Project cursors; Runtime facts reach the journal only through authenticated, idempotent ingestion. |
| Governance audit | Platform | Some related Event schemas exist (`ApprovalEvent`, `GrantChanged`, `PolicyEvaluated`, `PlatformState`) | These do not constitute a complete governance-audit contract or read API. Define audit record references, actor/sponsor attribution, decision identity, access control and retention without treating the Project journal as the full audit. |
| Supervised Delivery Loop | Platform policy/governance ledger; Runtime orchestration | `DeliveryLoopRun`, `DeliveryLoopItem`, `DeliveryLoopLedger`, `DeliveryLoopDecision`, `DeliveryLoopDecisionEvent`, Event union, GET ledger operation | The read/ledger family exists. The removed `WorkPackage.deliveryLoop` property and removed `DeliveryLoopPolicy` schema mean opt-in/policy write commands are absent. Existing phase/run fields are Platform projections of Runtime facts, not the Runtime state machine. See ADR-0085 for exact reconciliation requirements. |

## 4. Cross-product flow gaps

| Flow | Producer → consumer | Existing basis | Missing or unresolved contract |
|---|---|---|---|
| Bounded authorization | Platform → Runtime | `AuthorizationContext`, `AuthorizationRevocation`; ADR-0078/0088 | Authenticated context issuance/delivery, revocation-stream production/recovery, cryptographic profile, numeric freshness/offline policy and Runtime enforcement conformance. |
| Runtime trust | Platform → Runtime | Accepted ADR-0087; `RuntimeTrustProjection`, `RuntimeTrustChange`, `RuntimeTrustRecord`, `HostTrustRecord`, `MachineKeyIdentity`, `TrustRevocation` | Schema shapes and ordering semantics exist. Enrollment proof-of-possession, authenticated delivery, issuer-key bootstrap/rotation, canonical public-key fingerprint encoding, numeric freshness/offline limits and Runtime endpoint conformance remain. |
| Work dispatch | Platform → Runtime → Platform | `WorkDispatch`, `WorkflowSnapshot`, `WorkDispatchReceipt`, `AuthorizationContext`; ADR-0081/0088/0089 | Runtime verifies the supplied Work/Package versions and snapshot references, Project scope, Workflow source/hash and dispatch-bound authority; dispatchId is idempotent. Runtime returns WorkDispatchReceipt only after durable Execution creation; receipt is not Work acceptance. |
| Execution result handoff | Runtime → Platform | `RuntimeExecutionReport`, `PlatformIngestionReceipt`, Worker Result, Execution/Step schemas; ADR-0079/0090 | Ordered per-Execution reports, stable Event identity/sequence, accepted-attempt attestation, Usage/Artifact/Evidence references, fingerprinted outbox identity and captured/rejected receipt. Schemas/fixtures exist; producer/consumer conformance remains. |
| Artifact/Evidence capture | Runtime → Platform | `RuntimeExecutionReport`, `PlatformIngestionReceipt`, OutputRef, Artifact and Evidence shapes | Upload references, claimed hash, Platform verification, durable Artifact versions, Evidence completeness and immutable historical snapshot are represented. Upload transport and producer/consumer conformance remain. |
| Approval gate | Platform → Runtime | Approval and decision schemas | Decision reference bound to exact Execution occurrence, Evidence digest, scope, authority and validity; Runtime gate reference and resume semantics. |
| Host trust/session | Platform → Runtime → Host | Accepted ADR-0082/0087/0088; Worker handshake, `HostTrustRecord`, `AssignmentAuthorization` | Separate administrative enrollment from Runtime session; complete challenge lifecycle and test required Assignment authority, audience checks, Lease-bound attenuation and revocation. |
| Runtime operational events | Runtime → Platform Project journal | Event union and Worker StepEvents | Runtime event identity/source sequence, authenticated report, ordering preservation, idempotent ingestion and Platform cursor assignment. |
| Delivery Loop control/read | Platform ↔ Runtime; clients read Platform | DeliveryLoopLedger GET and decision Event | Opt-in/policy, enable/pause/resume/cancel commands, control acknowledgement, dispatch reference, phase source/projection semantics and report receipt. |
| Governance audit | Platform → authorized audit consumers | Approval/Grant/Policy related Events | Dedicated audit contract/read model; Project journal is not sufficient. |

## 5. Known drift to resolve before schema changes

1. **Worker protocol endpoint:** corrected in this PR. `WORKER_PROTOCOL.md` and comments in `worker.proto` now identify Runtime as the protocol peer and Assignment/Lease/result authority; Platform remains the Host enrollment/trust authority.
2. **Worker event ordering:** reconciled by ADR-0090 and the new schemas: Runtime reportSequence and Event sourceSequence/sourceEventId are distinct from the Platform Project cursor; PlatformIngestionReceipt maps source Events to Project cursors.
3. **Worker Assignment authority:** resolved at the contract layer in this PR. Protobuf Assignment now carries explicit Project/Assignment identity and AssignmentAuthorization; Grant identifiers remain deprecated and are not authority. Runtime/Host required-presence, binding, expiry and fencing checks remain.
4. **Usage attribution:** corrected in this PR's protocol documentation/comments: Runtime attaches Execution/Step/attempt identity; Platform owns the durable Usage record and capture.
5. **Delivery Loop:** the ledger GET and schemas exist, but WorkPackage/UpdateWorkPackage reject the `deliveryLoop` property and no enable/control write operations are declared. The existing ledger's `restartRecoveries` description refers to a Platform restart, which is stale after Runtime ownership. See ADR-0085.
6. **Ownership metadata:** corrected in this PR: `packages/contracts/README.md` names Contracts as logical owner, with Platform/Runtime retaining semantic approval for their domains.
7. **Versioning guide:** corrected in this PR: `CONTRACT_VERSIONING.md` now follows ADR-0025/0083, rejects a pre-1.0 wire-breaking exception and documents the existing Buf configuration/baseline.
8. **Worker protocol guide:** corrected in the preceding contract PR: `WORKER_PROTOCOL.md` points to the canonical `.proto` and fixture corpus and no longer duplicates the stale schema excerpt.
9. **Workflow graph validation:** corrected in this PR: WorkflowEdge endpoints now accept the same author-chosen slug grammar as WorkflowStep IDs; WorkflowSnapshot rejects active definitions with zero Steps at dispatch, while the existing Workflow v1 schema remains additive-compatible.
10. **Work dispatch snapshot:** corrected in PR #557: WorkDispatch requires a Workflow ID, pins a full WorkflowSnapshot with source provenance and includes exact Work/Package versions and dispatch-bound Authorization Context.
11. **Runtime report and Evidence read provenance:** corrected in this PR: RuntimeExecutionReport/PlatformIngestionReceipt carry ordered source identity and capture references; ExecutionEvidence exposes Runtime report provenance, StepExecution identity and the separate Project cursor.

## 6. Contract change workflow

For each family or cross-product flow:

1. The semantic owner writes the requirement, authority boundary, state ownership, failure behavior and security constraints.
2. Contracts identifies the canonical schema/protocol and checks whether an existing shape can be evolved without duplicating concepts.
3. Every affected producer and consumer reviews the direction-specific compatibility behavior, including strict unknown-field handling and enum evolution.
4. Update schema, OpenAPI/Protobuf, compatibility metadata, positive/negative/forward-compat fixtures and documentation together.
5. Validate the shared corpus in Go and TypeScript; run Protobuf lint/format/breaking checks where applicable.
6. Add producer/consumer integration tests for stateful semantics such as Lease fencing, outbox receipts, Approval binding, Work replay and Project cursor ordering. Schema validation alone is insufficient.
7. Record deprecation/release notes and do not release or adopt the contract until the relevant conformance gates pass.

No schema changes are made by this catalog. WorkDispatch, WorkflowSnapshot, WorkDispatchReceipt, RuntimeExecutionReport and PlatformIngestionReceipt schemas/fixtures now exist. The next contract batch should prioritize Delivery Loop control and governance audit, then authenticated authorization transport and end-to-end Runtime/Host conformance.

## 7. Explicitly deferred

- Independent Contracts repository or deployment service.
- Authenticated transport/cryptographic envelope for Authorization Context and revocation; Delivery Loop control and governance audit contracts; producer/consumer conformance and composed endpoints for the existing report/receipt schemas.
- Trust/revocation freshness values, offline windows, retry intervals, heartbeat thresholds and concurrency limits.
- Retention durations, tamper-evident audit storage and telemetry vendor.
- Provider sandbox/runtime implementation and new Provider capabilities.
- Generated SDK changes, schema code generation and CI/release automation beyond the existing package checks.

These require focused contract proposals or implementation decisions; this catalog does not silently choose them.
