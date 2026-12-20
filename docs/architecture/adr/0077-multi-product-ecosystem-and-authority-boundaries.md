---
title: Amaru is a multi-product ecosystem with explicit authority boundaries
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0077. Amaru is a multi-product ecosystem with explicit authority boundaries

## Context

The accepted architecture defines one Platform product with a modular-monolith implementation and a separate Worker role ([ADR-0002](0002-one-platform-multiple-deployment-models.md), [ADR-0009](0009-modular-monolith-platform-with-separate-worker-role.md)). Durable execution and its coordinator were subsequently specified as Platform-owned state ([ADR-0042](0042-durable-execution-with-explicit-restart-semantics.md), [ADR-0052](0052-adapt-the-prototype-execution-manager-into-the-execution-coordinator.md)).

The ecosystem proposal separates governance/project authority from operational execution while retaining optional advisory and client products. The proposal is documented in the [ecosystem target architecture](../ecosystem/ECOSYSTEM_TARGET_ARCHITECTURE.md) and the [legacy architecture assessment](../ecosystem/LEGACY_ARCHITECTURE_ASSESSMENT.md). Those documents are proposals, not accepted decisions.

The boundary must not silently reassign domains already governed by accepted ADRs. In particular, accepted decisions place Project-scoped Work state and the Project journal in Platform ([ADR-0043](0043-project-definitions-in-git-teams-and-operational-state-in-platform.md), [ADR-0070](0070-project-scoped-work-command-contract.md), [ADR-0074](0074-project-change-events-for-work-workflows-and-agents.md), [ADR-0075](0075-serve-the-project-event-stream-over-websocket-from-the-committed-journal.md)); Artifact storage and version metadata in Platform ([ADR-0017](0017-content-addressed-artifact-store-filesystem-or-s3.md)); and durable Evidence capture and authorized bundle reads in Platform ([ADR-0069](0069-durable-evidence-capture-and-authorized-bundle-reads.md), [ADR-0071](0071-project-scoped-evidence-read-contract.md)). This ADR preserves those decisions rather than transferring their authority by implication.

## Decision

Amaru is organized as a multi-product ecosystem with five logical product responsibilities:

1. **Amaru Platform — governance and Project authority.** Owns Organizations and Instances, human and machine identity authority, memberships and Teams, Policy and Grants, Approval authority and decision records, Project registration and trust, secret ownership and authorization, Runtime enrollment and administrative trust, organizational quotas and budgets, governance audit, and durable Usage capture/attribution under ADR-0033/0069. It also retains the accepted Platform-owned Project and durable-record responsibilities listed below.
2. **Amaru Runtime — execution control plane.** Owns Workflow execution, Executions and Step Executions, scheduling and durable execution timers, retries and recovery, Assignments and Leases, Worker/Execution Host coordination and health, Provider and plugin execution lifecycle, and per-execution context assembly. It validates and enforces bounded authorization context issued by Platform. Runtime produces execution facts, Artifact content and Evidence inputs; it does not independently establish the authoritative Project journal, Artifact version history or durable Evidence bundle.
3. **Amaru Brain — advisory intelligence.** Produces semantic recommendations and assessments. It does not grant permissions, approve actions, issue credentials, create Assignments or mutate authoritative Platform or Runtime state.
4. **Amaru Experience — human interaction.** Presents and accepts user intent through supported product APIs. It does not own authoritative state, Policy decisions, execution transitions or secrets.
5. **Amaru Contracts — interoperability definitions.** Owns versioned schemas, protocol definitions and conformance fixtures. It does not own product business logic or runtime execution.

### Existing Platform-owned Project and durable-record responsibilities

Until a later ADR explicitly supersedes or amends the relevant accepted decisions, Platform remains authoritative for:

- Project-scoped Work Packages and Work Items, their ownership, versions, command outcomes and delivery-loop ledgers ([ADR-0043](0043-project-definitions-in-git-teams-and-operational-state-in-platform.md), [ADR-0070](0070-project-scoped-work-command-contract.md)).
- The authoritative per-Project journal and its committed Event cursor/replay surface. Runtime may produce execution facts, but Project journal persistence and the accepted client stream remain Platform responsibilities ([ADR-0074](0074-project-change-events-for-work-workflows-and-agents.md), [ADR-0075](0075-serve-the-project-event-stream-over-websocket-from-the-committed-journal.md)).
- Artifact identity, immutable blob storage boundary, version metadata and provenance. Runtime produces output bytes and reports them through the Platform boundary ([ADR-0017](0017-content-addressed-artifact-store-filesystem-or-s3.md)).
- Durable Evidence capture, authoritative metadata composition, Evidence bundle reads and their Project authorization boundary. Runtime and Execution Hosts are evidence producers; Platform validates attribution and persists the authoritative records ([ADR-0069](0069-durable-evidence-capture-and-authorized-bundle-reads.md), [ADR-0071](0071-project-scoped-evidence-read-contract.md)).
- Project definitions remain Git-backed, and Teams/membership remain Platform-owned as already decided in ADR-0043.

