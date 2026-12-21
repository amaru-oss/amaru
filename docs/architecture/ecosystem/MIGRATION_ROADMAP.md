# Amaru Ecosystem Migration Roadmap

Status: **strategic migration context; sequencing authority is SERVICE_IMPLEMENTATION_MILESTONES.md**. This document preserves the migration rationale and service transition constraints. Its older sequential phases are subordinate to the accepted service-isolated milestones; no phase below makes one independently deployable service wait for another unless an explicit contract/integration dependency says so.

## 1. Strategy

Platform and Brain are greenfield rewrites, not Go compatibility ports. Their unreleased implementations, APIs, schemas and repository layout carry no backward-compatibility obligations. Existing repositories are evidence and reference material; the target may use new or reorganized repositories. First establish target authority/data ownership and contracts, then implement the target products.

Amaru Lite is pre-1.0 and targeting 0.2.0. Its behavior and data are discovery inputs for Runtime, not a blanket preservation contract. Minimize unnecessary user disruption where practical, but breaking API, configuration, CLI, schema and data changes are allowed. The Lite inventory must classify each capability as preserve, adapt, replace, defer or remove. See accepted ADR-0112.

## 2. Phases and gates

### Phase 0 — Architecture foundation stack

**Goal:** make the target model reviewable against the legacy architecture.

Deliverables:
- Historical Architecture Assessment (reference only).
- Target Ecosystem Architecture.
- Capability Ownership Mapping (not a compatibility promise).
- ADR Reconciliation.
- Migration Roadmap.
- Implementation Readiness and Phased Execution Plan.

Exit gate:
- Product owner reviews product boundaries and responsibility matrix.
- Open questions are acknowledged and prioritized.
- No legacy ADR is silently treated as superseded.

### Phase 1 — Architecture decisions

**Goal:** establish accepted authority boundaries and testable architecture constraints. The core Platform/Runtime authority decisions and ADRs 0096–0106, 0108–0118 are accepted. Detailed schemas, security fixtures and conformance remain implementation gates. Detailed wire contracts and implementation verification remain later gates.

The authority decisions for this phase are accepted and indexed. ADR-0119, ADR-0120 and ADR-0121 extend this baseline: WorkOwner remains display-only; Platform and Runtime use SQLx migrations with private histories; Brain owns external inference providers and Runtime consumes advisory outputs only.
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
11. Durable Execution state and restart recovery (ADR-0087), with Runtime persistence-engine reconciliation under accepted ADR-0108 (SQLite first-class; PostgreSQL optional).
12. NATS and Host delivery boundary (ADR-0088).
13. Plugin package governance and target-specific execution ownership (ADR-0089).
14. Configuration scope ownership and immutable Execution snapshots (ADR-0090).
15. Cross-product trust/dispatch/report/receipt envelope semantics (ADR-0091).
16. Authorization-context signing, Platform key trust and revocation epochs (ADR-0092).
17. Runtime registration, Host trust projection and ordered trust revocation (ADR-0095).
18. Unified signed Execution Dispatch, optional Work association, immutable inputs and one-time Runtime consumption (ADR-0093).
19. Worker v2 major with canonical Project scope and attenuated Assignment authority for Platform-managed mode; v1 remains unchanged (ADR-0094).
20. Platform-managed Runtime/Host registration and versioned trust projections (ADR-0095).
21. Mode-specific machine identity, enrollment and proof-of-possession (ADR-0096).
22. Execution Dispatch as the sole Platform-to-Runtime authority envelope (ADR-0097).
23. Platform Project journal ingestion of Runtime facts without shared Execution transactions (ADR-0098).
24. Platform-captured immutable Evidence snapshots and reads (ADR-0099).
25. Durable report streams partitioned per Execution (ADR-0100).
26. Static Platform-selected Runtime audience before dispatch (ADR-0101).
27. Experience-hosted UI plugin components with scoped Platform authority (ADR-0102).
28. Distinct plugin supervisor and plugin-instance identities (ADR-0103).
29. OpenAPI 3.1 as canonical HTTP contract (ADR-0105).
30. Broker-neutral outbox/inbox event integration (ADR-0106).
31. SQLite-first Runtime persistence with optional PostgreSQL (ADR-0108).
32. Standalone Runtime, Podman-first execution and optional remote Workers without mandatory Platform (ADR-0109).

