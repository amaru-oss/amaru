# Legacy Architecture Assessment

Status: **assessment based on inspected repository evidence**. Prepared for [#535](https://github.com/amaru-oss/amaru/issues/535).

## 1. Executive assessment

The original Amaru repository describes an engineering execution platform coordinating people, AI agents, tools, knowledge, workflows and execution environments. Its product intent is broader than an agent manager: it combines governance, work coordination, durable workflow execution, integrations, evidence and human review.

The current architecture is a **single Platform product** with a modular-monolith implementation and a separate Worker role. The Platform owns the domain model, API contracts, policies and execution coordination. This is explicit in the repository README, PRD, ADR-0002 and ADR-0009.

The proposed ecosystem changes that center of gravity:
- **Platform** becomes the organizational authority and governance control plane.
- **Runtime** becomes the operational workflow and execution control plane.
- **Brain** provides recommendations and assessments, without authority.
- **Experience** provides human-facing interaction across products.
- **Contracts** defines versioned inter-product protocols and schemas.

This is an architectural evolution, not a rename. It must be expressed through new or superseding ADRs before code and backlog are reorganized. In particular, accepted ADRs currently assign durable execution and the coordinator to the Platform.

## 2. Product and architecture baseline

### 2.1 Product intent

The PRD's core invariants remain valuable:
- Humans define intent, scope, quality criteria and approval boundaries.
- Agents act only within explicit authority.
- Amaru integrates with Git, GitHub, issue trackers, IDEs, CI and specialized tools rather than replacing them.
- Results, decisions and evidence remain observable and auditable.
- Work survives failures without silently repeating unsafe side effects.
- Capabilities are referenced independently of specific vendors.

The original problem statement groups into four durable concerns:

1. **Governance** — identity, trust, permissions, consent, approvals and audit.
2. **Coordination** — work decomposition, workflow dependencies, lifecycle and human/agent collaboration.
3. **Interoperability** — capabilities, providers, workers, plugins and shared contracts.
4. **Evidence** — execution history, artifacts, checks, provenance, usage and review.

These are product-level concerns, not necessarily separate deployables.

### 2.2 Existing architecture

Observed in the architecture document and ADR-0009:
- A modular-monolith Platform with internal modules and enforced dependency boundaries.
- A Worker role that can be embedded in compact mode or run separately in server/Cloud deployments.
- Plugin hosts and external Providers run out of process.
- Modules become separate services only when a measured operational need justifies it.
- The Platform owns the durable state machine, execution coordination and event log.

Avoiding premature microservices remains sound. However, the proposed Platform/Runtime product boundary is not represented in the old modular-monolith decision.

## 3. Current repository assets

### 3.1 Contracts

The current packages/contracts contains:
- OpenAPI 3.1 HTTP API definitions.
- JSON Schemas for API resources and requests, Policy, Grants, Approvals, Principals, Evidence and usage.
- Event-stream schemas.
- amaru.provider/v1 schemas.
- amaru.worker.v1 Protobuf protocol.
- Shared fixtures consumed by Go and TypeScript tests.
- Contract structure, route-drift and compatibility checks.

Its README describes the package as 0.x and says there is no fully composed Platform public API yet. It is a real asset, but ownership and scope need to expand or be clarified for inter-product contracts.

### 3.2 Platform implementation

services/platform is a partial Go implementation, not an empty shell. Its README records implementation and validation status for domain state machines, typed Capabilities, Agent/Workflow definitions, Work Items, PostgreSQL stores, event streams, Worker interfaces, process execution and other modules.

The same README records incomplete work and evidence limits. This assessment does not promote locally tested or partially integrated code to production-ready status.

The inspected package structure includes domain, coordinator, worker, provider, store, ports, artifact, evidence and egress concerns. This confirms that execution coordination and worker-side concerns currently coexist inside the Platform Go module.

### 3.3 Legacy source and migration decisions

The repository's ADRs establish selective migration from an earlier internal Runtime:
- ADR-0032 pins a migration baseline.
- ADR-0047 adapts the predecessor protocol into packages/contracts.
- ADR-0049 adapts selected domain and ports into services/platform.
- ADR-0050 reimplements stores.
- ADR-0052 adapts the execution manager into the Platform Execution coordinator.
- ADR-0055 rewrites Policy, Grants and Project trust against the accepted Amaru model.

These ADRs do not instruct a line-by-line port. They distinguish adaptation, fresh implementation, deferral and reference-only use.

## 4. Architectural tensions introduced by the ecosystem model

| Existing decision or assumption | Conflict with target model | Required treatment |
|---|---|---|
| One Platform owns domain state, policies and execution coordination (PRD, ADR-0002, ADR-0009) | Governance authority and operational execution have separate product responsibilities and lifecycles | Define product topology and ownership; amend/supersede affected ADRs |
| Platform owns the durable Execution/Step state machine (ADR-0014/0042) | Runtime owns workflow execution, retries, leases and recovery | Preserve behavioral guarantees; relocate execution authority and state ownership |
| Coordinator lives in services/platform (ADR-0052) | Coordinator is a Runtime responsibility | Treat existing code as a source asset to decompose, not a Platform requirement |
| Work and operational records are Platform state (ADR-0043) | Execution and Step state belong to Runtime. Work Packages, Work Items, the Project journal, Artifact metadata and Evidence stay with Platform (ADR-0077, ADR-0081) | Move only execution state; define the handoff between both (ADR-0079) |
| Policy is evaluated in Platform and enforced by its coordinator (ADR-0037, ADR-0055) | Platform remains authority; Runtime must enforce without a synchronous round trip for every action | Define bounded authorization context, local enforcement and revocation semantics |
| Worker enrollment and per-Lease delivery are Platform responsibilities (ADR-0024) | Administrative identity/trust and Runtime assignment/lease operation are distinct | Split registration/trust from operational connection and Lease lifecycle |

## 5. Principles to preserve

1. Human authority for consequential actions.
2. Evidence-bound approvals and immutable historical decisions.
3. Explicit, durable execution semantics with no unsafe automatic replay.
4. Idempotency for externally visible side effects.
5. Versioned, UI-agnostic contracts and shared fixtures.
6. Least privilege, deny-by-default and explicit project trust.
7. No direct database sharing across product boundaries.
8. Modular internal architecture before service proliferation.
9. Local and remote execution paths implement the same Worker/Assignment contract.
10. Accepted architecture and implementation evidence remain separately labelled.

## 6. Assessment limits

This is a documentation-led assessment with targeted inspection of repository metadata, selected ADRs, product/architecture/security documents, issue bodies, package READMEs and repository directory structure.

It is **not a complete source-code audit**. Individual Go implementations, all tests, all open issues, every ADR and every predecessor-repository file were not exhaustively inspected. Where implementation status matters, this assessment relies on the repository's own status documentation and issue descriptions, and labels that evidence accordingly.

Baseline inspected: main at commit 116da53629b80ad42e5c719b1c2f3d11faf3de32.

## 7. Primary sources

- [README](../../../README.md)
- [PRD](../../product/PRD.md)
- [Feature catalog](../../product/FEATURE_CATALOG.md)
- [Architecture](../ARCHITECTURE.md)
- [Domain model](../DOMAIN_MODEL.md)
- [Policy and Approval shapes](../POLICY_AND_APPROVAL_SHAPES.md)
- [Security model](../../security/SECURITY_MODEL.md)
- [Contracts package](../../../packages/contracts/README.md)
- [Platform implementation status](../../../services/platform/README.md)
- [ADR-0002](../adr/0002-one-platform-multiple-deployment-models.md)
- [ADR-0009](../adr/0009-modular-monolith-platform-with-separate-worker-role.md)
- [ADR-0042](../adr/0042-durable-execution-with-explicit-restart-semantics.md)
- [ADR-0043](../adr/0043-project-definitions-in-git-teams-and-operational-state-in-platform.md)
- [ADR-0049](../adr/0049-adapt-the-prototype-domain-and-ports-into-services-platform.md)
- [ADR-0052](../adr/0052-adapt-the-prototype-execution-manager-into-the-execution-coordinator.md)
- [ADR-0055](../adr/0055-write-policy-grants-and-project-trust-in-amaru-with-the-prototype-as-reference.md)
