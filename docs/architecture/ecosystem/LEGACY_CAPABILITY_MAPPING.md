# Legacy Capability Mapping

Status: **proposed ownership mapping**. This maps the legacy domain and roadmap to target products. It does not move or close issues.

## 1. Ownership rules

- **Platform owns authority**: identity, organizational scope, Policy, Grants, Approval decisions, trust and administrative registration.
- **Runtime owns execution**: Workflow/Step execution, Execution state, scheduling, Assignments, Leases, recovery and execution coordination. Platform retains authoritative Project Work state, Work Packages/Items, delivery-loop ledger, Project journal, Artifact metadata/storage and durable Evidence capture under accepted ADRs.
- **Brain advises**: semantic recommendations and assessments only.
- **Experience presents**: user interaction and cross-product views, without authoritative state.
- **Contracts defines interoperability**: schemas and protocols without domain behavior.

Where responsibility is shared, the matrix distinguishes authority from operational participation.

## 1.1 Product and deployment topology

- Platform is an optional, independently deployable service with its own API and frontend. It centrally manages multiple Runtime instances when operators need enterprise governance and fleet-wide visibility.
- Runtime is an independently deployable daemon with its own API and optional Console. It can run as a single standalone instance without Platform. Multiple Runtimes can also run independently without Platform; they are not automatically clustered.
- Platform-managed Runtimes remain independent execution services. Platform registration does not transfer their scheduler, execution state, API or Console ownership.
- Environment Workers are optional remote execution endpoints connected to a Runtime. They are used only when tasks need capabilities unavailable locally (for example, a Windows-only tool/MCP server, GUI, OS-specific test environment or dedicated hardware).
- A Runtime may have zero, one or many Workers. Workers do not connect to Platform for dispatch and do not own workflows, scheduling or execution lifecycle.

## 2. Capability ownership matrix

