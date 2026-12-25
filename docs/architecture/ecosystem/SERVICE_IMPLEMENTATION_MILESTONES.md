# Service-Isolated Implementation Milestones

Status: **architecture-approved planning baseline**. This plan is organized by independently owned service/product. It intentionally contains no calendar estimates; sequencing is dependency-driven. Target repository creation/splitting is a separate delivery decision and must not delay contract ownership or change product boundaries.

## Planning rules

- Every workstream has its own backlog, acceptance criteria, CI, release/versioning and implementation ownership. Cross-service integration is a separate milestone, not a shared database or shared domain model.
- Contracts is a language-neutral product/workstream and owns canonical schemas, fixtures, compatibility policy and conformance tooling. It does not own product semantics or runtime authority.
- Runtime must be implemented and validated as a standalone product before Platform integration. Podman-first per-Assignment containers, SQLite-first-class persistence, local Console and local operator authority are non-negotiable target constraints.
- Platform is a greenfield Rust modular monolith. It owns organizational governance and optional fleet management, not Runtime scheduling or execution lifecycle.
- Brain is advisory only. It cannot authorize, dispatch, execute or mutate authoritative product state.
- Experience is a TypeScript/React client. It consumes public APIs and never becomes an authority or persistence owner.
- Environment Host/Worker is a bounded execution endpoint coordinated by Runtime. It is not an independent scheduler or a second Runtime.
- Do not build deferred desktop/CLI product surfaces, third-party plugin execution, Delivery Loop, public Governance Audit export or collaborative Asset Library in the foundation milestones (ADRs 0107, 0115–0118).

## Milestone 0 — Contracts and architecture baseline (cross-cutting, first)

