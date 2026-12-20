# Amaru Cross-Product Contract Boundary Catalog

Status: **architecture inventory maintained under ADR-0083**. This document records the current contract artifacts and the gaps created or exposed by the Platform/Runtime split. The accepted logical envelope model and field-level design are in [Cross-Product Contract Envelope Design](CROSS_PRODUCT_CONTRACT_DESIGN.md), [ADR-0091](../adr/0091-cross-product-contracts-use-explicit-versioned-envelopes.md), [ADR-0092](../adr/0092-platform-authorization-contexts-use-ed25519-and-revocable-records.md) and [ADR-0095](../adr/0095-platform-owns-runtime-registration-and-versioned-trust-projections.md). It is not a wire-schema specification and does not authorize implementation.

## 1. Purpose and authority

The canonical contract source remains `packages/contracts` in the current Amaru monorepo. Contracts is the logical owner of schema shape, protocol definitions, compatibility policy, fixtures and release governance. The product that owns a domain remains authoritative for its meaning and behavior.

Apply the accepted boundaries:

- **Platform:** Organization/Project identity, Policy, Grants, Approval decisions, Work, Project journal/cursors, governance audit, Usage accounting, Artifact metadata/storage and durable Evidence capture.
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
| Worker / Execution Host protocol | `packages/contracts/proto/amaru/worker/v1/worker.proto`, `packages/contracts/proto/amaru/worker/v2/worker.proto` | Negotiated Protobuf majors `amaru.worker.v1` and `amaru.worker.v2` over WebSocket for remote Hosts and equivalent in-process transport for the embedded Host. |
| Provider protocol | `packages/contracts/schemas/provider/*.json` | `amaru.provider/v1`, JSON messages over stdio. Runtime is the semantic owner of Provider execution. |
| Shared fixtures | `packages/contracts/fixtures/` | Manifest-driven API, Event, Provider and Worker corpus; Go and TypeScript consumers validate the same fixtures. |
| Protobuf compatibility | `packages/contracts/buf.yaml`, `packages/contracts/baseline/worker-v1.binpb` | Buf v2, STANDARD lint and FILE breaking checks are present. The committed baseline is a draft snapshot until the first stable release. |

The package is currently versioned `0.x`. The package version is a maturity/release signal; it is not the wire major. The public HTTP and named schema families already use `v1`, and the Worker package is `amaru.worker.v1`.

## 3. Contract family inventory

