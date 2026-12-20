---
title: Rust Platform is a modular monolith with explicit domain and adapter boundaries
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0084. Rust Platform is a modular monolith with explicit domain and adapter boundaries

## Context

The accepted architecture establishes one Platform domain across local, self-hosted and managed deployments ([ADR-0002](0002-one-platform-multiple-deployment-models.md)), incremental infrastructure ([ADR-0008](0008-incremental-monorepo-layout.md)), and a modular-monolith implementation with separate execution responsibilities ([ADR-0009](0009-modular-monolith-platform-with-separate-worker-role.md)). PostgreSQL remains the Platform relational database ([ADR-0015](0015-postgresql-is-the-only-database-bundled-in-compact-installs.md)); Artifact storage and message transport retain their existing decisions ([ADR-0017](0017-content-addressed-artifact-store-filesystem-or-s3.md), [ADR-0016](0016-nats-jetstream-message-bus-embedded-in-compact-installs.md)).

The accepted ecosystem decisions now separate Platform governance and Project authority from Runtime execution. The Platform is intended to be reimplemented in Rust, but the target architecture must not reproduce the legacy mixed boundary or turn a language rewrite into premature microservice extraction.

[The ecosystem migration roadmap](../ecosystem/MIGRATION_ROADMAP.md) proposes a small Rust workspace and explicitly warns against copying the old Go package tree mechanically. This ADR fixes the architectural constraints while leaving framework and adapter choices open for evidence-based selection.

## Decision

Amaru Platform is implemented as a Rust modular monolith: one Platform application and domain model across supported deployment models, with explicit internal bounded contexts and dependency boundaries. Platform and Runtime remain distinct logical products and independent authority owners; co-location does not merge their state machines or private persistence.

### 1. Deployment and product boundary

- Platform remains one deployable application per Platform deployment model. Local, self-hosted and managed deployments share the same domain behavior and versioned Platform contracts; differences are supplied through configuration and adapters under ADR-0002.
- Runtime is a separate product and authority boundary under ADR-0077. A compact installation may supervise Platform and Runtime together, but must not compile Runtime's Execution state machine, Assignment scheduler or Host lifecycle into Platform's domain.
- Platform and Runtime never share private database tables or transact across product boundaries. Their integration follows the versioned contracts and result/receipt semantics in ADR-0078/0079/0081/0082/0083.
- Platform modules do not become independently deployed services merely because they are separate Rust modules or crates. Service extraction requires measured scaling, availability, security or lifecycle need and a later decision.
- The current repository remains the initial architecture and migration home. This ADR does not create a repository or prescribe a final directory path.

### 2. Internal architecture and dependency direction

Use explicit layers with dependencies pointing inward:

1. **Domain:** Platform-owned concepts, invariants, value types, state transitions and deterministic policy evaluation. Domain code has no dependency on HTTP, SQL, message brokers, filesystem, cloud SDKs, environment variables or framework runtime.
2. **Application:** use cases that authorize and coordinate domain operations, define transaction boundaries, call ports and compose domain services. Application code does not implement network, persistence or vendor behavior.
3. **Ports:** narrow interfaces for required external effects and data access, defined from the needs of the application/domain. Ports are not generic CRUD abstractions by default.
4. **Adapters:** PostgreSQL, HTTP, identity-provider, secret-backend, Artifact-store, message-bus and other infrastructure implementations. Adapters translate external representations into application inputs and domain values.
5. **Composition root and delivery adapters:** construct the application, wire adapters and expose versioned Platform APIs and background entry points. Contract types are translated at the boundary and do not become the domain model.

The dependency rule is strict: Domain depends on no outer layer; Application depends on Domain and declared Ports; Adapters depend inward on the interfaces they implement; the composition root is the only place that assembles concrete implementations.

### 3. Rust workspace and module strategy

- Begin with the smallest workspace that enforces real boundaries. Prefer bounded-context modules within a small number of crates before introducing a crate for every layer, entity or feature.
- Create a separate crate only when it provides a concrete compile-time boundary, independent test/build target, legitimate reuse by another Platform adapter or a stable public library boundary.
- Do not create a generic `common`, `shared` or `utils` crate for unrelated types. Shared concepts must have an explicit domain owner or belong in Contracts when they are wire definitions.
- Avoid circular module dependencies and cross-context writes. Cross-context collaboration occurs through application interfaces or explicit domain events/commands, not direct access to another context's persistence internals.
- Keep the number of crates and abstractions proportional to the current system. A new module or trait must protect a meaningful invariant or replace a real external dependency; do not add indirection solely to imitate a textbook diagram.
- Do not mechanically port Go packages or translate Go interfaces one-for-one. Re-derive types, ownership and error handling from the accepted Platform domain.

### 4. Platform bounded contexts

The initial Platform modular monolith contains bounded contexts aligned to its accepted authority:

- **Organization and Identity:** Organizations, Instances, human and machine principals, memberships, roles and authentication integration.
- **Policy and Authorization:** Policy evaluation, Grants, revocation and bounded authorization context issuance.
- **Approval and Governance Audit:** approver eligibility, separation of duties, immutable Approval decisions and authority audit.
- **Project and Trust:** canonical Project identity, registration, Git-backed definition access/trust, Runtime enrollment and Host administrative enrollment/trust.
- **Work:** Work Packages, Work Items, dependencies, command idempotency, versions, status and acceptance.
- **Evidence and Artifacts:** Platform-owned durable Evidence capture/read authorization, Artifact identity/version metadata and storage boundary.
- **Usage and Governance Operations:** Usage capture/attribution, quotas, budgets, administrative reporting and lifecycle operations.

