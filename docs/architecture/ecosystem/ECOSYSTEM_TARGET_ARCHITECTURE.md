# Amaru Ecosystem Target Architecture

Status: **proposed**. This is a target to review, not an accepted ADR.

## 1. Design objective

Separate the ecosystem by **authority, responsibility and lifecycle**, not by extracting every module into a service.

> Brain recommends. Platform governs Project authority and durable records. Runtime coordinates and executes. Experience lets humans observe and direct. Contracts define how products interoperate.

Humans remain the ultimate authority for decisions that require human approval.

## 2. Product responsibilities

### 2.1 Amaru Platform — optional centralized management and governance service

Platform is an independently deployable service with its own API and frontend. It is optional for Runtime operation and provides centralized, enterprise-oriented management when an operator chooses to register multiple Runtime instances. Platform owns organizational authority and administrative governance:
- Organizations, Instances, human identities, memberships, roles and Teams.
- Authentication, federation, machine-principal registration and revocation.
- Policies, Grants, authorization decisions and administrative trust.
- Approval eligibility, approver authority, decision records and audit of authority changes.
- Project registration, organizational ownership, trust posture and administrative configuration.
- Secret and credential metadata, ownership, scopes, grants and backend governance.
- Runtime registration, identity, trust and administrative fleet policy.
- Quotas, budgets, organization-level limits and governance reporting.
- Project-scoped Work Packages, Work Items, dependency eligibility and authoritative delivery-loop state.
- Artifact identity, versions and durable storage, plus authoritative Evidence capture and authorized reads.
- Issuance or signing of bounded authorization context and immutable Execution Dispatch for trusted Runtime instances.

Platform does **not** own the workflow engine, Assignment scheduler, Lease lifecycle, Worker health loop, retry/recovery engine or operational execution history.

### 2.2 Amaru Runtime — independently operable execution service

Runtime is an independently deployable daemon/service with its own API and an optional Runtime Console UI. It can run alone on a developer workstation, server or VPS without Platform or Environment Workers. Multiple Runtime instances may run independently without Platform; connecting them to Platform enables centralized management but does not combine their execution state. Runtime owns operational coordination and execution:
- In Platform-managed mode, consumption of Platform-authorized Git-backed Workflow revisions and signed Execution Dispatches; Runtime persists the exact immutable Workflow/plan/configuration/input snapshots bound by the dispatch.
- In standalone mode, acceptance of locally authenticated operator/API/Trigger requests and preservation of Runtime-local Project/workspace context, ticket intake/lifecycle, Forge/Git/PR operations, Workflow definitions/execution, settings and operational state. Runtime uses its local configuration and authority model to construct immutable execution snapshots. These local single-installation records are not Platform Work Packages/Work Items and do not create Organization-wide governance. This mode does not require Platform-issued dispatches, Platform authorization contexts or a Platform connection; it retains the product goal of low-friction standalone operation without guaranteeing compatibility with Amaru Lite's current APIs, data model or implementation.
- Platform-issued Authorization Context and Execution Dispatch verification applies when Runtime is registered/operated in Platform-managed mode. It does not disable or replace Runtime's local authority and configuration model in standalone mode.
- Executions, Step Executions, dependency evaluation and state transitions.
- Scheduling, concurrency, retries, timeouts, cancellation, recovery and durable timers.
- Assignment creation, dispatch, acceptance, Lease renewal, expiry and fencing.
- Worker/Execution Host coordination and Provider resolution.
- Containerized execution is the default for every Runtime Assignment on the local Host and on any authorized remote Environment Worker. Podman is the preferred container provider; Docker and other compatible providers may be supported through the same provider/strategy abstraction. Remote Workers may be used in either mode. Platform governs enrollment/trust in managed mode; standalone Runtime uses operator-approved local Worker trust under accepted ADR-0096/0109. The current v2 Assignment schema remains managed-mode-only; Accepted ADR-0110 defines standalone Runtime-local Assignment authority; Q76/ADR-0113 settle the protocol families, while exact wire encoding and peer-authentication/bootstrap conformance remain implementation work. Native-process execution, if retained, is an explicit opt-in/exception and never an automatic fallback.
- Runtime persistence keeps SQLite as a first-class option; PostgreSQL is an optional operator-selected backend. Legacy Amaru Lite schema/data compatibility is not guaranteed under ADR-0112. Both must satisfy the same execution durability, outbox, idempotency, Lease/fencing and recovery semantics; no forced database migration is part of Runtime adoption.
- Runtime owns the execution strategy/provider lifecycle, container creation, workspace mounts, resource limits, cancellation and cleanup. Workloads/agents never receive the host's container runtime socket/API or unrestricted host filesystem access.
- Implementation baseline note: current Amaru Light agent turns are spawned as child processes through src/process.rs; the existing Podman/Docker provider code in bot/src/runtime.rs is used by the bot/container runner. Moving each Runtime Assignment into a container is a deliberate target migration, not a claim that the current agent-turn path is already isolated.
- Environment Workers extend this existing container-based execution model to other machines and capabilities; they do not replace it or make remote execution mandatory.
- Context assembly for a specific execution, using explicit and versioned inputs.
- Production of output bytes and execution Evidence facts for submission to Platform's Artifact and Evidence capture boundaries.
- Runtime-local execution events and durable result outbox; the authoritative Project journal and replay surface remain Platform-owned.
- Enforcement of Platform-issued Authorization Context at execution and Capability-use boundaries in managed mode; Runtime-local operator/configuration authority in standalone mode.
- Runtime Console, which remains a Runtime-owned UI and can be accessed directly whether or not the Runtime is registered with Platform.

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