| Legacy capability / concept | Proposed owner | Supporting products | Disposition and notes |
|---|---|---|---|
| Organizations, Instances, tenant boundaries | Platform | Experience, Runtime | Preserve; define whether Instance is deployment, logical scope or both |
| Human accounts, OIDC, sessions | Platform | Experience | Preserve ADR-0028 intent; rework API/session boundary |
| Membership, roles, Teams, separation of duties | Platform | Experience, Runtime | Preserve authority model; Runtime consumes verified identity/role context |
| Agent principals and sponsors | Platform identity model | Runtime, Brain | Platform defines attribution/authority; Runtime owns execution snapshots |
| Policies and rules | Platform | Runtime, Contracts | Platform authors/versions Policy; Runtime enforces bounded decisions |
| Grants and revocations | Platform | Runtime | Platform is source of authority; Runtime applies versioned/revocable grants |
| Approval eligibility and approver authority | Platform | Experience, Runtime | Platform determines who may decide |
| Approval decision and audit record | Platform | Runtime, Experience | Platform stores authoritative human decision; Runtime stores gate/occurrence linkage and wait/resume state |
| Approval occurrence/Evidence digest | Shared contract | Platform, Runtime | Runtime supplies occurrence-specific Evidence inputs; Platform captures authoritative Evidence and binds the decision to its immutable digest; Runtime validates at use time |
| Project registration and organizational ownership | Platform | Runtime, Experience | Separate identity/ownership from operational attachment |
| Project trust and content authorization | Platform | Runtime | Platform records trust; Runtime refuses untrusted content before execution |
| Project definitions in Git (.amaru) | Runtime-facing definition model | Platform, Experience | Preserve Git as definition source where accepted; Platform controls trust and org-level constraints |
| Project configuration and Policy tightening | Platform authority | Runtime | Platform owns Policy ceilings; Runtime validates/applies execution configuration |
| Work Packages, Work Items and delivery-loop ledger | Platform | Runtime, Experience, Brain | Preserve accepted Project-scoped Work authority under ADR-0043/0070; Runtime executes selected/authorized Work but does not own or independently accept Work state |
| Workflow definitions and Project configuration | Git (Project definitions); Platform governs trust | Runtime, Experience | Runtime consumes exact Platform-authorized revisions; Experience edits through supported APIs |
| Workflow execution snapshots | Runtime | Platform, Contracts | Platform resolves/authorizes; Runtime persists the exact immutable snapshot per Execution |
| Execution and Step Execution state machines | Runtime | Contracts, Experience | Move from Platform; preserve explicit state and restart semantics |
| Durable timers, retries, cancellation, recovery | Runtime | Contracts | Move from Platform; preserve ADR-0042 safety invariants |
| Execution coordinator / workflow engine | Runtime | Platform, Contracts | Move from services/platform; redesign around target contracts |
| Assignment creation and dispatch | Runtime | Contracts | Runtime authoritative |
| Lease lifecycle, expiry and fencing | Runtime | Contracts, Execution Host | Runtime authoritative; Host validates bounded Lease |
| Containerized task execution and provider lifecycle | Runtime | local/remote Execution Host | Target: container per Assignment, Podman preferred, Docker/compatible providers supported; migrate current agent CLI child-process path. Reconcile existing bot/src/runtime.rs provider code; native process only by explicit exception |
| Runtime durable persistence and restart | Runtime | SQLite first-class; PostgreSQL optional | Keep SQLite as a first-class target backend; validate both engines against ADR-0042/0044/0087 durability, outbox, idempotency, fencing and recovery semantics. Legacy Lite schema/on-disk compatibility is not guaranteed under ADR-0112; any import path is separately scoped. |
| Worker/Execution Host enrollment and identity | Platform in managed mode; local operator/Runtime in standalone mode | Runtime, Contracts | Managed mode: Platform registers/trusts Runtime and Host identities. Standalone mode: the local operator explicitly authorizes enrollment and Runtime owns local Worker trust/revocation. In both modes Runtime owns live connection, Assignment, Lease and execution lifecycle. |
| Worker health, availability and scheduling | Runtime | Platform, Experience | Operational health/scheduling belong to Runtime |
| Capability definitions and schemas | Contracts | Runtime, Platform | Contracts defines wire shape; Runtime catalogs executable capabilities; Platform governs grants |
| Provider registry and resolution | Runtime | Contracts, Platform | Runtime resolves available Provider; Platform limits allowed use |
| Plugin manifest and package metadata | Contracts | Runtime, Platform | Contracts defines manifest; Runtime lifecycle/host; Platform trust/grants |
| Plugin execution host and sandbox | Runtime | Platform, Contracts | Runtime owns isolation/lifecycle; Platform owns installation permission/trust |
| Secrets, credentials and ownership | Platform | Runtime, Execution Host | Platform governs references, scope and grants; Runtime performs per-Assignment delivery |
| Artifact identity, versions and durable storage | Platform | Runtime, Contracts, Experience | Preserve ADR-0017; Runtime produces bytes and submits output through the Platform ArtifactStore boundary |
| Durable Evidence capture and authorized reads | Platform | Runtime, Experience, Brain | Preserve ADR-0069/0071; Runtime/Host produce execution facts and Evidence inputs; Platform owns authoritative capture, metadata and authorized reads |
| Governance audit trail | Platform | Runtime, Contracts | Platform records authority mutations/decisions; correlate Runtime events |
| Operational event log and replay | Runtime | Platform, Contracts | Runtime owns execution facts; Platform owns governance facts; Contracts defines envelopes |
| Usage and cost telemetry | Runtime | Platform, Experience, Brain | Runtime records execution usage; Platform applies budgets/quotas; Brain may analyze |
| Quotas, budgets and organizational limits | Platform | Runtime | Platform sets limits; Runtime meters/enforces at operational boundaries |
| Delivery loop / reconciliation | Platform (policy, ledger, controls); Runtime (orchestration) | Brain, Experience | Split by ADR-0085: Platform owns the ledger and budgets, Runtime runs the loop, Brain may recommend. Deferred by ADR-0117 |
| Context assembly | Runtime | Brain, Platform, Contracts | Runtime assembles explicit authorized context; Brain may score relevance; Platform constrains access |
| Semantic effort estimation | Brain | Runtime, Experience | Recommendation only; Runtime may consume as advisory input |
| Context relevance scoring | Brain | Runtime | Recommendation only; Runtime decides whether/how to use it |
| Output completeness assessment | Brain | Runtime, Experience | Assessment is evidence/recommendation, not acceptance |
| Human-facing console and cross-product activity | Experience (future) | Platform, Runtime | Keep Runtime Console in Runtime initially; extract only after stable APIs/release need |
| CLI and SDKs | Client/tooling layer (future) | Contracts, Platform, Runtime | Defer repo split; generated clients follow stable contracts |