Accepted decisions also include cross-ecosystem Rust target (ADR-0104), desktop/general-purpose CLI deferral (ADR-0107), standalone Runtime-local remote Worker Assignment authority variant (ADR-0110), WorkOwner semantics (ADR-0119), SQLx service-private migrations (ADR-0120) and Brain provider ownership (ADR-0121). Their implementation and contract conformance remain work items.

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
- Retain closed issues and historical PR evidence as provenance; do not treat them as mandatory implementation scope or compatibility commitments.
- Reuse existing epics where their scope remains valid; create tasks only for genuine gaps.
- Add repository/project labels only after repository ownership is formalized.

Exit gate:
- Every in-scope capability has one owner and a traceable issue.
- Existing issues are not duplicated or bulk-moved.
- Dependency branches and integration-PR rules are respected.

### Phase 3 — Contracts-first boundary

**Goal:** define the Platform↔Runtime contracts for Platform-managed operation and the Runtime↔Host contracts for local/remote execution. Standalone Runtime local requests use Runtime's own API and local authority model; they do not require Platform envelopes. Use the [Cross-Product Contract Boundary Catalog](CONTRACT_BOUNDARY_CATALOG.md) as the inventory and [Cross-Product Contract Envelope Design](CROSS_PRODUCT_CONTRACT_DESIGN.md) for logical members and failure semantics. Avoid creating parallel schemas for existing families.

Initial Platform-managed security schema batch now exists in packages/contracts: PlatformSignature, PlatformSigningKey, PlatformTrustKeySet, RuntimeTrustProjection, RuntimeTrustChange, RuntimeTrustRecord, HostTrustRecord, MachineKeyIdentity, TrustRevocation, AuthorizationContext and RevocationEvent. These schemas validate structure only; signature verification, trust bootstrap, revocation freshness and offline enforcement require Runtime/Platform conformance tests. They are not prerequisites for standalone local Runtime execution. Accepted ADR-0093 now defines one signed Execution Dispatch with Workflow/single-Step plan variants, optional Work association, immutable input/configuration snapshots, one-time Runtime consumption and pre-consumption revocation. The current Contracts batches define unified Execution Dispatch, immutable input/configuration snapshots, Artifact Read Grant, Runtime Result Report, Platform Ingestion Receipt, Artifact Upload Grant, ApprovalRequest, ApprovalDecisionReference and Worker v2 Assignment authority. The result-report schema now distinguishes Runtime report-stream ordering from per-Execution Event ordering; Project journal ingestion must preserve both and assign a separate Platform cursor. Runtime Event source-envelope and Project journal ingestion semantic conformance remain required, including the explicit source-to-public-Event projection (Q78). Per-Execution report-stream partitioning is accepted under ADR-0100 (Q75 closed); cross-product transport families are selected under ADR-0113/0029; exact peer-authentication and credential conformance remain implementation work under Q76; static Platform-owned Runtime placement is accepted under ADR-0101 (Q77 closed).

