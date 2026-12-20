# Amaru Ecosystem Target Architecture

Status: **proposed**. This is a target to review, not an accepted ADR.

## 1. Design objective

Separate the ecosystem by **authority, responsibility and lifecycle**, not by extracting every module into a service.

> Brain recommends. Platform governs Project authority and durable records. Runtime coordinates and executes. Experience lets humans observe and direct. Contracts define how products interoperate.

Humans remain the ultimate authority for decisions that require human approval.

## 2. Product responsibilities

### 2.1 Amaru Platform — governance control plane

Platform owns organizational authority and administrative governance:
- Organizations, Instances, human identities, memberships, roles and Teams.
- Authentication, federation, machine-principal registration and revocation.
- Policies, Grants, authorization decisions and administrative trust.
- Approval eligibility, approver authority, decision records and audit of authority changes.
- Project registration, organizational ownership, trust posture and administrative configuration.
- Secret and credential metadata, ownership, scopes, grants and backend governance.
- Runtime registration, identity, trust and administrative fleet policy.
- Quotas, budgets, organization-level limits and governance reporting.
- Project-scoped Work Packages/Work Items and delivery-loop ledgers under ADR-0043/0070.
- The authoritative Project journal/Event replay under ADR-0074/0075.
- Artifact identity, versions and durable storage under ADR-0017.
- Durable Evidence capture, bundle metadata and authorized reads under ADR-0069/0071.
- Issuance or signing of bounded authorization context for trusted Runtime instances.

Platform does **not** own the Workflow engine, Assignment scheduler, Lease lifecycle, Worker health loop or execution retry/recovery state machine. It does retain Project-scoped Work state, the authoritative Project journal, Artifact metadata/storage and durable Evidence capture under accepted ADRs.

### 2.2 Amaru Runtime — execution control plane

Runtime owns operational coordination and execution:
- Pinned Workflow revisions and execution snapshots; definitions remain Git-backed under ADR-0043.
- No independent Work Package/Work Item or delivery-ledger authority; these remain Platform-owned under ADR-0043 and ADR-0070.
- Executions, Step Executions, dependency evaluation and state transitions.
- Scheduling, concurrency, retries, timeouts, cancellation, recovery and durable timers.
- Assignment creation, dispatch, acceptance, Lease renewal, expiry and fencing.
- Worker/Execution Host coordination and Provider resolution.
- Context assembly for a specific execution, using explicit and versioned inputs.
- Production of output bytes and execution Evidence facts for submission to Platform's accepted Artifact and Evidence capture boundaries.
- Execution event production and Runtime-local diagnostics; the authoritative Project journal and its replay surface remain Platform-owned under ADR-0074 and ADR-0075.
- Enforcement of Platform-issued authorization context at execution and capability-use boundaries.
- Runtime Console during the initial transition.

Runtime is authoritative for whether an execution is queued, running, waiting, interrupted, succeeded or failed. A successful result is evidence; it does not itself grant permission or constitute human acceptance.

### 2.3 Amaru Brain — advisory and assessment layer

Brain provides optional semantic assistance:
- Context relevance and prioritization.
- Effort and complexity estimation.
- Role, capability and Provider recommendations.
- Output completeness and quality assessments.
- Semantic decisions requiring model reasoning.

Brain cannot create Grants, approve actions, change Policy, issue credentials, lease Assignments or directly mutate authoritative Runtime state. Its outputs are recommendations with provenance and confidence/limitations, not authority.

Deterministic gates remain in Runtime or Platform according to the authority being checked. CEL may be used for deterministic expressions and gates; it is not a substitute for semantic reasoning.

### 2.4 Amaru Experience — human interaction layer

Experience provides cross-product human interaction:
- Organization, membership, Policy and Approval administration.
- Work, Workflow, execution and Evidence views.
- Approval inboxes and decision interfaces.
- Notifications, activity views and operator workflows.
- Consistent interaction across local, self-hosted and managed deployments.

Experience is a client. It does not own authoritative state, Policy evaluation, execution transitions or secrets. Existing Runtime Console remains in Runtime initially; extraction into a standalone Experience product should wait until cross-product interaction and independent release needs justify it.