Tracking epic: [#588](https://github.com/amaru-oss/amaru/issues/588).

**Goal:** freeze the minimum versioned interfaces that let services be implemented independently.

Deliver:
- Complete product-by-product HTTP route inventory and OpenAPI 3.1 coverage.
- Versioned JSON Schema and Protobuf source contracts for dispatch, authorization, Assignment/Lease, report stream, receipts, source Events, Evidence projection and machine identity.
- Versioned Brain advisory request/response contract with bounded context, typed recommendation variants, confidence/provenance, expiry and rejection semantics; no authority-bearing fields or provider-specific JEV API.
- Platform↔Runtime gRPC service and envelope contracts per ADR-0113.
- Runtime↔Host WebSocket + Protobuf contract, preserving ADR-0029.
- Positive, negative, compatibility and security fixtures; deterministic code generation and validation.
- Contract ownership, compatibility rules, release process and deprecation policy.
- Explicit field allowlists, payload size/depth limits, redaction and unknown-version quarantine.
- Explicit M0 exclusions: third-party plugin execution, Delivery Loop controls, public Governance Audit read/export, third-party UI plugin activation, collaborative Asset Library and JEV/provider-specific API/credentials (ADRs 0115–0118, 0121).

Exit: every foundation service boundary has a canonical contract or an explicit implementation-independent stub; fixtures run in CI without requiring service implementations.

## Runtime workstream — Standalone Runtime (first product implementation)

Tracking epic: [Amaru Light #434](https://github.com/amaru-oss/amaru-light/issues/434).

### R1 — Runtime skeleton and local operator surface
- Define Rust workspace/process boundaries and configuration model.
- Implement SQLx SQLite and optional PostgreSQL migrations under #596; Runtime migration history remains private and independent from Platform (accepted ADR-0120).
- Implement local authentication/operator authorization, Runtime API and Runtime Console integration boundary.
- Define local Project/workspace, Workflow and immutable input snapshot semantics.
- Implement health, diagnostics, graceful shutdown and standalone packaging.

### R2 — Durable execution core
- Implement Execution/Step lifecycle, scheduling, idempotency, timers, Assignment/Lease, fencing, cancellation and recovery.
- Implement SQLite adapter first; prove durability/restart invariants.
- Add PostgreSQL adapter only against the same conformance suite; it is optional.
- Implement durable event/report outbox and per-Execution report stream.

### R3 — Container-first local execution
- Implement provider abstraction with Podman preferred and Docker-compatible alternative.
- Execute every Assignment in a bounded container by default; no implicit native-process fallback.
- Enforce workspace mounts, resource limits, cancellation, cleanup and no host container-socket exposure to workloads.
- Validate crash, timeout, retry, stale result and container cleanup behavior.

### R4 — Runtime standalone release gate
- Run without Platform, Brain, broker or remote Worker.
- Validate local Console/API, SQLite, Podman and backup/restore.
- Complete Lite capability inventory and classify preserve/adapt/replace/defer/remove; do not promise schema/API compatibility.

## Platform workstream — Governance and fleet management

Tracking epic: [#589](https://github.com/amaru-oss/amaru/issues/589).

### P1 — Platform foundation
- Implement Rust modular monolith and module boundaries per ADR-0084.
- Implement Organization/Instance identity, authentication, authorization, Policy, Grants and configuration resolution.
- Implement Project, Work/WorkPackage, Approval and governance audit write model.
- Keep Platform persistence and migrations private.
- Implement SQLx PostgreSQL migrations under #595; do not reuse the Go Goose runtime or share migration metadata with Runtime (accepted ADR-0120).

### P2 — Project journal, Evidence and artifacts
- Implement Platform-owned Project journal and cursor.
- Implement immutable Runtime result receipt ingestion and Evidence capture.
- Apply ADR-0111 Evidence DTO and ADR-0114 source Event allowlist/projection.
- Implement Artifact metadata/version ownership and scoped byte access without taking over Git source authority.

### P3 — Managed Runtime and fleet governance
- Implement Runtime registration/trust and stable audience selection.
- Implement outbound mTLS gRPC session, dispatch, command delivery, acknowledgements and durable receipt ingestion.
- Add fleet views and governance projections without owning Runtime execution state or scheduler.
- Validate disconnect/reconnect, replay, revocation and multi-Runtime isolation.

## Brain workstream — Advisory intelligence

Tracking epic: [#590](https://github.com/amaru-oss/amaru/issues/590).

### B1 — Brain service boundary
- Define Brain API, identity, tenant/project scope and data minimization.
- Define request/response contracts for recommendations, analysis and planning.
- Explicitly prohibit authorization, dispatch, execution, secret access and direct writes to Platform/Runtime authoritative stores.

### B2 — Advisory capabilities
- Implement retrieval/context assembly with explicit source provenance and bounded context.
- Implement recommendation/evaluation interfaces and deterministic structured outputs.
- Keep inference providers behind Brain's provider abstraction; JEV is optional and is adopted only if evaluation passes (Amaru #594, accepted ADR-0121).
- Ensure Platform/Runtime validate every proposed action independently; Brain output is untrusted input. Runtime owns deterministic validation, fallback and application; JEV credentials/provider cache remain inside Brain.
- Add privacy, redaction, retention and cost/latency tests.

### B3 — Integration and isolation
- Integrate through versioned contracts only.
- Test Brain unavailable/slow/malformed output; core Runtime and Platform operations remain functional.
- Verify Brain cannot acquire execution or governance authority through plugins/tools.

## Environment Host / Worker workstream — Bounded remote execution

Tracking epic: [#591](https://github.com/amaru-oss/amaru/issues/591).

### H1 — Host identity and session
- Implement machine identity, enrollment, proof-of-possession, credential rotation/revocation and authenticated Runtime peer binding.
- Preserve WebSocket + Protobuf protocol family.
- Implement capability advertisement and health without allowing self-granted capability authority.

### H2 — Assignment execution
- Validate mode-discriminated managed versus standalone Assignment authority (ADR-0110).
- Validate Worker audience, Runtime issuer, Assignment/Execution/Step/attempt, Lease/fencing, Capability, resource scope, snapshot digests and expiry.
- Execute workloads through the same Podman-first container provider semantics as local Runtime.
- Return bounded results and source Events; no scheduler, independent persistence authority or Platform credentials.

### H3 — Remote execution hardening
- Test disconnect, reconnect, replay, stale fencing, revocation, clock skew, partial result and resource exhaustion.
- Verify standalone Runtime can enroll remote Workers through local operator approval without Platform.
- Verify managed mode retains Platform-issued authorization and Runtime-owned live execution.

## Experience workstream — Web clients

Tracking epic: [#592](https://github.com/amaru-oss/amaru/issues/592).

### E1 — API-driven Web foundation
- Maintain TypeScript/React, shadcn/ui and Tailwind.
- Generate/consume typed clients from canonical OpenAPI.
- Separate Platform Experience from Runtime Console; neither shares private state or backend authority.
- Implement authentication/session handling and accessible error/loading states.

### E2 — Product workflows
- Runtime Console: local workflows, executions, logs/reports, settings and operator actions through Runtime APIs.
- Platform UI: Organization/Project/Work/Policy/Approval, fleet and Evidence views through Platform APIs.
- Treat Brain recommendations as advisory UI, with explicit human confirmation for consequential actions.

### E3 — Plugin UI gate
- First-party components only until ADR-0116 sandbox/CSP, activation descriptor, scoped session and revocation conformance pass.
- No desktop/Tauri or general-purpose CLI client in the foundation scope.

## Integration milestones

Tracking epic: [#593](https://github.com/amaru-oss/amaru/issues/593).

### I1 — Runtime ↔ Host
Requires R1–R3 and H1–H2. Prove local and remote execution share Assignment/Lease/fencing/container semantics.

### I2 — Platform ↔ Runtime
Requires M0, R2 and P1–P2. Prove dispatch authorization, durable reports, Project journal, Evidence and replay.

### I3 — Experience ↔ products
Requires E1 plus the corresponding stable Runtime/Platform API operations. Clients remain replaceable and non-authoritative.

### I4 — Brain ↔ products
Requires B1–B2 and stable advisory APIs. Failure of Brain never blocks deterministic execution or governance enforcement.

### I5 — Optional advanced capabilities
Only after foundation releases: third-party plugins, Delivery Loop, Governance Audit read/export, authored Asset Library and desktop/CLI surfaces. Each gets a dedicated ADR/contract/milestone before implementation.

## Cross-service release gates

- No cross-product database reads/writes or shared transactions.
- No service trusts another service's mutable database state; exchange versioned, audience-bound contracts.
- All consequential operations are authorized by the owning service at execution time.
- Outbox/inbox, idempotency, replay and failure recovery are tested at every asynchronous boundary.
- Runtime standalone mode remains useful without Platform, Brain, broker or remote Worker.
- All workload execution remains Podman-first and container-isolated by default.
- Security/privacy fixtures prove no prompt, Step input, answer, secret or arbitrary tool payload leaks into Project Events or Evidence.
- Each service can be built, tested, deployed and versioned independently.