Initial contract families, in dependency order:
- Principal and Organization scope.
- Platform-issued Authorization Context, Policy/Grant/Approval references and Runtime trust projection, signed with JCS/Ed25519 and backed by revocable issuance records (ADR-0092).
- Runtime registration identity, Host trust projection and ordered trust revocation under ADR-0095. Signed snapshot/change envelopes and Runtime/Host/key/revocation record schemas now exist; machine key records include the Ed25519 public key and its fingerprint. Mode-specific machine-identity enrollment and proof-of-possession semantics are accepted under ADR-0096; transport/peer authentication, wire schemas and numeric freshness/offline policy remain Contracts/operational implementation work under Q76.
- Post-foundation only under ADR-0116: plugin package activation, per-component authority, per-plugin-instance workload identity, host-function and authorized Event subscription contracts. These do not block Contracts M0 or service foundation releases.
- Immutable Execution Configuration Snapshot, scope provenance, digest, secret references and Execution Dispatch binding (ADR-0090/0093).
- Unified Execution Dispatch for Workflow and direct single-Step plans, optional Work version/dependency eligibility, immutable Workflow/Input snapshots and Artifact Read Grants (ADR-0093).
- Execution Dispatch, accepted Runtime Result Report, Runtime outbox identity, Platform Ingestion Receipt and Artifact Upload Grant are now schema-defined; conformance must prove durable Artifact/Evidence capture acknowledgement.
- Platform-managed Host enrollment/handshake and trust projection; Assignment, Lease, heartbeat, cancellation, fencing and Result acknowledgement. Standalone Worker enrollment/trust and the Runtime-local Assignment authority model are accepted under ADR-0096/0109/0110. The current v2 Assignment remains managed-mode-only; a separately discriminated standalone authority variant must be encoded and validated under Q76, which still requires wire encoding and transport/peer-authentication/credential conformance.
- Approval gate/decision reference bound to exact occurrence and Evidence digest.
- Post-foundation only: Delivery Loop enable/control commands, policy snapshot, phase/report, side-effect identity and governance ledger references (ADR-0117).
- Governance audit capture references remain Platform-private in the foundation; public read/export and retention contracts are deferred under ADR-0115. Runtime operational Events, Project journal ingestion, correlation, source ordering and Project cursor/watermark remain foundation contracts.
- Provider invocation/negotiation, Usage measurement and Artifact reference contracts.

Exit gate:
- Every cross-product flow has a versioned envelope with explicit issuer, audience, subject/scope, expiry/revocation, idempotency identity, replay behavior and stable failure semantics.
- Schemas have positive, negative and compatibility fixtures. Fixtures isolate the intended invalid condition rather than relying on validator error ordering.
- Foundation semantic conformance tests cover JCS/Ed25519 verification, key/fingerprint binding, challenge-purpose separation, trust freshness/revocation, dispatch audience and one-time consumption, Worker Assignment Host/audience equality, repeated identity/digest binding, Authorization expiry ≤ Lease expiry, Project restrictions, Capability/resource attenuation and no-v1-downgrade, report/receipt replay, per-Execution Event ordering, Project cursor mapping, Artifact durability, Evidence capture and privacy-safe source Event projection. Plugin-host execution, Delivery Loop command/ack/report replay and public Governance Audit read/retention are explicitly excluded from the foundation gate and require their own post-foundation milestones under ADR-0116/0117/0115.
- Unknown-field, unknown-version and compatibility behavior is explicit; the migration validator and selected implementation-language consumers validate the same shared fixtures.
- Engine-specific workflows that require authored binary asset hydration/write-back are gated by Q70; code-only workflows may proceed with explicit Git source revisions and immutable declared inputs, but must not invent an Asset Library, edit-lock or write-back policy.
- Q72, Q74, Q75, Q77, Q84 and Q89 are closed architecture decisions. Remaining work is implementation/conformance, not unresolved ownership: Evidence DTO/redaction/Step identity/snapshot selection (Q73; ADR-0111); source Event allowlist and source-to-public projection (Q78; ADR-0114); exact wire schemas, peer/bootstrap, credential lifecycle and conformance for the accepted transport and Assignment authority decisions (Q76; ADR-0029/0110/0113); plugin-host identity/contract design (Q79; ADR-0103), with third-party plugin execution deferred by ADR-0116; Delivery Loop command/report contracts deferred beyond foundation by ADR-0117 (Q80); Governance Audit public read/export and retention contract deferred by ADR-0115 (Q81); Experience UI plugin activation/API authority remains gated and is not a foundation prerequisite (Q82; ADR-0102/0116); OpenAPI route inventory/conformance (Q85); and Rust implementation under ADR-0104 (Q86). Local standalone execution, standalone remote Worker execution and Platform-managed remote Worker execution remain separate validation targets.
- No contract requires shared database access.

### Phase 4 — Amaru Platform in Rust

**Goal:** implement governance authority independently of execution coordination.