### 2.4 Amaru Experience — cross-product human interaction layer

Platform's frontend is the enterprise/cross-Runtime interface, while Runtime's optional Console is the direct interface to one Runtime. Experience provides cross-product human interaction:
- Organization, membership, Policy and Approval administration.
- Work, Workflow, execution and Evidence views.
- Approval inboxes and decision interfaces.
- Notifications, activity views and operator workflows.
- Consistent interaction across local, self-hosted and managed deployments.

Experience is a client. It does not own authoritative state, Policy evaluation, execution transitions or secrets. Platform frontend and Runtime Console are distinct UIs with distinct scopes. Runtime Console remains Runtime-owned and independently usable; it is not replaced by Platform UI. A separate Experience product is not required by this model.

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

## 2.6 Deployment and connection model

The products are not mandatory tiers in one installation:

- **Standalone Runtime:** one Runtime daemon/API, with its optional Console. No Platform or Environment Worker is required.
- **Multiple independent Runtimes:** operators may run several isolated Runtime instances without Platform. Each has its own state, API, lifecycle and administration; there is no implied federation or shared control plane.
- **Platform-managed fleet:** one Platform service/API/frontend can register and manage multiple independent Runtime instances. Platform provides organizational, administrative and fleet-wide visibility; each Runtime continues to own its own execution lifecycle, API and optional Console.
- **Remote execution capacity:** a Platform-managed Runtime may connect to zero, one or many Environment Workers. Workers are added only when a workload requires a remote OS, GUI, device, tool, MCP server or other capability unavailable in the Runtime's local environment. Standalone Runtime local execution and optional remote Worker operation are accepted under ADR-0109. Remote Worker enrollment uses the local operator/Runtime trust authority; accepted ADR-0110 defines the standalone Assignment authority variant, while exact wire encoding and peer-authentication/bootstrap conformance remain implementation work under Q76.

Environment Workers connect to Runtime, not directly to Platform for assignment coordination. In Platform-managed mode, Platform may govern their enrollment/trust and administrative identity, but Runtime owns live connectivity, capability availability, Assignment/Lease dispatch and execution coordination. Standalone Runtime's local Worker enrollment/trust path is accepted under ADR-0096/0109; the mode-specific Assignment wire encoding and peer-authentication bootstrap conformance remain implementation work under Q76. Platform registration does not make Platform the Runtime's scheduler.

The Runtime API and Console remain directly accessible under the Runtime's own authentication and authorization rules. Platform UI is a separate, broader administrative interface; it does not proxy or replace every Runtime-local operation.

## 3. Authority and state ownership

The matrix below describes the **Platform-managed integration mode**. Standalone Runtime preserves its existing local single-installation Project/workspace, ticket, Workflow, Forge and operational state model; it does not create or emulate Platform Organization/Work governance. Platform-owned Work/Project authority applies when the Runtime is connected to Platform-managed workflows.