| Contract family | Semantic owner | Existing artifacts | Boundary status and required work |
|---|---|---|---|
| Organization, Project and principals | Platform | `Project`, `ProjectList`, `Principal`, `Role`, Team schemas and Platform OpenAPI routes | Existing Platform domain/API shapes. Runtime must receive explicit canonical scope, never infer it from repository paths, labels or ambient configuration. |
| Policy, Grants and bounded authorization | Platform | `PolicyRequest`, `PolicyDecision`, `PolicyResource`, `Grant`, `GrantList`, `Principal`, `AuthorizationContext`, `PlatformSignature`, `PlatformSigningKey`, `PlatformTrustKeySet`, `RuntimeTrustProjection`, `RevocationEvent` | JSON Schema v1 envelopes and shape fixtures exist. Runtime must still verify JCS/Ed25519 signatures, audience/scope/time, key rotation and authorization revocation freshness; trust-key distribution endpoints and semantic conformance are not implemented. |
| Approval and execution gates | Platform decisions; Runtime gate state | `Approval`, `ApprovalDecisionRecord`, `ApprovalOccurrence`, `ApprovalGate`, `ApprovalRequirement`, `ApprovalRequest`, `ApprovalDecisionReference`, `DecideApproval`, Approval Events | Existing human decision shapes plus `ApprovalRequest` and signed `ApprovalDecisionReference` now define the cross-product request/decision binding. Runtime wait/resume remains Runtime state; it cannot create or edit Approval decisions. Work Item acceptance remains Platform-owned. |
| Project Work | Platform | `WorkPackage`, `WorkItem`, Create/Update schemas, Work keys/owners/status, WorkChanged Event | Work identity, versions, commands and Project ownership are Platform semantics. `workflowId` is a reference, not a revision pin. Runtime dispatch must carry a Platform-authorized Work reference and observed version; no direct Runtime Work write is allowed. |
| Workflow definition and immutable snapshot | Project definition source in Git; Platform resolves/trusts; Runtime executes | `Workflow`, `WorkflowId`, `WorkflowStep`, `WorkflowEdge`, `WorkflowSnapshot`, `ProjectRevisionProvenance`, `ExecutionInputSnapshot`, `ArtifactReadGrant`, `ExecutionDispatch`, `CreateWorkflow`, `UpdateWorkflow`, `RunWorkflow`, `CreateExecution` | WorkflowSnapshot preserves the active definition and committed/dirty source provenance. ExecutionDispatch binds either a Workflow Snapshot or a direct single-Step input snapshot, optional Work version/dependency eligibility, configuration snapshot, Authorization Context, operation and idempotency. Runtime must verify cross-envelope identity/digest consistency and consume each dispatch once. |
| Execution and Step Execution | Runtime | `Execution`, `ExecutionList`, `ExecutionState`, `StepExecution`, `StepState`, `ExecutionError`, `ExecutionEvidence`, `ExecutionResultReport`, `PlatformIngestionReceipt`, `CancelExecution` and related Events | Existing public/domain shapes predate the ownership split. Runtime becomes authoritative for live lifecycle and attempts under ADR-0087, including PostgreSQL persistence and restart recovery. Runtime reports an immutable Execution summary snapshot; Platform captures it as historical Evidence and references, not a mutable mirror of Runtime state. |
| Execution Host, Assignment and Lease | Platform enrollment/trust; Runtime operations | `worker/v1/worker.proto` and `worker/v2/worker.proto`: Hello/Welcome/challenge, Manifest, Offer, v1/v2 Assignment, Accept/RejectAttempt, Lease/Renew/Release/Revoked, StepEvents, Result/ResultAck, Cancel, SecretDelivery | ADR-0082 moves the operational endpoint, session, Assignment, Lease, fencing and result disposition to Runtime. v1 remains unchanged as legacy; ADR-0094 introduces v2 with canonical Project/Dispatch identity, snapshot digests and a required attenuated AssignmentAuthorization. Runtime must not send new Platform-dispatched work to v1 peers. Local and remote Hosts use the same v2 semantics. |
| Plugin package and component activation | Platform governance; Runtime non-UI execution; Experience UI | Plugin manifests and component targets are defined by ADR-0012/0021; the current package README lists the manifest schema as future work. Platform trust/enablement and Runtime activation require a versioned desired-state snapshot, plugin-host identity, host-function grants and event-subscription contract. |
| Execution configuration snapshot | Platform resolves; Runtime pins | `ExecutionConfigurationSnapshot`, `ExecutionConfigValue`, `SecretReference`, `ProjectRevisionProvenance` plus ADR-0039/0062/0090 | Immutable effective values, source revisions/digests, scope provenance, locked-key origin and explicit Organization/Project secret references are schema-defined and bound to Work/Workflow/Authorization Context. User preferences and Runtime operational configuration are excluded. |
| Provider execution | Runtime | `schemas/provider/{Describe,DescribeRequest,Manifest,Message,Request,RunRequest}.json`, `Provider` schemas | Provider protocol shape exists. Runtime owns invocation lifecycle and negotiation. Contracts must clarify capability negotiation, failure/replay semantics and how Provider output becomes a Runtime-validated result. |
| Artifact and Evidence | Platform capture/storage; Runtime produces inputs | `Artifact`, `ArtifactId`, `ArtifactReadGrant`, `ArtifactUploadGrant`, `ExecutionEvidence`, `EvidenceItem`, Worker `OutputRef` | ArtifactReadGrant authorizes Runtime retrieval of one immutable input Artifact version. ArtifactUploadGrant authorizes one exact Runtime output upload; ExecutionResultReport and PlatformIngestionReceipt define the authenticated, idempotent handoff and durable Platform capture acknowledgement. Platform verifies bytes before metadata commit. A Host must not write Platform Evidence, Artifact metadata or Project Events directly. |
| Usage | Platform accounting; Runtime/Host measurements | `UsageRecord`, `UsageReport`, `UsageSource`, `UsageRecorded`, Protobuf `UsageReport` | Measurement shapes and provenance exist. Runtime attaches Execution/Step/attempt identity to accepted Host measurements; Platform captures authoritative Usage records. Unknown measurement is not zero. |
| Project journal and operational events | Runtime produces operational facts; Platform owns Project journal/cursor | `EventBase`, `Event`, `EventList`, typed Events, `Frame`, Worker `StepEvents` | Project event envelope and replay cursor exist. Distinguish Worker ordinal, Runtime source sequence, Runtime report identity and Platform Project cursor. Runtime facts reach the journal only through authenticated, idempotent ingestion. |
| Governance audit | Platform | Some related Event schemas exist (`ApprovalEvent`, `GrantChanged`, `PolicyEvaluated`, `PlatformState`) | These do not constitute a complete governance-audit contract or read API. Define audit record references, actor/sponsor attribution, decision identity, access control and retention without treating the Project journal as the full audit. |
| Supervised Delivery Loop | Platform policy/governance ledger; Runtime orchestration | `DeliveryLoopRun`, `DeliveryLoopItem`, `DeliveryLoopLedger`, `DeliveryLoopDecision`, `DeliveryLoopDecisionEvent`, Event union, GET ledger operation | The read/ledger family exists. The removed `WorkPackage.deliveryLoop` property and removed `DeliveryLoopPolicy` schema mean opt-in/policy write commands are absent. Existing phase/run fields are Platform projections of Runtime facts, not the Runtime state machine. See ADR-0085 for exact reconciliation requirements. |

