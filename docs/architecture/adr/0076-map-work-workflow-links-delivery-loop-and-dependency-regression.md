---
title: Map Work Workflow links, the delivery-loop policy and dependency regression for the first Work API
status: accepted
date: 2026-12-01
deciders: Ricardo Lüders
---

# 0076. Map Work Workflow links, the delivery-loop policy and dependency regression for the first Work API

## Context

Accepted [ADR-0070](0070-project-scoped-work-command-contract.md) decides Work ownership, keys, reopening, idempotency, versions and the atomic Work/outcome/Event boundary. Accepted [ADR-0074](0074-project-change-events-for-work-workflows-and-agents.md) decides the `work.*.changed` payload and puts Work in slice 4 of #219, "gated by Q68 where it applies". [Q68](../OPEN_QUESTIONS.md#q68-project-scoped-work-contract-and-unresolved-mappings) lists the mappings still open: public fields that exceed the Work domain model, the dependency-regression Event, and principal-linked responsibility. It also says not to invent wire fields for them. Slice 4 cannot start until each public Work field has a mapping or is gone.

Verified on `feat/18-wp-m3-06-public-api-events` at `6f1600a` (2026-12-01):

| Field or rule | Contract | Platform | Gap |
|---|---|---|---|
| `deliveryLoop` | Optional `DeliveryLoopPolicy` (the schema file was removed when this decision was implemented) on [WorkPackage](../../../packages/contracts/schemas/WorkPackage.json) and [UpdateWorkPackage](../../../packages/contracts/schemas/UpdateWorkPackage.json); four `UpdateWorkPackage` fixtures use it. | No delivery loop. It is FEAT-WRK-004, milestone M4 ([feature catalog](../../product/FEATURE_CATALOG.md)). `domain.WorkPackage` has no such field. | Accepting or returning a policy that nothing enforces would claim autonomous delivery that does not exist. |
| `workflowId` | Optional on [WorkItem](../../../packages/contracts/schemas/WorkItem.json); `WorkflowId` or `""` on [CreateWorkItem](../../../packages/contracts/schemas/CreateWorkItem.json) and [UpdateWorkItem](../../../packages/contracts/schemas/UpdateWorkItem.json). | `domain.WorkItem` says the Workflow link is "not modelled here". Since slice 3 (#499), the Platform records Workflow revisions per Project with a `deleted` tombstone, and rescans one definition before reading it (ADR-0074 §3–4). | No rule says whether the id must exist, how `""` behaves, or what a later delete does. |
| `external` | Optional [IssueRef](../../../packages/contracts/schemas/IssueRef.json) on WorkItem, output only; no request body accepts it. | No issue import exists. | None for writes. Only the output rule needs to be stated. |
| Dependency regression | ADR-0070 §1: reopening a done prerequisite does not change a running dependent, but must leave "a visible committed change for affected people". [WorkChanged](../../../packages/contracts/schemas/events/WorkChanged.json) has no field for it. | `domain.WorkItem.SetStatus` allows `done → in_progress` for a human with a reason; it is the only edge out of `done`. | The Event mapping. |
| Responsibility | [WorkOwner](../../../packages/contracts/schemas/WorkOwner.json) has `kind: human` and an optional label. | ADR-0070 §1 already fixes the omitted-owner and label rules. | A principal-linked owner. No public field depends on it. |

## Decision

**Accepted by the product owner on 2026-12-01.**

1. **`deliveryLoop` leaves the contract.**
   - `deliveryLoop` is removed from WorkPackage and UpdateWorkPackage. `DeliveryLoopPolicy.json` is removed when nothing else references it.
   - Its four `UpdateWorkPackage` fixtures are removed, and the fixture manifest, SDK types and contract docs are updated in the same change (pre-v1.0 rule 10).
   - With the field gone, an UpdateWorkPackage body that contains `deliveryLoop` is an unknown field and fails validation, as the strict schema already does for any other unknown field.
   - The ADR that implements the delivery loop (FEAT-WRK-004) adds the policy back, with its behavior.
2. **`workflowId` is a validated reference.**
   - On create, an absent `workflowId` and `""` both mean no link, and normalize to `""` in the request fingerprint.
   - On update, an absent `workflowId` keeps the link, `""` clears it, and a value replaces it.
   - A non-empty value must name a Workflow of the selected Project whose recorded head is not deleted. The check uses the same rescan-then-read as `getWorkflow`, inside the Work command and before commit.
   - Otherwise the command answers 400 `invalid_request` with the field named. It never reveals whether a Workflow with that id exists in another Project.
   - The Item stores the id only. It pins no revision, commit or hash; `runWorkflow` pins those when it runs.
   - A later Workflow delete, or an invalid file on disk, does not change the Item. Reads return the stored id, and the client finds the state of the Workflow through the Workflow routes.
   - Setting a value that is already stored is still validated, and still counts as an update under ADR-0070 §4.
3. **`external` stays output only.** No request sets it. The Platform omits it from every Work Item until an issue-import feature has its own decision. The schema does not change.
4. **Dependency regression is listed on the reopen Event.**
   - `work.item.changed` data gains optional `regressedDependents`: the ids of the Work Items in the same Project whose `dependsOn` contains the reopened Item and whose status is `in_progress`.
   - The ids are unique, sorted ascending, and computed from the state the reopen command commits, inside the same transaction.
   - The field appears only when `previousStatus` is `done` and the list is not empty.
   - The dependents themselves do not change: no status, version or `updatedAt` change, and no extra Event.
   - `todo` and `blocked` dependents are not listed, because the start rule already checks their dependencies when they move to `in_progress`.
   - This is the "visible committed change for affected people" of ADR-0070 §1. Who is notified, and how, is a delivery concern outside this decision.
5. **Responsibility is unchanged.** ADR-0070 §1 applies as written: the owner is `kind: human` with an optional display label, never a principal reference. A principal-linked owner stays open in Q68. It does not gate slice 4, because no wire field is added for it.

With these mappings, every public Work field has a defined meaning, and ADR-0074 slice 4 may proceed. Q68 keeps only the principal-linked responsibility question.

## Consequences

- **Easier:** slice 4 can implement every remaining Work field without inventing behavior. Clients see no policy that nothing enforces. People working on a running dependent learn from one Event that a prerequisite was reopened.
- **Harder:**
  - The Work command reads the Workflow revision index, so the Work store and the Workflow revision store must share the PostgreSQL transaction, or the check must run under the same Project lock before commit.
  - A dangling `workflowId` can still appear after a later delete. That is intended: the link records what the human chose, and a run fails on the deleted Workflow.
- **Contract change before v1:**
  - `deliveryLoop` and its fixtures are removed;
  - `regressedDependents` is added to WorkChanged, next to the ADR-0074 §2 fields;
  - SDK types are regenerated.
- **Follow-up:**
  - slice 4 implements ADR-0070 together with this ADR, with fake and PostgreSQL tests for each rule, and the two-client/two-Project HTTP and SDK acceptance that ADR-0070 lists;
  - slice 4 may land as two PRs: the store, migration and port conformance first, then the commands, routes, Events and SDK;
  - the delivery-loop ADR restores `deliveryLoop`;
  - an issue-import decision sets `external`.
- **Revisit** if a Project has so many running dependents of one Item that the reopen Event grows too large. The list is not capped here because no bound on Work Items per Project exists yet.

## Alternatives considered

- **Keep `deliveryLoop` and reject it on input.** The contract would keep promising a field the server always refuses, and the SDK would offer it.
- **Store `deliveryLoop` without acting on it.** A client could believe autonomous delivery is on when nothing runs.
- **Store `workflowId` without checking it.** Typos and foreign ids would become dangling links from the start, and a foreign id would sit in the Work record unchecked.
- **Remove `workflowId` until M4.** The link is plain data that the recorded revision index can now check, and UC-1 starts from a Work Item that names a Workflow.
- **Signal regression with the reopen Event alone.** Clients would have to refetch every Item to find who is affected. ADR-0070 asks for a visible change for the affected people.
- **One extra `work.item.changed` per running dependent.** These Events would carry no version change and need a new `change` value, so one logical command would emit many Events.

## Approval

Proposed by: Claude Code (Opus 5.5), 2026-12-01, under #219, #191 and #18, from the product owner's answers in the #18/#219 continuation conversation (remove `deliveryLoop`, validated `workflowId`, list on the reopen Event). Approved by: Ricardo Lüders on 2026-12-01 in the #18/#219 continuation conversation ("All approved, you can update it and continue."), recorded in PR #502.