Recommended first vertical slice:
1. Organization/Instance and principal identity.
2. Membership, fixed roles and separation of duties.
3. Plugin package/publisher trust and manifest validation; third-party activation/execution remains gated by ADR-0116 and is not a foundation dependency.
4. Project/Trust registration and deterministic Project configuration resolution.
5. Policy and Grant evaluation as a pure deterministic domain function.
6. Bounded authorization context and immutable Execution Configuration Snapshot issuance.
7. Approval authority and immutable decision records.
8. Governance audit records and narrowly authorized internal inspection; no public read/export contract in the foundation (ADR-0115).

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
- Revocation and expiry behavior is tested against the accepted freshness policy; production Runtime trust/dispatch integration remains gated by the Phase 3 contract and conformance exit criteria.
- Governance mutations and audit records are atomic.
- Platform resolves and issues exact immutable Execution inputs/configuration and signed dispatch; it does not delegate mutable Project/Workflow resolution to Runtime.
- No Workflow engine, Assignment scheduler or Worker process execution has been added to Platform.

### Phase 5 — Amaru Runtime boundary and implementation (R1–R4)

**Goal:** make Runtime the sole owner of operational execution.

Actions:
- Implement the accepted Runtime ownership decisions and their service-owned contracts. Architecture questions Q73, Q76, Q78–Q82, Q83, Q85 and Q86 have accepted decisions; their remaining schemas, fixtures, security checks and conformance are implementation gates, not open product decisions. Standalone local Runtime R1–R4 proceeds independently of Platform. Platform P1–P3 proceeds as a separate workstream; only the explicit Platform↔Runtime integration gate waits for both sides.
- Inventory services/platform coordinator, execution state, event, Artifact, Worker and Provider code.
- Decide what is useful evidence/reference versus what must be redesigned or intentionally omitted. Do not port legacy Platform/Brain implementation merely to retain behavior or internal contracts.
- Define Runtime-owned execution persistence and event production. In Platform-managed mode, implement target Platform-owned Work state, Project journal, Artifact metadata/storage and durable Evidence capture under accepted ADRs. In standalone mode, design Runtime-local ticket/project/workspace and result lifecycle from target product requirements, using Lite behavior as evidence rather than a compatibility mandate.
- Implement durable Workflow/Execution lifecycle, Assignment and Lease semantics under ADR-0087. Keep SQLite first-class and PostgreSQL optional under ADR-0108. Legacy Lite schema/data compatibility and in-place engine/schema migration are not required under ADR-0112; any import/conversion path is separately scoped.
- Defer the Delivery Loop controller and its cross-service command/report contracts to the post-foundation capability gate under ADR-0117; they are not required for the standalone Runtime release.
- Implement local Execution Host using the same Assignment and container strategy contracts as remote Hosts.
- Migrate local agent/command execution from direct child processes to per-Assignment containers; Podman preferred, Docker/compatible providers supported through one Runtime-owned provider abstraction. No silent native-process fallback.
- Inspect the existing Podman/Docker provider code in Amaru Light `bot/src/runtime.rs` for reusable ideas and operational lessons. Reuse is optional; do not preserve its structure or duplicate provider discovery/command handling. The existing whole-daemon bot runner is not assumed to be the same lifecycle as per-Assignment execution.
- Require bounded workspace mounts/resources, cancellation and crash cleanup, and no workload access to the host container-runtime socket/API.
- In Platform-managed mode, integrate Platform-issued trust projections, machine identity, signed Authorization Context, exact Runtime-audience Execution Dispatch and immutable Execution snapshots. Runtime Host delivery must not depend on Platform NATS (ADR-0088). Standalone local execution must not require any of these Platform-issued envelopes.
- In Platform-managed mode, implement Runtime outbox/report delivery and Platform receipt handling with independent report-stream and per-Execution Event ordering, explicit source-to-public Event projection, durable Artifact transfer and Platform cursor assignment. Standalone Runtime retains local result state without a Platform receipt.
- In Platform-managed mode, implement the Platform-captured Evidence snapshot/read contract with immutable report/attempt identity, field allowlisting/redaction, explicit completeness and blob availability; Evidence reads must not query live Runtime state. Standalone mode uses Runtime's local result/artifact behavior and does not require Platform Evidence capture.
- Keep non-UI third-party plugin execution, plugin-host identity/host-function/event-subscription contracts and lifecycle reports outside the foundation release under ADR-0116; preserve the accepted ownership boundary in ADR-0089 without making plugin execution a Runtime foundation dependency.
- Keep Delivery Loop command/ack/report work under ADR-0117 and public Governance Audit read/export/retention under ADR-0115 as post-foundation capabilities. Foundation Platform work may persist governance audit records and support narrowly authorized internal inspection, but must not advertise a public audit export contract.
- Do not supervise or execute third-party non-UI plugin components in the foundation; retain Platform package trust/desired-state ownership and defer execution until ADR-0116's host-authority, identity, sandbox and revocation gates pass.
- Preserve crash, idempotency, fencing and no-unsafe-replay invariants across Runtime and Platform boundaries.