These are deliberate authority boundaries, not a claim that Platform executes the Workflow engine or owns the Runtime state machine. A future proposal may move one or more of these domains, but must name the affected ADRs, define data migration and compatibility, and preserve authorization, audit, replay and Evidence semantics.

### Cross-product rules

- Each authoritative concern has one owning product. Other products may hold references, projections or bounded snapshots, but must not create a competing source of truth.
- Products interoperate through explicit, versioned APIs and event contracts. They do not share private databases or rely on another product's internal source structure.
- Brain recommendations and Experience commands are inputs, never authority. Platform remains the authority for organizational/Project permissions and human decisions; Runtime remains the authority for execution lifecycle and Assignment/Lease state.
- Runtime emits execution facts and results; Platform owns the durable Project journal, Artifact records and Evidence capture where accepted ADRs assign that authority.
- The Execution Host remains an execution role within the Runtime product initially. It is not a separate product or repository by this decision.
- Product boundaries are logical responsibility and lifecycle boundaries. They do not require separate processes, machines, deployment units or repositories.
- Local deployments may co-locate Platform and Runtime while preserving the same authority rules and inter-product contracts used by separated deployments. Self-hosted and managed deployments may separate them when security, scaling or operational ownership justify it.
- The ecosystem must preserve supported local, self-hosted and managed deployment models without forking domain logic or contract semantics.
- Existing repositories remain the initial homes for their current responsibilities. This decision does not create repositories, mandate an extraction date or authorize a code migration.

This accepted decision supersedes the Platform-owned execution-coordinator/state-machine placement in ADR-0009, ADR-0042 and ADR-0052, and adapts ADR-0002's deployment model to a composition of logical products. It partially amends ADR-0043 by moving authoritative Execution and Step Execution state to Runtime; ADR-0043's Git-backed definitions, Platform-owned Teams, Work Packages/Work Items, Project journal, Approvals, Grants, trust decisions, delivery-loop ledgers, Usage, Artifact metadata and secrets remain Platform-owned. It also requires amendments to the cross-product integration assumptions in ADR-0069, ADR-0071 and ADR-0074: their Platform-owned Evidence capture/read and Project journal authority remain, but their current single-Platform transaction/snapshot coupling to Execution state cannot be carried across the new Runtime boundary unchanged. ADR-0075's public Project Event stream remains Platform-served; its source journal ingestion semantics must follow the ADR-0074 amendment. ADR-0017 and ADR-0070 remain unchanged. The follow-up ADR must define these handoffs before implementation. The affected legacy ADRs remain indexed as accepted because their remaining constraints still apply; this ADR is the authoritative amendment for the product ownership and placement described here.

## Consequences

- Product APIs, identity boundaries, execution persistence, Project journal ownership, Artifact/Evidence capture and failure semantics must be defined before implementation is moved across products.
- Moving execution state to Runtime while retaining Platform-owned Evidence capture and the Project journal creates cross-product handoffs. This ADR does not claim a distributed atomic transaction or silently weaken ADR-0069/0071/0074. A follow-up ADR must define Runtime transactional outbox/reporting, Platform idempotent ingestion, acceptance/acknowledgement, replay, stale-attempt fencing, Project cursor ordering/watermarks, Evidence completeness and read consistency, and how partial failure is represented before implementation.
- Runtime owns durable execution lifecycle and coordination; Platform remains the authority for Project Work state, journal, Artifact records and Evidence capture under the accepted ADRs above.
- Platform and Runtime may be developed and deployed independently only after their shared contracts and failure semantics are stable.
- Co-located deployments must exercise the same product contracts and authorization semantics; co-location must not become a second architecture.
- The current Platform implementation must be assessed by responsibility, not moved wholesale. Execution coordination and the execution state machine move to Runtime; Project and durable-record responsibilities listed above do not move by this ADR.
- Brain and Experience remain optional. Disabling or replacing either must not compromise authorization, execution correctness or human authority.
- Contracts needs explicit compatibility, versioning and release governance, which is addressed separately.
- This decision does not select the exact deployment topology, API transport, event transport, database technology or repository extraction sequence.

## Alternatives considered

- **Keep one Platform product and a separate Worker role.** This preserves the legacy topology but does not establish independent governance and execution responsibilities.
- **Move all operational state, Events, Artifacts and Evidence to Runtime immediately.** Rejected because it would silently conflict with accepted ADRs and conflate execution coordination with Project authority and durable audit records. Each such transfer needs its own superseding decision and migration plan.
- **Split every domain into microservices immediately.** Rejected because process and operational boundaries would precede stable ownership and contracts, increasing failure modes and deployment complexity.
- **Create a separate repository and independently deployable service for every product immediately.** Rejected because repository and release independence are not prerequisites for logical product boundaries. Extraction should follow proven ownership, consumer and operational needs.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19, under the product owner's explicit delegation in the architecture continuation: "revise as proposed ADRs, accept them, or make changes and continue". Acceptance covers the authority boundaries and semantics in this ADR; implementation, public schemas and deployment changes remain subject to subsequent reviewed work.