| Concern | Authority / owner | Operational participant |
|---|---|---|
| Human identity, membership and roles | Platform | Experience presents; Runtime validates supplied identity context |
| Policy rules and Grants | Platform | Runtime enforces applicable bounded decisions |
| Approval authority and decision record | Platform | Runtime pauses/resumes execution and binds the decision to occurrence/Evidence |
| Project organizational ownership and trust | Platform | Runtime loads authorized Project snapshots and enforces trust constraints |
| Workflow definitions and Project configuration | Git-backed Project definitions; Platform governs trust and authorization | Runtime consumes exact Platform-authorized revisions; Experience edits through supported APIs |
| Workflow execution snapshots | Runtime | Platform resolves and authorizes the revision; Runtime persists the exact immutable snapshot per Execution |
| Work Packages, Work Items and delivery-loop ledger | Platform | Runtime executes Work selected/authorized by Platform; Experience presents |
| Execution/Step lifecycle | Runtime | Experience observes and issues commands |
| Assignment and Lease lifecycle | Runtime | Execution Host accepts and performs bounded work |
| Worker administrative identity and enrollment | Platform in managed mode; local operator/Runtime in standalone mode (ADR-0096/0109) | Runtime owns connection health, availability and active Assignments; Q76 implementation conformance covers standalone Assignment wire encoding and peer authentication |
| Provider/Capability execution availability | Runtime | Contracts define shape; Platform governs grants |
| Secret ownership, scopes and grants | Platform | Runtime resolves and delivers only authorized secrets to intended Host |
| Artifact identity, versions and durable blob storage | Platform | Runtime produces bytes and submits output through the Platform ArtifactStore boundary |
| Durable Evidence capture and authorized reads | Platform | Runtime/Host produce execution facts and Evidence inputs; Experience presents |
| Project journal and Event replay | Platform | Runtime emits execution facts; Contracts defines envelopes |
| Governance audit of authority changes | Platform | Runtime emits correlated operational events |
| Semantic recommendation | Brain | Platform/Runtime independently validate and decide whether to act |

A cross-product record may reference another product's resource, but must not create a second source of truth. Shared identifiers, correlation IDs and immutable digests connect records without shared databases.

## 4. Core interaction flows

### 4.1 Start an execution

Execution entry differs by deployment mode; the Runtime execution lifecycle after acceptance is shared.

**Standalone Runtime:**
1. A local human, API client or configured Trigger submits an execution request directly to the Runtime API.
2. Runtime applies its local authentication, operator permissions, Project trust/configuration and existing standalone policy behavior. This is a single-installation/local authority boundary, not Platform organizational governance.
3. Runtime resolves the locally available Workflow/plan, configuration and immutable inputs, then persists the exact execution snapshot it will run. No Platform-issued `ExecutionDispatch` or Platform Authorization Context is required.

**Platform-managed Runtime:**
1. A human or approved Trigger submits an execution request to Platform with the intended Project/Work reference and requested operation.
2. Platform validates caller authority, Project trust, Work eligibility (when applicable), Policy/Grant constraints and approval prerequisites.
3. Platform resolves and pins the exact Workflow or direct single-Step plan, configuration and immutable input references. It issues one signed `ExecutionDispatch` containing that plan, optional Work association and dispatch-bound Authorization Context.
4. Runtime authenticates the Platform issuer, validates dispatch signature, audience, scope, expiry, revocation and immutable snapshot bindings, then durably accepts the dispatch and creates the Execution. Runtime does not resolve mutable Platform Project/Work state or choose a different Workflow revision.

**Shared execution path:**
5. Runtime creates Assignments only for capabilities authorized by the active mode and the exact pinned plan.
6. The local Execution Host or a remote Environment Worker accepts a scoped Assignment and receives only the context and resources required for that attempt.

A command is a request, not a fact. Runtime records the accepted command and resulting state transition. Events describe facts that have occurred.

### 4.2 Consequential action and Approval

In Platform-managed mode, Platform determines organizational standing authority and human Approval requirements; it records authorized decisions and Evidence bindings. Runtime persists the wait state, does not dispatch a gated action before a valid decision is available, and verifies that the decision applies to the same occurrence and Evidence digest. A changed digest requires a new decision; the old decision remains immutable history.

In standalone mode, Runtime applies only the local operator/authentication and approval behavior supported by the standalone product. It must not claim to enforce Platform Organization/Project Policy or Platform-issued human Approval when Platform is absent. The exact local behavior remains governed by the Runtime standalone contract and must not be silently expanded into multi-tenancy/RBAC.

The exact managed-mode API choreography, ownership of pending Approval requests, and behavior during Platform unavailability remain open for a dedicated ADR.

### 4.3 Secret delivery

In Platform-managed mode, Platform owns secret references, scopes, Policy and authorization. Runtime resolves only the secret authorized for a specific Assignment and delivers it through a protected channel to the intended Host/Provider.