This is an initial domain map, not a mandate for one crate per context. Contexts may share a process and database while preserving ownership, application interfaces and transaction boundaries.

Platform explicitly excludes Runtime-owned Workflow execution, Execution/Step Execution state machines, scheduling, retry/recovery, timers, Assignment/Lease lifecycle, Host sessions, Provider execution and Worker OS/process control. Platform may authorize, register, inspect or govern those resources through contracts, but does not become their operational coordinator.

### 5. Persistence and transaction boundaries

- PostgreSQL remains the Platform relational database under ADR-0015. The choice of Rust database driver, query layer and migration runner is not made by this ADR.
- Each application command defines its own atomic Platform transaction. Work state, command outcome and Project journal Event follow ADR-0070/0074; Evidence/Usage/Artifact metadata and ingestion receipt follow ADR-0079.
- Platform outbox publication is committed with the Platform-owned records it represents. Network publication is at least once and consumers deduplicate by stable identity; no cross-product database transaction is implied.
- Artifact bytes remain behind the ArtifactStore port under ADR-0017. Secret material remains behind the governed secret-delivery/storage boundaries and must not be copied into domain Events or logs.
- Schema changes use forward-compatible expand/contract where rolling upgrades require it. The migration runner and file format for the Rust Platform must be selected in a separate implementation decision; ADR-0051's Go-specific goose runner is not silently assumed to be the Rust choice.
- No Runtime-owned data is written into Platform tables as a shortcut. Platform stores only its authoritative records and explicit, versioned references or captured snapshots from Runtime.

### 6. API, contracts and errors

- Platform APIs and Events are defined by Contracts under ADR-0083. HTTP handlers and transport adapters validate wire shapes and map them to application commands/queries.
- Domain and application layers use domain types and typed error categories, not HTTP status codes, JSON schema types or Protobuf messages.
- The API boundary maps application outcomes to the versioned error contract. Authorization failures, invalid input, stale versions, idempotency conflicts, missing/foreign resources and infrastructure failures remain distinguishable without disclosing unauthorized resource existence.
- Authentication and authorization are explicit inputs to each use case. No ambient global principal, Project, Organization or authorization context is permitted.
- Background jobs, webhooks and internal triggers enter through application use cases and the same authority checks as public requests; they do not bypass Policy or audit.

### 7. Testing and architectural enforcement

- **Domain tests** prove invariants and deterministic transitions without infrastructure.
- **Application tests** use fakes for Ports and verify authorization order, transaction intent, idempotency and failure behavior.
- **Adapter integration tests** exercise PostgreSQL constraints, transaction rollback, migrations, Artifact storage and message delivery.
- **Contract conformance tests** consume the canonical positive/negative fixtures and compatibility matrix under ADR-0083.
- **Security and resilience tests** cover Project isolation, revocation, Approval binding, secret redaction, outbox replay, duplicate commands, concurrent Work graph updates and Platform restart.
- **Architecture checks** enforce inward dependency direction, prevent Domain/Application imports of infrastructure packages and prevent direct persistence access across bounded contexts.
- Tests must validate behavior and failure semantics, not only that types compile or handlers return expected happy-path responses.

### 8. Technology choices intentionally deferred

This ADR does not select:

- HTTP framework, async runtime or RPC framework.
- PostgreSQL driver/query library or migration tool.
- Dependency injection/container library.
- Logging, tracing or metrics vendor.
- Cloud provider, deployment orchestrator or repository extraction plan.
- A universal event bus abstraction or generic repository framework.

Each choice requires a focused evaluation against the accepted architecture, operational requirements, licensing, maintenance and deployment targets. A framework choice must not weaken the dependency rules or become part of the domain model.

## Consequences

- Rust Platform can evolve independently of Runtime without duplicating authority or requiring premature microservices.
- Domain and application tests can run without PostgreSQL, network access or external providers; adapter tests prove the actual persistence and delivery guarantees.
- The initial workspace remains intentionally small. Crate boundaries emerge from stable ownership and compile-time needs rather than speculative decomposition.
- The Go implementation remains a behavioral and migration reference where verified, not a package-layout template.
- The exact Rust framework, async runtime, database adapter and migration runner remain open and must be decided before their implementation begins.
- No implementation code, crate skeleton, Cargo manifest, migration, API schema or dependency is authorized by this ADR.

## Alternatives considered

- **Port the Go package tree directly into Rust.** Rejected because package names encode legacy mixed responsibilities and would carry the old Platform/Runtime boundary into the rewrite.
- **Start with one microservice per bounded context.** Rejected because independent deployment and distributed transactions would add failure modes before ownership and contracts have proven stable.
- **Put every layer and domain concept in its own crate.** Rejected because excessive crate boundaries increase build and maintenance cost without necessarily strengthening the architecture.
- **Use one large crate with unrestricted module access.** Rejected because the modular-monolith boundary would exist only as convention and could erode during implementation.
- **Select frameworks and persistence libraries in this ADR.** Rejected because those choices require separate evidence and should not determine domain boundaries.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19, under the product owner's explicit delegation in the architecture continuation: "revise as proposed ADRs, accept them, or make changes and continue". Acceptance covers the modular-monolith, dependency, bounded-context and persistence-boundary constraints; framework, database adapter and migration-tool choices remain explicitly deferred.
