---
title: Platform Work Dispatch binds immutable execution inputs and is signed, scoped and revocable
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0093. Platform Work Dispatch binds immutable execution inputs and is signed, scoped and revocable

## Context

[ADR-0081](0081-platform-project-work-ownership-and-runtime-workflow-snapshots.md) assigns Project/Work authority to Platform and Execution lifecycle to Runtime. It requires Runtime to accept an explicit immutable Workflow snapshot and a Work reference/version authorized by Platform. [ADR-0090](0090-platform-resolves-configuration-runtime-pins-execution-snapshots.md) assigns Organization/Project configuration resolution to Platform and requires a versioned immutable Execution Configuration Snapshot. [ADR-0078](0078-platform-issued-bounded-authorization-context.md) requires Runtime-local validation of explicit action/Capability scope. [ADR-0091](0091-cross-product-contracts-use-explicit-versioned-envelopes.md) defines Work Dispatch and its snapshot references as cross-product envelopes. [ADR-0092](0092-platform-authorization-contexts-use-ed25519-and-revocable-records.md) specifies the Platform signing and revocation mechanism.

Those decisions establish ownership and required inputs, but leave open how a dispatch is authenticated, replayed, invalidated before consumption and bound to exact immutable snapshots. Without this contract, Runtime could accept a tampered or stale Work reference, resolve a mutable Workflow/configuration, or treat a Work Item version as current without Platform authorization.

## Decision

Platform issues an immutable, signed Work Dispatch only after validating Project access, Work eligibility, dependency state, expected Work Item version, Workflow resolution, effective configuration, Policy and bounded authorization. This Work Dispatch contract applies to Workflow-backed Work execution; direct single-Step Execution requests remain a separate explicit Platform command/authorization contract and must not be represented as a Work Dispatch without a Workflow Snapshot. Runtime consumes a Work Dispatch as the sole authority to create its corresponding Workflow-backed Execution; it does not independently resolve or mutate Platform Work state.

### 1. Dispatch identity and signed binding

Every Work Dispatch has a unique dispatch ID and is signed using the JCS/Ed25519 envelope mechanism in ADR-0092. The signed payload binds:

- Issuer, exact Runtime audience, Organization, Instance and canonical Project identity.
- Work Package and Work Item identities plus the expected Work Item version.
- A dependency/eligibility snapshot and the Platform decision that the Work is eligible for dispatch.
- The exact immutable Workflow Snapshot ID and digest.
- The exact Execution Configuration Snapshot ID and digest.
- The Authorization Context ID and digest, Policy revision and permitted operation.
- Initiating principal and human sponsor attribution where applicable.
- Dispatch issue/expiry times, revocation epoch and idempotency identity.

The dispatch signature authenticates the envelope type, schema version, key ID and canonicalized payload under ADR-0092. Snapshot and Authorization Context digests are SHA-256 digests of their respective JCS-canonicalized payloads, excluding the digest field itself; Workflow definition content hash remains the Workflow schema's canonical-definition hash and is not interchangeable with the enclosing Workflow Snapshot digest. A valid signature does not replace Runtime validation of audience, scope, expiry, revocation, snapshot digests or Authorization Context coverage.

### 2. Platform issuance is the authorization boundary

Before issuing a dispatch, Platform:

1. Resolves the canonical Project and Organization/Instance scope.
2. Loads the authoritative Work Package and Work Item and compares the caller's expected Work Item version.
3. Evaluates current Work status, ownership/assignment rules, dependencies and dispatch eligibility.
4. Resolves the Work Item's Workflow reference to one immutable Workflow Snapshot, preserving Git commit or dirty-worktree provenance as required by ADR-0081.
5. Resolves the effective Organization/Project execution configuration and creates the immutable Execution Configuration Snapshot under ADR-0090. User presentation preferences and Runtime operational settings are excluded.
6. Evaluates Policy, Grants and any required Approval, and issues a bounded Authorization Context whose audience, operation, Project/Work/Workflow scope and validity cover this dispatch.
7. Persists the immutable dispatch identity, payload digest and idempotency outcome before making the dispatch available to Runtime.

A stale Work Item version, unresolved/deleted Workflow, failed dependency, ineligible Work status, invalid Project definition, denied Policy result or missing required Approval prevents dispatch issuance. A client-supplied Project, Workflow or Work ID is a selector, never authority.

### 3. Immutable snapshots and secret references

- A Workflow Snapshot contains the exact resolved active Workflow definition plus its Workflow ID/revision, canonical Project identity, exact `.amaru/` source path, source revision, content digest and resolution provenance. A committed Git revision is identified by its commit; a dirty worktree is identified by its exact content digest and dirty-state provenance and must never be represented as a clean commit.
- An Execution Configuration Snapshot contains effective execution values, schema/version identifiers, Organization/Project/Deployment source-scope provenance, locked-key origin, relevant configuration/Policy revisions and its canonical digest.
- User preferences and Runtime deployment/operational settings are not execution snapshot inputs. Platform may include only deployment-scoped values that are explicitly execution-effective and authorized for the Project; it never copies Runtime infrastructure credentials or operational settings into the snapshot.
- Secret values never appear in either snapshot. Secret entries are explicit references with exact Organization or Project scope and case-sensitive name under ADR-0062. There is no fallback between Project, Organization, Deployment or User scopes. Actual secret resolution and delivery remain a separate authorized flow.
- Runtime validates each snapshot's ID, digest, schema version, Project/Work/Workflow binding and dispatch audience, then pins the exact snapshots to the new Execution. It does not read Git, merge mutable configuration layers or resolve secrets by ambient name during execution.

