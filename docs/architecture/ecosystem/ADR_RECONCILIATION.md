# ADR Reconciliation

Status: **maintained reconciliation**. Accepted ADRs remain authoritative except where an accepted superseding or amending ADR explicitly changes their scope.

## 1. Reconciliation vocabulary

- **Preserve** — decision remains compatible with the target model.
- **Adapt** — core intent remains, but product ownership, interfaces or enforcement placement changes.
- **Supersede** — old decision assumes an architecture that the target model replaces.
- **Open** — evidence is insufficient or a product/technical choice remains unresolved.

These labels are recommendations for review; they do not change ADR status.

## 2. Priority ADRs

| ADR | Existing accepted decision | Proposed treatment | Rationale / required follow-up |
|---|---|---|---|
| [0002](../adr/0002-one-platform-multiple-deployment-models.md) | One Platform, one domain model and contracts across local, self-hosted and Cloud deployments | **Adapt / supersede in part** | Preserve deployment parity, but the ecosystem now contains multiple products. Define how Platform and Runtime deploy together or independently without divergent domain logic. |
| [0003](../adr/0003-desktop-is-a-client.md) | Desktop is a client; it does not own execution state | **Preserve / adapt** | Extend to all Experience clients. Clients use Platform and Runtime APIs; no client owns authoritative state. |
| [0009](../adr/0009-modular-monolith-platform-with-separate-worker-role.md) | Platform is a modular monolith; Worker is a separate role and may be embedded | **Supersede** | Platform/Runtime product boundary is absent. Keep modularity and avoid premature microservices, but place execution coordination and Worker lifecycle under Runtime. |
| [0042](../adr/0042-durable-execution-with-explicit-restart-semantics.md) (supersedes [0014](../adr/0014-durable-execution-on-own-state-machine-over-postgres.md)) | Platform-owned durable state machine in PostgreSQL, with explicit restart, idempotency and no-unsafe-replay semantics | **Adapt ownership; preserve execution guarantees** | ADR-0014 is already superseded by ADR-0042 and is historical, not a current decision. Move the execution state machine and its execution-event lifecycle to Runtime; preserve durable transitions, timers, transactional state/event handling, idempotency, fencing and interruption semantics. The separate Project journal and durable Evidence/Artifact records remain Platform-owned under ADR-0074/0075, ADR-0069/0071 and ADR-0017. Re-evaluate Runtime persistence in a Runtime-specific ADR rather than assuming a direct port. |
| [0024](../adr/0024-remote-worker-registration-identity-and-delivery.md) | Platform enrolls Workers, authenticates keys and delivers per-Lease credentials | **Adapt** | Platform owns administrative registration, identity, trust and revocation. Runtime owns connection sessions, availability, Assignments and Leases. Secret delivery crosses the boundary through an explicit secure contract. |
| [0028](../adr/0028-identity-local-accounts-oidc-and-opaque-tokens.md) | Human identity via local/OIDC accounts and revocable sessions; machine identities distinct | **Preserve / adapt** | Identity authority belongs to Platform. Runtime service identities and Host credentials must be audience- and scope-bound; no long-lived unrevocable bearer tokens. ADR-0087 defines Platform registration and versioned trust distribution. |
| [0036](../adr/0036-approvals-bind-to-evidence-and-gate-work.md) | Human Approval is bound to Evidence and gates consequential work | **Adapt** | Platform owns approver eligibility and authoritative decision/audit record. Runtime owns execution wait, occurrence association and revalidation before dispatch/use. |
| [0037](../adr/0037-one-policy-evaluates-capabilities-grants-and-approvals.md) | One Policy function evaluates principal, capability, scope and context | **Adapt** | Platform owns Policy and Grants. Runtime enforces bounded, versioned authorization context locally. Define when online reauthorization is mandatory. |
| [0038](../adr/0038-roles-teams-and-separation-of-duties.md) | Fixed Organization roles, Teams and per-gate separation of duties | **Preserve / adapt** | Keep roles, Team membership and human-only approval authority in Platform. Runtime receives verified claims needed to enforce a gate. |
| [0043](../adr/0043-project-definitions-in-git-teams-and-operational-state-in-platform.md) | Project definitions live in Git; Teams and operational state live in Platform | **Partially amend** | Move only authoritative Execution and Step Execution state to Runtime. Preserve Git-backed definitions, Platform-owned Teams, Work/Work Package state, Project journal, Approvals, Grants, trust decisions, delivery-loop ledgers, Usage, Artifact metadata and secrets. Any later transfer of these retained Platform responsibilities needs a separate superseding ADR and migration plan. |
| [0047](../adr/0047-migrate-the-prototype-protocol-into-packages-contracts.md) | Adapt predecessor protocol into versioned packages/contracts with provenance and fixtures | **Preserve / expand** | Contracts becomes shared interoperability authority. Extend to Platform↔Runtime and Host contracts; do not move business logic. |
| [0049](../adr/0049-adapt-the-prototype-domain-and-ports-into-services-platform.md) | Adapt selected predecessor domain and ports into services/platform | **Supersede as migration target** | Existing Go code remains a source asset/reference, but mixed execution and governance responsibilities must be decomposed before Rust reimplementation. |
| [0052](../adr/0052-adapt-the-prototype-execution-manager-into-the-execution-coordinator.md) | Adapt predecessor coordinator into the Platform Execution coordinator | **Supersede as ownership decision** | Coordinator and durable execution state machine become Runtime-owned. Preserve lifecycle behavior and tests where valid; do not port them into Rust Platform. |
| [0055](../adr/0055-write-policy-grants-and-project-trust-in-amaru-with-the-prototype-as-reference.md) | Rewrite Policy, Grants and Project trust against Amaru's accepted model | **Preserve / adapt** | Keep Platform as authority owner; separate Runtime enforcement and per-Assignment use. Fresh implementation rather than copying predecessor logic remains valid. |

