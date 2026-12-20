---
title: Contracts owns cross-product schemas, compatibility and release governance
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0083. Contracts owns cross-product schemas, compatibility and release governance

## Context

Accepted decisions already establish the need for canonical, versioned contracts:

- [ADR-0004](0004-shared-versioned-contracts.md) requires one machine-readable contract source and shared fixtures for Platform, SDKs, clients, Plugins and Workers.
- [ADR-0025](0025-api-and-protocol-versioning-policy.md) defines major-version namespaces, additive-only changes within a major, breaking-change migration, protocol negotiation and SDK versioning.
- [ADR-0029](0029-worker-protocol-over-websocket-and-protobuf.md) defines the Worker protocol as Protobuf over WebSocket.
- [ADR-0047](0047-migrate-the-prototype-protocol-into-packages-contracts.md) establishes `packages/contracts` as the canonical Amaru home for migrated/adapted protocol definitions and fixtures.
- [ADR-0077](0077-multi-product-ecosystem-and-authority-boundaries.md) defines Contracts as a logical product responsibility for versioned schemas, protocols and conformance fixtures, without business logic.
- [ADR-0078](0078-platform-issued-bounded-authorization-context.md), [ADR-0079](0079-runtime-result-handoff-to-platform-evidence-and-project-journal.md), [ADR-0080](0080-platform-owns-approval-decisions-runtime-owns-execution-gates.md), [ADR-0081](0081-platform-project-work-ownership-and-runtime-workflow-snapshots.md) and [ADR-0082](0082-runtime-owns-execution-host-assignment-and-lease.md) create cross-product boundaries that must be represented consistently.

The existing ADRs define versioning principles but predate Contracts as a product responsibility. ADR-0047 also names the Platform contract owner as the package's single owner, and ADR-0025 assumes Platform negotiates Worker protocol versions. Those ownership assumptions no longer fit the accepted Platform/Runtime split.

## Decision

Contracts is the logical product responsibility that owns canonical cross-product schema definitions, protocol specifications, compatibility policy, conformance fixtures and contract release governance. Contracts owns the shape and compatibility of an interface; the product that owns the domain remains authoritative for its meaning and behavior.

### 1. Scope and ownership

Contracts owns:

- Machine-readable schemas and protocol definitions for product APIs, Events, authorization references, execution requests/results, Host/Assignment/Lease messages, Approval references, Artifact references and Evidence handoff.
- Version namespaces, compatibility declarations, deprecation metadata and cross-product compatibility matrices.
- Positive and negative fixtures, conformance suites and generated contract artifacts.
- Contract release notes and migration guidance for breaking or deprecated versions.

Contracts does not own:

- Product domain models, Policy evaluation, authorization decisions, Work or Execution state, scheduling, Evidence capture, Artifact storage, business workflows or user experience.
- Runtime validation policy beyond the normative protocol requirements. Each producer/consumer implements and tests its own adapter and domain behavior.
- Shared runtime libraries or a common business-logic package. A schema repository must not become a dumping ground for cross-product code.

The semantic owner remains the product that owns the domain:

- Platform approves the meaning of Organization, Project, Work, Policy, Grant, Approval, governance audit, Artifact metadata and durable Evidence records.
- Runtime approves the meaning of Execution, Step Execution, Assignment, Lease, Host session, execution result and operational Event source data.
- Experience and Brain may propose consumer requirements but cannot redefine Platform or Runtime authority.
- Cross-product contracts require review by every affected producer/consumer owner and Contracts. A schema change cannot transfer domain ownership.

### 2. Canonical source and repository lifecycle

- The existing `packages/contracts` directory remains the canonical source location in the current Amaru repository. This ADR does not create a repository or require immediate extraction.
- Contracts is a logical product boundary, not a deployment service. It may be versioned and released independently when consumer count and operational needs justify it.
- The canonical source contains schemas, protocol definitions, fixtures, compatibility metadata, documentation and generated outputs only where generation is deterministic and reproducible.
- Product repositories consume released or pinned contract versions. They must not copy a schema and silently maintain a divergent private variant.
- Generated SDK bindings and code artifacts are derived from canonical schemas by committed, reproducible tooling. Generated files are not manually edited as an alternative source of truth.
- Any future repository extraction requires a separate decision covering maintainers, release automation, security ownership, CI, package distribution and contribution policy.

This decision partially amends ADR-0047's statement that `packages/contracts` has a single Platform contract owner: the logical owner becomes Contracts, while the current path, migration provenance and canonical-source rule remain unchanged.

### 3. Versioning and compatibility

Preserve ADR-0004 and ADR-0025's versioning model:

- Public Platform HTTP APIs remain major-versioned by path (currently `/v1`).
- Named schema contracts use `amaru.<kind>/v<major>`; Protobuf packages use `amaru.<kind>.v<major>`.
- Within a major, changes must be backward-compatible and additive. A breaking change requires a new major and an explicit migration/deprecation plan.
- The previous public HTTP major remains supported for at least 12 months after the next major ships, as specified by ADR-0025.
- Worker and Provider handshakes negotiate a mutually supported major. Runtime selects the highest mutually supported major for Runtime-owned Worker/Provider protocols; Platform does not negotiate operational Host sessions.
- The client-facing Project Event stream remains Platform-owned and follows its own versioned Event contract and Project cursor semantics.
- SDK semver remains aligned to the API/protocol major it targets. SDKs must not claim compatibility with an unsupported contract major.

