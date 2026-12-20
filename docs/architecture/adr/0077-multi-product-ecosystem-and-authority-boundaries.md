---
title: Amaru is a multi-product ecosystem with explicit authority boundaries
status: proposed
date: 2026-12-19
deciders:
---

# 0077. Amaru is a multi-product ecosystem with explicit authority boundaries

## Context

The original Amaru architecture defines one Platform product with a modular-monolith implementation and a separate Worker role ([ADR-0002](0002-one-platform-multiple-deployment-models.md), [ADR-0009](0009-modular-monolith-platform-with-separate-worker-role.md)). The Platform owns organizational concerns and durable execution coordination.

The ecosystem proposal separates governance authority from operational execution while retaining optional advisory and client products. The proposal is documented in the [ecosystem target architecture](../ecosystem/ECOSYSTEM_TARGET_ARCHITECTURE.md) and the [legacy architecture assessment](../ecosystem/LEGACY_ARCHITECTURE_ASSESSMENT.md). Those documents are proposed architecture, not accepted decisions.

The distinction must be explicit because the change affects the ownership of durable state, Policy enforcement, approvals, Worker lifecycle, artifacts, events and contracts. It must not be mistaken for a requirement to create microservices or repositories immediately.

## Decision

Amaru is organized as a multi-product ecosystem with five logical product responsibilities:

1. **Amaru Platform — governance authority.** Owns Organizations and Instances, human and machine identity authority, memberships and roles, Policy and Grants, Approval authority and decision records, Project registration and trust, secret ownership and authorization, Runtime enrollment and administrative trust, organizational quotas and budgets, and governance audit.
2. **Amaru Runtime — operational execution authority.** Owns Work and delivery state, Workflow interpretation and snapshots, Executions and Step Executions, scheduling and durable timers, retries and recovery, Assignments and Leases, Worker/Execution Host coordination and health, Provider and plugin execution lifecycle, execution context assembly, Artifact lifecycle, operational Evidence, and operational event history.
3. **Amaru Brain — advisory intelligence.** Produces semantic recommendations and assessments. It does not grant permissions, approve actions, issue credentials, create Assignments or mutate authoritative Platform or Runtime state.
4. **Amaru Experience — human interaction.** Presents and accepts user intent through supported product APIs. It does not own authoritative state, Policy decisions, execution transitions or secrets.
5. **Amaru Contracts — interoperability definitions.** Owns versioned schemas, protocol definitions and conformance fixtures. It does not own product business logic or runtime execution.

The following rules apply across these products:

- Each authoritative concern has one owning product. Other products may hold references, projections or bounded snapshots, but must not create a competing source of truth.
- Products interoperate through explicit, versioned APIs and event contracts. They do not share private databases or rely on another product's internal source structure.
- Brain recommendations and Experience commands are inputs, never authority. Platform remains the authority for organizational permissions and human decisions; Runtime remains the authority for operational execution state.
- The Execution Host remains an execution role within the Runtime product initially. It is not a separate product or repository by this decision.
- Product boundaries are logical responsibility and lifecycle boundaries. They do not require separate processes, machines, deployment units or repositories.
- Local deployments may co-locate Platform and Runtime while preserving the same authority rules and inter-product contracts used by separated deployments. Self-hosted and managed deployments may separate them when security, scaling or operational ownership justify it.
- The ecosystem must preserve the supported local, self-hosted and managed deployment models without forking domain behavior or contract semantics.
- Existing repositories remain the initial homes for their current responsibilities. This decision does not create repositories, mandate an extraction date or authorize a code migration.

If accepted, this decision supersedes the single-product Platform/Worker ownership assumptions in ADR-0009 and adapts ADR-0002's deployment model to a composition of products. Existing ADR records and statuses remain unchanged until this decision is accepted and the index is updated accordingly.

## Consequences

- Product APIs, events, identity boundaries and data ownership must be defined before implementation is moved across products.
- Platform and Runtime may be developed and deployed independently only after their shared contracts and failure semantics are stable.
- Co-located deployments must exercise the same product contracts and authorization semantics; co-location must not become a second architecture.
- The current Platform implementation must be assessed by responsibility, not moved wholesale. Execution coordination and operational state are Runtime concerns even if legacy code currently places them in Platform.
- Brain and Experience remain optional. Disabling or replacing either must not compromise authorization, execution correctness or human authority.
- Contracts needs explicit compatibility, versioning and release governance, which is addressed separately.
- The product boundary does not decide the exact deployment topology, API transport, event transport, database technology or repository extraction sequence.

## Alternatives considered

- **Keep one Platform product and a separate Worker role.** This preserves the legacy topology but does not establish the desired independent governance and execution responsibilities.
- **Split every domain into microservices immediately.** Rejected because process and operational boundaries would precede stable ownership and contracts, increasing failure modes and deployment complexity.
- **Create a separate repository and independently deployable service for every product immediately.** Rejected because repository and release independence are not prerequisites for logical product boundaries. Extraction should follow proven ownership, consumer and operational needs.

## Approval

Proposed by: ChatGPT · Approval pending. This ADR remains proposed until explicitly accepted by the product owner.
