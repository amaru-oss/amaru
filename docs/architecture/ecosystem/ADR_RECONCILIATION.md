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
| [0015](../adr/0015-postgresql-is-the-only-database-bundled-in-compact-installs.md) | PostgreSQL is the only database engine; compact installs supervise a bundled server | **Partially amend** | Preserve PostgreSQL and the bundled compact server. ADR-0087 gives server lifecycle to the installation supervisor, keeps it alive across an individual Platform restart, and requires separate Platform/Runtime logical databases, roles and migrations. |
| [0016](../adr/0016-nats-jetstream-message-bus-embedded-in-compact-installs.md) | NATS JetStream is the Platform message bus, including Worker queues/gateway | **Partially amend** | Preserve Platform NATS for internal notifications and Project client-event fan-out. ADR-0088 removes Worker-pool Assignment queues and Runtime Execution event fan-out from Platform NATS; Runtime owns Host delivery and its own outbox. |
| [0042](../adr/0042-durable-execution-with-explicit-restart-semantics.md) (supersedes [0014](../adr/0014-durable-execution-on-own-state-machine-over-postgres.md)) | Platform-owned durable state machine in PostgreSQL, with explicit restart, idempotency and no-unsafe-replay semantics | **Adapt ownership; preserve execution guarantees** | ADR-0014 is already superseded by ADR-0042 and is historical, not a current decision. Accepted ADR-0087 moves the PostgreSQL-backed state machine, timers, Lease/recovery, source events and restart reconciliation to Runtime with an independent persistence boundary. Preserve durable transitions, transactional state/event/outbox, idempotency, fencing and interruption semantics. Project journal and durable Evidence/Artifact records remain Platform-owned under ADR-0074/0075, ADR-0069/0071 and ADR-0017. |
| [0024](../adr/0024-remote-worker-registration-identity-and-delivery.md) | Platform enrolls Workers, authenticates keys and delivers per-Lease credentials | **Adapt** | Platform owns administrative registration, identity, trust and revocation. Runtime owns connection sessions, availability, Assignments and Leases. Secret delivery crosses the boundary through an explicit secure contract. |
| [0028](../adr/0028-identity-local-accounts-oidc-and-opaque-tokens.md) | Human identity via local/OIDC accounts and revocable sessions; machine identities distinct | **Preserve / adapt** | Identity authority belongs to Platform. Runtime service identities and Host credentials must be audience- and scope-bound; no long-lived unrevocable bearer tokens. |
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
| Versioned contracts and compatibility | ADR-0004, ADR-0025, ADR-0047, ADR-0028, accepted ADR-0083/0091/0092, [Contract Boundary Catalog](CONTRACT_BOUNDARY_CATALOG.md), [Cross-Product Contract Design](CROSS_PRODUCT_CONTRACT_DESIGN.md) | Preserve major-version and additive-change rules; Contracts owns canonical schemas, fixtures, compatibility and release governance. ADR-0091 defines explicit trust/dispatch/report/receipt envelope semantics; the catalog and design doc inventory artifacts and required logical members. |
| Plugin extensibility and isolation | ADR-0005, ADR-0012, ADR-0019, ADR-0020, ADR-0021, ADR-0035, ADR-0040, ADR-0041, accepted ADR-0089 | Platform owns package/publisher trust, install/enablement and Grants; Runtime supervises non-UI plugin/Provider execution and plugin-host state; Experience hosts UI. Isolation tiers are preserved. ADR-0089 distinguishes the per-Organization supervisor identity from per-plugin-instance workload identity. The Cross-Product Contract Design inventories the logical desired-state, per-instance identity, host-function and event-subscription shapes; versioned schemas and fixtures are not yet present. Q79 retains issuer/verifier, credential lifecycle and event/host-function semantics. |
| Project configuration scopes | ADR-0039, ADR-0062, ADR-0081, accepted ADR-0090 | Platform resolves Organization/Project config and secret references into an immutable execution snapshot; Runtime pins it per Execution. Runtime deployment config remains product-scoped; User preferences are UI-only. |
| Rust Platform implementation architecture | ADR-0002, ADR-0008, ADR-0009, ADR-0015, ADR-0017, ADR-0042, ADR-0051, accepted ADR-0084 | Preserve one Platform domain across deployment models and a modular monolith. Rust re-derives bounded contexts and ports; Runtime execution is excluded. Framework, database adapter and migration-tool choices remain deferred. |
| Approval authority and execution gates | ADR-0006, ADR-0036, ADR-0037, ADR-0038, ADR-0048, accepted ADR-0080 | Preserve human-only, Evidence-bound Approval and standing-Grant semantics. Platform owns Approval records/Policy/approver authority; Runtime owns gate/wait/resume state. |
| Project, Work and Workflow revision ownership | ADR-0043, ADR-0070, ADR-0074, ADR-0076, accepted ADR-0081 | Preserve Git-backed Project definitions and Platform-owned Work/journal/acceptance. Platform resolves and authorizes the Workflow revision; Runtime pins the immutable snapshot per Execution. ADR-0085 separately assigns supervised Delivery Loop governance to Platform and orchestration to Runtime. |
| Runtime execution persistence and restart | ADR-0042, ADR-0044, accepted ADR-0087 | Runtime owns the PostgreSQL-backed Execution/Step state machine, timers, Leases, source events, outbox and restart reconciliation. Embedded Host recovery is immediate; remote Hosts retain valid Leases. |
| Event ordering and durability | ADR-0016, ADR-0042, ADR-0069, ADR-0071, ADR-0074, ADR-0075, accepted ADR-0079/0086/0088 | Preserve Platform-owned Evidence capture/read and Project journal/replay authority. Runtime commits source facts/outbox; Platform ingests idempotently, assigns Project cursors and captures durable Evidence. |
| Governance audit and operational events | ADR-0043, ADR-0074, ADR-0075, ADR-0079, accepted ADR-0086 | Platform owns governance audit and public Project journal; Runtime owns operational lifecycle facts. Contracts defines envelopes. Project journal is not the complete governance audit. |
| Supervised Delivery Loop | ADR-0043, ADR-0048, ADR-0076, ADR-0077, ADR-0080, ADR-0081, accepted ADR-0085 | Platform owns opt-in, Policy, sponsor, Approval, Work authority and governance ledger; Runtime owns orchestration phases, scheduling, recovery and side-effect coordination. Human promotion/merge only; no automatic merge. |
| Worker/Execution Host protocol and transport | ADR-0013, ADR-0016, ADR-0024, ADR-0029, accepted ADR-0082/0088/0095 | Preserve outbound connection, per-Host identity, Protobuf/WebSocket and per-Lease delivery. Platform owns Runtime/Host enrollment, key identity, scope restrictions and revocation; Runtime owns Host sessions, Assignments, Leases, fencing and protocol endpoint. ADR-0095 defines the versioned trust projection and fail-closed freshness/recovery semantics. |
| Artifacts, Evidence and data retention | ADR-0017, ADR-0069, ADR-0071, ADR-0022, ADR-0050, ADR-0062, Security Model | Preserve Platform-owned Artifact identity/version/storage and durable Evidence capture/read authority. Runtime produces content and evidence inputs; retention/redaction must be explicit. |
| Local deployment and clients | ADR-0002, ADR-0003, ADR-0010, ADR-0018, ADR-0045 | Preserve local-first simplicity and client parity while allowing Platform/Runtime co-location |