## 3. Existing issue disposition — initial guidance

This is a routing guide, not an issue migration operation.

### 3.1 Platform-oriented legacy work

Review and decompose these areas into Platform governance work where issue scope supports it:
- #16 WP-M3-04 Policy, Grants and Approval — split authority/decision ownership from Runtime enforcement and execution-gate behavior.
- #132 Capability policy and grants — Platform authority; Runtime enforcement.
- #187 Consequential-action classification — Platform Policy semantics; Runtime enforcement at use time.
- #188 Audit trail of approvals, grants and Policy changes — Platform governance audit, correlated with Runtime events.
- #168 Egress consent — Platform consent/Policy; Runtime/Host connection-time enforcement.
- #163 Secrets port and backends — Platform secret ownership/scope; Runtime per-Assignment delivery.
- #92 local authentication and #99 scoped/revocable automation tokens — Platform identity and machine-principal governance.
- #100 Worker registration — Platform administrative enrollment/trust only; Runtime operational connection/availability.
- #146 Capability manifest/health — Contracts for manifest shape, Runtime availability, Platform registration/trust.

Existing issue states and branch dependencies must be rechecked before replacement tasks are created. Do not close, relabel or move existing issues as part of this mapping.

### 3.2 Runtime-oriented work

Keep execution concerns with Runtime, even where the legacy implementation currently places them in services/platform:
- Workflow and Execution lifecycle, coordinator, timers, retries and recovery.
- Runtime execution coordination for Work selected/authorized by Platform; it does not own Work Packages, Work Items or the delivery-loop ledger.
- Assignment, Lease, Worker coordination and Provider resolution.
- Context assembly and output production; Platform owns durable Artifact and Evidence records.
- Plugin execution lifecycle and Runtime Console.
- Existing amaru-light Runtime issues, including plugin-system epic #303, remain Runtime unless a narrower contract or Platform-authority subtask is identified.

### 3.3 Contracts extraction candidates

Promote protocol/schema ownership, not whole implementation issues:
- Coordinator–Host/Worker protocol (#323).
- Semantic Decision API (#337).
- Plugin manifest (#304).
- Plugin workflow step (#305).
- Plugin event delivery (#316).
- MCP schema mapping (#315).
- Assignment, Lease, Execution Request/Result, Artifact Reference, Effective Execution Context and Authorization Context.

The current packages/contracts remains the starting point. A separate Contracts repository should wait until release ownership and cross-product consumers justify it.

### 3.4 Keep deferred until a boundary is proven

- Execution Host extraction: keep inside Runtime until Assignment/Lease contracts, independent release cadence and operational ownership are stable.
- Experience extraction: keep Runtime Console in Runtime initially.
- SDK/CLI repositories: defer until public contracts stabilize and multiple consumers need independent releases.
- Do not create a repository for each plugin or adapter before independent maintenance needs exist.

## 4. Mapping caveats

1. A capability may involve several products without being jointly owned. Identify one authority owner.
2. An issue may split into multiple tasks; do not move it wholesale because its title matches a product.
3. Legacy labels such as area:* describe concerns, not repository ownership.
4. project:* labels should be introduced only after repositories and ownership are formalized.
5. This mapping does not claim that a feature is implemented or validated.
