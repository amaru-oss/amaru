---
title: Platform owns Project and Work authority; Runtime pins and executes Workflow revisions
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0081. Platform owns Project and Work authority; Runtime pins and executes Workflow revisions

## Context

The accepted architecture already assigns the relevant source responsibilities:

- [ADR-0043](0043-project-definitions-in-git-teams-and-operational-state-in-platform.md) places Project definitions, including Workflows, Agents and configuration, in the Project Git tree under `.amaru/`. It places Teams, Work Packages, Work Items, Executions, Step Executions, Events, Approvals, Grants, trust decisions, delivery-loop ledgers, Usage, Artifact metadata and secrets in Platform PostgreSQL.
- [ADR-0070](0070-project-scoped-work-command-contract.md) defines Platform-owned Project-scoped Work identity, ownership, dependencies, commands, idempotency, versions and atomic Work/outcome/Event persistence.
- [ADR-0074](0074-project-change-events-for-work-workflows-and-agents.md) makes the Platform Project journal authoritative for committed Work, Workflow and Agent changes.
- [ADR-0076](0076-map-work-workflow-links-delivery-loop-and-dependency-regression.md) defines `workflowId` as a validated reference from a Work Item to a Workflow in the selected Project. The reference stores an ID, not a revision; the Workflow revision is pinned when execution runs. It also removes the unenforced `deliveryLoop` field until a future decision defines real behavior.
- [ADR-0077](0077-multi-product-ecosystem-and-authority-boundaries.md) moves authoritative Execution and Step Execution lifecycle to Runtime while preserving Platform authority over Project Work, Git-backed definitions and the Project journal.
- [ADR-0079](0079-runtime-result-handoff-to-platform-evidence-and-project-journal.md) defines the Runtime result outbox and Platform capture receipt.
- [ADR-0080](0080-platform-owns-approval-decisions-runtime-owns-execution-gates.md) keeps Work Item acceptance and Approval authority in Platform.

These decisions establish ownership individually, but do not yet state the complete relationship between a Platform Work Item, a Git-backed Workflow definition and one or more Runtime Executions. Without that relationship, implementations can accidentally let Runtime mutate Work status, let a mutable Workflow edit change an in-flight Execution, or treat successful execution as accepted Work.

## Decision

Platform is the authority for Project identity, Project authorization, Work Package and Work Item state, Work commands, Work acceptance and the Project journal. Git is the source of versioned Project definitions. Runtime is the authority for Execution lifecycle and executes only an immutable, explicitly resolved Workflow revision.

### 1. Project identity and authorization

- Platform owns the canonical Project identity and its Organization/Instance association. A repository URL, local clone, Git branch, Work key or caller-supplied Project identifier is not independently authoritative.
- Every Work command and read is scoped to one Platform-authorized Project, preserving ADR-0062, ADR-0070 and the redacted behavior for foreign or inaccessible resources.
- A Runtime request carries an explicit Project reference and a Platform-authorized Work dispatch reference. Platform validates the current Work Item version and Project/Workflow association before issuing that dispatch authority; a stale version is rejected at the Platform command boundary. Runtime accepts the request only when its authenticated identity, bounded authorization context and dispatch reference permit that exact Project, Work Item, version and operation under ADR-0078.
- Runtime does not resolve Project authority from a Git remote, repository path, Work key or ambient process configuration.
- Two clones of the same canonical Project share Platform Work state. A clone does not create a second Work authority or independent Work history.

### 2. Git-backed definitions and Workflow revision resolution

- Project definitions remain in the Git-backed `.amaru/` tree under ADR-0043. Platform remains responsible for authorized Project access and for the existing Workflow revision discovery/index behavior.
- A Work Item's `workflowId` is a reference to a Workflow in the same selected Project, validated according to ADR-0076. It is not a copied Workflow definition, an authorization grant or a revision pin.
- Before dispatching an Execution, Platform resolves the Workflow reference against the selected Project and obtains one immutable definition snapshot. The snapshot records the Workflow ID, canonical Project identity, source revision (Git commit when applicable), content hash and the relevant resolution provenance.
- Runtime accepts and persists that explicit snapshot as part of the Execution's immutable input. It must not re-resolve a mutable branch, working tree or `workflowId` during retries or recovery of that Execution.
- For a clean committed tree, the Git commit SHA and content hash identify the revision. For a local dirty working tree, the snapshot must preserve the exact content hash and dirty-state provenance required by ADR-0043; dirty content must not be represented as if it came from a clean commit. Remote/managed resolution uses an explicitly fetched commit and verifies the content hash.
- A new Execution may resolve a newer Workflow revision. An existing Execution never silently changes revision because the branch, file, Project clone or Workflow head changes.
- Runtime validates that the supplied snapshot is complete, internally consistent and within the authorized Project scope. Runtime does not become the authority for Git repository membership, Project access or Workflow editing rights.

### 3. Work-to-Execution relationship

