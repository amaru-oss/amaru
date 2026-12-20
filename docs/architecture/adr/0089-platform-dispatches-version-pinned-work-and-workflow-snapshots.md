---
title: Platform dispatches version-pinned Work and Workflow snapshots; Runtime acknowledges Execution creation
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0089. Platform dispatches version-pinned Work and Workflow snapshots; Runtime acknowledges Execution creation

## Context

Accepted ADR-0081 establishes that Platform owns Project, Work Package and Work Item state, while Runtime owns Execution. It also requires Work Item version pinning and an immutable Workflow snapshot when an Execution is requested. ADR-0070 defines the Platform Work command boundary; ADR-0076 defines Work Item workflow links and dependencies; ADR-0043 makes Project Workflow definitions Git-backed. ADR-0088 now defines the Platform Authorization Context and Runtime-to-Host attenuation.

The repository has WorkPackage, WorkItem and Workflow schemas, but no single contract currently carries the exact Work snapshots, Workflow source provenance and authorization needed for Runtime to create an Execution, nor a durable acknowledgement that distinguishes dispatch acceptance from Work acceptance.

## Decision

The Platform-to-Runtime dispatch contract consists of three immutable payloads:
- WorkDispatch: the authorized request and exact Work snapshots.
- WorkflowSnapshot: the executable Workflow definition and source provenance pinned for this dispatch.
- WorkDispatchReceipt: Runtime's durable acceptance or rejection of that dispatch.

These contracts refine ADR-0081; they do not move Work ownership to Runtime or Execution ownership to Platform.

### 1. Platform validates and issues WorkDispatch

Platform issues a WorkDispatch only after validating, in its own transaction:
- The Project and Organization scope.
- The Work Package is active.
- The Work Item belongs to that Work Package and its current version matches the command's expected version.
- The Work Item is dispatchable (todo or in_progress), and its declared dependencies are satisfied.
- The Work Item's workflowId resolves to an active Workflow definition in the Project.
- The Workflow definition and source provenance can be captured as an immutable WorkflowSnapshot.
- The Authorization Context is valid for the exact Runtime audience, Organization, Project and dispatch identity.

WorkDispatch carries immutable snapshots of the Work Package and Work Item, including their versions, the WorkflowSnapshot and the complete Authorization Context. Runtime must not query Platform's mutable Work tables or resolve the Workflow again from a branch, working tree or mutable reference.

The Platform commits the WorkDispatch record and outbound publication intent with the Work command outcome and Project journal fact; publication may be at least once. The dispatchId is the stable idempotency identity. Re-delivery of the same dispatchId and same payload is idempotent. Reuse of that dispatchId with different content is rejected as a conflicting replay.

The Authorization Context embedded in WorkDispatch must have binding.kind = work_dispatch and binding.id equal to dispatchId. Its Runtime audience, issuer, Organization and Project scope must match the dispatch. Its permission set must cover the exact Capability/resource pairs required by the Workflow Steps; Runtime validates each Step against that bounded set. Its expiry must cover the dispatch interval; WorkDispatch cannot outlive the context.

### 2. WorkflowSnapshot pins executable content and provenance

WorkflowSnapshot contains:
- A stable snapshot identity and canonical Project identity.
- Workflow ID, Workflow revision and the exact Workflow definition.
- definitionHash, equal to the Workflow definition's canonical hash.
- Source repository path and Workflow file path.
- contentDigest of the exact source file bytes.
- Capture time and source kind.

Source provenance is explicit:
- local_commit: a clean local Git tree, identified by commit SHA and content digest.
- dirty_worktree: exact captured content plus its base commit SHA and content digest. It must never be represented as though the dirty content existed in the base commit.
- remote_commit: an explicitly fetched remote commit whose content hash was verified.

Commit SHA accepts the repository's Git object format (40- or 64-hex). The content digest is SHA-256 over the exact source bytes; the Workflow definition hash is the canonical Workflow hash already defined by the Workflow contract. These digests are different claims and must not be substituted for one another.

The snapshot is immutable once dispatched. Workflow definitions may contain secret references but never secret values; Platform rejects inline secret material, and Runtime obtains values only through the separately scoped SecretDelivery contract. Runtime persists the exact snapshot it accepted and uses that same content for execution, retry, restart and recovery. A later change to WorkItem.workflowId, Workflow revision, Git branch or working tree affects only a future dispatch.

A Workflow must be active and contain at least one Step to be dispatched. Every WorkflowEdge endpoint must identify an existing WorkflowStep ID, and the graph must satisfy the Workflow validation rules before Platform issues the snapshot.

### 3. Runtime acceptance and durable receipt