## 4. Cross-product flow gaps

| Flow | Producer → consumer | Existing basis | Missing or unresolved contract |
|---|---|---|---|
| Bounded authorization | Platform → Runtime | `AuthorizationContext`, `PlatformSignature`, `PlatformTrustKeySet`, Policy, Grant, Principal and Approval shapes; ADR-0078/0092 | Schema carries issuer/audience, explicit Project/Work/Workflow/operation/Capability/resource scope, Policy revision, Grant/Approval occurrence and Evidence digest references, validity and revocation epoch. Runtime signature/time/scope checks and bounded offline behavior still need semantic conformance tests. |
| Runtime trust | Platform → Runtime | `RuntimeTrustProjection`, `PlatformTrustKeySet`, `PlatformSignature`, `RevocationEvent` plus Organization/Worker enrollment concepts | ADR-0095 accepts Platform-owned Runtime/Host registration, audience-bound trust projections, ordered changes, contiguous watermarks and fail-closed handling. Signed complete snapshot/change envelopes and Runtime/Host/key/revocation record schemas now exist. Enrollment endpoints, machine-identity proof/credential format, authenticated delivery, numeric freshness/offline limits and cryptographic/semantic conformance remain open. |
| Execution dispatch | Platform → Runtime | `ExecutionDispatch`, `WorkflowSnapshot`, `ExecutionInputSnapshot`, `ExecutionConfigurationSnapshot`, `ArtifactReadGrant`, `AuthorizationContext`, WorkItem and WorkPackage | One signed dispatch schema supports Workflow and direct single-Step plans, with optional Work association. It binds exact plan/input/configuration snapshots, Authorization Context, Capability/resource scope, initiating principal, audience, validity and idempotency. Runtime one-time consumption and replay/revocation behavior still need conformance tests. |
| Execution result handoff | Runtime → Platform | `ExecutionResultReport`, `PlatformIngestionReceipt`, Worker Result, Execution/Step schemas, ADR-0079 | `ExecutionResultReport`, `PlatformIngestionReceipt`; Runtime identity authenticated at the product boundary, source stream/sequence, accepted-attempt disposition, outbox identity/fingerprint, captured record references and replay/conflict behavior. Semantic conformance remains. |
| Artifact/Evidence capture | Runtime → Platform | `ArtifactUploadGrant`, OutputRef, Artifact and Evidence shapes | `ArtifactUploadGrant` is schema-defined and binds one upload to one Runtime/Project/Execution/Step/attempt/Assignment and expected digest/size/media type. Exact transfer transport, byte verification, blob durability, Artifact version creation and Evidence completeness remain conformance/operations work. |
| Approval gate | Platform → Runtime | Approval and decision schemas | Decision reference bound to exact Execution occurrence, Evidence digest, scope, authority and validity; Runtime gate reference and resume semantics. |
| Host trust/session | Platform → Runtime → Host | Worker handshake and key proof | ADR-0095 separates administrative enrollment/trust from Runtime sessions and defines the trust projection/revocation semantics; ADR-0094 defines scoped Host Assignment authority. Challenge lifecycle, machine-identity proof details and end-to-end conformance remain open. |
| Runtime operational events | Runtime → Platform Project journal | Event union and Worker StepEvents | Runtime event identity/source sequence, authenticated report, ordering preservation, idempotent ingestion and Platform cursor assignment. |
| Delivery Loop control/read | Platform ↔ Runtime; clients read Platform | DeliveryLoopLedger GET and decision Event | Opt-in/policy, enable/pause/resume/cancel commands, control acknowledgement, dispatch reference, phase source/projection semantics and report receipt. |
| Governance audit | Platform → authorized audit consumers | Approval/Grant/Policy related Events | Dedicated audit contract/read model; Project journal is not sufficient. |
| Plugin activation/events | Platform → Runtime → plugin-host; plugin commands → Platform | Plugin manifest/permission decisions and Platform Project Event stream | Desired-state snapshot, plugin-host identity, component-scoped host functions, authorized event subscription/replay and command idempotency. |
| Execution configuration | Platform → Runtime | `ExecutionConfigurationSnapshot`, `ExecutionConfigValue`, `SecretReference`, `ProjectRevisionProvenance` | Schema-defined immutable snapshot, provenance, digest, locked-key origin and explicit secret references bound to dispatch/Execution. Runtime pinning and secret delivery remain implementation/conformance work. |

