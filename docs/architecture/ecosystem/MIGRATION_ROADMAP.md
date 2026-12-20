# Amaru Ecosystem Migration Roadmap

Status: **proposed sequence**. This is a dependency-aware plan for review, not a commitment to dates or a bulk backlog rewrite.

## 1. Strategy

Do not start by creating every repository or porting the Go Platform to Rust. First agree on authority and data ownership, then freeze inter-product contracts, then migrate responsibilities and implementation.

The current amaru repository is the source of product requirements, accepted ADRs, contract assets, migration provenance and partial Go implementation. It should remain the architecture and migration source until product/repository strategy is explicitly accepted.

## 2. Phases and gates

### Phase 0 — Architecture foundation (this PR)

**Goal:** make the target model reviewable against the legacy architecture.

Deliverables:
- Legacy Architecture Assessment.
- Target Ecosystem Architecture.
- Legacy Capability Mapping.
- ADR Reconciliation.
- Migration Roadmap.

Exit gate:
- Product owner reviews product boundaries and responsibility matrix.
- Open questions are acknowledged and prioritized.
- No legacy ADR is silently treated as superseded.

### Phase 1 — Architecture decisions

**Goal:** establish accepted authority boundaries and testable architecture constraints. This decision gate is complete; detailed wire contracts and implementation verification remain later gates.

The authority decisions for this phase are accepted and indexed:
1. Product topology and deployment/co-location (ADR-0077).
2. Platform–Runtime identity, trust and authorization context (ADR-0078).
3. Approval and consequential-action ownership (ADR-0080).
4. Project/Work/Workflow/Execution data ownership (ADR-0081).
5. Operational events and governance audit (ADR-0086).
6. Cross-product result/Evidence/Event handoff (ADR-0079).
7. Assignment, Lease and Execution Host boundary (ADR-0082).
8. Contracts governance and versioning (ADR-0083).
9. Rust Platform modular-monolith architecture (ADR-0084).
10. Supervised Delivery Loop governance and Runtime orchestration (ADR-0085).
11. Durable Execution state, PostgreSQL persistence and restart recovery (ADR-0087).
12. NATS and Host delivery boundary (ADR-0088).
13. Plugin package governance and target-specific execution ownership (ADR-0089).
14. Configuration scope ownership and immutable Execution snapshots (ADR-0090).
15. Cross-product trust/dispatch/report/receipt envelope semantics (ADR-0091).
16. Authorization-context signing, Platform key trust and revocation epochs (ADR-0092).
17. Runtime registration, Host trust projection and ordered trust revocation (ADR-0095).
18. Unified signed Execution Dispatch, optional Work association, immutable inputs and one-time Runtime consumption (ADR-0093).
19. Worker v2 major with canonical Project scope and attenuated Assignment authority; v1 remains unchanged (ADR-0094).

Exit gate:
- Each critical authority boundary has one owner.
- Each cross-product flow has a contract owner and failure semantics.
- Security, revocation and offline behavior are explicit.
- Accepted ADRs are indexed and cross-linked.

### Phase 2 — Legacy capability and backlog decomposition

**Goal:** translate ownership into executable work without duplicating or losing existing commitments.

Actions:
- Review existing issues and native dependencies against accepted ADRs.
- Split mixed issues into Platform authority, Runtime enforcement/operation and Contracts schema tasks.
- Preserve closed issues and historical PR evidence.
- Reuse existing epics where their scope remains valid; create tasks only for genuine gaps.
- Add repository/project labels only after repository ownership is formalized.

Exit gate:
- Every in-scope capability has one owner and a traceable issue.
- Existing issues are not duplicated or bulk-moved.
- Dependency branches and integration-PR rules are respected.

### Phase 3 — Contracts-first boundary