Exit gate:
- Standalone Runtime starts and executes local containerized work with SQLite and its local authentication/configuration model, without Platform, Brain, Environment Workers or an external broker.
- In Platform-managed mode, Platform selects an explicitly authorized Runtime audience; Runtime validates and consumes each signed dispatch exactly once, with replay, wrong-audience, expiry, revocation and digest-mismatch tests.
- In Platform-managed mode, Runtime and Host enrollment/session proofs, key rotation/recovery, revocation and reconnect pass conformance tests; stale trust fails closed.
- Local and Platform-managed remote Host paths pass the same Assignment/Lease and container-strategy contract suite and cannot bypass fencing or scoped authorization. Platform-free remote Worker enrollment/trust and the standalone Assignment authority variant are accepted under ADR-0096/0109/0110; do not claim protocol/contract completion until Q76 implementation conformance passes.
- In Platform-managed mode, Runtime commits accepted Execution transitions and outbox reports atomically; Platform ingestion is idempotent, source-ordered and commits journal/Evidence/Usage/Artifact metadata with a matching durable receipt.
- Report-stream and per-Execution Event sequences are independently validated; Project cursors are Platform-assigned; unknown/unmapped Runtime Events cannot be blindly published.
- In Platform-managed mode, Artifact bytes are verified and durable before Platform acknowledges their metadata capture.
- Evidence reads use versioned Platform-captured snapshots only, preserve per-Execution `seq`, redact unapproved raw inputs, distinguish pending/incomplete capture from terminal Execution state and report blob availability separately.
- Third-party plugin identity, host-function and Project Event subscription conformance is a post-foundation release gate under ADR-0116; it is not a Runtime foundation exit criterion.
- Delivery Loop requested/applied-state semantics and replay conformance are deferred to the dedicated post-foundation milestone under ADR-0117.
- Foundation requires Platform-owned append-only governance audit capture and narrowly authorized internal inspection only. Public Governance Audit read/export and its retention/tamper-evidence contract remain deferred under ADR-0115.
- Platform unavailability, Policy revocation and Runtime restart have explicit tested behavior within bounded freshness/offline rules.
- Runtime result acceptance, Platform Evidence capture and Platform Work acceptance remain distinct; Evidence is not itself authority or human acceptance.

### Phase 5A — Environment Host / Worker (H1–H3)

**Goal:** implement the Host as an independently deployable, bounded execution endpoint. It is not a scheduler, a second Runtime coordinator or an authority issuer.

Workstream:
- **H1 — Identity and session:** machine identity, operator/Platform-mode enrollment, proof-of-possession, key rotation/revocation, authenticated Runtime peer binding and capability/health advertisement. Preserve Runtime↔Host WebSocket + Protobuf under ADR-0029.
- **H2 — Assignment execution:** validate the mode-discriminated managed versus standalone Assignment authority under ADR-0110; enforce issuer/audience, Project/resource scope, Execution/Step/attempt, Lease/fencing, snapshot digest and expiry. Execute through the same Podman-first bounded container strategy as local Runtime.
- **H3 — Hardening:** test replay, disconnect/reconnect, stale fencing, expiry, revocation, clock skew, partial results, resource exhaustion and recovery. Prove standalone operator-approved enrollment independently from Platform-managed trust governance.

Dependencies and release gates:
- H1 follows Contracts M0 and can proceed alongside Runtime R1.
- H2 requires H1 plus Runtime R2/R3 Assignment/container interfaces.
- H3 requires H2 and Runtime↔Host integration I1.
- Runtime remains the sole owner of workflow, scheduling, Assignment/Lease, cancellation, retry, recovery and accepted-result disposition. Host cannot widen authority, mint its own credentials or access the host container socket/API.
- Standalone Runtime and local execution do not require a remote Host. Platform-managed and standalone Host authority remain mutually exclusive and separately tested.