## 4. Accepted architecture decisions and remaining work before implementation

1. **Ecosystem product topology** — accepted ADR-0077 defines product boundaries, independent lifecycle, deployment modes and co-location.
2. **Platform–Runtime trust and authorization context** — accepted ADR-0095 defines Runtime registration, Host trust projection, ordered revocation and fail-closed freshness/recovery; ADR-0078 defines bounded action authority and ADR-0092 specifies signed envelopes and revocable issuance records. Numeric freshness/offline limits and machine-identity challenge/proof contracts remain open; Q74 tracks the enrollment/session proof boundary, Q76 tracks cross-product transport and peer authentication, and Q77 tracks Runtime audience selection. Q75 tracks Runtime report-stream partition/gap semantics.
3. **Authority and Approval ownership** — accepted ADR-0080 allocates Platform Approval records/Policy/approver authority and Runtime gate/wait/resume state while preserving Evidence-bound decisions and standing-Grant semantics.
4. **Project and operational data ownership** — accepted ADR-0081 fixes Project/Work authority and Workflow snapshot pinning.
5. **Event and audit ownership** — accepted ADR-0086 separates Platform governance audit/Project journal from Runtime operational facts; authorized audit reads, retention and tamper-evident storage remain deferred under Q81.
6. **Cross-product result and Evidence handoff** — accepted ADR-0079 defines Runtime transactional outbox, Platform idempotent capture, Artifact transfer, acknowledgement, replay, stale-attempt fencing, Project cursor ordering and Evidence completeness/read consistency. Proposed ADR-0098/0099 refine Project journal ingestion and historical Evidence reads; they remain proposals pending human approval. Q78 tracks the missing Runtime-source-to-public-Event projection contract; Q79–Q81 track the deferred plugin, Delivery Loop and Governance Audit contract families.
7. **Assignment and Execution Host boundary** — accepted ADR-0082 assigns Host enrollment/trust to Platform and operational Host sessions, Assignments, Leases and fencing to Runtime.
8. **Contracts governance** — accepted ADR-0083 assigns canonical schemas, compatibility, fixtures and release governance to Contracts; exact schemas and tooling remain follow-up work.
9. **Rust implementation architecture** — accepted ADR-0084 establishes modular-monolith, dependency, persistence and testing constraints; specific frameworks and adapters remain deferred.
10. **Delivery Loop authority and migration** — accepted ADR-0085 assigns Platform governance/ledger and Runtime orchestration; exact control/ack/report contracts and Amaru-owned verification remain before implementation under Q80.
11. **Durable Execution and restart recovery** — accepted ADR-0087 assigns the PostgreSQL-backed state machine, Lease/recovery and restart semantics to Runtime; Platform retains Work/Approval/Evidence/Project journal authority.
12. **NATS and Host delivery boundary** — accepted ADR-0088 preserves Platform NATS for Platform internals/client Events and moves Host delivery/Assignment queues to Runtime; Platform–Runtime and Runtime–Host transport/authentication remain open under Q76.
13. **Plugin execution ownership** — accepted ADR-0089 assigns package trust/install/Grants to Platform, non-UI execution to Runtime and UI hosting to Experience; plugin-host identity, desired-state, host-function and event-subscription contracts remain open under Q79.
14. **Configuration scope resolution** — accepted ADR-0090 assigns Organization/Project resolution and immutable execution snapshots to Platform; Runtime pins them and owns only its deployment/operational configuration.
15. **Cross-product contract envelope model** — accepted ADR-0091 defines explicit trust, authorization, dispatch, result, receipt, Artifact, Event, plugin and Delivery Loop envelopes; ADR-0093 consolidates the dispatch shape. Exact schemas and transport remain Contracts work.
16. **Authorization context signing and revocation** — accepted ADR-0092 specifies JCS-canonicalized detached Ed25519 signatures, Platform-side revocable issuance records, trusted key rotation and bounded offline validation.
17. **Execution Dispatch and immutable inputs** — accepted ADR-0093 makes Platform-issued Execution Dispatch a signed, idempotent, revocable envelope with Workflow/single-Step plan variants, optional Work association, exact input/configuration snapshots and Authorization Context. Platform selection of the exact registered Runtime audience remains open under Q77.
18. **Worker protocol compatibility and Assignment scope** — accepted ADR-0094 keeps v1 unchanged and introduces a negotiated v2 Assignment carrying canonical Project/Dispatch scope, snapshot digests and Runtime-attenuated Host authority; Runtime cannot downgrade new Platform-dispatched work to v1.