**Goal:** define minimum stable Platform↔Runtime and Runtime↔Host interfaces. Use the [Cross-Product Contract Boundary Catalog](CONTRACT_BOUNDARY_CATALOG.md) as the inventory and [Cross-Product Contract Envelope Design](CROSS_PRODUCT_CONTRACT_DESIGN.md) for logical members and failure semantics. Avoid creating parallel schemas for existing families.

Initial security schema batch now exists in packages/contracts: PlatformSignature, PlatformSigningKey, PlatformTrustKeySet, RuntimeTrustProjection, RuntimeTrustChange, RuntimeTrustRecord, HostTrustRecord, MachineKeyIdentity, TrustRevocation, AuthorizationContext and RevocationEvent. These schemas validate structure only; signature verification, trust bootstrap, revocation freshness and offline enforcement require Runtime/Platform conformance tests. Accepted ADR-0093 now defines one signed Execution Dispatch with Workflow/single-Step plan variants, optional Work association, immutable input/configuration snapshots, one-time Runtime consumption and pre-consumption revocation. The current Contracts batches define unified Execution Dispatch, immutable input/configuration snapshots, Artifact Read Grant, Runtime Result Report, Platform Ingestion Receipt, Artifact Upload Grant, ApprovalRequest, ApprovalDecisionReference and Worker v2 Assignment authority. The result-report schema now distinguishes Runtime report-stream ordering from per-Execution Event ordering; Project journal ingestion must preserve both and assign a separate Platform cursor. Runtime Event source-envelope and Project journal ingestion semantic conformance remain required, including the explicit source-to-public-Event projection (Q78). The report-stream partition/gap policy is open under Q75; Platform–Runtime transport is open under Q76; Platform selection of the exact Runtime audience is open under Q77.

Initial contract families, in dependency order:
- Principal and Organization scope.
- Platform-issued Authorization Context, Policy/Grant/Approval references and Runtime trust projection, signed with JCS/Ed25519 and backed by revocable issuance records (ADR-0092).
- Runtime registration identity, Host trust projection and ordered trust revocation under ADR-0095. Signed snapshot/change envelopes and Runtime/Host/key/revocation record schemas now exist; machine key records include the Ed25519 public key and its fingerprint. Machine-identity enrollment challenge/proof envelopes, authenticated delivery and numeric freshness/offline policy remain required Contracts/operational decisions (Q74).
- Plugin package manifest/trust, desired-state activation, per-component authority, plugin-host identity and authorized event subscription.
- Immutable Execution Configuration Snapshot, scope provenance, digest, secret references and Execution Dispatch binding (ADR-0090/0093).
- Unified Execution Dispatch for Workflow and direct single-Step plans, optional Work version/dependency eligibility, immutable Workflow/Input snapshots and Artifact Read Grants (ADR-0093).
- Execution Dispatch, accepted Runtime Result Report, Runtime outbox identity, Platform Ingestion Receipt and Artifact Upload Grant are now schema-defined; conformance must prove durable Artifact/Evidence capture acknowledgement.
- Execution Host handshake, Assignment, Lease, heartbeat, cancellation, fencing and Result acknowledgement.
- Approval gate/decision reference bound to exact occurrence and Evidence digest.
- Delivery Loop enable/control commands, policy snapshot, phase/report, side-effect identity and governance ledger references.
- Governance audit references, Runtime operational events, Project journal ingestion, correlation, source ordering and Project cursor/watermark.
- Provider invocation/negotiation, Usage measurement and Artifact reference contracts.

Exit gate:
- Schemas have positive, negative and compatibility fixtures.
- Unknown-field and version behavior is explicit.
- Go and Rust consumers validate the same fixtures.
- No contract requires shared database access.

### Phase 4 — Amaru Platform in Rust

**Goal:** implement governance authority independently of execution coordination.

Recommended first vertical slice:
1. Organization/Instance and principal identity.
2. Membership, fixed roles and separation of duties.
3. Plugin package/publisher trust, manifest validation and component enablement.
4. Project/Trust registration and deterministic Project configuration resolution.
5. Policy and Grant evaluation as a pure deterministic domain function.
6. Bounded authorization context and immutable Execution Configuration Snapshot issuance.
7. Approval authority and immutable decision records.
8. Governance audit records and authorized read model.

