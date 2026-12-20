# Legacy Capability Mapping

Status: **proposed ownership mapping**. This maps the legacy domain and roadmap to target products. It does not move or close issues.

## 1. Ownership rules

- **Platform owns authority**: identity, organizational scope, Policy, Grants, Approval decisions, trust and administrative registration.
- **Runtime owns execution**: Workflow execution, Step/Execution state, scheduling, Assignments, Leases, recovery and execution coordination. Platform retains Project Work state, the Project journal, Artifact metadata/storage and durable Evidence capture under accepted ADRs.
- **Brain advises**: semantic recommendations and assessments only.
- **Experience presents**: user interaction and cross-product views, without authoritative state.
- **Contracts defines interoperability**: schemas and protocols without domain behavior.

Where responsibility is shared, the matrix distinguishes authority from operational participation.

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
| Approval occurrence/Evidence digest | Shared contract | Platform, Runtime | Runtime supplies occurrence-specific Evidence inputs; Platform assembles/captures authoritative Evidence and binds the decision to its immutable digest; Runtime validates at use time |
| Project registration and organizational ownership | Platform | Runtime, Experience | Separate identity/ownership from operational attachment |
| Project trust and content authorization | Platform | Runtime | Platform records trust; Runtime refuses untrusted content before execution |
| Project definitions in Git (.amaru) | Git-backed Project definitions | Platform, Runtime, Experience | Preserve ADR-0043; Platform controls trust and organizational constraints, Runtime consumes pinned revisions |
| Project configuration and Policy tightening | Platform authority | Runtime | Platform resolves effective configuration and Policy-constrained values into an immutable snapshot; Runtime validates, pins and applies only that snapshot |
| Work Packages and Work Items | Platform | Runtime, Experience, Brain | Preserve accepted Project-scoped Work ownership under ADR-0043/0070; any move to Runtime requires a superseding ADR and migration plan |
| Workflow/input/configuration snapshots | Platform | Runtime, Contracts | Platform resolves and authorizes exact immutable Workflow, direct-Step input and configuration snapshots; Runtime validates and pins the exact snapshot references at Execution creation |
| Execution and Step Execution state machines | Runtime | Contracts, Experience | Move from Platform; preserve explicit state and restart semantics |
| Durable timers, retries, cancellation, recovery | Runtime | Contracts | Move from Platform; preserve ADR-0042 safety invariants |
| Execution coordinator / workflow engine | Runtime | Platform, Contracts | Move from services/platform; redesign around target contracts |
| Runtime-to-Host Assignment creation and dispatch | Runtime | Contracts, Execution Host | Runtime creates/fences Assignments and Leases for Hosts; the Platform-to-Runtime signed Execution Dispatch and its authorization/snapshot binding are Platform-owned under ADR-0093 |
| Lease lifecycle, expiry and fencing | Runtime | Contracts, Execution Host | Runtime authoritative; Host validates bounded Lease |
| Worker/Execution Host enrollment and identity | Platform | Runtime, Contracts | Platform registers/trusts identity; Runtime owns live connection and assignment |
| Worker health, availability and scheduling | Runtime | Platform, Experience | Operational health/scheduling belong to Runtime |
| Capability definitions and schemas | Contracts | Runtime, Platform | Contracts defines wire shape; Runtime catalogs executable capabilities; Platform governs grants |
| Provider registry and resolution | Runtime | Contracts, Platform | Runtime resolves available Provider; Platform limits allowed use |
| Plugin manifest and package metadata | Contracts | Runtime, Platform | Contracts defines manifest; Runtime lifecycle/host; Platform trust/grants |
| Plugin execution host and sandbox | Runtime | Platform, Contracts | Runtime owns isolation/lifecycle; Platform owns installation permission/trust |
| Secrets, credentials and ownership | Platform | Runtime, Execution Host | Platform governs references, scope and grants; Runtime performs per-Assignment delivery |
| Artifact identity, versions and durable storage | Platform | Runtime, Contracts, Experience | Preserve ADR-0017; Runtime produces bytes and submits output through the Platform ArtifactStore boundary |
| Durable Evidence capture and authorized bundle reads | Platform | Runtime, Experience, Brain | Preserve ADR-0069/0071; Runtime/Host produce execution facts and Evidence inputs, Platform owns authoritative capture and query composition |
| Governance audit trail | Platform | Runtime, Contracts | Platform records authority mutations/decisions; correlate Runtime events |
| Project journal and Event replay | Platform | Runtime, Contracts | Preserve ADR-0074/0075; Runtime emits execution facts, Platform persists the authoritative Project journal and serves its accepted stream |
| Usage capture and Evidence attribution | Platform | Runtime, Experience, Brain | Runtime reports measurements; Platform persists attributable records under ADR-0069; Platform applies budgets/quotas |
| Quotas, budgets and organizational limits | Platform | Runtime | Platform sets limits; Runtime meters/enforces at operational boundaries |
| Delivery-loop ledger and Work state | Platform | Runtime, Brain, Experience | Preserve ADR-0043; Runtime owns execution scheduling/coordination, not the authoritative Work ledger |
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
- Assignment, Lease, Worker coordination and Provider resolution.
- Context assembly and execution-time Evidence production; Platform owns durable Artifact/Evidence records and reads under ADR-0017/0069/0071.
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