### Proposed follow-up ADRs — not accepted

The following proposals refine the accepted architecture but do not change its status until explicit human approval:

- **ADR-0096 — Machine identity enrollment and proof of possession:** proposes separate Runtime/Host enrollment and operational-session proofs. The machine key schema now includes public-key material in the stacked contract follow-up, but challenge/proof envelopes and numeric freshness/rotation policy remain open (Q74).
- **ADR-0097 — Execution Dispatch as the sole Platform–Runtime authority:** clarifies the existing ADR-0093 unified dispatch boundary and rejects a parallel Work Dispatch authority. It does not replace transport selection (Q76); proposed ADR-0101 addresses Runtime audience selection (Q77), pending approval.
- **ADR-0098 — Platform Project Journal ingestion:** proposes Runtime outbox ingestion and Platform cursor assignment without cross-product foreign keys/transactions. Source Event projection and migration/backfill remain open (Q72/Q78); proposed ADR-0100 addresses report-stream ordering (Q75), pending approval.
- **ADR-0099 — Evidence reads from Platform-captured Runtime snapshots:** proposes historical, immutable Platform-captured Evidence reads without live Runtime queries. DTO field allowlisting/redaction, Step identity mapping and compatibility with ADR-0071 remain open (Q73). 
- **ADR-0100 — Per-Execution Runtime report streams:** proposes stable per-Execution report stream identity/sequence, isolated gaps and independent Event ordering; pending approval (Q75). 
- **ADR-0101 — Stable Runtime audience selection:** proposes static Platform-owned Organization/Project placement before dispatch signing, with explicit dispatch replacement semantics; pending approval (Q77).

