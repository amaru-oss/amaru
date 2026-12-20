---
title: Platform governs the supervised Delivery Loop; Runtime owns orchestration
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0085. Platform governs the supervised Delivery Loop; Runtime owns orchestration

## Context

The accepted architecture establishes separate Project/Work authority and execution authority:

- [ADR-0043](0043-project-definitions-in-git-teams-and-operational-state-in-platform.md) places Work Packages, Work Items, delivery-loop ledgers, Approvals, Grants, Usage and Project operational records in Platform state.
- [ADR-0048](0048-approval-reuse-uncovered-capabilities-and-policy-defaults.md) defines Trigger principals with a named human sponsor, Policy handling for uncovered Capabilities, item-level `needs_grant` behavior in a delivery loop, approval requirements for consequential actions, and the MVP prohibition on merge.
- [ADR-0070](0070-project-scoped-work-command-contract.md) makes Platform the authority for Work commands, status, dependencies, versions, idempotency and atomic Work/Event persistence.
- [ADR-0076](0076-map-work-workflow-links-delivery-loop-and-dependency-regression.md) removed the unenforced `deliveryLoop` contract field until a future decision defines real behavior. It explicitly states that the delivery-loop ADR must restore the policy with its behavior.
- [ADR-0077](0077-multi-product-ecosystem-and-authority-boundaries.md) assigns operational execution coordination to Runtime while preserving Platform-owned Work and delivery-loop ledgers.
- [ADR-0078](0078-platform-issued-bounded-authorization-context.md) makes Platform the authorization authority and Runtime the local enforcement point for bounded context.
- [ADR-0079](0079-runtime-result-handoff-to-platform-evidence-and-project-journal.md) defines authenticated, idempotent Runtime-to-Platform reporting and Platform-owned Project journal/Evidence capture.
- [ADR-0080](0080-platform-owns-approval-decisions-runtime-owns-execution-gates.md) assigns Approval decisions to Platform and durable wait/resume gates to Runtime.
- [ADR-0081](0081-platform-project-work-ownership-and-runtime-workflow-snapshots.md) keeps Work state and acceptance in Platform and pins immutable Workflow snapshots per Execution.
- [ADR-0083](0083-contracts-owns-cross-product-schemas-and-governance.md) assigns cross-product contract definitions and compatibility governance to Contracts.
- [ADR-0084](0084-rust-platform-modular-monolith-and-dependency-boundaries.md) excludes Runtime orchestration and execution state from the Rust Platform.