Implementation guidance:
- Start with a small Rust workspace; create crates only for real dependency boundaries.
- Keep domain logic pure and independent from database, network and identity-provider adapters.
- Define persistence/transaction boundaries before selecting detailed schema.
- Avoid making Platform a synchronous authorization proxy for every Runtime operation.
- Keep machine identity, human identity and Runtime identity distinct.
- Build contract-conformance tests before expanding the API surface.
- Platform issues desired-state and config snapshots; it does not start/supervise non-UI plugin code.

Exit gate:
- Platform can register/trust a Runtime, govern a principal/action/scope and issue bounded authorization context.
- Revocation and expiry behavior is tested.
- Governance mutations and audit records are atomic.
- No Workflow engine, Assignment scheduler or Worker process execution has been added to Platform.

### Phase 5 — Amaru Runtime boundary and implementation

**Goal:** make Runtime the sole owner of operational execution.

Actions:
- Inventory services/platform coordinator, execution state, event, Artifact, Worker and Provider code.
- Decide what can be reused as behavior/reference versus what must be redesigned.
- Define Runtime-owned execution persistence and event production. Preserve Platform-owned Work state, Project journal, Artifact metadata/storage and durable Evidence capture under accepted ADRs unless separately superseded.
- Implement durable Workflow/Execution lifecycle, Assignment and Lease semantics, including Runtime-owned PostgreSQL persistence and restart reconciliation under ADR-0087.
- Implement the supervised Delivery Loop controller and idempotent side-effect reconciliation under ADR-0085.
- Implement local Execution Host using the same contract as remote Hosts.
- Integrate Platform authorization context, immutable Execution Configuration Snapshots and secret delivery. Runtime Host delivery must not depend on Platform NATS (ADR-0088).
- Supervise non-UI plugin components and plugin-host processes under ADR-0089; Platform retains package trust and desired-state authority.
- Preserve crash, idempotency, fencing and no-unsafe-replay invariants; integrate Runtime-produced facts with Platform-owned Evidence and Artifact capture.

Exit gate:
- Local and remote Host paths pass the same contract suite.
- Runtime cannot execute beyond its bounded authorization context.
- Platform unavailability, Policy revocation and Runtime restart have explicit tested behavior.
- Results are submitted by Runtime as Evidence inputs; Platform owns durable Evidence capture under ADR-0069/0071. Evidence is not itself authority or human acceptance.

### Phase 6 — Brain and Experience integration

**Goal:** introduce optional intelligence and cross-product human workflows after authoritative APIs are stable.

Actions:
- Brain consumes explicit context and returns versioned recommendations with provenance.
- Runtime and Platform remain responsible for validating and acting on recommendations.
- Experience combines Platform governance views and Runtime operational views through public APIs.
- Keep Runtime Console in Runtime until standalone Experience has a real release/ownership case.
- Experience hosts UI plugin components in its sandbox; it never hosts non-UI plugin code or owns plugin grants.

Exit gate:
- Disabling Brain does not break authorization or execution.
- Replacing Experience does not move authoritative state.
- Human Approval and audit remain available through supported APIs.

### Phase 7 — Repository and release separation

**Goal:** extract products only when ownership and lifecycle are proven.

Suggested order:
1. Keep amaru as Platform's initial home, after its scope is narrowed.
2. Keep amaru-light as Runtime's initial home, preserving Runtime Console.
3. Extract Contracts when multiple products need independently versioned releases.
4. Extract Brain and Experience when contracts and release cadence are stable.
5. Extract Execution Host only when protocol, security model and operations justify independent ownership.
6. Create SDK/CLI repositories only when external consumers and release needs justify them.

Exit gate:
- Each repository has maintainers, release/version policy, CI, security ownership and contribution rules.
- Cross-repository dependency and compatibility policy is documented.
- No product depends on another product's private database or source internals.