### 2.5 Amaru Contracts — interoperability layer

Contracts owns versioned schemas and protocols, not their business logic:
- Platform ↔ Runtime control and authorization contracts.
- Assignment, Lease, execution request/result and cancellation contracts.
- Worker/Execution Host protocol.
- Artifact references and Evidence descriptors.
- Effective execution context and authorization context.
- Plugin manifests, capability descriptors and event envelopes.
- Brain request/response contracts where a stable boundary is needed.

Contracts needs compatibility policy, fixtures, validation tooling and ownership rules. The current packages/contracts is the starting asset. A separate repository is a distinct decision.

## 3. Authority and state ownership

| Concern | Authority / owner | Operational participant |
|---|---|---|
| Human identity, membership and roles | Platform | Experience presents; Runtime validates supplied identity context |
| Policy rules and Grants | Platform | Runtime enforces applicable bounded decisions |
| Approval authority and decision record | Platform | Runtime pauses/resumes execution and binds the decision to occurrence/Evidence |
| Project organizational ownership and trust | Platform | Runtime loads authorized Project snapshots and enforces trust constraints |
| Workflow definitions and Project configuration | Git-backed Project definitions; Platform governs trust | Runtime consumes pinned, authorized revisions; Experience edits through supported APIs |
| Workflow execution snapshots | Runtime | Platform supplies authorized Project reference/configuration |
| Work Packages, Work Items and delivery-loop ledgers | Platform | Runtime executes Work selected/authorized by Platform; Experience presents |
| Execution/Step lifecycle | Runtime | Experience observes and issues commands |
| Assignment and Lease lifecycle | Runtime | Execution Host accepts and performs bounded work |
| Worker administrative identity and enrollment | Platform | Runtime owns connection health, availability and active assignments |
| Provider/Capability execution availability | Runtime | Contracts define shape; Platform governs grants |
| Secret ownership, scopes and grants | Platform | Runtime resolves and delivers only authorized secrets to intended Host |
| Artifact identity, versions and durable blob storage | Platform | Runtime produces bytes and reports output; Contracts defines references |
| Durable Evidence capture, bundle metadata and authorized reads | Platform | Runtime/Host produce execution facts and Evidence inputs; Experience presents |
| Governance audit of authority changes | Platform | Runtime emits correlated operational events |
| Project journal and Event replay | Platform | Runtime emits execution facts; Contracts defines envelopes |
| Semantic recommendation | Brain | Platform/Runtime independently validate and decide whether to act |

A cross-product record may reference another product's resource, but must not create a second source of truth. Shared identifiers, correlation IDs and immutable digests connect records without shared databases.

## 4. Core interaction flows

### 4.1 Start an execution

1. A human or approved Trigger submits an execution request to Platform with the intended Project/Work reference and requested operation.
2. Platform validates the caller's authority, Project trust, Work eligibility (when applicable), Policy/Grant constraints and approval prerequisites.
3. Platform resolves and pins the exact Workflow or direct single-Step plan, configuration and immutable input references. It issues one signed `ExecutionDispatch` containing that plan, the optional Work association and a dispatch-bound Authorization Context.
4. Runtime authenticates the Platform issuer, validates the dispatch signature, audience, scope, expiry, revocation and immutable snapshot bindings, then durably accepts the dispatch and creates the Execution. Runtime does not resolve mutable Project/Work state or choose a different Workflow revision.
5. Runtime creates Assignments only for Capabilities covered by the dispatch-bound authorization and the exact pinned plan.
6. Execution Host accepts a scoped Assignment and receives only the context and resources required for that attempt.

A command is a request, not a fact. Runtime records the accepted command and resulting state transition. Events describe facts that have occurred.

### 4.2 Consequential action and Approval

1. Runtime identifies the action, principal, resource scope and Evidence digest.
2. Platform determines whether the actor has standing authority or a human Approval is required.
3. If approval is required, Platform records the authorized human decision and its Evidence binding.
4. Runtime persists the wait state and does not dispatch the gated action before a valid decision is available.
5. Before use, Runtime verifies that the decision still applies to the same occurrence and Evidence digest.
6. A changed digest requires a new decision; the old decision remains immutable history.