The product backlog already specifies the intended supervised feature and its regressions: [WRK-004 #220](https://github.com/amaru-oss/amaru/issues/220), [WRK-005 #221](https://github.com/amaru-oss/amaru/issues/221), parent [WP-M4-03 #23](https://github.com/amaru-oss/amaru/issues/23), and migration decision task [#87](https://github.com/amaru-oss/amaru/issues/87). The target must preserve their human-supervised behavior without placing a second execution coordinator in Platform or transferring Work authority to Runtime.

## Decision

The Delivery Loop is a supervised orchestration capability of Runtime, governed by Platform. Platform owns opt-in, policy, sponsor/authority, Approval decisions, Work state and the durable governance ledger. Runtime owns the durable loop controller, per-item orchestration phases, scheduling, recovery and side-effect coordination. The loop is not a separate product or repository.

The Platform Delivery Loop ledger and Runtime orchestration state are distinct records with distinct purposes; neither product writes the other's private persistence.

### 1. Enablement, policy and sponsorship — Platform

- Enablement is explicit and opt-in per Work Package. A loop never starts merely because a Work Package has eligible items or a Workflow reference.
- An authorized human Platform command enables, pauses, resumes or cancels the loop for a Work Package. The enable command records the human sponsor required by ADR-0048. The Trigger identity is distinct from the sponsor and from any Agent or Runtime identity.
- Platform owns the Delivery Loop policy and its immutable revision/snapshot: allowed Capabilities, Project/Work scope, approval requirements, concurrency ceilings, base-refresh permission, attempt/review/repair budgets, consecutive no-change threshold and any bounded unblock allowance.
- Budgets and thresholds are Policy values, not hard-coded Runtime constants and not independent overrides supplied by a Work Package. Project configuration may tighten but not loosen the Organization/Platform policy under ADR-0039/0048.
- Platform validates the Work Package and selected Project, verifies the sponsor's authority, records the enablement and issues a bounded, audience-specific dispatch authorization under ADR-0078. The authorization binds the loop, Work Package, Project, policy revision, sponsor, permitted operations and validity window.
- A pause/cancel request is a Platform governance command. Runtime acknowledges when the operational controller has applied it. Until that acknowledgement, Platform reports the control request as pending; it must not imply that in-flight external effects were synchronously rolled back. Runtime stops starting new consequential actions when the authorization/control view is stale, expired, paused or revoked.
- Platform remains authoritative for Work Item dependencies, eligibility, status, version and acceptance. Runtime receives explicit authorized Work dispatch references; it does not query Platform's private database or infer Work authority from a Git checkout.

### 2. Runtime owns loop orchestration and operational checkpoints

- Runtime creates and persists the loop controller/run record after validating the Platform-issued dispatch authorization. It owns scheduling, per-item orchestration phase, next-action selection, execution coordination, retry/recovery and operational checkpoint state.
- The supervised phases are `waiting`, `implementing`, `validating`, `reviewing`, `awaiting_ci`, `awaiting_merge` and `done`, with `blocked`, `needs_grant` and `paused` outcomes. These are Delivery Loop orchestration phases, not Work Item statuses, Execution states or new Workflow Step types.
- Runtime coordinates eligible dependency-ordered Work Items within the authorized Work Package. It may park one item for a missing Grant, pending Approval, validation failure, conflict or policy budget while continuing other eligible items. A missing Grant produces `needs_grant`; an explicit Policy deny is a refusal, not an indefinite wait.
- Each Work Item remains linked to its Platform Work identity/version and to zero or more Runtime Executions. Runtime pins the Workflow definition snapshot for every Execution under ADR-0081. A changed Work version, Workflow snapshot or authorization reference requires a new authorized dispatch; it never mutates an accepted Execution.
- Runtime's operational checkpoint stores the current phase, the exact head/definition/context/Evidence references, the Execution references, pending operation identity, attempt counters and reconciliation cursor needed to recover safely. It is not a second Platform Work or governance ledger.
- Runtime may request a Work status transition, completion or acceptance through a Platform command carrying the required idempotency key, expected Work version, Evidence references and authorization context. Only Platform validates and commits the Work command. Runtime cannot write Work rows or treat Execution success as Work acceptance.
- Brain recommendations may influence a proposed next action but never authorize it, change loop policy or bypass a Platform Work/Approval command.

### 3. Platform owns the durable Delivery Loop governance ledger

The Platform ledger required by ADR-0043 remains authoritative for the business/governance history of each enabled loop and its Work Items. It records, at minimum:

- Loop identity, Project and Work Package identity, sponsor, enable/pause/resume/cancel decisions and policy revision/digest.
- Work Item association and the Work version/dispatch reference accepted for each run.
- Platform Policy decisions, Grant/Approval references, human decisions and the authority/scope under which an action was permitted.
- Accepted Runtime reports and stable references to Executions, source revisions/heads, pull requests, validation/check outcomes, Evidence and Artifact records.
- Work transitions and acceptance outcomes committed by Platform, including the actor, expected/resulting version and Evidence/Approval references.
- Correlation, idempotency and source-ordering metadata sufficient to reconcile duplicate reports and reconstruct the governance history.

The Platform ledger is not the live Runtime phase machine. Runtime does not write it directly. Runtime reports operational facts through the authenticated, idempotent Platform ingestion boundary; Platform validates and commits ledger/journal records under its own transaction. Project journal cursors remain Platform-assigned under ADR-0074/0079.

### 4. Side effects, idempotency and restart recovery — Runtime

- Before any external side effect, Runtime durably records the operation identity, intended effect, relevant Work/Execution/head/Evidence snapshot and reconciliation state. The identity is stable across retry and restart.
- Runtime performs check-before-act and reconciles the external system after uncertain outcomes. A lost response must not create a duplicate commit, draft PR, check request or other external side effect.
- Runtime reports accepted outcomes to Platform through the durable outbox/receipt pattern in ADR-0079. Platform unavailability cannot erase a committed Runtime checkpoint or cause an unbounded duplicate side effect; reports remain retryable until a durable Platform receipt is received.
- On restart, Runtime resumes from the last durable phase and reconciles external PR/head/check observations before repeating an action. It does not infer success merely from a local timeout or assume that a request with no response failed.
- Refreshing a moved base is allowed only when the Platform policy snapshot permits it. Refresh uses a merge, never a rebase or force-push. A conflict parks the affected item for human resolution.
- Cancellation, pause, Grant revocation, Approval invalidation or expired authorization prevents new consequential actions. An already-issued external operation is reconciled and recorded; Runtime does not claim it was rolled back unless the external system confirms that result.
- The Runtime action journal is operational state, not the Platform governance ledger. The Platform ledger receives the resulting durable facts and decisions; it does not become a synchronous side-effect coordinator.

### 5. Policy, Approval and human authority

- Before a consequential action, Runtime must validate that the bounded authorization context and its attenuated Assignment/operation scope permit that action. Platform remains the source of Policy, Grants, Approval decisions and revocation.
- A current bounded context may be enforced locally; Runtime does not call Platform synchronously for every internal transition. Fresh Platform authorization is required when the context is expired, revoked, insufficient for the action or when the applicable Policy requires an online check.
- An uncovered Capability parks only the affected Work Item as `needs_grant`, spends no implementation attempt and does not stall unrelated eligible items. An explicit deny refuses the action.
- A pending human Approval parks only the affected Work Item. Approval is bound to the exact occurrence and Evidence digest under ADR-0036/0048/0080. A changed head or Evidence digest requires current validation and a new applicable Approval; old Approval is not transferred.
- The loop's sponsor cannot approve their own consequential action where separation of duties applies. Runtime, Agents and Execution Hosts are never human approvers.
- The MVP never merges. Runtime may create a draft pull request and observe CI/check/forge state, but must not promote it to ready, invoke a merge operation, merge automatically, force-push or bypass a human decision. A human may promote the draft when ready and performs the merge. Runtime observes and reports the resulting external state; Platform records the accepted fact.
- Human approval, PR creation and human merge remain distinct events. A successful Execution, passing CI or an open/merged PR does not by itself mark a Work Item accepted.

### 6. Attempt, budget and resume semantics

The following rules from WRK-005 #221 are normative:

- An implementation run that produces no change relative to its starting head is `no_changes`; it consumes no implementation attempt and causes no push or PR update. This remains true when the branch already contains a non-empty diff relative to its base.
- A real implementation change consumes exactly one implementation attempt, including when completion is replayed after a crash or restart. The same change is never charged twice.
- Consecutive no-change runs are bounded by a Policy-defined threshold. Reaching the threshold blocks that Work Item for human intervention with an explicit cause; the threshold is not hard-coded in Runtime.
- Restart recovery, quota refusal, missing Grant, pending Approval and other pre-execution waits do not consume an implementation attempt.
- Implementation, review, repair and recovery budgets are distinct. A review/repair action cannot silently spend an implementation attempt.
- After a human unblocks a review failure, if the head is unchanged, Runtime resumes review rather than starting a new implementation. If the head changed, Runtime validates and reviews the new head and requires current Evidence/Approval where applicable.
- An unblock may carry only a bounded additional allowance explicitly authorized by Platform Policy. Runtime records the resumed phase, reason, allowance and policy reference.
- The current head, not whether a commit exists or whether a diff against the base is non-empty, determines whether an implementation attempt produced a real change.

### 7. Contract restoration and relationship to prior ADRs

- ADR-0076's removal of the unenforced `deliveryLoop` property from WorkPackage/UpdateWorkPackage is partially amended: the supervised policy and per-Work-Package opt-in are approved concepts with defined behavior. ADR-0076 did not remove the existing DeliveryLoopLedger/Item/Run/Decision schemas, the `delivery_loop.decision` Event schema or the GET `/v1/projects/{projectId}/work-packages/{id}/delivery-loop` OpenAPI operation. Those remain the starting v1 contract surface; this ADR does not create a parallel ledger or route.
- The existing GET ledger is Platform-owned state/read model. Its per-item `phase`, attempt/run summaries, PR/check observations and decisions are projections/captured references of Runtime-owned operational facts. Runtime remains authoritative for the live phase machine, action journal and Execution state. `DeliveryLoopRun.state` is a captured Execution-state observation, not a second Execution authority in Platform.
- The current WorkPackage and UpdateWorkPackage schemas do not expose a `deliveryLoop` policy property; the fixture `UpdateWorkPackage/invalid-delivery-loop.json` explicitly rejects it. The DeliveryLoopPolicy schema was removed, and the OpenAPI contract currently defines only the ledger GET route, not enable/pause/resume/cancel commands. Contracts must define the opt-in/control write surface and reconcile the existing read/event schemas before implementation. The package README records that there is no composed Platform public API yet and the route guard has not been exercised against a real router.
- ADR-0043 is preserved: Platform owns the durable Delivery Loop governance ledger and Work/Project records. This ADR clarifies that Runtime separately owns operational orchestration checkpoints, action intents and recovery state; those are not a transfer of the Platform ledger.
- ADR-0048 is preserved and applied: Policy values govern budgets and thresholds; sponsor/Trigger identity, Grant handling, Approval reuse and no-merge behavior remain.
- ADR-0077/0078/0079/0080/0081/0082/0083 remain authoritative: Runtime orchestrates and reports; Platform authorizes, owns Work/Approvals/governance ledger and captures durable Evidence; Contracts defines interfaces.
- This ADR defines the Amaru target behavior. It does not move source code, copy history, add schemas, change APIs, create migrations or claim the feature is implemented.

### 8. Migration disposition and readiness evidence

This ADR addresses [migration task #87](https://github.com/amaru-oss/amaru/issues/87) for `runtime/internal/app/autoloop*` from `rluders/weave-obsidian@c8a2f6e983beba59edc446f36df2f442edaa9855`.

**Disposition:** adapt the supervised behavior into Amaru Runtime using a fresh Amaru implementation. The source is behavioral evidence only. No source code, Git history or tests are imported or copied by this decision. Any later proposal to reuse source code requires a separate explicit owner decision and must preserve applicable MIT notices under ADR-0026.

| #87 readiness check | Finding |
|---|---|
| 1. Component and exact source commit | Identified: `runtime/internal/app/autoloop*` at `c8a2f6e983beba59edc446f36df2f442edaa9855`. |
| 2. Source behavior and test evidence | The component behavior and named source tests are documented in #220/#221 and #87. Source tests were inspected according to the issue record but were not executed in this review; no test result is claimed. |
| 3. Accepted Amaru target boundary | Established by ADR-0077/0078/0079/0080/0081/0082/0083/0084 and this ADR: Platform policy/ledger/Work authority; Runtime orchestration/execution; Contracts interfaces. |
| 4. Existing Amaru contracts | Existing v1 draft schemas: `DeliveryLoopRun`, `DeliveryLoopItem`, `DeliveryLoopLedger`, `DeliveryLoopDecision`, `events/DeliveryLoopDecisionEvent`; `Event.json` includes the decision Event, and OpenAPI defines GET `/v1/projects/{projectId}/work-packages/{id}/delivery-loop`. WorkPackage/UpdateWorkPackage do not expose a `deliveryLoop` property; the invalid fixture rejects it. No DeliveryLoopPolicy schema or enable/control write routes exist. The contract package README says no composed public API exists and the GET route has not been checked against a real router. |
| 5. Amaru-owned behavior tests | Required cases are enumerated below. They must be authored and executed in Amaru; predecessor tests are not a substitute. |
| 6. Real validation | Not performed. WP-M4-07 #27 owns the recorded supervised run on a real repository and supported OS matrix; this is not represented as completed. |
| 7. Licensing and provenance | ADR-0026 records the predecessor Runtime as MIT and the product owner's copyright/consent position. This decision imports no code/history and changes no license text. Any later source reuse must retain MIT notices and receive the required explicit review. |
| 8. Product-owner approval | Accepted by Ricardo Lüders on 2026-12-19 under the explicit instruction to review, accept or amend proposed ADRs and continue the architecture work. |

Existing contract details that must be reconciled before implementation:

- Preserve the existing `DeliveryLoopLedger` GET response and schema family as the Platform-owned ledger/read model. Its `DeliveryLoopItem.phase` and `DeliveryLoopRun` values are projections/captured observations from Runtime, not authoritative Runtime state stored in Platform.
- Preserve `DeliveryLoopDecisionEvent` in the Project Event union, but define its producer/source identity and ordering: the Project Event `seq` is the Platform cursor; `DeliveryLoopDecision.triggerSeq` must identify the triggering source event/sequence and must not be confused with that cursor.
- Update the stale `DeliveryLoopItem.restartRecoveries` description from “Platform restart” to Runtime controller restart. The current schema also bounds this counter at 3; Contracts must decide and fixture the exhaustion behavior before implementation rather than silently removing the bound or treating it as an implementation attempt.
- Reconcile `extraAttempts` and `reviewFloor` descriptions with Platform-authorized human unblock and Policy-bounded additional allowance; a person cannot directly grant an attempt outside Platform Policy.
- Add the missing opt-in/policy and enable/pause/resume/cancel command contracts. Do not put the policy back into WorkPackage/UpdateWorkPackage until the command semantics, version/idempotency and compatibility impact are explicit. ADR-0083's strict-consumer compatibility rules apply; do not assume optional fields are automatically additive.
- Existing fixtures include valid/invalid DeliveryLoopLedger shapes, CI/refresh cases, and a `delivery_loop.decision` Event. They are a contract baseline, not proof that Runtime/Platform behavior is implemented or that the public route is served.

Required Amaru-owned verification before implementation can be considered complete:

- Dependency ordering, opt-in/opt-out and multiple eligible items.
- Per-item Grant/Approval parking without globally stalling the loop; explicit deny; sponsor separation of duties.
- Draft PR creation only; assert that no merge operation is called under any path.
- Duplicate Events, stable side-effect identities, lost acknowledgements and restart immediately before/after every external side effect.
- Base movement, policy-enabled merge refresh, merge conflict parking, changed head and stale Evidence/Approval invalidation.
- F-39/F-40 no-change accounting, net-zero edits, exact attempt charging, review-only unblock, quota/Grant/Approval/recovery paths and Policy-defined thresholds.
- Pause/resume/cancel, revocation, Platform unavailability, Runtime restart and delayed/duplicate Platform receipts.
- Work version conflicts, Platform Work command idempotency, Work acceptance remaining distinct from Execution success and human merge observation.
- Secret redaction, Project isolation, bounded authorization expiry and local/remote Execution Host parity where the relevant Runtime/Host contract is exercised.

## Consequences

- Delivery Loop is not implemented by Platform Rust and does not become a second Platform Execution coordinator.
- Platform needs durable policy/enablement, governance ledger, Work command and report-ingestion support. Runtime needs durable orchestration state and idempotent side-effect reconciliation.
- The existing Delivery Loop contract family must be reconciled before implementation: retain/evolve the ledger GET and decision Event, add policy/enable/control and Platform↔Runtime dispatch/report contracts, and specify source-versus-Project ordering, idempotency, version conflicts and projection freshness.
- Platform and Runtime do not share a transaction. Runtime checkpoints and outbox are authoritative for operational recovery; Platform receipts and ledger are authoritative for governance capture.
- The source behavior is adapted, not copied. The source tests are not Amaru tests and were not run here.
- No implementation code, schema, fixture, migration, issue state or runtime behavior is changed by this ADR.

## Alternatives considered

- **Keep the entire loop controller and execution coordination in Platform.** Rejected because it recreates the execution coordinator that ADR-0077/0084 explicitly exclude from Platform.
- **Move Work policy, ledger, Approval and Work status into Runtime.** Rejected because it conflicts with ADR-0043/0070/0080/0081 and would make Runtime an organizational authority.
- **Put the entire ledger in Runtime and mirror it into Platform.** Rejected because it transfers the Platform-owned delivery-loop governance ledger and risks two authoritative Work histories.
- **Use Platform as a synchronous authorization proxy for every loop transition.** Rejected because it violates bounded local enforcement under ADR-0078 and couples execution availability to Platform round trips.
- **Let the loop merge automatically after Approval or CI.** Rejected because ADR-0048 and the security baseline prohibit merge in the MVP; the human performs merge.
- **Copy the predecessor controller and tests with Git history.** Rejected because this decision chooses a fresh Amaru implementation from the documented behavior; no source code/history import is authorized.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19, under the product owner's explicit instruction: "Siga no mesmo processo que a gente veio fazendo até agora. Abre, revisa, aprova/altera, continua." Acceptance covers the Delivery Loop authority boundary, target behavior and migration disposition for the identified component. It does not claim implementation, source test execution or real validation.