## 3. Critical dependency order

~~~text
Target boundaries
      |
Accepted ADRs
      |
Capability / issue decomposition
      |
Contracts and fixtures
      |
Platform governance slice
      |
Runtime execution slice
      |
Brain + Experience integration
      |
Repository extraction and independent releases
~~~

Platform and Runtime can be developed in parallel after their authority contracts are stable, but neither should invent the shared protocol independently.

## 4. Rust Platform starter workspace — illustrative only; constraints are accepted in ADR-0084

One possible starting shape is:

~~~text
amaru-platform/
  Cargo.toml
  crates/
    platform-domain/
    platform-application/
    platform-ports/
    platform-adapters/
    platform-api/
  migrations/
  contracts/
  tests/
  docs/
~~~

This tree is illustrative, not an approved directory or crate plan. ADR-0084 requires a small modular monolith and says to begin with bounded-context modules; create crates only when a real compile-time, testing or reuse boundary justifies them.

Do not copy the old Go package tree mechanically. Re-derive bounded contexts and ports from accepted Platform responsibilities. In particular, do not include the Workflow engine, Execution coordinator, Assignment scheduler or Worker OS layer in Rust Platform. Preserve Platform ownership of Project Work state, the Project journal, Artifact metadata/storage and durable Evidence capture unless separately superseded.

## 5. Risks and mitigations

| Risk | Mitigation |
|---|---|
| Legacy ADRs silently conflict with target architecture | Explicit superseding/amending ADRs before implementation |
| Platform becomes central online dependency for every Runtime action | Bounded authorization context, local validation, explicit high-risk online checks |
| Runtime becomes an authority source for organizational permissions | Platform remains source of Policy, Grants and human identity |
| Contracts becomes a dumping ground for shared code | Contracts contains schemas/protocols/fixtures only |
| Premature repository and service sprawl | Keep modular products and current repos until independent lifecycle is justified |
| Rust rewrite recreates old mixed boundaries | Capability mapping and ADR acceptance precede code |
| Existing issue/PR evidence is lost during migration | Decompose and link; never bulk-close or replace historical issues |
| Approval and secret semantics weaken across boundaries | Dedicated security ADRs and adversarial contract tests |

## 6. Immediate next steps

1. Treat ADR-0077 (product topology) and ADR-0078 (Platform–Runtime authorization context) as accepted; resolve only their explicitly deferred protocol and operational parameters in Contracts.
2. Treat ADR-0079 (cross-product result/Evidence/Event handoff) as accepted; define its versioned report, receipt and Event envelopes in Contracts.
3. Treat ADR-0080 (Approval authority and Runtime execution gates) as accepted; define its versioned request and signed decision references in Contracts.
4. Treat Project/Work ownership and immutable Workflow snapshot semantics as accepted in ADR-0081, and unified Execution Dispatch as accepted in ADR-0093. The dispatch and snapshot schemas now exist; continue with Delivery Loop contracts and semantic conformance.
5. Treat Host/Assignment/Lease ownership as accepted in ADR-0082 and Contracts governance as accepted in ADR-0083. ADR-0094 accepts Worker v2 as the scope-complete major; its Assignment/Lease and attenuated authorization schemas, plus Approval request/decision references, now exist. Runtime must not downgrade Platform-dispatched work to v1.
6. Treat Rust Platform architecture constraints as accepted in ADR-0084. Select frameworks, database adapter and migration tooling only through focused evidence-based decisions.
7. Treat supervised Delivery Loop ownership and behavior as accepted in ADR-0085; define its contracts and Amaru-owned verification before implementation.
8. Treat event/audit ownership as accepted in ADR-0086; define event envelopes, retention and tamper-evidence decisions where required.
9. Proceed to Phase 2 capability/backlog decomposition and Phase 3 Contracts-first interface design. Do not begin implementation merely because the architecture ADRs are accepted.
