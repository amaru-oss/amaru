---
title: Platform Execution Dispatch binds immutable inputs and is signed, scoped and revocable
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0093. Platform Execution Dispatch binds immutable inputs and is signed, scoped and revocable

## Context

[ADR-0081](0081-platform-project-work-ownership-and-runtime-workflow-snapshots.md) assigns Project/Work authority to Platform and Execution lifecycle to Runtime. It requires Runtime to accept an explicit immutable Workflow snapshot and a Work reference/version authorized by Platform. [ADR-0090](0090-platform-resolves-configuration-runtime-pins-execution-snapshots.md) assigns Organization/Project configuration resolution to Platform and requires a versioned immutable Execution Configuration Snapshot. [ADR-0078](0078-platform-issued-bounded-authorization-context.md) requires Runtime-local validation of explicit action/Capability scope. [ADR-0091](0091-cross-product-contracts-use-explicit-versioned-envelopes.md) defines Platform-to-Runtime dispatch and snapshot envelopes. [ADR-0092](0092-platform-authorization-contexts-use-ed25519-and-revocable-records.md) specifies the Platform signing and revocation mechanism.

The first design separated Workflow-backed Work Dispatch from direct single-Step Execution. Review of the existing `RunWorkflow` and `CreateExecution` commands exposed a third path: a Workflow can run without a Work Item, and a direct single-Step Execution may optionally be associated with Work. Separate dispatch protocols would duplicate identity, authorization, snapshot, replay and revocation semantics while creating inconsistent enforcement.

## Decision

Platform issues one immutable, signed **Execution Dispatch** for every new Runtime Execution. The dispatch carries an explicit execution plan that is either a Workflow Snapshot or a direct single-Step input snapshot. A Work association is optional and independent of the execution plan. Runtime consumes the dispatch as the sole authority to create the corresponding Execution; it does not independently resolve or mutate Platform Work state.

### 1. One dispatch envelope, explicit execution plans

Every Execution Dispatch has a unique dispatch ID and is signed using the JCS/Ed25519 envelope mechanism in ADR-0092. Its signed payload binds:

- Issuer, exact Runtime audience, Organization, Instance and canonical Project identity.
- The execution plan: either an immutable Workflow Snapshot reference, or a direct single-Step Capability/resource and immutable input snapshot reference.
- An optional Work Package/Work Item reference with the expected Work Item version and dependency/eligibility snapshot. Absence means the Execution is not associated with a Work Item; it does not create implicit Work.
- The exact Execution Configuration Snapshot ID/digest.
- The Authorization Context ID/digest, Policy revision and permitted operation.
- Initiating principal and human sponsor attribution where applicable.
- Optional requested Provider identity as a routing preference, never as authorization.
- Dispatch issue/expiry times, revocation epoch and idempotency identity.

The envelope type and plan kind are explicit and versioned. A Workflow plan cannot also carry direct single-Step input; a single-Step plan cannot carry a Workflow Snapshot. The dispatch signature authenticates envelope type, schema version, key ID and canonicalized payload under ADR-0092.

Workflow, Execution Input and Execution Configuration Snapshot digests, plus the Authorization Context reference digest, are SHA-256 digests of their respective JCS-canonicalized payloads, excluding the digest field itself. Prompt content digest is SHA-256 of exact UTF-8 prompt bytes. Artifact Read Grant reference digest is SHA-256 of its JCS-canonicalized payload excluding the detached signature; the grant itself is signed under ADR-0092. The Workflow definition hash, exact source-content digest and enclosing Workflow Snapshot digest are distinct and are not interchangeable.

### 2. Platform issuance is the authorization boundary

Before issuing a dispatch, Platform:

1. Resolves the canonical Project and Organization/Instance scope.
2. If a Work reference is supplied, loads the authoritative Work Package/Item, compares the expected Work Item version and evaluates Work status, ownership/assignment rules, dependencies and eligibility.
3. For a Workflow plan, resolves the selected Workflow to one immutable Workflow Snapshot, preserving exact `.amaru/` source path, Git commit or dirty-worktree provenance as required by ADR-0081.
4. For a single-Step plan, validates the Capability/resource request and creates an immutable Execution Input Snapshot. Prompt input is captured as exact content plus digest. Artifact input resolves to an immutable Artifact version/content digest and a separately scoped Artifact Read Grant; a mutable project-relative path alone is not an executable input.
5. Resolves effective Organization/Project execution configuration and creates an immutable Execution Configuration Snapshot under ADR-0090. User presentation preferences and Runtime operational settings are excluded.
6. Evaluates Policy, Grants and any required Approval, and issues a bounded Authorization Context whose audience, operation, Project/resource scope and validity cover the requested plan.
7. Persists the immutable dispatch identity, payload digest and idempotency outcome before making the dispatch available to Runtime.

A stale Work Item version, failed dependency, ineligible Work status, unresolved/deleted Workflow, invalid Project definition, denied Policy result or missing required Approval prevents dispatch issuance. A client-supplied Project, Workflow, Work or Artifact ID is a selector, never authority.

### 3. Immutable execution inputs and configuration

- A Workflow Snapshot contains the exact active, non-empty Workflow definition plus Workflow ID/revision, canonical Project identity, exact source path, source revision, content digest and resolution provenance. Dirty content is never represented as a clean commit.
- A direct single-Step Execution Input Snapshot contains either the exact prompt content and its digest, or an immutable Artifact identity/version/content digest. Artifact input also references an Artifact Read Grant scoped to one Runtime, Project, Artifact version and digest.
- An Execution Configuration Snapshot contains effective execution values, schema/version identifiers, Organization/Project/authorized Deployment source-scope provenance, locked-key origin, relevant configuration/Policy revisions and its canonical digest. It binds the Project, optional Work reference, optional Workflow Snapshot and Authorization Context.
- User preferences and Runtime deployment/operational settings are not execution snapshot inputs. Platform may include only Deployment-scoped values explicitly execution-effective and authorized for the Project; it never copies Runtime infrastructure credentials or operational settings into the snapshot.
- Secret values never appear in Workflow, input or configuration snapshots. Secret entries are explicit references with exact Organization or Project scope and case-sensitive name under ADR-0062. There is no fallback between Project, Organization, Deployment or User scopes. Actual secret resolution/delivery remains a separate authorized flow.
- Runtime validates snapshot IDs, digests, schema versions, Project/Work/Workflow bindings, Artifact Read Grants and dispatch audience, then pins the exact inputs to the new Execution. It does not read Git, merge mutable configuration layers, resolve secrets by ambient name or treat a mutable Artifact path as immutable content.

### 4. Runtime consumption and replay

- Runtime verifies the Platform signature, trusted key, exact audience, Organization/Instance/Project scope, expiry, revocation epoch, Authorization Context identity/digest and operation/Capability/resource coverage.
- Runtime verifies that the execution plan is internally consistent: exactly one plan kind; all referenced snapshots match the signed IDs/digests; optional Work identity/version matches the dispatch; and the configuration snapshot binds the same Project, Work/Workflow and Authorization Context.
- A dispatch ID is consumed at most once. At-least-once delivery of the same dispatch ID and identical payload returns the original acceptance/outcome; reuse with a different payload digest is rejected as a conflict.
- Runtime persists the dispatch ID and digest with the Execution so restart/replay cannot create a second Execution for the same dispatch.
- Runtime does not query mutable Platform Work state to reinterpret a dispatch after issuance. The Platform-issued Work version and immutable snapshots are authoritative for that dispatch until it expires or is revoked.
- Execution creation is the consumption boundary. After Runtime has accepted the dispatch and durably created the Execution, later Work edits do not rewrite the Execution's pinned inputs. Explicit Policy/Grant/Approval revocation or a separately classified emergency stop may still gate an active Execution under the applicable Runtime rules.

### 5. Revocation before consumption

Platform may revoke an unconsumed dispatch when a material authority input changes before Runtime accepts it, including Work status/owner/dependency eligibility, Project trust, Workflow selection, Policy/Grant/Approval authority or the dispatch itself. Revocation identifies the dispatch ID and advances the relevant Organization/Instance revocation epoch.

An Artifact Read Grant may be revoked independently. Runtime rejects a dispatch or input read known to be revoked or issued under an obsolete epoch. A dispatch already consumed into a durable Execution is not retroactively rewritten; active Execution handling follows the separate revocation and execution-gate rules. Expiry remains mandatory even when no revocation event is received.

