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
11. Runtime registration and audience-bound trust projection (ADR-0087).
12. Authorization Context, ordered revocation and per-Assignment attenuation (ADR-0088).
13. Version-pinned Work dispatch, immutable Workflow snapshots and durable Runtime receipts (ADR-0089).
14. Ordered Runtime Execution reports, Platform ingestion receipts and historical Evidence provenance (ADR-0090).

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

**Goal:** define minimum stable Platform↔Runtime and Runtime↔Host interfaces. Use the [Cross-Product Contract Boundary Catalog](CONTRACT_BOUNDARY_CATALOG.md) as the inventory and avoid creating parallel schemas for existing families.

Initial contract families, in dependency order:
- Principal and Organization scope.
- Authorization Context / Policy Decision reference and Runtime trust projection (logical schemas and fixtures exist under ADR-0087/0088).
- Runtime registration and identity.
- Project reference, authorized Work dispatch and immutable Workflow snapshot (WorkDispatch, WorkflowSnapshot and WorkDispatchReceipt schemas/fixtures exist under ADR-0089; endpoint and producer/consumer implementation remain).
- RuntimeExecutionReport, PlatformIngestionReceipt, source Event ordering, Usage/Artifact/Evidence references and historical Evidence provenance (schemas/fixtures exist under ADR-0090; endpoint and producer/consumer implementation remain).
- Delivery Loop enablement/control, policy snapshot, phase/report, side-effect identity and governance ledger references.
- Governance audit references, Runtime operational events, Project journal ingestion, correlation, ordering and receipts.
- Assignment, Lease, heartbeat, cancellation and fencing.
- Approval request/decision reference and Evidence digest.
- Delivery Loop enablement/control, policy snapshot, phase/report, side-effect identity and governance ledger references.
- Governance audit references, Runtime operational events, Project journal ingestion, correlation, ordering and receipts.
- Assignment, Lease, heartbeat, cancellation and fencing.
- Approval request/decision reference and Evidence digest.
- Artifact Reference and Evidence descriptor, including durable-upload acknowledgement.

Exit gate:
- Schemas have positive, negative and compatibility fixtures.
- Unknown-field and version behavior is explicit.
- Go and Rust consumers validate the same fixtures.
- No contract requires shared database access.

### Phase 4 — Amaru Platform in Rust

**Goal:** implement governance authority independently of execution coordination.

Recommended first vertical slice:
1. Organization/Instance and principal identity.
2. Membership and fixed roles.
3. Runtime registration and trust.
4. Policy and Grant evaluation as a pure deterministic domain function.
5. Bounded Authorization Context issuance/validation and ordered authorization revocation publication.
6. Approval authority and immutable decision records.
7. WorkDispatch issuance, authorization binding and WorkDispatchReceipt ingestion/reconciliation.
8. RuntimeExecutionReport ingestion, ordered Event capture, Artifact verification, Usage/Evidence persistence and PlatformIngestionReceipt issuance.
9. Governance audit events.

Implementation guidance:
- Start with a small Rust workspace; create crates only for real dependency boundaries.
- Keep domain logic pure and independent from database, network and identity-provider adapters.
- Define persistence/transaction boundaries before selecting detailed schema.
- Avoid making Platform a synchronous authorization proxy for every Runtime operation.
- Keep machine identity, human identity and Runtime identity distinct.
- Build contract-conformance tests before expanding the API surface.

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
- Accept WorkDispatch, validate its Work/Package snapshots and Authorization Context, persist the immutable WorkflowSnapshot and create an idempotent WorkDispatchReceipt in the Runtime outbox.
- Persist RuntimeExecutionReport records in a per-Execution ordered outbox; include stable Event source identities, accepted-result attestation, UsageReport, Artifact upload and Evidence completeness references. Reconcile PlatformIngestionReceipt before marking the outbox delivered.
- Implement durable Workflow/Execution lifecycle, Assignment and Lease semantics, including dispatch idempotency and exact WorkflowSnapshot recovery.
- Implement the supervised Delivery Loop controller and idempotent side-effect reconciliation under ADR-0085.
- Implement local Execution Host using the same contract as remote Hosts.
- Integrate Platform Authorization Context, revocation stream and secret delivery; enforce AssignmentAuthorization on every Host path.
- Preserve the Platform-owned Evidence/Usage/Artifact and Project journal capture boundary; Runtime reports facts and never writes Platform records directly.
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

1. Treat ADR-0077 (product topology), ADR-0078 (Platform–Runtime authorization context), ADR-0087 (Runtime/Host trust distribution) and ADR-0088 (context, revocation and Assignment attenuation) as accepted; resolve only their explicitly deferred protocol and operational parameters in Contracts.
2. Treat ADR-0079 (cross-product result/Evidence/Event handoff) as accepted; define its versioned report, receipt and Event envelopes in Contracts.
3. Treat ADR-0080 (Approval authority and Runtime execution gates) as accepted; define its versioned request and decision references in Contracts.
4. Treat Project/Work ownership and immutable Workflow snapshot semantics as accepted in ADR-0081. Define the remaining Project dispatch envelope and Delivery Loop contracts in Contracts.
5. Treat Host/Assignment/Lease ownership as accepted in ADR-0082, Contracts governance in ADR-0083, Runtime/Host trust distribution in ADR-0087, Authorization Context/attenuation in ADR-0088, Work dispatch in ADR-0089 and Runtime report/receipt in ADR-0090. Complete enrollment/proof-of-possession, authenticated context/revocation delivery, producer/consumer conformance and Delivery Loop control contracts.
6. Treat Rust Platform architecture constraints as accepted in ADR-0084. Select frameworks, database adapter and migration tooling only through focused evidence-based decisions.
7. Treat supervised Delivery Loop ownership and behavior as accepted in ADR-0085; define its contracts and Amaru-owned verification before implementation.
8. Treat event/audit ownership as accepted in ADR-0086; define event envelopes, retention and tamper-evidence decisions where required.
9. Continue Phase 3 Contracts-first interface design with Work dispatch, immutable Workflow snapshot, Runtime result/report and Platform receipt, Delivery Loop control, Approval/Evidence references and governance audit. Do not begin product implementation merely because the architecture ADRs and initial schemas are accepted.
