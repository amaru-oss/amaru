---
title: Platform issues bounded Authorization Context; Runtime attenuates authority per Assignment
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0088. Platform issues bounded Authorization Context; Runtime attenuates authority per Assignment

## Context

Accepted ADR-0078 assigns organizational authorization to Platform and local enforcement to Runtime, but intentionally leaves the wire representation and revocation contract to Contracts/security design. The first trust schemas in ADR-0087 establish the registered Runtime audience and a separate trust-change stream.

The existing contracts already define the inputs and records from which authority is derived: PolicyRequest, PolicyDecision, Grant, Principal, Approval, ApprovalOccurrence and Evidence digests. They do not yet define the bounded authority payload Runtime receives, the revocation updates Runtime must apply, or the attenuated authority carried to an Execution Host.

This ADR makes those logical contract semantics explicit without selecting a bearer-token format, cryptographic algorithm, network transport or numeric expiry.

## Decision

Platform issues a bounded, audience-specific Authorization Context only after the applicable Policy requirements have been satisfied. Runtime validates and enforces that context locally. Before sending work to an Execution Host, Runtime attenuates the authority to the exact Assignment and Lease.

The canonical contract payloads are:
- AuthorizationContext: Platform → Runtime authority snapshot.
- AuthorizationRevocation: Platform → Runtime invalidation fact on an ordered, audience-specific authorization stream.
- AssignmentAuthorization: Runtime → Host attenuated authority for one Assignment/Lease.

These are distinct from Runtime/Host trust projections under ADR-0087 and from the Project journal under ADR-0086.

### 1. Issuance and binding — Platform

Platform issues an Authorization Context only to a registered, currently trusted Runtime identity.

A context binds, at minimum:
- Platform instance issuer and exact Runtime audience.
- Organization and optional Project scope.
- A minimal Principal reference (kind, identity and, for Agent/Trigger, sponsor), preserving accountability without copying display names, roles or team membership.
- The command, Work dispatch, Execution or Delivery Loop resource to which the context applies.
- One or more permitted Capability/resource pairs. Omitted Capabilities and resources are not authorized.
- The final Policy decision reference: Policy request identity, Policy version, effective configuration digest and evaluation time.
- The standing Grant references used to establish authority.
- Any per-occurrence Approval references, each bound to its Approval identity, exact occurrence and Evidence digest.
- A unique context identity, issue time, expiry time and authorization-stream watermark.

A context is not a general user session, a reusable Project credential or an unrestricted Runtime service credential. It cannot be used by a different Runtime, Organization, Project, binding or Capability/resource pair.

### 2. Policy, Grant and Approval semantics

- Platform issues a context only after the final Policy result is allow. A deny or unresolved require_approval result never produces executable authority.
- When Policy requires Approval, the human decision must already be durably recorded and valid for the exact occurrence and Evidence digest before Platform issues the context. Platform re-evaluates the applicable Policy after the Approval decision.
- A standing Grant reference and a per-occurrence Approval reference are different authority bases. A Grant may cover multiple matching occurrences within its scope; an Approval covers only the exact occurrence and Evidence digest it names.
- The context's permission list is the bounded set Runtime may enforce. Grant or Approval references explain why that set was authorized; they do not widen the permission list.
- A changed Policy version, revoked/changed Grant, voided/replaced Approval, changed Evidence digest or changed occurrence invalidates the affected context authority according to the revocation and expiry rules.
- Runtime never creates, edits or substitutes a Platform Grant or Approval decision.

### 3. Runtime-local validation

Before accepting a command, creating an Assignment or invoking a Capability, Runtime validates:
- Platform issuer and Platform instance against its configured trust anchor.
- Runtime audience against its registered identity and the trust projection under ADR-0087.
- Context issue/expiry time and current authorization-stream identity/watermark.
- Organization, Project, Principal, binding, Capability and resource scope.
- Policy version and effective configuration reference.
- Every referenced Grant and Approval as Platform-issued authority claims, including exact Approval occurrence and Evidence digest, and checks those references against local revocation state. Runtime does not read Platform's database or independently re-evaluate the underlying Grant/Approval decision.
- Known revocations and the applicable offline policy.

Runtime may narrow the permission set and validity interval. It cannot add a Principal, Organization, Project, Capability, resource, Grant, Approval, duration or audience. Runtime does not independently re-evaluate organizational Policy and does not call Platform for every internal transition.

### 4. Authorization revocation stream

Platform publishes authorization invalidations to each affected registered Runtime audience. The stream is separate from the Runtime trust stream, Runtime operational-event sequence and Platform Project journal cursor.

Each revocation carries:
- Stable revocation identity and stream identity.
- Runtime audience and Platform instance.
- A monotonically increasing sequence.
- Subject kind and subject identity, with Organization/Project scope where applicable.
- Occurrence time, effective time and a bounded reason code.

Revocation subjects include Authorization Context, Grant, Approval, Principal, Project, Policy version and Organization. Runtime invalidates only contexts whose issuer, scope, Principal, Grant/Approval references or Policy version match the revocation.

Runtime applies revocations idempotently and persists the highest contiguous sequence. A duplicate revocation identity with different content is rejected and audited. A sequence gap, stream mismatch or unverifiable update makes revocation state incomplete; Runtime must fail closed for consequential actions until it restores a contiguous stream or completes an explicit online authorization check for the exact request and receives fresh, authenticated Platform authority. It must not infer that an unavailable revocation stream means no revocations occurred.

An Authorization Context carries the stream identity and sequence current at issuance. Runtime must have applied all revocations through that sequence before using the context, then apply later matching revocations before consequential use. An unrelated revocation does not automatically invalidate every context.