## 5. Technology and interface-contract reconciliation

The following proposals apply the product-owner's clarified implementation direction without changing product/service ownership:

| Proposed ADR | Existing decisions / source | Proposed treatment |
|---|---|---|
| [0104](../adr/0104-rust-is-the-target-language-for-amaru-backend-services.md) — Rust backend language | ADR-0084; legacy Go services and tooling | **Propose cross-ecosystem baseline.** Rust applies to Amaru-owned Platform, Runtime, Brain and Environment Host backend components. ADR-0084 remains Platform-specific; independent products do not become one Rust monolith. Go remains behavioral/migration evidence, not the target backend. |
| [0105](../adr/0105-openapi-is-the-canonical-contract-for-http-apis.md) — OpenAPI | ADR-0004, ADR-0025, ADR-0047, ADR-0083; existing OpenAPI 3.1 corpus | **Extend contract governance.** Every supported HTTP integration API needs a maintained OpenAPI specification and Rust/TypeScript conformance. JSON Schema, Protobuf and native protocol specifications remain authoritative for non-HTTP contracts. |
| [0106](../adr/0106-event-integration-is-broker-neutral-and-outbox-backed.md) — Event integration | ADR-0016, ADR-0079, ADR-0088, ADR-0091 | **Clarify broker boundary.** Keep NATS as Platform infrastructure under existing ADRs; preserve outbox/inbox and explicit delivery semantics. Do not require a broker for standalone Runtime or assume Platform NATS is the Platform↔Runtime transport. |
| [0107](../adr/0107-desktop-and-general-purpose-cli-surfaces-are-deferred.md) — Client delivery scope | ADR-0003, ADR-0010, ADR-0018 | **Defer delivery, retain evaluation.** Web remains current with TypeScript/React, shadcn/ui and Tailwind. Tauri and a general-purpose CLI are future options; preserve required lifecycle/operator commands. |

These are proposed dispositions only. Existing accepted ADR status remains unchanged until explicit human approval. ADR-0018's Tauri technical evaluation is retained while its former M8 delivery commitment is proposed for deferral.

## 6. Acceptance rule

Do not mark an ADR superseded merely because this document recommends it. The architecture review should produce explicit ADRs with:
- exact prior decision being replaced or amended;
- rationale and alternatives;
- migration impact on code, contracts and issues;
- compatibility and security implications;
- testable acceptance criteria;
- explicit product-owner decision.
