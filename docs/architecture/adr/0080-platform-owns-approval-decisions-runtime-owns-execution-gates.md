---
title: Platform owns Approval decisions; Runtime owns execution gates
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0080. Platform owns Approval decisions; Runtime owns execution gates

## Context

Accepted decisions already define Approval semantics but predate the Platform/Runtime product boundary:

- [ADR-0006](0006-human-authorization-for-consequential-actions.md) requires explicit human authorization for consequential actions, either through a standing human Policy Grant or a per-occurrence Approval.
- [ADR-0036](0036-approvals-bind-to-evidence-and-gate-work.md) defines immutable human Approval decisions bound to specific Evidence and gates Steps and Work Item acceptance.
- [ADR-0037](0037-one-policy-evaluates-capabilities-grants-and-approvals.md) defines one Policy evaluation over principal, Capability, resource scope and context.
- [ADR-0038](0038-roles-teams-and-separation-of-duties.md) defines human roles, Teams and separation of duties.
- [ADR-0048](0048-approval-reuse-uncovered-capabilities-and-policy-defaults.md) defines Approval validity, occurrence identity, retry reuse, first-use secret approval and Policy defaults.
- [ADR-0070](0070-project-scoped-work-command-contract.md) keeps authoritative Work ownership and status in Platform.
- [ADR-0077](0077-multi-product-ecosystem-and-authority-boundaries.md) proposes Platform authority over human decisions and Runtime authority over Execution/Step state.
- [ADR-0078](0078-platform-issued-bounded-authorization-context.md) proposes bounded authorization context and local Runtime enforcement.
- [ADR-0079](0079-runtime-result-handoff-to-platform-evidence-and-project-journal.md) proposes Platform-owned durable Evidence capture and the cross-product handoff required before Evidence-dependent decisions.

The existing ADRs define what an Approval means, but do not fully specify which product owns a pending Approval record, how Runtime's wait state relates to it, or how an Approval decision is returned to Runtime without creating a second authority source.

## Decision

Platform owns Approval request/decision records, approver authority, Policy evaluation and governance audit. Runtime owns execution gating, wait/resume state and the association between a gate and the specific Execution occurrence. Experience presents the human interaction but owns neither decision nor execution state.

### 1. Separate Approval authority from execution-gate state

- **Platform Approval record:** authoritative request state, requester, approver, decision, rationale, timestamps, Evidence binding, occurrence reference, replacement relationship and audit history.
- **Runtime gate state:** operational state indicating that a specific Step/action is waiting for an Approval, the Approval reference it awaits, and whether execution may resume. Runtime does not own or mutate the Approval decision.
- **Experience:** displays pending requests, Evidence and decision controls through Platform APIs; it is a client and cannot approve on behalf of a human.
- **Contracts:** defines the versioned request, decision-reference, notification/event and authorization-context shapes. Contracts does not evaluate Policy or own Approval state.

A Runtime awaiting_approval state is not a second Approval record. It is an execution gate referencing the authoritative Platform Approval. Platform may retain a pending Approval after Runtime restart; Runtime reconstructs or reconciles its gate from its own durable Execution state and the Platform reference.

### 2. Policy decision and Approval request flow

For each action that uses a Capability or resource, the following authority flow applies:

1. Runtime identifies the requested action, principal/sponsor, Project/resource scope, Capability and exact Execution occurrence. The request and Agent/Brain output are not authority.
2. Runtime validates its current Platform-issued bounded authorization context under ADR-0078. If the context already covers the action under a standing Grant and remains valid for the audience, scope, expiry and known revocation/version state, Runtime enforces it locally; no per-operation Platform call is required.
3. If no valid context covers the action, the context requires fresh Policy evaluation, or a per-occurrence Approval is required, Runtime requests the relevant authorization decision from Platform with the exact occurrence and Evidence reference.
4. Platform evaluates Policy under ADR-0037/0048 using the authoritative principal, Grant, rule and resource scope. If the result is deny, Platform returns a denial and Runtime does not dispatch the action.
5. If a standing Grant authorizes the action, Platform issues or confirms bounded authority under ADR-0078. No per-occurrence Approval is created unless Policy independently requires one.
6. If the result is require_approval, Runtime persists the gate/wait state and requests a Platform Approval for that exact occurrence. The request is bound to the Evidence snapshot and digest that the human must review.
7. Platform validates the Project scope, occurrence reference, Evidence capture and digest, requester/sponsor attribution, approver eligibility and separation-of-duties requirements before exposing the request as actionable.
8. Only a human principal authorized by Platform may decide. Agents, Brain, Triggers, hooks, service accounts and Runtime cannot approve.
9. Platform records the immutable decision and returns an authenticated decision reference to Runtime.
10. Runtime validates that the decision applies to the same Project, occurrence, Capability/resource and Evidence digest before resuming the gate or dispatching the consequential action.

Platform owns the authoritative Policy outcome. Runtime may reject an invalid, stale or over-broad decision reference, but cannot turn a denial into an allow or create a substitute Approval.

### 3. Evidence binding and capture prerequisite

An Approval is valid only for the exact Evidence it records, under ADR-0036/0048.

- The request identifies the exact Evidence digest and immutable capture references presented to the approver. Runtime may assemble proposed-action or completed-work Evidence inputs, but Platform owns the authoritative capture and digest under ADR-0069/0071/0079.
- Platform must not expose an Approval as ready for human decision until the required Evidence snapshot is durably captured, authorized for that Project and available for review. A missing report/receipt is pending, not an empty successful Evidence set.
- The human decision is immutable. An approved or rejected decision is never edited or erased.
- If Evidence changes while an Approval is pending, Platform invalidates that pending request and creates a replacement request bound to the new digest; the prior request remains auditable.
- If Evidence changes after a decision, the old decision remains attached to the Evidence the human saw but does not authorize use against the changed digest. A new request is required.
- Runtime revalidates the digest and occurrence binding immediately before the gated action. It must not rely solely on a previously cached UI state or an Agent's claim.

This rule applies to pre-action consequential approvals and post-execution review/acceptance gates. The Evidence describes the proposal or completed work being approved; it must not be silently substituted after the human decision.

### 4. Occurrence identity and retry reuse

Preserve ADR-0048's occurrence identity: (Step Execution id, Capability, resource).

- Runtime owns the Step Execution and occurrence lifecycle; Platform stores the occurrence identifiers as references, not as foreign keys into Runtime-private storage.
- An idempotent retry of the same occurrence may reuse the existing Approval only when the Evidence digest and relevant authority remain unchanged.
- A different occurrence, changed Evidence digest, changed secret reference or revoked Grant requires a new Policy/Approval decision as specified by ADR-0048.
- A new Lease for the same idempotent occurrence is not a new human decision by itself.
- A duplicate Approval request for the same occurrence and Evidence must resolve to the existing pending/decided Platform record, not create parallel prompts.
- Rejected Approvals remain immutable history. A retry that constitutes a new occurrence follows the existing occurrence rules; it must not mutate the old decision.

### 5. Work Item acceptance remains Platform-owned

ADR-0070 keeps Work Packages and Work Items in Platform. Therefore:

- Platform owns the Work Item's authoritative status and the acceptance gate/Approval record.
- Runtime may provide the completed Execution result and Evidence references, but it cannot set Work Item status to accepted or treat Execution success as acceptance.
- Platform validates the accepted Evidence digest and required human Approval before committing the Work acceptance command.
- A pending or rejected acceptance Approval leaves the Work Item unaccepted. Other eligible Work may continue independently.
- Runtime's Execution wait/resume state remains distinct from the Platform Work Item status.

### 6. Secret first-use Approval

Preserve ADR-0048's first-use secret rule:

- Platform owns the secret identity, scope, Grant and Approval record.
- The Approval binds to the secret name and the (Capability, secret name, Project) key, never the secret value.
- Runtime resolves and delivers secret material only for an authorized Assignment/Host under the bounded context and secret-delivery contract.
- A changed/rotated secret reference or revoked authority requires a new decision as defined by ADR-0048.
- Secret values never enter Approval records, Evidence, Events, rationale, notifications or diagnostics.

### 7. Failure and availability semantics

- Runtime persists the gate before it waits. A crash/restart cannot turn a pending Approval into permission.
- If Platform is unavailable, Runtime cannot create a new Approval, infer a human decision or proceed with an action that requires fresh Approval. The gate remains pending.
- A previously issued Approval may be honored offline only when its authenticated decision reference is already bound into a still-valid authorization context for the same occurrence/Evidence digest and ADR-0078's offline policy permits it; absence of a fresh Platform response is never itself approval.
- Runtime may continue unrelated executions and actions covered by still-valid bounded Grants, subject to ADR-0078's expiry, revocation and offline rules.
- A lost decision response is recovered by querying/replaying the same Platform Approval reference; duplicate delivery cannot create a second decision or cause a second action.
- A revoked Runtime identity, invalid audience, wrong Project, wrong occurrence or changed Evidence digest fails closed.
- Platform records the decision before notifying Runtime. Runtime resumes only after validating the authoritative decision reference and the applicable authorization context.
- Platform does not need to be synchronously called for every Runtime state transition; only Approval creation, decision and risk-classified reauthorization require the Platform boundary.

### 8. Audit and event ownership

Platform records Approval creation, approver identity, decision, rationale, Evidence binding, replacement and Policy/Grant context in its authoritative audit/Project records. Runtime records the gate transition, wait/resume, dispatch and result, correlated to the Platform Approval reference. The Project journal remains Platform-owned under ADR-0074/0075; Runtime does not publish directly into its private tables.

The cross-product Event and receipt semantics follow ADR-0079. No Approval decision is inferred from a notification, WebSocket delivery, Runtime state transition or Brain assessment.

## Consequences

- Platform needs an Approval application boundary that validates Project scope, Policy outcome, approver eligibility, separation of duties, Evidence digest and immutable decision rules.
- Runtime needs durable gate references and wait/resume reconciliation, plus use-time validation before consequential dispatch.
- Experience needs separate request, Evidence-review and decision interactions; it cannot own or cache authoritative Approval state.
- Contracts must define Approval request/decision references and the bounded authorization context without leaking secret values or duplicating domain logic.
- Existing ADR-0036/0048 semantics remain authoritative; this ADR allocates product ownership and cross-product choreography rather than weakening human authority.
- Exact API choreography, notification transport, timeout/expiry values and public schema fields remain for Contracts and implementation design.
- Required tests include pending Approval across Runtime restart, duplicate request, lost decision response, wrong Project/occurrence/digest, Evidence mutation before and after decision, standing Grant versus per-occurrence Approval, retry reuse, separation of duties, secret rotation, Platform outage and concurrent independent Work progress.
- No implementation code or public schema is authorized by this ADR.

## Alternatives considered

- **Runtime owns pending Approval records and decisions.** Rejected because Runtime cannot become the authority for human identity, Policy, approver eligibility or governance audit.
- **Platform owns the entire Execution wait/resume lifecycle.** Rejected because Platform would become an execution coordinator and duplicate Runtime's durable state machine.
- **Experience stores Approval status and sends a boolean allow to Runtime.** Rejected because clients are untrusted, can be stale and cannot attest human authority or Evidence binding.
- **Treat Execution success or Brain assessment as Work acceptance.** Rejected because results and assessments are evidence, not human approval or authoritative Work status.
- **Allow a pending Approval to proceed during Platform outage.** Rejected because absence of a decision is not approval and would violate ADR-0006.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19, under the product owner's explicit delegation in the architecture continuation: "revise as proposed ADRs, accept them, or make changes and continue". Acceptance covers the authority boundaries and semantics in this ADR; implementation, public schemas and deployment changes remain subject to subsequent reviewed work.