### 6. Idempotency and authority separation

- Dispatch issuance is a Platform command and follows ADR-0058's idempotency contract: the same command/key and normalized request identity returns the original dispatch; conflicting reuse is a conflict. The idempotency record is not silently expired.
- Dispatch identity, Execution identity and attempt identity are distinct. A new authorized follow-up Execution requires a new dispatch identity.
- Runtime may select a Host and create an Assignment/Lease only after accepting the dispatch. The Host receives only an attenuated Assignment/Lease context, never the full Execution Dispatch, Platform Authorization Context or Artifact Read Grant.
- Runtime reports execution facts through ADR-0079. Execution success is not Work acceptance; only Platform Work commands change Work status or acceptance under ADR-0070/0080/0081.
- No direct Host-to-Platform dispatch consumption, shared database, cross-product transaction or synchronous Platform authorization proxy is introduced.

### 7. Relationship to prior ADRs

- **ADR-0078/0091:** refined. Authorization Context is referenced by identity/digest; one Execution Dispatch carries either a Workflow or single-Step plan and binds all immutable inputs.
- **ADR-0081:** specified. Optional Work association, expected version and dependency eligibility remain Platform-authorized; Runtime consumes the exact dispatch and never owns Work.
- **ADR-0090:** specified. The immutable configuration snapshot is bound to the dispatch, plan, optional Work reference and Authorization Context.
- **ADR-0092:** reused. Execution Dispatch and Artifact Read Grant use the same Platform trust-key and JCS/Ed25519 mechanism.
- **ADR-0058:** preserved. Platform dispatch command idempotency follows existing command-key conflict/replay rules.
- **ADR-0079/0080:** preserved. Runtime result handoff and Platform Approval/Work acceptance authority are unchanged.

No prior ADR is wholly superseded.

## Consequences

- Contracts needs schemas for Execution Dispatch, Workflow Snapshot, Execution Input Snapshot, Execution Configuration Snapshot and Artifact Read Grant, with positive/negative fixtures.
- Platform needs immutable snapshot/dispatch/grant records and a durable idempotency outcome before dispatch publication.
- Runtime needs signature verification, cross-envelope digest checks, plan validation, one-time consumption, replay conflict handling, Artifact Read Grant enforcement and durable dispatch-to-Execution association.
- Workflow-backed Work, standalone Workflow runs, direct single-Step executions and optional Work association share one dispatch envelope without conflating their execution plans.
- Security/conformance tests must cover wrong audience, stale Work version, dependency changes, mismatched Project/Workflow/configuration/input digests, dirty-tree provenance, revoked/expired dispatch or Artifact Read Grant, conflicting replay, duplicate delivery and restart after dispatch acceptance.
- Exact transport, numeric dispatch/grant TTLs, snapshot retention and storage retrieval protocol remain Contracts/operations work; no implementation, migration or endpoint is changed by this ADR.

## Alternatives considered

- **Separate Work Dispatch, Workflow Dispatch and direct Execution Dispatch protocols.** Rejected because they duplicate signing, audience, authorization, snapshot, idempotency, revocation and replay rules.
- **Pass Work/Workflow IDs and let Runtime resolve current state.** Rejected because Runtime would become a competing Project/Work authority and executions would be mutable/reproducibility-unsafe.
- **Send only an Authorization Context without an Execution Dispatch.** Rejected because the context alone does not prove Work eligibility or bind all immutable inputs to one Execution.
- **Send the full Project Git tree and ask Runtime to resolve it.** Rejected because Platform owns Project trust, Workflow resolution and Organization/Project configuration semantics.
- **Use an unsigned dispatch over an authenticated connection.** Rejected because dispatches are durable, replayable authority artifacts that must remain independently verifiable.
- **Allow Runtime to accept the same dispatch more than once.** Rejected because duplicate delivery must not create duplicate Executions.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19 under the explicit instruction to continue reviewing, accepting or amending architecture decisions. Acceptance covers one signed Execution Dispatch with Workflow/single-Step plan variants, optional Work association, immutable input/configuration snapshots, one-time Runtime consumption, idempotent replay and pre-consumption revocation. Exact wire schemas, transport and numeric expiry values remain deferred.
