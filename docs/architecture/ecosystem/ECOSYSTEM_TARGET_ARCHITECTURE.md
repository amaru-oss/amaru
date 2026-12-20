# Amaru Ecosystem Target Architecture

Status: **maintained architecture synthesis; non-normative**. Accepted ADRs are authoritative when this summary differs from a decision record. This document describes the target model and must be updated as open questions are resolved.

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
- Execution of the exact immutable Workflow, input and configuration snapshots issued by Platform; Runtime validates and pins them per Execution. Workflow definitions remain Git-backed under ADR-0043 and Platform owns trust/resolution under ADR-0090/0093.
- No independent Work Package/Work Item or delivery-ledger authority; these remain Platform-owned under ADR-0043 and ADR-0070.
- Executions, Step Executions, dependency evaluation and state transitions.
- Scheduling, concurrency, retries, timeouts, cancellation, recovery and durable timers.
- Runtime-side dispatch consumption, Assignment creation/acceptance, Lease renewal/expiry and fencing. Platform-to-Runtime authorization uses the signed Execution Dispatch; Runtime-to-Host Assignment is a separate protocol.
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
| Workflow/input/configuration snapshots | Platform resolves and authorizes exact immutable snapshots | Runtime validates and pins the exact snapshots per Execution |
| Work Packages, Work Items and delivery-loop ledgers | Platform | Runtime executes Work selected/authorized by Platform; Experience presents |
| Execution/Step lifecycle | Runtime | Experience observes and issues commands |
| Assignment and Lease lifecycle | Runtime | Execution Host accepts and performs bounded work |
| Runtime/Host registration and machine trust | Platform | Runtime validates fresh trust projections and owns operational Host sessions, health and active assignments |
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

1. A human, approved Trigger or authorized product workflow submits an execution request to Platform with explicit Project and optional Work scope.
2. Platform authenticates the initiating principal/sponsor, validates Project trust, Policy, Grants and any Work version/dependency eligibility.
3. Platform resolves the exact immutable Workflow Snapshot or direct single-Step Capability/resource and Execution Input Snapshot, plus the Execution Configuration Snapshot and required secret references.
4. Platform issues one signed, audience-bound Execution Dispatch to the selected registered Runtime. The dispatch binds the exact snapshots, Authorization Context and optional Work association; it is the sole Platform-to-Runtime execution authority envelope (ADR-0093).
5. Runtime authenticates Platform trust, verifies the dispatch signature, audience, scope, expiry/revocation and cross-envelope digests, consumes the dispatch idempotently and creates durable Execution state pinned to those exact inputs.
6. Runtime evaluates its operational gates, schedules the Execution and creates Host Assignments/Leases only within the attenuated authority.
7. The selected Execution Host authenticates to Runtime, accepts its scoped Assignment and receives only the inputs, secrets and Capability resources required for that attempt.

A command is a request, not a fact. Platform owns authorization and immutable input resolution; Runtime records dispatch consumption, accepted operational commands and resulting Execution transitions. Project journal cursors are assigned later by Platform when accepted Runtime facts are ingested.

### 4.2 Consequential action and Approval

1. Runtime identifies the consequential action, initiating principal/sponsor, resource scope, exact Approval occurrence and required durable Evidence capture/digest.
2. Runtime sends an authenticated, idempotent ApprovalRequest to Platform; it does not create or modify the Approval record.
3. Platform validates request scope and authority, evaluates Policy/standing Grants, and obtains a human decision when required. Platform owns the Approval request/decision records and governance audit.
4. Platform returns an immutable, signed ApprovalDecisionReference bound to the exact Project/Dispatch/Execution occurrence, Evidence digest, Policy revision and Runtime audience.
5. Runtime validates the reference and persists its own wait/resume gate state. It releases the gated action only when the decision is applicable and approved.
6. A changed occurrence, authority or Evidence digest requires a new applicable decision; prior decisions remain immutable history. Work Item acceptance remains a Platform-owned Work decision, not a Runtime execution gate.

Platform unavailability never turns a pending Approval into approval. Runtime may act only under an already valid decision and the bounded offline rules; it must fail closed when required authority is absent, expired or stale.

### 4.3 Secret delivery

1. Platform owns the secret reference, scope, Policy and authorization, and resolves the exact secret for the authorized operation.
2. The execution snapshot contains only the explicit secret reference and provenance, never the secret value.
3. Runtime validates the bounded authorization and receives/delivers only the short-lived secret material required by the specific Assignment/Lease through the protected secret-delivery boundary.
4. Host keeps the value only for the required execution lifetime and prevents it from entering Events, logs, Artifacts or ordinary context.
5. Runtime records safe metadata and outcome, never the secret value.

### 4.4 Result and acceptance