Tracking: [Environment Host Epic #591](https://github.com/amaru-oss/amaru/issues/591); integration gate I1 is tracked by [#593](https://github.com/amaru-oss/amaru/issues/593). The detailed service-isolated plan is authoritative in SERVICE_IMPLEMENTATION_MILESTONES.md.

### Phase 6 — Brain and Experience workstreams and optional integration (B1–B3, E1–E3, I3–I4)

**Goal:** introduce optional intelligence and cross-product human workflows after authoritative APIs are stable.

Actions:
- Brain B1–B2 and Experience E1–E2 are independently owned workstreams after Contracts M0; they do not wait for the Runtime release. Brain consumes explicit bounded context and returns versioned recommendations with provenance. Runtime and Platform remain responsible for validating and acting on recommendations. Brain owns external inference providers, including optional JEV, under ADR-0121; JEV is adopted only if evaluation passes. Experience combines Platform governance views and Runtime operational views through their separate public APIs. Runtime Console remains part of Runtime.
- Keep Runtime Console in Runtime until standalone Experience has a real release/ownership case.
- Third-party UI plugin activation remains gated under ADR-0116; Experience hosts any future UI components in its sandbox, while Platform owns activation/grants/revocation. This is not an E1/E2 foundation dependency.

Exit gate:
- Disabling Brain does not break authorization or execution.
- Replacing Experience does not move authoritative state.
- Human Approval and audit remain available through supported APIs.
- Third-party UI plugin activation is not a foundation exit criterion. Before any later enablement, immutable package digests, component-scoped API authority, Web/Desktop isolation and revocation must pass the ADR-0116/Q82 conformance gate.

### Phase 7 — Repository and release separation

**Goal:** extract products only when ownership and lifecycle are proven.

Suggested order:
1. Keep `amaru` as Platform's initial home, after its scope is narrowed.
2. Amaru Light is the current product/repository baseline evolving into Amaru Runtime under Epic amaru-oss/amaru-light#434. Preserve its useful standalone workflows selectively under ADR-0112; do not treat the existing repository layout or legacy schema/API as a compatibility obligation. A future repository split/rename is a separate lifecycle decision and must not delay Runtime R1–R4.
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
Accepted service boundaries and ADRs
      |
Contracts M0 (versioned contracts and fixtures)
      |
      +----------------+----------------+----------------+----------------+
      |                |                |                |
Runtime R1-R4    Platform P1-P3    Brain B1-B3     Host H1-H3 / Experience E1-E3
      |                |                |                |
      +----------------+----------------+----------------+
                       |
             Explicit integration gates I1-I5
                       |
          Independent service releases / optional repository extraction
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
4. Treat Project/Work ownership and immutable Workflow snapshot semantics as accepted in ADR-0081, and unified Execution Dispatch as accepted in ADR-0093. The dispatch and snapshot schemas now exist. Delivery Loop contracts are post-foundation under ADR-0117 and must not block M0 or service foundations.
5. Treat Host/Assignment/Lease ownership as accepted in ADR-0082 and Contracts governance as accepted in ADR-0083. ADR-0094 accepts Worker v2 as the scope-complete major; its Assignment/Lease and attenuated authorization schemas, plus Approval request/decision references, now exist. Runtime must not downgrade Platform-dispatched work to v1.
6. Treat Rust Platform architecture constraints as accepted in ADR-0084. SQLx migration tooling is selected for Platform and Runtime under ADR-0120; framework and adapter details remain focused evidence-based implementation choices.
7. Treat supervised Delivery Loop ownership and behavior as accepted in ADR-0085, but defer its contracts and implementation to the post-foundation milestone under ADR-0117.
8. Treat event/audit ownership as accepted in ADR-0086; define event envelopes, retention and tamper-evidence decisions where required.
9. Use SERVICE_IMPLEMENTATION_MILESTONES.md and the service-owned Epics as the implementation plan: Contracts M0 first for shared boundaries; Runtime R1 may begin its local skeleton in parallel; Platform P1, Brain B1, Host H1 and Experience E1 follow their documented M0 dependencies. Runtime R2–R4, Platform P2–P3, Brain B2–B3 and Host H2–H3 advance independently; integration I1–I5 is explicit and later. Do not create a shared cross-service implementation backlog or make optional capabilities foundation prerequisites.


## 7. Target implementation and interface-contract baseline

ADR-0108 is accepted: SQLite is the first-class Runtime backend and PostgreSQL is an optional operator-selected substitute. Before persistence implementation is finalized, validate both adapters against the same durability/recovery conformance suite. Do not force migration of existing SQLite-backed Amaru Light installations; legacy schema/data compatibility is not guaranteed under ADR-0112.


This section separates accepted technology/contract decisions from proposals. ADR-0105 (OpenAPI 3.1 for HTTP) and ADR-0106 (broker-neutral outbox/inbox event integration) are accepted. ADR-0104 (cross-ecosystem Rust backend) and ADR-0107 (desktop/general-purpose CLI deferral) are accepted. Nothing here collapses product ownership or authorizes an un-gated rewrite.

### Backend implementation and migration

- Implement Platform in Rust under accepted ADR-0084, preserving its modular-monolith boundary.
- Implement Runtime, Brain and Environment Host backends in Rust under accepted ADR-0104. Their product boundaries and private persistence remain independent; Runtime remains Podman-first and standalone-capable.
- Treat Go code as behavioral/domain reference and migration evidence. Re-derive module boundaries from target product responsibilities; do not mechanically port Go packages.
- Use SQLx migrations for Platform PostgreSQL and Runtime SQLite/optional PostgreSQL under ADR-0120. Keep migration directories, histories, databases and credentials service-private; Brain and Host choose independently.
- Implement against the accepted target contracts and service-owned conformance suites. Preserve selected Lite behaviors only where the Runtime capability inventory explicitly chooses preserve/adapt; do not require legacy Platform/Brain API or schema compatibility. Verify target-to-target contract compatibility, semantic behavior and persistence/recovery before retiring any deliberately retained legacy path.
- Keep language-neutral contract sources and fixtures. Rust is an implementation language, not the contract format.

### Web and client surfaces

- Keep the existing TypeScript/React web application with shadcn/ui and Tailwind CSS.
- Runtime Console remains part of Runtime/Amaru Light and continues to work independently of Platform.
- ADR-0107 defers Tauri desktop and general-purpose CLI client surfaces; this is accepted scope. Do not remove lifecycle/administrative commands needed by current deployment forms.

### API and event contracts

- Inventory all supported HTTP routes for Platform, Runtime, Brain and Environment Hosts and map each to a canonical OpenAPI operation.
- Extend the accepted OpenAPI 3.1 canonical corpus to cover missing supported HTTP APIs; route inventory and handler/client conformance remain implementation work under ADR-0105.
- Retain JSON Schema, Protobuf and other native specifications for non-HTTP protocols.
- Apply accepted ADR-0106: define event envelopes, producer ownership, idempotency, ordering scope, replay, retention, redaction and failure handling independently of broker selection.
- Implement transactional outbox/inbox and consumer idempotency for durable cross-product flows. Keep Runtime standalone broker-independent; NATS remains Platform infrastructure and is not presumed to be the Platform↔Runtime transport.

### Exit gate

- Product/service boundaries remain unchanged by the Rust migration.
- All supported HTTP integration routes have OpenAPI coverage or an explicit documented exclusion.
- Each selected implementation language validates against the same language-neutral contract fixtures; Rust/TypeScript conformance applies where those implementations are selected.
- Runtime remains useful without Platform, Brain, broker or remote Worker; every local/remote Assignment runs in a bounded Podman-first container by default, with no workload access to the host container socket/API.
- Event delivery/replay semantics are tested independently of a specific broker.
- Runtime standalone starts and executes work without Platform, Brain or an external message broker.
- Desktop and general-purpose CLI deferral remains subject to acceptance of ADR-0107.
\n\n## 8. Service-isolated delivery plan\n\nUse [SERVICE_IMPLEMENTATION_MILESTONES.md](SERVICE_IMPLEMENTATION_MILESTONES.md) as the execution plan. It defines independent workstreams and exit gates for Contracts, Runtime, Platform, Brain, Environment Host and Experience, followed by explicit integration milestones. The service backlogs must remain isolated; cross-service dependencies are represented as contract/integration gates, not shared implementation tasks.\n