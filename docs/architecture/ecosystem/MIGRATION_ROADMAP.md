# Amaru Ecosystem Migration Roadmap

Status: **proposed sequence**. This is a dependency-aware plan for review, not a commitment to dates or a bulk backlog rewrite.

## 1. Strategy

Do not start by creating every repository or porting the Go Platform to Rust. First agree on authority and data ownership, then freeze inter-product contracts, then migrate responsibilities and implementation.

The current amaru repository is the source of product requirements, accepted ADRs, contract assets, migration provenance and partial Go implementation. It should remain the architecture and migration source until product/repository strategy is explicitly accepted.

## 1.1 Deployment topology constraints

The migration must preserve three independent deployment choices:

1. Standalone Runtime: daemon/API and optional Runtime Console, without Platform or Environment Workers.
2. Platform-managed Runtime fleet: an optional Platform API/frontend manages multiple independently operating Runtime instances; each Runtime retains its own API, optional Console, execution state and lifecycle.
3. Optional Environment Workers: separately deployed remote execution endpoints attached to a Runtime only when workload capabilities require them. Platform may govern enrollment/trust, but Runtime owns assignment and live execution coordination.

Do not make Platform a prerequisite for starting or operating Runtime. Do not make an Environment Worker mandatory for local execution. Do not make Platform frontend a replacement for the Runtime Console.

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

**Goal:** convert the reviewed target into accepted, testable decisions.

Create or update ADRs for:
1. Product topology and deployment/co-location.
2. Platform–Runtime identity, trust and authorization context.
3. Approval and consequential-action ownership.
4. Project/Work/Workflow/Execution data ownership.
5. Operational events and governance audit.
6. Assignment, Lease and Execution Host boundary.
7. Contracts governance and versioning.
8. Rust implementation architecture.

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

**Goal:** define minimum stable Platform↔Runtime and Runtime↔Host interfaces.

Initial contract families:
- Principal and Organization scope.
- Authorization Context / Policy Decision reference.
- Runtime registration and identity.
- Project reference and authorized configuration snapshot.
- Execution Request and Execution Result.
- A single Platform-signed `ExecutionDispatch` for Workflow-backed Work, standalone Workflow and direct single-Step execution; Work is an optional association, never a separate dispatch protocol.
- Assignment, Lease, heartbeat, cancellation and fencing, with Runtime attenuating dispatch authority to each exact Assignment/Host attempt.
- Approval request/decision reference and Evidence digest.
- Artifact Reference and Evidence descriptor.
- Operational Event and governance Audit Event envelopes.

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
5. Bounded authorization context issuance/validation.
6. Approval authority and immutable decision records.
7. Governance audit events.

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
- Define Runtime-owned Execution/Assignment/Lease persistence and operational outbox; preserve Platform ownership of Project Work state, the authoritative Project journal, Artifact metadata/storage and durable Evidence capture.
- Implement durable Workflow/Execution lifecycle, Assignment and Lease semantics.
- Implement local Execution Host using the same contract as remote Hosts.
- Preserve the current container-first execution path when introducing the local/remote Host abstraction: Podman preferred, Docker and compatible providers supported through one strategy contract; no silent native-process fallback.
- Reuse or explicitly reconcile the existing `bot/` container runner rather than introducing a second independent container lifecycle implementation.
- Integrate Platform authorization context and secret delivery.
- Preserve crash, idempotency, fencing, Evidence and no-unsafe-replay invariants.

Exit gate:
- Local and remote Host paths pass the same contract suite.
- Runtime cannot execute beyond its bounded authorization context.
- Platform unavailability, Policy revocation and Runtime restart have explicit tested behavior.
- Runtime reports accepted attempt facts as Evidence inputs; Platform owns durable Evidence capture. Execution success is not Work acceptance or organizational authority.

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

## 4. Rust Platform starter architecture — intentionally provisional

A reasonable starting workspace is:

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

This is a starting shape, not a mandate to create all crates immediately. Begin with a modular application and split crates when compile-time dependency boundaries, independent testing or reuse justify them.

Do not copy the old Go package tree mechanically. Re-derive bounded contexts and ports from accepted Platform responsibilities. In particular, do not include the Workflow engine, Execution coordinator, Assignment scheduler, Worker OS layer or operational Artifact lifecycle in Rust Platform.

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

## 6. Immediate next steps after this PR

1. Review and correct the proposed product responsibility matrix.
2. Resolve open questions in ECOSYSTEM_TARGET_ARCHITECTURE.md.
3. Approve ADR reconciliation dispositions or request changes.
4. Draft the first two ADRs: product topology and Platform–Runtime trust/authorization context.
5. Only then create the next batch of implementation and migration issues.