1. Host returns the result and output references to Runtime; it never writes Platform Evidence, Usage, Artifact metadata or Project journal records directly.
2. Runtime validates the result against the authenticated Host, Assignment, attempt and Lease fencing, then atomically commits the accepted Execution transition and durable outbox report.
3. Runtime transfers output bytes through a scoped Platform Artifact Upload Grant or equivalent delegated capability. Platform verifies content and makes the blob durable before committing Artifact metadata.
4. Platform authenticates the Runtime report, validates source identity/order and fingerprint, then atomically captures its own Evidence, Usage, Artifact metadata, Project journal rows and Ingestion Receipt. This is a Platform transaction only, not a distributed transaction with Runtime.
5. Runtime validates the matching durable receipt before marking the outbox entry delivered. Identical replay returns the original receipt; conflicting replay is rejected.
6. Brain may assess captured completeness or quality and return a recommendation. Platform/humans retain Work acceptance and consequential decision authority.

Runtime result acceptance, Platform Evidence capture and Work acceptance are three distinct facts. An Execution Result is evidence; it is not a Grant, Approval or acceptance decision.

## 5. Platform ↔ Runtime trust model

The authority and cryptographic model is defined by accepted ADR-0078/0092/0095, with machine-identity enrollment/proof details still proposed in ADR-0096.

- Platform is the sole authority for Runtime and Host registration, Organization/Project restrictions, enabled/suspended/revoked status and trust history.
- Platform distributes a signed, versioned Runtime Trust Projection and ordered changes. Runtime validates the Platform trust anchor, signature, audience, sequence and freshness locally; a gap or expired projection fails closed for new Host sessions and new Assignments.
- Runtime and Host are distinct machine identities with distinct Ed25519 key pairs. Platform envelope-signing keys are separate from machine-identity keys. Proposed ADR-0096 requires locally generated keys, proof of possession, separate enrollment/session purposes and explicit rotation/recovery; its challenge/proof wire contracts remain open under Q74. Host must also authenticate the Runtime server endpoint before sending proof or accepting Assignments/SecretDelivery; the selected transport must bind that peer to the exact registered Runtime audience (Q76).
- Platform issues short-lived, scope-bound Authorization Contexts signed with JCS/Ed25519 and backed by revocable issuance records. Runtime verifies issuer, Runtime audience, Project/Work/Capability/resource scope, expiry, Policy revision and known revocation state before use.
- Trust establishes whether a Runtime/Host identity is enrolled; Authorization Context establishes which action is authorized. Neither substitutes for the other. Runtime attenuates authority to one Assignment/Lease and authenticated Host.
- Runtime does not call Platform for every internal transition. It may continue only within valid context, fresh trust/revocation state and explicit offline policy; numeric freshness, TTL, clock-skew and offline grace remain deployment/security decisions.
- A trusted Runtime does not gain unrestricted Project authority. Runtime compromise is bounded by the scopes of its registration, issued contexts, dispatches and active Leases; revocation and incident response remain Platform governance operations.
- The exact Platform–Runtime control/report transport and Artifact transfer binding are not selected. ADR-0091 is transport-neutral; ADR-0088 rules out assuming Platform NATS for Runtime Host delivery. Q76 tracks cross-product transport and peer authentication.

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

## 8. Remaining architecture decisions and implementation gates

The core product authority boundaries are accepted in ADR-0077–0095. The following items remain open and must be resolved before the affected integration is considered implementation-ready:

1. **Machine identity enrollment and proof:** challenge/proof envelopes, four purpose-specific flows, rotation/recovery and numeric TTL/overlap/freshness parameters (Q74; proposed ADR-0096).
2. **Runtime report ordering:** define the scope of `sourceStreamId/sourceSequence`, its gap/replay policy and whether a missing report can block unrelated Executions (Q75).
3. **Platform–Runtime transport:** choose the control, trust, dispatch, report/receipt and Artifact-transfer transport and define authentication, retries, backpressure and observability (Q76).
4. **Runtime target selection:** define how Platform selects the exact registered Runtime audience for a Project/Execution Dispatch when multiple Runtimes are available; keep this separate from Runtime's Host scheduling (Q77).
5. **Project journal ingestion:** finalize source identity/report-to-cursor mapping, migration/backfill and replay semantics for Runtime-produced facts (Q72; proposed ADR-0098), plus the allowlist/projection from Runtime source Events to public Project Events (Q78).
6. **Historical Evidence reads:** finalize the captured Execution snapshot DTO, completeness/pending states and compatibility with ADR-0071's public projection (Q73; proposed ADR-0099).
7. **Authored binary assets and engine workspaces:** decide ownership/history, reproducible hydration, collaboration and promotion of generated outputs without conflating authored inputs with Artifacts (Q70).
8. **Deferred product contracts:** non-UI plugin desired-state, supervisor versus per-`logic`-plugin-instance identity (proposed ADR-0103), host functions and event subscription/replay (Q79); Experience UI plugin activation and scoped API authority (Q82); Delivery Loop control/ack/report (Q80); Governance Audit reads, integrity and retention (Q81). Their ownership boundaries are decided; exact contracts and conformance remain.

Other numeric operational defaults (Lease/heartbeat, report retry/backoff, payload limits and retention) must be selected with deployment evidence and recorded in the relevant product/operations contract. Do not reopen accepted ownership decisions as implementation convenience.

