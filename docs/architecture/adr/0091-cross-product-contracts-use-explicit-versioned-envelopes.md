---
title: Cross-product contracts use explicit trust, dispatch, report and receipt envelopes
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0091. Cross-product contracts use explicit trust, dispatch, report and receipt envelopes

## Context

Accepted ADRs define the product authority boundaries and durable behavior, but the current contract inventory shows that several cross-product interfaces are absent or still reflect the former single-Platform execution model.

- Platform issues bounded authorization and owns Work/Approval/configuration authority ([ADR-0078](0078-platform-issued-bounded-authorization-context.md), [ADR-0080](0080-platform-owns-approval-decisions-runtime-owns-execution-gates.md), [ADR-0081](0081-platform-project-work-ownership-and-runtime-workflow-snapshots.md), [ADR-0090](0090-platform-resolves-configuration-runtime-pins-execution-snapshots.md)).
- Runtime owns Execution/Host/Lease/plugin execution and operational source facts ([ADR-0082](0082-runtime-owns-execution-host-assignment-and-lease.md), [ADR-0087](0087-runtime-owns-durable-execution-and-restart-recovery.md), [ADR-0089](0089-platform-governs-plugins-runtime-executes-non-ui-components.md)).
- Runtime reports accepted results through a durable outbox; Platform captures Evidence, Usage, Artifact metadata and Project journal facts and returns a durable receipt ([ADR-0079](0079-runtime-result-handoff-to-platform-evidence-and-project-journal.md)).
- Contracts owns canonical interface definitions and compatibility governance ([ADR-0083](0083-contracts-owns-cross-product-schemas-and-governance.md)).

A shared database, ambient context, direct Host-to-Platform write or synchronous Platform authorization proxy would violate these decisions. The missing interfaces must make authority, scope, identity, ordering, idempotency and failure behavior explicit before wire schemas or implementation are written. The supporting [Cross-Product Contract Envelope Design](../ecosystem/CROSS_PRODUCT_CONTRACT_DESIGN.md) records the logical members, validation rules and error outcomes.

## Decision

Every cross-product operation uses an explicit, versioned contract envelope that identifies its authority owner, producer, consumer, scope, immutable references, validity and replay semantics. The initial logical envelope families are:

1. Platform Runtime Trust Projection.
2. Platform Authorization Context.
3. Platform Work Dispatch and immutable Execution Configuration Snapshot.
4. Platform Approval Decision Reference.
5. Runtime Assignment/Lease to Execution Host.
6. Runtime Execution Result Report and Platform Ingestion Receipt.
7. Platform Artifact Upload Grant.
8. Platform Project Event Envelope and Governance Audit Reference.
9. Platform Plugin Desired-State Snapshot and authorized event subscription.
10. Delivery Loop control/report and governance-ledger references.

The semantic requirements below are accepted. Authorization/trust envelope signing is specified by ADR-0092. Exact field names, serialization, endpoint paths and transport binding remain Contracts work and must not be inferred from this ADR.

### 1. Trust and authorization are separate envelopes

- **Runtime Trust Projection** answers whether a Runtime identity is enrolled, enabled, trusted and allowed to serve the specified Organization/Instance and permitted Project/Host scope. It carries a trust revision/revocation epoch and bounded freshness. It is not permission to perform a particular Work action.
- **Authorization Context** answers which principal/sponsor, Organization, Project, Work/Workflow occurrence, Capabilities/resources and operations are authorized under a specific Policy revision and validity window. It carries Grant/Approval references where required and an audience bound to Runtime.
- Runtime authenticates its own product identity and validates the Trust Projection independently from validating the Authorization Context. A trusted Runtime does not gain unrestricted Project authority.
- A Host, plugin-host or Provider receives only an attenuated Assignment/component/operation scope. It never receives the full Runtime Trust Projection, a broad Platform session or a reusable Organization-wide credential.
- Human principal, sponsor, Agent, Runtime identity, Execution Host identity and plugin-host identity remain distinct. A machine identity cannot stand in for a human approver.

### 2. Work Dispatch binds the exact immutable execution inputs

A Platform-issued Work Dispatch binds:

- Canonical Organization and Project identity.
- Work Package and Work Item identity plus the expected Work version.
- Dependency/eligibility result and the authorized operation to perform.
- Workflow identity, immutable revision and content digest.
- Execution Configuration Snapshot identity/digest and scope provenance.
- Initiating principal and human sponsor attribution where applicable.
- Authorization Context reference, Policy revision and validity.
- Stable dispatch identity/idempotency and expiry.

Platform validates Work eligibility, dependency state, Project trust, Policy and expected version before issuing the dispatch. Runtime validates the exact binding and pins the Workflow/configuration snapshots to each Execution. A stale Work version is a Platform command conflict; Runtime must not silently execute a newer version or re-resolve mutable Project configuration.

### 3. Approval references are immutable and occurrence-bound

A Platform Approval Decision Reference identifies the Approval record, human approver, decision, exact occurrence, Work/Execution scope, Evidence digest, applicable Policy/authority revision and validity. Runtime may use it to release or maintain its durable gate only when the occurrence and Evidence digest match.

A reference does not allow Runtime or an Agent to create, edit or reinterpret an Approval. A changed head, occurrence or Evidence digest requires a new applicable decision. Standing Grants remain distinct from per-occurrence Approvals.

### 4. Runtime Assignment attenuates authority to one Host attempt

The Runtime Assignment/Lease contract binds one Execution/Step occurrence and attempt to one authenticated Host, Project, Workflow/configuration snapshot, Lease identity, fencing token and expiry. It carries only the minimum inputs, secret references and attenuated Capability authority needed for that attempt.

Runtime owns Assignment selection, Lease lifecycle, fencing, cancellation and result disposition. Host-local message ordinals are deduplication hints, not authoritative Execution or Project sequence numbers. A stale Lease result is rejected by Runtime before an outbox report is created.

### 5. Runtime Result Report and Platform Ingestion Receipt are distinct

The Runtime Result Report is emitted only after Runtime has durably committed the accepted result disposition, Execution state transition and outbox entry. It identifies:

- Stable report identity and payload fingerprint.
- Authenticated Runtime source identity, source stream and source sequence.
- Execution, Step, attempt, Work/dispatch and immutable Workflow/configuration snapshot references, plus the immutable Execution summary/state snapshot required for historical Evidence capture.
- Accepted result disposition and bounded result/error data.
- Artifact, Usage and Evidence input references/measurements.
- Ordered operational Event facts and correlation/causation references.
- Source committed-at time, distinct from occurrence and Platform ingestion time.

Platform authenticates the Runtime, derives authoritative Project/Organization scope, validates source ordering and fingerprint, verifies Artifact durability, and atomically captures its own Evidence/Usage/Artifact metadata/Project journal records with an Ingestion Receipt.

The receipt identifies the exact report/fingerprint and the durable Platform records/cursor it committed. An identical replay returns the original receipt; a conflicting fingerprint is rejected. Runtime marks its outbox delivered only after validating the matching durable receipt. A rejected report is not represented as a successful receipt.

Runtime result acceptance is not Platform Evidence capture, and neither is Work acceptance. Evidence-dependent Approval/Work gates wait for the required Platform receipt.

### 6. Artifact upload is scoped to Runtime and Platform capture

Platform issues a short-lived Artifact Upload Grant or equivalent delegated upload capability scoped to Organization/Project, Execution/attempt, expected content hash/size/media type and expiry. Runtime mediates the upload; a Host never writes directly to Platform Artifact/Evidence endpoints.

Platform verifies content and makes the blob durable before committing Artifact metadata. The blob hash, Artifact version and Evidence digest are separate identities. An orphan blob after failed metadata commit is reconcilable; a committed dangling reference is not acceptable.

The storage adapter remains governed by ADR-0017. Exact multipart/resume, URL and upload protocol fields remain Contracts/storage work.

### 7. Event identity and ordering are not interchangeable

- Runtime assigns source identity and source sequence for its operational facts.
- Host-local ordinals deduplicate Host messages only.
- Platform assigns the Project journal cursor when it commits an ingested Event.
- Governance Audit records are Platform-owned and are not inferred from the Project journal.
- Correlation/causation IDs link facts but do not create a shared transaction or global causal order.
- Wall-clock timestamps are informational and never replace source sequence, Lease fencing, report identity or Project cursor.

### 8. Idempotency identities are scoped by operation

Do not reuse one generic idempotency key for unrelated layers:

- Platform Work command identity is scoped to the caller/Organization/Project/command.
- Work Dispatch identity is stable across duplicate delivery of that dispatch.
- Runtime Execution/Step/Capability idempotency is tied to the exact occurrence and retry semantics.
- Runtime Result Report identity is paired with a payload fingerprint.
- Operational Event identity is scoped to source product/stream/sequence and fingerprint.
- Artifact identity is content-addressed by verified content hash, while Artifact version identity records provenance.
- Plugin command identity is scoped to the plugin instance, Organization/Project, operation and input fingerprint.

Each consumer documents retention and conflict behavior. An identical retry returns the original outcome; a conflicting reuse never overwrites an accepted fact.

### 9. Transport neutrality and versioning

- This ADR does not choose HTTP/JSON, gRPC/Protobuf, WebSocket or NATS for the Platform↔Runtime control/report boundary. Signed trust/authorization payloads use JCS canonicalization and detached Ed25519 signatures under ADR-0092.
- Platform NATS remains Platform infrastructure and is not implicitly the Runtime transport under ADR-0088.
- Existing Worker Host protocol remains Protobuf over WebSocket; Provider protocol remains its versioned JSON protocol; Platform public APIs remain OpenAPI/HTTP. Their transport choices do not automatically dictate internal product integration.
- Contracts defines each envelope in the canonical package, specifies direction-specific unknown-field/enum behavior, compatibility and conformance fixtures, and reviews every affected producer/consumer.
- ADR-0025/0083 major-version and additive-change rules apply. Package 0.x does not create a wire-compatibility exception.
- No product may read another product's database, tables, filesystem internals or unversioned in-process structs as a cross-product contract.

### 10. Implementation sequence

Contracts should define and validate the envelope families in this dependency order:

1. Runtime Trust Projection and Authorization Context.
2. Work Dispatch and Execution Configuration Snapshot.
3. Runtime Result Report, Platform Ingestion Receipt and Artifact Upload Grant.
4. Approval Decision Reference and Host Assignment/Lease attenuation.
5. Runtime Event source envelope and Platform Project Event ingestion.
6. Plugin Desired-State Snapshot, plugin-host identity and authorized event subscription.
7. Delivery Loop enable/control/report and governance-ledger projection.
8. Governance Audit read/reference contracts and remaining Usage/Artifact extensions.

The order is a dependency plan, not authorization to implement runtime behavior. Each schema change requires positive/negative/compatibility fixtures and producer/consumer conformance before release.

## Consequences

- Contracts has a coherent semantic model for the missing Platform↔Runtime envelopes and can evolve existing Work, Worker, Evidence, Delivery Loop and Event schemas without creating parallel authorities.
- Platform remains the only authority for Policy, Work, Approval, configuration resolution, governance audit, Project journal, Usage accounting and durable Evidence/Artifact capture.
- Runtime remains the only authority for Execution state, Host/Lease operations, plugin execution, result acceptance and operational source ordering.
- Transport, exact field names, endpoint composition, numeric expiry/refresh bounds, retry intervals and retention windows remain deferred; signature/key lifecycle follows ADR-0092.
- No schema, fixture, API, Protobuf field, implementation code, database migration or deployment manifest is changed by this ADR.

## Alternatives considered

- **Use ambient context or infer scope from repository paths, Host labels or process environment.** Rejected because authority and Project scope must be explicit and verifiable.
- **Use one generic token for Runtime, Host, plugin-host and human principals.** Rejected because each identity has a distinct audience and authority.
- **Let Runtime update Work/Approval directly.** Rejected because Platform owns those decisions and records.
- **Let Hosts report directly to Platform.** Rejected because Runtime must validate Assignment/Lease fencing and accepted attempt disposition first.
- **Use one shared database or shared unversioned Go/Rust structs.** Rejected because it couples product lifecycles and bypasses Contracts governance.
- **Select NATS as the transport simply because Platform already uses it.** Rejected because ADR-0088 keeps Platform NATS within Platform; cross-product transport requires its own evidence and decision.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19 under the explicit instruction to continue reviewing, accepting or amending architecture decisions. Acceptance covers the logical envelope families, authority/identity separation, dispatch/result/receipt semantics and dependency order. Exact schemas and transport remain deferred to Contracts.