## 3. Current treatment and remaining decisions

| Area | Existing ADRs / sources | Current treatment |
|---|---|---|
| Versioned contracts and compatibility | ADR-0004, ADR-0025, ADR-0047, accepted ADR-0083, [Contract Boundary Catalog](CONTRACT_BOUNDARY_CATALOG.md) | Preserve major-version and additive-change rules; Contracts owns canonical schemas, fixtures, compatibility and release governance. Runtime negotiates Runtime-owned Worker/Provider protocols. The catalog inventories existing artifacts and cross-product gaps. |
| Plugin extensibility and isolation | ADR-0005, ADR-0012, ADR-0019, ADR-0020, ADR-0021, ADR-0040, ADR-0041 | Runtime owns plugin lifecycle/host; Platform owns trust/grants; Contracts owns manifest/protocol shapes |
| Project configuration scopes | ADR-0039 | Adapt so Platform Policy ceilings and Runtime execution configuration cannot be confused |
| Rust Platform implementation architecture | ADR-0002, ADR-0008, ADR-0009, ADR-0015, ADR-0017, ADR-0042, ADR-0051, accepted ADR-0084 | Preserve one Platform domain across deployment models and a modular monolith. Rust re-derives bounded contexts and ports; Runtime execution is excluded. Framework, database adapter and migration-tool choices remain deferred. |
| Approval authority and execution gates | ADR-0006, ADR-0036, ADR-0037, ADR-0038, ADR-0048, accepted ADR-0080 | Preserve human-only, Evidence-bound Approval and standing-Grant semantics. Platform owns Approval records/Policy/approver authority; Runtime owns gate/wait/resume state. |
| Project, Work and Workflow revision ownership | ADR-0043, ADR-0070, ADR-0074, ADR-0076, accepted ADR-0081 | Preserve Git-backed Project definitions and Platform-owned Work/journal/acceptance. Platform resolves and authorizes the Workflow revision; Runtime pins the immutable snapshot per Execution. Accepted ADR-0089 defines WorkDispatch, WorkflowSnapshot and durable WorkDispatchReceipt, including version-checked Platform reconciliation. ADR-0085 separately assigns supervised Delivery Loop governance to Platform and orchestration to Runtime. |
| Runtime Execution reports and ingestion receipts | ADR-0069, ADR-0071, ADR-0074, ADR-0079, accepted ADR-0090 | Runtime emits fingerprinted, ordered transaction reports with source Event identity, accepted-attempt attestation, UsageReport, Artifact upload and Evidence references. Platform atomically captures Evidence/Usage/Artifact metadata and Project journal facts, returns a durable receipt, and owns the historical Evidence read snapshot and Project cursor. |
| Work dispatch and immutable Workflow snapshot | ADR-0043, ADR-0070, ADR-0076, ADR-0079, ADR-0081, ADR-0088, accepted ADR-0089 | Platform sends immutable Work Package/Item snapshots with versions, Git-pinned WorkflowSnapshot and dispatch-bound Authorization Context. Runtime creates Execution and returns an idempotent receipt; Platform alone reconciles Work state and never treats Execution success as Work acceptance. |
| Event ordering and durability | ADR-0016, ADR-0042, ADR-0069, ADR-0071, ADR-0074, ADR-0075, accepted ADR-0079 | Preserve Platform-owned Evidence capture/read and Project journal/replay authority. Runtime commits source facts/outbox; Platform ingests idempotently, assigns Project cursors and captures durable Evidence. |
| Governance audit and operational events | ADR-0043, ADR-0074, ADR-0075, ADR-0079, accepted ADR-0086 | Platform owns governance audit and public Project journal; Runtime owns operational lifecycle facts. Contracts defines envelopes. Project journal is not the complete governance audit. |
| Supervised Delivery Loop | ADR-0043, ADR-0048, ADR-0076, ADR-0077, ADR-0080, ADR-0081, accepted ADR-0085 | Platform owns opt-in, Policy, sponsor, Approval, Work authority and governance ledger; Runtime owns orchestration phases, scheduling, recovery and side-effect coordination. Human promotion/merge only; no automatic merge. |
| Runtime registration and trust distribution | ADR-0028, ADR-0078, ADR-0082, accepted ADR-0087 | Platform registers and revokes Runtime identities and Host trust; Runtime consumes an audience-bound, versioned snapshot/change stream with contiguous ordering and bounded freshness. ADR-0087 and the initial trust schemas now define the contract shape. Trust is not authorization. |
| Authorization Context and revocation | ADR-0028, ADR-0036/0037/0038/0048, ADR-0078, ADR-0080, accepted ADR-0088 | Platform issues a scoped context only after Policy/Approval requirements are satisfied; Runtime validates locally, consumes an ordered revocation stream and attenuates authority to one Host Assignment/Lease. AssignmentAuthorization now maps to the Worker Protobuf contract; cryptographic transport and numeric freshness remain deferred. |
| Worker/Execution Host protocol and transport | ADR-0013, ADR-0024, ADR-0029, accepted ADR-0082/0087 | Preserve outbound connection, per-Host identity, Protobuf/WebSocket and per-Lease delivery. Platform owns Host enrollment/trust; Runtime owns Host sessions, Assignments, Leases, fencing and protocol endpoint. |
| Artifacts, Evidence and data retention | ADR-0017, ADR-0069, ADR-0071, ADR-0022, ADR-0050, ADR-0062, Security Model | Preserve Platform-owned Artifact identity/version/storage and durable Evidence capture/read authority. Runtime produces content and evidence inputs; retention/redaction must be explicit. |
| Local deployment and clients | ADR-0002, ADR-0003, ADR-0010, ADR-0018, ADR-0045 | Preserve local-first simplicity and client parity while allowing Platform/Runtime co-location |