In standalone mode, Runtime uses its local secret/configuration mechanism and local operator authority; no Platform secret service is required.

In both modes, the Host keeps a secret only for the required execution lifetime and prevents it from entering Events, logs, Artifacts or ordinary context. Runtime records safe metadata and outcome, never the secret value.

### 4.4 Result and acceptance

1. The local Host or remote Worker returns an Execution Result and Artifact references.
2. Runtime validates the response against the Assignment/Lease, fences stale attempts and commits the execution transition and durable local result state.
3. In Platform-managed mode, Runtime also commits the durable outbox record and reports the accepted result, Evidence inputs and Artifact content to Platform through ADR-0079. Platform validates attribution and captures Evidence/Artifact metadata; its receipt confirms Platform capture, not human acceptance.
4. In standalone mode, Runtime retains its operational result and local artifacts according to its standalone persistence/storage contract. No Platform ingestion receipt is required.
5. Brain may optionally assess completeness or quality and return a recommendation where configured.
6. Platform Work acceptance and organizational Policy gates apply only when Platform-managed Work is in scope. Standalone execution success is governed by Runtime's local workflow/ticket lifecycle; it does not imply a Platform Work acceptance record.

An Execution Result is evidence. It is not a Grant, Approval or acceptance decision.

## 5. Platform-managed trust model and standalone local authority

**Platform-managed mode:** Platform issues bounded, short-lived, audience-restricted authorization context to a registered Runtime. The context should identify organization/instance, Runtime identity, principal, Project/resource scope, permitted Capabilities, relevant Policy/Grant versions, expiry and correlation/provenance metadata.

Runtime validates the context locally and enforces it at command, Assignment and capability-use boundaries. An agent request or Brain recommendation is never authority.

The design must address:
- Signature/key rotation and Runtime identity.
- Expiry, revocation latency and Policy-version changes.
- Offline operation and Platform unavailability.
- Replay protection, audience binding and scope narrowing.
- Runtime compromise and the maximum authority of a compromised Runtime.
- Whether high-risk actions require an online re-check.
- Audit correlation between Platform decisions and Runtime enforcement.

A long-lived bearer token without bounded scope or revocation semantics is inadequate in Platform-managed mode. A synchronous Platform call for every internal Runtime operation is also not the target.

**Standalone mode:** Runtime authenticates local operators/API clients using its own supported local authentication and configuration model. It remains a single-installation authority boundary and does not provide Platform's Organization identity, fleet governance, central Policy/Grant or cross-Runtime trust semantics. Absence of Platform is a supported mode, not a degraded Platform-managed mode.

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

## 8. Remaining architecture and contract decisions

The earlier product-boundary questions are resolved by accepted ADR-0077–0109. The remaining work is narrower and tracked in [OPEN_QUESTIONS](../OPEN_QUESTIONS.md):

1. **Q73 — Evidence projection:** field allowlist, redaction, Step identity mapping and immutable snapshot selection.
2. **Q76 — Transport and peer-authentication conformance:** Platform↔Runtime uses outbound mTLS gRPC under ADR-0113; Runtime↔Host uses WebSocket + Protobuf under ADR-0029. Remaining work is exact peer identity/bootstrap, enrollment handshake, credential lifecycle/freshness and wire encoding/conformance for the standalone authority model accepted by ADR-0110.
3. **Q78 — Public Event projection:** mapping allowlisted Runtime source facts into Platform Project Events without leaking raw execution inputs.
4. **Q79–Q82 — Optional plugin and governance integrations:** non-UI plugin identity/contracts, Delivery Loop control/report, Governance Audit reads/retention, and UI plugin activation/sandbox/API sessions.
5. **Q83 — Client delivery scope:** closed by accepted ADR-0107; Web remains the current client, while Tauri and a general-purpose CLI are deferred product surfaces.
6. **Q85 — HTTP contract coverage:** complete per-product OpenAPI route inventory and implementation conformance (canonical OpenAPI 3.1 accepted under ADR-0105).
7. **Q86 — Cross-ecosystem backend language:** closed by accepted ADR-0104; Rust is the target for Platform, Runtime, Brain and Amaru-owned Environment Host backends, with independent product boundaries.

These questions do not block the standalone local Runtime baseline. Q76 implementation conformance blocks claiming standalone remote Worker protocol completion; Q73/Q78 architecture decisions are closed by ADR-0111/0114; Platform-managed Evidence/Event implementation remains gated by schema fixtures and conformance; Q79–Q82 gate the corresponding optional integrations.