### 4. Runtime consumption and replay

- Runtime verifies the Platform signature, key trust, exact audience, Organization/Instance/Project scope, expiry, revocation epoch, Authorization Context identity/digest and operation coverage.
- Runtime verifies that the Workflow and Execution Configuration Snapshot contents match the signed IDs/digests and all bound Work/Project/Workflow revisions before creating the Execution.
- A dispatch ID is consumed at most once. At-least-once delivery of the same dispatch ID and identical payload returns the original acceptance/outcome; reuse with a different payload digest is rejected as a conflict.
- Runtime persists the dispatch ID and digest with the Execution so restart/replay cannot create a second Execution for the same dispatch.
- Runtime does not query mutable Platform Work state to reinterpret a dispatch after issuance. The Platform-issued expected version and immutable snapshots are authoritative for that dispatch until it expires or is revoked.
- Execution creation is the consumption boundary. After Runtime has accepted the dispatch and durably created the Execution, later Work edits do not rewrite the Execution's pinned inputs. Explicit Policy/Grant/Approval revocation or a separately classified emergency stop may still gate an active Execution under the applicable Runtime rules.

### 5. Revocation before consumption

Platform may revoke an unconsumed dispatch when a material authority input changes before Runtime accepts it, including Work Item status/owner/dependency eligibility, Project trust, the linked Workflow selection, Policy/Grant/Approval authority or the dispatch itself. Revocation identifies the dispatch ID and advances the relevant Organization/Instance revocation epoch.

Runtime rejects a dispatch known to be revoked or issued under an obsolete epoch. A dispatch already consumed into a durable Execution is not retroactively rewritten; active Execution handling follows the separate revocation and execution-gate rules. Expiry remains mandatory even when no revocation event is received.

### 6. Idempotency and authority separation

- Dispatch issuance is a Platform command and follows ADR-0058's idempotency contract: the same command/key and normalized request identity returns the original dispatch; conflicting reuse is a conflict. The idempotency record is not silently expired.
- Dispatch identity, Execution identity and attempt identity are distinct. A new authorized follow-up Execution requires a new dispatch identity.
- Runtime may select a Host and create an Assignment/Lease only after accepting the dispatch. The Host receives only an attenuated Assignment/Lease context, never the full Work Dispatch or Platform Authorization Context.
- Runtime reports execution facts through ADR-0079. Execution success is not Work acceptance; only Platform Work commands change Work status or acceptance under ADR-0070/0080/0081.
- No direct Host-to-Platform dispatch consumption, shared database, cross-product transaction or synchronous Platform authorization proxy is introduced.

### 7. Relationship to prior ADRs

- **ADR-0078/0091:** refined. The Authorization Context is referenced by identity and digest; Work Dispatch is a distinct signed Platform authorization envelope with exact Work/Workflow/configuration bindings.
- **ADR-0081:** specified. The Platform-authorized dispatch and Runtime consumption boundary are made explicit; Work and Project authority remain Platform-owned.
- **ADR-0090:** specified. The immutable configuration snapshot is a dispatch-bound input, with explicit provenance and secret-reference rules.
- **ADR-0092:** reused. Work Dispatch signatures and dispatch revocation use the same Platform trust-key and JCS/Ed25519 mechanism.
- **ADR-0058:** preserved. Platform dispatch command idempotency follows the existing command-key conflict/replay rules.
- **ADR-0079/0080:** preserved. Runtime result handoff and Platform Approval/Work acceptance authority are unchanged.

No prior ADR is wholly superseded.

## Consequences

- Contracts needs schemas for Workflow Snapshot, Execution Configuration Snapshot, Work Dispatch and dispatch revocation targets, with positive/negative fixtures.
- Platform needs immutable snapshot/dispatch records and a durable idempotency outcome before dispatch publication.
- Runtime needs signed dispatch verification, snapshot digest verification, one-time consumption, replay conflict handling and durable dispatch-to-Execution association.
- Runtime cannot execute a Work Item by accepting an unbound Work ID or mutable Workflow pointer.
- Security/conformance tests must cover wrong audience, stale Work version, dependency changes, mismatched Project/Workflow/configuration digests, dirty-tree provenance, revoked/expired dispatch, conflicting replay, duplicate delivery and restart after dispatch acceptance.
- Exact transport, numeric dispatch TTL, snapshot retention and schema field names are Contracts/operations work; no implementation, migration or endpoint is changed by this ADR.

## Alternatives considered

- **Pass Work/Workflow IDs and let Runtime resolve current state.** Rejected because Runtime would become a competing Project/Work authority and executions would be mutable/reproducibility-unsafe.
- **Send only an Authorization Context without a Work Dispatch.** Rejected because the context alone does not prove current Work eligibility or bind all immutable inputs to one dispatch.
- **Send the full Project Git tree and ask Runtime to resolve it.** Rejected because Platform owns Project trust, Workflow resolution and Organization/Project configuration semantics.
- **Use an unsigned dispatch over an authenticated connection.** Rejected because dispatches are durable, replayable authority artifacts that must remain independently verifiable.
- **Allow Runtime to accept the same dispatch more than once.** Rejected because duplicate delivery must not create duplicate Executions.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19 under the explicit instruction to continue reviewing, accepting or amending architecture decisions. Acceptance covers signed Work Dispatch, immutable snapshot binding, one-time Runtime consumption, idempotent replay and pre-consumption revocation. Exact wire schemas, transport and numeric expiry values remain deferred.