## 4. Accepted architecture decisions and remaining work before implementation

1. **Ecosystem product topology** — accepted ADR-0077 defines product boundaries, independent lifecycle, deployment modes and co-location.
2. **Platform–Runtime trust and authorization context** — accepted ADR-0078 defines bounded context, audience, expiry, revocation, offline behavior and high-risk online checks; exact freshness parameters remain contract/operations work.
3. **Authority and Approval ownership** — accepted ADR-0080 allocates Platform Approval records/Policy/approver authority and Runtime gate/wait/resume state while preserving Evidence-bound decisions and standing-Grant semantics.
4. **Project and operational data ownership** — accepted ADR-0081 fixes Project/Work authority and Workflow snapshot pinning.
5. **Event and audit ownership** — accepted ADR-0086 separates Platform governance audit/Project journal from Runtime operational facts; retention and tamper-evident storage remain deferred.
6. **Cross-product result and Evidence handoff** — accepted ADR-0079 defines Runtime transactional outbox and Platform idempotent capture; accepted ADR-0090 defines RuntimeExecutionReport, PlatformIngestionReceipt, source/report ordering, capture references and Evidence read-model provenance.
7. **Assignment and Execution Host boundary** — accepted ADR-0082 assigns Host enrollment/trust to Platform and operational Host sessions, Assignments, Leases and fencing to Runtime.
8. **Contracts governance** — accepted ADR-0083 assigns canonical schemas, compatibility, fixtures and release governance to Contracts; exact schemas and tooling remain follow-up work.
9. **Rust implementation architecture** — accepted ADR-0084 establishes modular-monolith, dependency, persistence and testing constraints; specific frameworks and adapters remain deferred.
10. **Delivery Loop authority and migration** — accepted ADR-0085 assigns Platform governance/ledger and Runtime orchestration; exact contracts and Amaru-owned verification remain before implementation.
11. **Runtime and Host trust distribution** — accepted ADR-0087 makes Platform the registration/revocation authority and requires Runtime to consume a versioned, audience-bound trust projection; credential mechanics and freshness values remain deferred.
12. **Authorization Context and attenuation** — accepted ADR-0088 defines Platform-issued context, an ordered authorization revocation stream and Runtime-issued per-Assignment authority; cryptographic representation and numeric expiry remain deferred.
13. **Work dispatch and immutable Workflow snapshots** — accepted ADR-0089 defines version-pinned Work/Package snapshots, Git source provenance, dispatch-bound authorization, Runtime acceptance receipts and Platform-only Work state reconciliation.
14. **Runtime report and Evidence capture contract** — accepted ADR-0090 defines report/receipt identities, per-Execution report and Event ordering, Artifact/Usage/Evidence references and the historical Evidence read-model provenance.

## 5. Acceptance rule

Do not mark an ADR superseded merely because this document recommends it. The architecture review should produce explicit ADRs with:
- exact prior decision being replaced or amended;
- rationale and alternatives;
- migration impact on code, contracts and issues;
- compatibility and security implications;
- testable acceptance criteria;
- explicit product-owner decision.