The exact API choreography, ownership of pending Approval requests, and behavior during Platform unavailability remain open for a dedicated ADR. The ownership principle is proposed here.

### 4.3 Secret delivery

1. Platform owns the secret reference, scope, Policy and authorization.
2. Runtime requests resolution for a specific Assignment and verifies authorization context.
3. Runtime delivers the secret through a protected channel to the intended Host/Provider.
4. Host keeps the value only for the required execution lifetime and prevents it from entering Events, logs, Artifacts or ordinary context.
5. Runtime records safe metadata and outcome, never the secret value.

### 4.4 Result and acceptance

1. Host returns an Execution Result and Artifact references.
2. Runtime validates the response against the Assignment/Lease and commits the execution transition within its own durable state boundary.
3. Runtime reports the result, Evidence inputs and Artifact content to Platform using an idempotent, versioned cross-product contract.
4. Platform validates attribution and durably captures Evidence and Artifact metadata under ADR-0017/0069. The handoff, acknowledgement, replay and partial-failure semantics are defined by ADR-0079 and its versioned contracts; no distributed database transaction is assumed.
5. Brain may assess completeness or quality and return a recommendation.
6. A human or deterministic Policy gate decides acceptance where required.

An Execution Result is evidence. It is not a Grant, Approval or acceptance decision.

## 5. Platform ↔ Runtime trust model

**Proposed direction:** Platform issues bounded, short-lived, audience-restricted authorization context to a registered Runtime. The context should identify organization/instance, Runtime identity, principal, Project/resource scope, permitted Capabilities, relevant Policy/Grant versions, expiry and correlation/provenance metadata.

Runtime validates the context locally and enforces it at command, Assignment and capability-use boundaries. An agent request or Brain recommendation is never authority.

The design must address:
- Signature/key rotation and Runtime identity.
- Expiry, revocation latency and Policy-version changes.
- Offline operation and Platform unavailability.
- Replay protection, audience binding and scope narrowing.
- Runtime compromise and the maximum authority of a compromised Runtime.
- Whether high-risk actions require an online re-check.
- Audit correlation between Platform decisions and Runtime enforcement.

A long-lived bearer token without bounded scope or revocation semantics is inadequate. A synchronous Platform call for every internal Runtime operation is also not the target.

## 6. Product and deployment topology

Product boundaries do not imply separate machines or processes in every deployment:
- Local installations may co-locate Platform and Runtime while preserving APIs, identity and contracts used remotely.
- Self-hosted and managed deployments may separate processes/infrastructure when operational needs justify it.
- Runtime uses the same Assignment contract for local and remote Execution Hosts.
- Brain may be absent, replaced or disabled without compromising authorization or execution correctness.
- Experience may be replaced without moving authoritative state.

Start with explicit modules and ports. Separate services and repositories only when independent release, security isolation, scaling or operational ownership justify them.

## 7. Non-goals

- No microservice-per-domain design.
- No direct cross-product database access.
- No Brain-controlled permissions or autonomous approval.
- No model-owned ambient context or unbounded access to project data.
- No automatic trust of repository/plugin content.
- No assumption that all existing Platform Go code belongs in Rust.
- No independent Experience repository before cross-product UX has stable contracts and release need.

## 8. Open architecture decisions

1. Must Platform be available for every new Runtime execution, or can Runtime operate with cached bounded authority?
2. Which actions require online authorization at use time?
3. Is Approval a Platform-owned resource with Runtime-owned pending-gate state, or is the request/decision split into explicit resources?
4. How are Policy/Grant revocations propagated to multiple Runtimes?
5. Is Project identity globally Platform-owned while operational state is Runtime-owned per Runtime/Instance?
6. What is event ownership and replay across Platform and Runtime?
7. Can one Platform govern multiple Runtime instances, and what is the tenancy/failure-isolation model?
8. Which contracts belong in shared Contracts versus product-specific APIs?
9. What is the minimum independently deployable Runtime boundary, and when does Execution Host become a separate product?
10. What is the Rust module/workspace strategy for Platform and Runtime?

Resolve these questions in ADRs before turning them into implementation assumptions.
