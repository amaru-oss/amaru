---
title: Runtime remains standalone and Environment Workers extend Podman-first container execution
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders
---

# 0109. Runtime remains standalone and Environment Workers extend Podman-first container execution

## Context

Accepted ADR-0077 establishes Platform, Runtime, Brain, Experience and Contracts as distinct product responsibilities. Accepted ADR-0082 assigns live Execution Host coordination, Assignments and Leases to Runtime while Platform retains administrative enrollment and trust.

Amaru Lite is a pre-1.0 product and its useful workflows inform Runtime design, but accepted ADR-0112 makes continuity best-effort: breaking APIs, configuration, persisted data and internal contracts are allowed. Runtime's standalone value and Podman-first execution are target requirements, not a requirement to preserve every Lite implementation detail. The existing product is a standalone daemon with its own API, Console/WebUI and local execution capability. Today, the agent driver starts CLI child processes through src/process.rs; the repository also has Podman/Docker provider code in bot/src/runtime.rs and a bot runner that can run a whole daemon/bot image. Per-assignment container execution is therefore a target migration, not a claim about the current agent-turn path. The target makes containerized task execution the default, with Podman preferred and Docker supported. The distributed-execution work in Amaru Light #270 adds optional remote capacity to that same target; it must not replace local execution or make a remote Worker a prerequisite.

The topology also needs to distinguish two independent scaling dimensions:
- Platform may govern a fleet of multiple independent Runtime instances.
- One Runtime may coordinate a workload across its local execution host and zero or more remote Environment Workers.

These are different use cases and must not be conflated.

## Decision

The accepted design is:

### 1. Runtime is independently operable

- Product boundaries are independent of repository layout. Existing repositories may remain useful reference/documentation locations, but ADR-0112 allows new or reorganized repositories for rewritten products. Runtime Console/WebUI remains part of the Runtime product boundary; its repository placement is not a compatibility requirement.
- Runtime remains a first-class, independently deployable service with its own target API and optional Runtime Console/WebUI; legacy API compatibility is not guaranteed.
- Runtime can start, execute work, persist state and be operated without Platform, Brain, Contracts service, or Environment Workers. Its target data model and APIs may break from Amaru Lite before 1.0.
- Standalone, headless and Runtime Console are deployment/operation forms of the same Runtime product, not separate products.
- The Runtime Console remains owned and shipped with Runtime. Platform has its own separate API and frontend for cross-Runtime governance and fleet management; it does not replace or proxy every Runtime-local operation.
- Multiple Runtime instances may run without Platform. They remain independent, isolated and separately administered; no federation, shared scheduler or common execution state is implied.
- In standalone mode, local human/API/Trigger requests enter through the Runtime API; Runtime uses its local authentication, operator permissions, Project/Workflow/configuration inputs and existing standalone lifecycle to construct immutable execution snapshots. Platform-issued Execution Dispatch, Authorization Context, organizational Policy and Platform Evidence receipt are not prerequisites in this mode.
- Standalone mode also preserves the current Light-owned local project/workspace context, ticket intake and lifecycle, Forge/Git/PR operations, Workflow definitions/execution, settings and operational state. These local single-installation records are not Platform Work Packages/Work Items and do not create an Organization-wide authority model. When Platform-managed, Platform remains authoritative for Project/Work governance and Runtime consumes the authorized immutable references/snapshots.
- In Platform-managed mode, Platform supplies signed, scoped Execution Dispatch and Authorization Context; Runtime validates and enforces them without resolving mutable Platform Work/Workflow state. Platform's organizational governance applies only to the connected managed scope.
- Standalone mode preserves the existing single-installation authority model. It does not imply new multi-tenancy, organization-wide RBAC, fleet governance or shared identity across independent Runtime instances.
- Platform is optional. When explicitly adopted, it may provide centralized organizational governance, registration, visibility and fleet management across multiple independent Runtime instances. Registration does not merge their execution state or transfer their scheduler to Platform.

### 2. Containerized execution remains the default

- Runtime executes each Assignment in a container by default on its local execution host and on remote Environment Workers. This is the normal target path, not a special remote-only capability; the current direct agent CLI child-process path must be migrated.
- Podman is the preferred container provider. Docker and other compatible providers may be supported through one Runtime-owned provider/strategy abstraction.
- The same container strategy contract and lifecycle semantics apply to local execution and remote Environment Workers.
- Runtime owns container creation, image selection, workspace mounts, environment, resource limits, cancellation, cleanup and provider health/capability reporting.
- Workloads and agents never receive the host's Podman/Docker socket or unrestricted container-runtime API access. Workspace mounts and host filesystem access remain explicitly bounded.
- Native-process execution, if retained for a narrow compatibility or debugging case, is explicit opt-in. It is never the default and never an automatic fallback when a container provider is unavailable.
- Reuse or deliberately reconcile the existing Podman/Docker provider code in Amaru Light bot/src/runtime.rs. Do not assume the whole-daemon amaru-bot container lifecycle is identical to per-Assignment container execution, and do not introduce duplicate provider discovery/command handling.

### 3. Environment Workers are optional extensions