## 5. Known drift to resolve before schema changes

1. **Worker protocol endpoint:** corrected in this PR. `WORKER_PROTOCOL.md` and comments in `worker.proto` now identify Runtime as the protocol peer and Assignment/Lease/result authority; Platform remains the Host enrollment/trust authority.
2. **Worker event ordering:** Worker-local ordinals deduplicate messages; Runtime assigns a report-stream `sourceSequence` and a distinct per-Execution Event `executionSequence`; Platform assigns the Project journal cursor only after ingestion. Evidence maps the per-Execution sequence to its public `seq` without renumbering.
3. **Worker Assignment authority:** the current Protobuf Assignment lacks an explicit Project reference and bounded authorization envelope required by ADR-0078/0082. Grant identifiers alone are not an authorization context.
4. **Usage attribution:** corrected in this PR's protocol documentation/comments: Runtime attaches Execution/Step/attempt identity; Platform owns the durable Usage record and capture.
5. **Delivery Loop:** the ledger GET and schemas exist, but WorkPackage/UpdateWorkPackage reject the `deliveryLoop` property and no enable/control write operations are declared. The existing ledger's `restartRecoveries` description refers to a Platform restart, which is stale after Runtime ownership. See ADR-0085.
6. **Ownership metadata:** corrected in this PR: `packages/contracts/README.md` names Contracts as logical owner, with Platform/Runtime retaining semantic approval for their domains.
7. **Versioning guide:** corrected in this PR: `CONTRACT_VERSIONING.md` now follows ADR-0025/0083, rejects a pre-1.0 wire-breaking exception and documents the existing Buf configuration/baseline.
8. **Worker protocol guide:** corrected in PR #544: `WORKER_PROTOCOL.md` points to the canonical `.proto` and fixture corpus and no longer duplicates the stale schema excerpt.
9. **NATS Worker gateway placement:** ADR-0016's Worker-pool queue/gateway placement is partially amended by accepted ADR-0088. Platform NATS remains internal/client-event infrastructure; Runtime owns Host delivery.
10. **Plugin execution ownership:** accepted ADR-0089 moves non-UI plugin-host supervision to Runtime while Platform retains package trust/Grants and Experience hosts UI.
11. **Configuration resolution:** accepted ADR-0090 assigns Project/Organization resolution and immutable snapshot creation to Platform; Runtime pins the snapshot and cannot re-resolve ambient configuration.

## 6. Contract change workflow

For each family or cross-product flow:

1. The semantic owner writes the requirement, authority boundary, state ownership, failure behavior and security constraints.
2. Contracts identifies the canonical schema/protocol and checks whether an existing shape can be evolved without duplicating concepts.
3. Every affected producer and consumer reviews the direction-specific compatibility behavior, including strict unknown-field handling and enum evolution.
4. Update schema, OpenAPI/Protobuf, compatibility metadata, positive/negative/forward-compat fixtures and documentation together.
5. Validate the shared corpus in Go and TypeScript; run Protobuf lint/format/breaking checks where applicable.
6. Add producer/consumer integration tests for stateful semantics such as Lease fencing, outbox receipts, Approval binding, Work replay and Project cursor ordering. Schema validation alone is insufficient.
7. Record deprecation/release notes and do not release or adopt the contract until the relevant conformance gates pass.

No schema changes are made by this catalog. Trust/authorization, unified Execution Dispatch/input snapshots, Runtime Result Report, Platform Ingestion Receipt and Artifact Upload Grant schemas now exist in packages/contracts. Approval request/decision and Worker v2 Assignment attenuation schemas now exist. MachineKeyIdentity now needs to carry the Ed25519 public key and algorithm as well as its fingerprint; challenge/proof envelopes remain a Contracts follow-up under proposed ADR-0096. The next contract batch should prioritize Runtime Event source-envelope and Project journal ingestion conformance, including the source-to-public-Event projection and unknown-type policy (Q78).

## 7. Explicitly deferred

- Independent Contracts repository or deployment service.
- Exact transport, upload/resume protocol, payload-size limits and retention details for Result/Receipt/Artifact transfer; Governance Audit schemas/read API. Trust/authorization, Execution Dispatch/snapshot and result-handoff schemas exist, but cryptographic, cross-envelope digest, source ordering, report/receipt replay, Artifact byte verification and revocation behavior still need semantic conformance tests.
- Trust/revocation freshness values, offline windows, retry intervals, heartbeat thresholds and concurrency limits.
- Retention durations, tamper-evident audit storage and telemetry vendor.
- Provider sandbox/runtime implementation and new Provider capabilities.
- Generated SDK changes, schema code generation and CI/release automation beyond the existing package checks.

These require focused contract proposals or implementation decisions; this catalog does not silently choose them.