Numeric freshness, delivery retry and offline windows remain deployment/security parameters and must be selected before production.

### 5. Assignment attenuation — Runtime

Runtime creates an AssignmentAuthorization for one Host and one exact execution occurrence. It binds:
- Runtime and Host audiences.
- Organization and Project.
- Execution, Step Execution and attempt.
- Assignment and Lease identities, including the current fencing token.
- Exactly one Capability and its resource.
- The source Authorization Context identity for correlation.
- Issue and expiry times no later than the source context and Lease validity.

The AssignmentAuthorization is a strict subset of the source context's permissions and validity. It is not the original Platform Authorization Context and does not carry the full Principal profile, Grant records, Approval records, Policy configuration, secret values or reusable credentials.

The Host accepts it only over its authenticated Runtime session, verifies that runtimeAudience matches that session and hostAudience matches its own enrolled identity, and uses it only for the named Assignment/Lease. It must stop when the Lease is revoked or expires. It cannot choose another Project, Execution, Step, Capability or resource, renew authority on its own, or infer additional permission from its manifest. Runtime remains responsible for validation, fencing, result acceptance and attribution. Runtime attaches the authoritative Principal/sponsor and decision references to accepted reports; the Host does not become an approver or authorization authority.

The logical AssignmentAuthorization schema is canonical even before its field mapping is added to the Protobuf Worker envelope. No Host is authorized merely because it can parse the payload.

### 6. Expiry, outage and recovery

- Every Authorization Context and AssignmentAuthorization has an explicit expiry. Assignment expiry cannot exceed source-context expiry or Lease expiry.
- Platform unavailability does not permit Runtime to mint new context, extend expiry, invent a Grant/Approval or bypass a required fresh decision.
- Runtime may continue only actions covered by a still-valid context and the accepted offline policy. Actions classified as requiring fresh online authority fail closed.
- A required or pending per-occurrence Approval cannot be bypassed during an outage.
- Runtime restart preserves the context identity, revocation watermark and accepted decisions needed to enforce the same rules. A missing or unverifiable revocation history is not treated as an empty history.
- Local co-location does not bypass issuer, audience, expiry, scope, revocation or attenuation checks.

### 7. Relationship to existing ADRs

- ADR-0036/0037/0038/0048: preserve human-only Approval, standing Grant, Policy and separation-of-duties semantics. A context carries references; it does not replace those records.
- ADR-0028: preserve revocable machine identity and reject long-lived, unrevocable bearer credentials.
- ADR-0078: this ADR specifies the logical context, revocation and attenuation payloads while preserving Platform authority, Runtime-local enforcement and bounded offline behavior. It does not select cryptographic representation or numeric limits.
- ADR-0080: Platform still owns Approval decisions; Runtime owns the durable execution gate.
- ADR-0082/0087: Host and Runtime identities remain distinct; Runtime is the Platform audience and Host receives only the attenuated Assignment authority.
- ADR-0083: Contracts owns the canonical schema and compatibility rules; Platform and Runtime retain semantic approval.

No prior ADR is superseded. This ADR specifies the logical contract and enforcement semantics needed to implement ADR-0078.

## Consequences

- Contracts now has versioned schemas and fixtures for Authorization Context, revocation and Assignment attenuation; authenticated issuance and conformance remain.
- Platform needs auditable issuance and ordered revocation publication.
- Runtime needs durable local validation, revocation watermark tracking, matching invalidation and strict attenuation.
- The Worker Protobuf Assignment carries the AssignmentAuthorization shape without forwarding the Platform context.
- Security validation must cover wrong audience/scope, stale Policy/Grant/Approval, changed Evidence, revocation gaps, duplicate/conflicting revocations, Host substitution, Lease fencing and expiry.
- No credential/token format, signature algorithm, canonical serialization, transport, numeric freshness/offline values, implementation code or migration is selected by this ADR.

## Alternatives considered

- Forward the Platform Authorization Context directly to the Host. Rejected because the Host must receive only the minimum authority for one Assignment/Lease and must not receive reusable Project-wide authority.
- Let Runtime recreate Policy/Grant/Approval decisions. Rejected because it creates a competing organizational authority.
- Treat every Approval as a standing Grant. Rejected because Approval is bound to one occurrence and Evidence digest.
- Call Platform for every Capability invocation. Rejected as the default because it couples operational availability to synchronous governance round trips; explicit high-risk online checks remain possible.
- Treat a missing revocation update as no revocation. Rejected because delayed or lost invalidations could preserve stale authority indefinitely.
- Use one unscoped bearer token for Platform, Runtime and Host. Rejected because the audiences and authority boundaries are distinct.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19, under the product owner's explicit delegation to review, accept or amend proposed ADRs and continue the architecture work. Acceptance covers the logical Authorization Context, authorization revocation stream and per-Assignment attenuation semantics. Cryptographic representation, transport, numeric freshness/offline limits and implementation remain separate reviewed decisions.


## Amendment 2026-12-19: Worker Protobuf Assignment mapping

The Worker v1 Protobuf Assignment now carries:
- field 13: canonical Project identity;
- field 14: stable Assignment identity;
- field 15: the Runtime-issued AssignmentAuthorization message.

The nested message carries the Runtime/Host audiences, Organization/Project, Execution/Step, attempt, Assignment/Lease, fencing token, Capability/resource and validity interval. The legacy Assignment grant_ids field 11 is retained for wire compatibility but deprecated; new senders omit it. This is an additive v1 contract mapping and does not change the authority model above.

Proto3 cannot require message presence or enforce cross-field equality. Runtime and Host must reject missing or mismatched authority, check the nested bindings against the containing Assignment/session, and enforce expiry and Lease fencing. Cryptographic envelope and transport remain deferred.