- A Runtime may use zero, one or many Environment Workers in either mode. Standalone Runtime does not require Platform for remote Worker enrollment, authorization, live dispatch or revocation; Platform-managed Runtime may use Platform for organizational enrollment/trust governance while Runtime retains live execution authority.
- A Worker is added only when a workload needs a capability unavailable on the Runtime's local machine, such as a different operating system, GUI session, hardware/device, local toolchain, MCP server or other environment-specific capability.
- A Worker is a bounded execution endpoint attached to a specific Runtime. It does not own Workflow scheduling, Execution lifecycle, Assignment/Lease authority, Runtime persistence or a separate control plane.
- Runtime owns live Worker connectivity, capability availability, placement, Assignment/Lease dispatch, result acceptance and operational health.
- For a standalone Runtime, the local operator is the trust authority: remote Worker enrollment must be explicitly operator-approved, each Worker must have its own bounded identity/credentials, and Runtime owns authorization, revocation, live connectivity, Assignment/Lease dispatch and recovery. The exact enrollment handshake, credential format/rotation and wire schemas are implementation/contract work; this ADR establishes their ownership and security invariants, not a premature protocol design.
- For a Platform-managed Runtime, Platform may govern administrative enrollment and organizational trust policy, but Runtime remains authoritative for live Worker connectivity, Assignment/Lease dispatch and execution. Platform is not in the live Runtime-to-Worker dispatch path. Platform-managed and standalone modes must use the same bounded Worker identity and Assignment semantics, with the trust authority/source explicit for each mode.
- The local execution host and remote Workers use the same Assignment and container strategy contracts; remote execution must not become a different semantic mode.

### 4. Keep fleet management separate from distributed execution

- Platform fleet management answers: "How do I govern and observe multiple independent Runtime instances?"
- Runtime distributed execution answers: "How does one Runtime execute a workload using its local environment and optional remote Workers?"
- Platform does not become the scheduler for a Runtime's Workers.
- A Runtime may be connected to Platform while continuing to expose and operate its own API and Console under Runtime's authentication/authorization rules.

## Consequences

- Runtime remains useful in a low-friction standalone installation and does not require operators to deploy Platform or remote Workers.
- Podman remains the preferred local and remote container provider; Docker compatibility does not change workflow or Assignment semantics.
- Environment Worker deployment is driven by explicit capability requirements rather than by a default assumption that every machine needs a full Runtime or a Worker agent.
- Runtime needs a provider abstraction and conformance tests covering Podman and Docker behavior, container isolation, mount boundaries, resource limits, cancellation, crash cleanup and orphan detection.
- The distributed execution architecture must preserve host affinity and workspace identity, including uncommitted and untracked state where the existing Light behavior requires it.
- Platform fleet APIs and Runtime Worker APIs remain distinct contract families.
- Runtime standalone must be tested with SQLite and no external broker, consistent with ADR-0108 and ADR-0106.

## Alternatives considered

- **Make Platform mandatory for every Runtime:** rejected because it breaks standalone operation and makes governance infrastructure a prerequisite for local execution.
- **Run a full independent Runtime on every remote machine for one distributed workload:** rejected as the default distributed-execution model; one Runtime should coordinate optional bounded Workers. Multiple standalone Runtimes remain valid for independent workloads.
- **Make Workers mandatory and move all execution off the Runtime host:** rejected because it discards the existing local execution model and adds deployment/operational complexity to every installation.
- **Make native processes the default and containers optional:** rejected because it reverses the confirmed container-first Runtime target and weakens the existing Podman/Docker deployment/provider capability. The current agent-turn child-process path must be migrated explicitly.
- **Require Podman exclusively:** rejected because Docker and compatible providers are useful alternatives; provider abstraction must preserve one execution contract.
- **Give workload containers access to the host container socket:** rejected because it lets workloads control the host runtime and escape the intended isolation boundary.

## Relationship to prior decisions

- **ADR-0077:** clarifies deployment and product-topology consequences without changing its accepted authority ownership matrix.
- **ADR-0082:** clarifies local/remote Execution Host parity and container-provider ownership; Runtime remains authoritative for live Assignment/Lease dispatch.
- **ADR-0084:** unchanged; Platform remains a modular monolith and does not absorb Runtime.
- **ADR-0087 and ADR-0108:** Runtime retains durable execution/recovery semantics and supports SQLite-first plus optional PostgreSQL persistence.
- **ADR-0094:** partially amended for standalone mode. The current v2 AssignmentAuthorization bound to Platform Dispatch/Authorization Context remains the Platform-managed mode contract. Standalone remote Workers require a Runtime-local, operator-authorized Assignment authority variant with the same bounded Assignment, Lease, fencing, idempotency and Host-audience semantics; they must not fabricate Platform Dispatch or Authorization Context. Q76 gates its transport, peer-authentication and wire-contract definition. Until those contracts are completed, the existing v2 schema is not standalone-remote-Worker complete.
- **ADR-0095:** partially amended for deployment mode. Platform remains the canonical registration/trust authority for Platform-managed Runtime and Host identities. In standalone mode, no Platform registration or trust projection is required; the local operator is the trust authority and Runtime owns its locally enrolled Worker identities, authorization and revocation. This does not permit a standalone Runtime to impersonate a Platform-managed Runtime or consume Platform authorization without a valid Platform registration.
- **ADR-0096:** its accepted enrollment/proof semantics preserve the same identity and proof-of-possession guarantees while defining distinct issuer/authority paths for managed and standalone enrollment. Q76 remains open for transport, peer authentication and wire-contract details.
- **ADR-0106:** standalone Runtime remains broker-independent.
- **Amaru Light #270, #331 and #432:** implementation and documentation work must preserve these invariants.

## Status and approval

Accepted by: Ricardo Lüders on 2026-12-20. The product owner explicitly selected Platform-independent remote Workers for standalone Runtime. Standalone Runtime is the local trust authority through operator-approved enrollment and owns Worker identity enforcement, authorization, revocation and Assignment/Lease lifecycle. Platform remains the registration/trust authority in managed mode; this ADR partially amends ADR-0095 only for standalone mode. Platform is not required for standalone remote execution. This ADR records architectural ownership and invariants; enrollment handshake, credential lifecycle, transport and versioned contract schemas remain implementation design work. Acceptance does not claim those mechanisms are already implemented.