- Platform Work Items remain durable planning and acceptance records. Runtime Executions are operational attempts to perform work; they are not replacements for Work Items.
- A Runtime Execution references the canonical Project and Work Item identity, the Work Item version observed when the Execution was requested, the Workflow ID and immutable Workflow snapshot, and the initiating principal/sponsor attribution.
- Runtime owns the Execution-to-Work reference within its Execution record. Platform may retain the accepted report and references needed for Work history, Evidence and journal presentation, but does not mirror Runtime's mutable Execution state machine.
- One Work Item may be associated with multiple Executions over its lifetime, including retries represented as attempts within an Execution and separately initiated follow-up Executions. The association must not imply that all such Executions are simultaneously authorized or that a later result overwrites earlier Evidence.
- A Work Item's `workflowId` may be changed through an authorized Platform Work command. That change affects future Execution requests only; it does not rewrite the Workflow snapshot of an Execution already accepted by Runtime.
- Runtime must reject an Execution request whose Work Item reference, Project scope, Workflow snapshot or authorization context is inconsistent. The Platform dispatch boundary returns a conflict when the requested Work Item version is stale. Runtime validates the exact version bound into the authenticated dispatch reference; it does not query or infer mutable Platform Work state and must not silently execute against a different Work revision.

### 4. Work state transitions and acceptance

- Only Platform Work commands change authoritative Work Package and Work Item status, ownership, dependencies, version and acceptance state.
- Runtime may report operational facts and results through ADR-0079. Ingestion of a result may append accepted facts to the Platform Project journal and Evidence records, but it does not implicitly change Work Item status or mark Work accepted.
- A human or authorized Platform workflow must issue the relevant Work command to transition or accept Work. Policy and Approval requirements are evaluated by Platform under ADR-0036, ADR-0037, ADR-0048 and ADR-0080.
- Execution success is evidence that an Execution completed according to Runtime's state machine. It is not proof that the Work Item's acceptance criteria were met.
- Work acceptance binds to the required captured Evidence and Approval decision. If a later Execution produces different Evidence, the prior acceptance decision is not silently transferred to the new digest.
- Runtime cannot reopen, complete, accept, reject or otherwise mutate a Work Item by writing to Platform storage or by treating an Execution terminal state as a Work command.

### 5. Project journal and read models

- Platform remains the sole authority for the Project journal, Project cursor and public replay surface under ADR-0074/0075.
- Platform Work commands commit Work state, command outcome and their Work change Events atomically as required by ADR-0070.
- Runtime execution facts enter the Project journal only through the authenticated, idempotent ingestion boundary in ADR-0079. Platform assigns Project cursor values; Runtime source ordering is preserved without claiming a global order across independent Runtime instances.
- A Project/Work read model may present Platform Work state alongside captured Runtime Execution references and historical Evidence. Such a projection is not a new authority and must identify the source and freshness of each product-owned field.
- Experience clients may combine these views but may not infer or persist authoritative Work status from Runtime UI state, notifications or Brain recommendations.

### 6. Delivery-loop behavior remains a separate decision

ADR-0043 places delivery-loop ledgers in Platform, while ADR-0076 removes the unenforced `deliveryLoop` contract field until a future decision defines its behavior. This ADR preserves both constraints:

- No `deliveryLoop` field or autonomous loop behavior is reintroduced by implication.
- A future delivery-loop ADR must explicitly separate Platform-owned policy, Work/acceptance ledger and governance from Runtime-owned scheduling and Execution orchestration, define pause/resume and Approval gates, and specify crash/replay semantics.
- Until that decision is accepted, Work execution is initiated through explicit authorized commands and the existing supported workflow; no autonomous delivery-loop coordinator is assumed.

## Consequences

- Platform remains the single authority for Project and Work APIs, Work status/version, acceptance and Project journal.
- Runtime needs an immutable Workflow snapshot input and durable Work/Project reference on each Execution, including the observed Work version and principal/sponsor attribution.
- The Project-to-Runtime request contract must distinguish a Workflow ID from the resolved immutable Workflow snapshot.
- The Platform-to-Runtime boundary must define stale Work version handling and ensure that authorization and Project scope are validated before dispatch.
- Evidence and journal ingestion must retain enough stable references to correlate a Runtime result with the Work Item and the exact Workflow snapshot without creating a cross-product foreign key.
- Required tests include two clones of one Project, same Work key across different Projects, Workflow edits after dispatch, dirty local Workflow snapshots, deleted Workflow references, stale Work versions, multiple Executions for one Work Item, duplicate result reports, Execution success without Work acceptance, Evidence mutation after Approval and Platform/Runtime restart.
- Delivery-loop policy and orchestration remain explicitly out of scope until a dedicated ADR.
- No implementation code, public schema or migration is authorized by this ADR. Contracts and implementation changes require subsequent decisions and review.

## Alternatives considered

- **Move Work Packages and Work Items into Runtime with Executions.** Rejected because it conflicts with accepted ADR-0043/0070 and would conflate Project planning/acceptance authority with operational execution.
- **Let Runtime update Work status directly when an Execution completes.** Rejected because Runtime success is not Work acceptance and would bypass Platform Policy, Approval and the atomic Work command/Event boundary.
- **Resolve the Workflow branch on every retry.** Rejected because a mutable definition could change the meaning of an already accepted Execution and make recovery non-deterministic.
- **Pin the Workflow revision when the Work Item is created.** Rejected because ADR-0076 explicitly defines `workflowId` as a reference without a revision pin; a new Execution resolves and pins the then-authorized revision.
- **Reintroduce delivery-loop behavior as part of this ownership ADR.** Rejected because ADR-0076 removed the unenforced field and the policy/orchestration boundary needs its own failure and Approval semantics.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19, under the product owner's explicit delegation in the architecture continuation: "revise as proposed ADRs, accept them, or make changes and continue". Acceptance covers the ownership and immutable Workflow snapshot semantics in this ADR; delivery-loop behavior, public schemas and implementation remain separate decisions.