Runtime validates the dispatch audience, authorization context, expiry, Project/Organization scope, Work snapshot relationships, WorkflowSnapshot identity/hash and supported Workflow version before creating an Execution.

On acceptance, Runtime atomically persists:
- The new Execution and its exact Project, Work Package and Work Item references/versions.
- The accepted WorkflowSnapshot identity, definition hash and source provenance.
- The dispatch identity and the WorkDispatchReceipt outbox record.

Runtime publishes WorkDispatchReceipt through the authenticated Runtime-to-Platform reporting/outbox path under ADR-0079. Duplicate delivery of the same dispatch returns the same logical receipt. A conflicting payload for an existing dispatchId is rejected.

A receipt with outcome accepted means that Runtime durably created an Execution bound to the exact dispatch and snapshots. A receipt with outcome rejected means no Execution was created and includes a bounded rejection code. A receipt is not a Work Item acceptance, completion or approval.

### 4. Platform reconciles receipt without surrendering Work authority

Platform authenticates and idempotently records WorkDispatchReceipt. It verifies that the receipt matches the issued dispatch, audience, Project, Work Package/Item versions, WorkflowSnapshot and Authorization Context. Receipt persistence, Execution association, any permitted Work state transition (or reconciliation conflict) and the Project journal fact are committed atomically.

After an accepted receipt:
- Platform records the Execution association on the Work Item/Project journal.
- If the current Work Package and Work Item versions still match the dispatched versions, Platform may transition a todo Work Item to in_progress through its own command transaction. An already in_progress item remains in_progress.
- If either version has changed, Platform records the Execution association and a reconciliation conflict but does not overwrite the newer Work state.
- No accepted receipt sets a Work Item to done, accepted or completed.

Work Item completion and acceptance remain explicit Platform decisions under ADR-0070/0080 and require the appropriate Evidence/Approval gates. Execution success is evidence about execution, not Work acceptance. A Work Item may have multiple Execution associations over its lifetime; the receipt does not impose a one-to-one Work Item/Execution model.

### 5. Ownership and security boundaries

- Platform remains the authority for Work Package/Item state, versions, dependencies, dispatch authorization, Work status transitions and Project journal.
- Runtime remains the authority for Execution creation and state, Step Execution, Assignment/Lease and result disposition.
- Contracts owns the canonical WorkDispatch, WorkflowSnapshot and WorkDispatchReceipt schemas and compatibility rules.
- Experience presents dispatch and status; it does not create authoritative Work or Execution state.
- Runtime receives explicit snapshots and bounded authority; it does not receive database access or ambient Project context.
- WorkDispatch does not authorize Host access directly. Runtime still attenuates the Authorization Context into AssignmentAuthorization under ADR-0088.
- Delivery Loop may request dispatch through Platform policy, but its control/ledger semantics remain under ADR-0085.

## Consequences

- Contracts needs schemas and positive/negative fixtures for WorkDispatch, WorkflowSnapshot and WorkDispatchReceipt.
- WorkflowEdge endpoint identifiers must use the same author-chosen slug grammar as WorkflowStep IDs.
- An active Workflow with zero Steps is invalid for dispatch.
- Platform needs a transactional dispatch record/outbox and receipt reconciliation that preserves Work version ownership.
- Runtime needs durable dispatch idempotency, immutable snapshot persistence and receipt publication.
- Cross-product integration tests must cover dirty Worktree provenance, source hash mismatch, Work/Package version conflicts, Workflow changes after dispatch, expired/revoked context, duplicate dispatch, conflicting replay and receipt replay.
- No direct shared database, synchronous per-Step Platform authorization proxy or automatic Work acceptance is introduced.

## Alternatives considered

- Runtime fetches Work Item and Workflow from Platform/Git after receiving only IDs. Rejected because it introduces mutable reads, race conditions and branch drift after authorization.
- Dispatch carries only workflowId and resolves the latest revision. Rejected because the Work Item could execute a different Workflow than the one authorized.
- Treat a Git commit SHA as the content digest for dirty worktrees. Rejected because dirty content is not represented by that commit.
- Runtime directly updates Work Item status. Rejected because Work state remains Platform-owned.
- Treat accepted Execution creation as Work acceptance. Rejected because Execution success and Evidence do not replace Platform's Work acceptance decision.
- Platform marks Work done when Runtime reports success. Rejected because it bypasses Evidence/Approval and explicit human acceptance.
- Reuse one dispatchId with a changed payload. Rejected because it makes retries ambiguous and can execute different Work under one identity.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19, under the product owner's explicit delegation to review, accept or amend proposed ADRs and continue the architecture work. Acceptance covers immutable Work/Workflow dispatch snapshots, Runtime receipt semantics and Platform-only Work state reconciliation. Implementation, transport details and production validation remain separate reviewed work.