"Additive" does not automatically mean compatible for every encoding or direction. Each contract must specify:

- Whether unknown fields are ignored, preserved or rejected for each producer/consumer direction.
- Whether enum values are open to unknown values and how consumers handle them.
- Required versus optional fields, defaults and omission/null semantics.
- Ordering, identity, idempotency, replay, expiry and error behavior where applicable.
- Negotiation and minimum supported versions for independently upgraded consumers.

A new optional request field is not compatible if an existing strict consumer rejects it. Such a change requires a documented compatibility mechanism, capability/version negotiation or a new major; it must not be labelled additive by syntax alone. New enum values require tolerant consumers or an explicit negotiated capability. Protobuf field numbers are never reused; removed fields/numbers are reserved according to Protobuf compatibility rules.

### 4. Contract change and approval process

Every contract change follows this sequence:

1. The domain-owning product describes the semantic requirement, authority owner, security implications and failure behavior.
2. Contracts reviews the schema/protocol shape, naming, versioning, compatibility and fixture impact.
3. Every affected producer and consumer reviews compatibility and implementation feasibility.
4. Breaking or security-sensitive changes require an ADR or an amendment decision before schema publication.
5. The canonical schema, compatibility metadata, positive/negative fixtures and migration note are updated together.
6. Generated outputs are regenerated from the canonical source and checked for staleness.
7. Producer and consumer conformance gates pass before a contract version is released or adopted.
8. Deprecation and removal follow the support window and migration policy; no consumer is silently stranded.

A product owner may delegate routine additive changes within an accepted semantic boundary to named maintainers. That delegation does not authorize a maintainer or Contracts to change domain authority, weaken security invariants, introduce a breaking change or resolve an open product decision without the required approval.

### 5. Conformance and release requirements

- Each contract has positive and negative fixtures for valid shape, invalid shape, boundary values, unknown fields/enum values where relevant, and version negotiation.
- Every implementation language consumes the same canonical fixtures. A passing schema validator alone is not proof of correct authorization, state transitions, idempotency or failure behavior.
- Stateful semantics such as Lease fencing, outbox receipts, Approval binding, Work command replay and Project cursor ordering require producer/consumer integration tests in addition to schema fixtures.
- Protobuf compatibility is checked against the last released major using the repository's configured breaking-change tooling.
- CI must fail on schema/index drift, invalid references, stale generated artifacts, fixture divergence and unsupported breaking changes.
- A release publishes the contract version, compatibility matrix, supported consumer versions, deprecations and migration notes as one reviewable unit.
- Contracts must not include secret values, credentials, private keys or production customer data in schemas, examples or fixtures.

### 6. Ownership amendments to prior ADRs

- **ADR-0047:** the canonical package owner changes from the Platform contract owner to the Contracts product responsibility. The `packages/contracts` path and its migration provenance remain canonical until a separate repository decision.
- **ADR-0025:** Platform no longer negotiates Worker/Provider protocol majors. Runtime selects the mutually supported major for Runtime-owned Host and Provider protocols. Platform API versioning, HTTP support windows, SDK semver and client Event stream rules remain.
- **ADR-0004:** shared canonical contracts and fixtures apply across Platform, Runtime, Brain, Experience and SDK consumers; product boundaries do not create duplicate schema authorities.

These are partial amendments only. No prior ADR is wholly superseded by this decision.

## Consequences

- Contracts needs an explicit maintainer/approval process and a compatibility matrix across Platform, Runtime, Experience, Brain and SDK consumers.
- Platform and Runtime remain responsible for semantic correctness and domain-specific conformance; Contracts is responsible for canonical interface shape and compatibility.
- The current monorepo can host all logical products while preserving one canonical contract source.
- Runtime must own Worker/Provider protocol negotiation; Platform retains its public API and Project Event versioning.
- Breaking changes and security-sensitive interface changes require explicit review before implementation.
- CI and release automation are required gates before independent contract releases. This ADR defines the required outcome, not a selected toolchain or implementation.
- No schema, generated code, CI workflow, repository extraction or implementation is authorized by this ADR.

## Alternatives considered

- **Keep contract ownership inside Platform.** Rejected because Runtime and other products would depend on a Platform-owned release gate for their own operational protocols, and Platform would become an implicit owner of Runtime interfaces.
- **Let every product own private copies of its schemas.** Rejected because it recreates contract drift and makes cross-product compatibility unverifiable.
- **Make Contracts own domain semantics and business logic.** Rejected because that would create a second authority for Platform and Runtime decisions.
- **Extract a separate Contracts repository immediately.** Rejected because logical ownership and canonical schemas can be established in the existing monorepo before independent release operations are justified.
- **Treat every syntactically additive field as backward-compatible.** Rejected because strict request validation, enum handling and independently upgraded consumers can still break.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19, under the product owner's explicit delegation in the architecture continuation: "revise as proposed ADRs, accept them, or make changes and continue". Acceptance covers Contracts' logical ownership, governance and partial amendments to ADR-0025/0047; exact schemas, CI tooling and repository extraction remain separate work.
