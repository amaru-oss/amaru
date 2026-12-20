---
title: Platform owns Runtime registration and distributes versioned trust projections
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0095. Platform owns Runtime registration and distributes versioned trust projections

## Context

The accepted ecosystem decisions separate administrative trust from operational execution:

- [ADR-0028](0028-identity-local-accounts-oidc-and-opaque-tokens.md) requires distinct machine identity and revocable credentials; long-lived stateless bearer credentials are not an acceptable substitute for revocation.
- [ADR-0077](0077-multi-product-ecosystem-and-authority-boundaries.md) makes Platform the governance authority and Runtime the execution product.
- [ADR-0078](0078-platform-issued-bounded-authorization-context.md) requires a registered, trusted Runtime audience before Platform issues bounded authorization context.
- [ADR-0082](0082-runtime-owns-execution-host-assignment-and-lease.md) keeps Host enrollment, registered public-key identity, Project restrictions and revocation in Platform, while Runtime owns Host sessions, Assignments and Leases.
- [ADR-0083](0083-contracts-owns-cross-product-schemas-and-governance.md) assigns canonical cross-product schema and compatibility governance to Contracts.
- [ADR-0091](0091-cross-product-contracts-use-explicit-versioned-envelopes.md) establishes explicit Runtime Trust Projection and revocation envelopes; [ADR-0092](0092-platform-authorization-contexts-use-ed25519-and-revocable-records.md) specifies their signing and Platform key-trust foundation.

The current Worker protocol assumes a Host enrollment/trust projection but does not define how Runtime itself becomes a trusted Platform audience, how Host trust reaches Runtime, or how Runtime detects stale, missing or reordered trust updates. ADR-0091 defines the explicit cross-product trust envelope family, while ADR-0092 defines the signed-envelope, Platform key-trust and revocable-record mechanisms. This ADR specifies the registration and trust-projection semantics those contracts must carry.

The goal is not to make Platform a synchronous session broker. Runtime must validate trust locally from an authenticated, versioned Platform projection while Platform remains the sole administrative authority.

## Decision

Platform owns canonical registration, trust and revocation for Runtime identities and Execution Hosts. Runtime consumes a bounded, versioned trust projection from Platform and enforces it locally before accepting Host sessions, issuing Assignments, renewing Leases or accepting authorization contexts.

Runtime identity and Host identity are separate machine identities with separate credentials, key material, registration records and lifecycle. Co-location does not collapse these identities.

### 1. Runtime registration and identity

- A Runtime must be explicitly registered and trusted by the relevant Platform before it can receive Platform-issued authorization context or act as an operational audience.
- Registration binds a stable Runtime identity to the Platform instance and the Organization scope it is authorized to serve. A Runtime serving multiple Organizations must have explicit authorization for each; deployment co-location is not implicit cross-Organization authority.
- Registration records the Runtime's identity status, active public-key identity/key identifiers, permitted Organization/Instance scope, creation and rotation metadata, and revocation state.
- Enrollment and credential issuance follow the machine-identity and revocation requirements of ADR-0028. The exact Runtime/Host enrollment transport, proof-of-possession protocol and machine-identity credential format are not selected here. Platform-issued trust-projection envelope signing and Platform key distribution follow ADR-0092; this ADR does not duplicate that cryptographic decision.
- Runtime proves possession of its registered machine identity when establishing its authenticated Platform relationship. A Host credential, human session, Agent identity or static deployment secret is not a substitute for Runtime identity.
- Platform administrators may register, restrict, rotate, suspend and revoke Runtime identities. Runtime cannot self-enroll, widen its Organization scope or reactivate a revoked identity.
- A Runtime identity is not a human Principal and does not become the sponsor or approver of actions it coordinates. Audit attribution preserves the initiating human/Agent and sponsor separately from Runtime execution identity.

### 2. Platform-owned Host registration and trust

Platform remains authoritative for each Host's:

- Stable Host identity and Organization association.
- Registered public-key identity and key lifecycle.
- Enabled, suspended and revoked status.
- Explicit Project restrictions and administrative labels/placement constraints.
- Enrollment, rotation and revocation decisions.

Host capability manifests, health reports, available slots and runtime observations are operational claims, not administrative grants. Runtime may use them for scheduling only after authenticating the Host and applying Platform's current restrictions. A Host cannot grant itself Project access by changing its manifest, labels or claimed capabilities.

Platform does not own Host connection state, heartbeat, capacity observations, Assignment eligibility at a particular instant, Lease state or execution results. Those are Runtime operational facts under ADR-0082.

### 3. Versioned trust projection

Platform publishes a trust projection addressed to one registered Runtime identity. The projection is a bounded operational view, not a second source of truth.

It contains, at minimum:

- Platform instance identity, Runtime audience identity and the authorized Organization scope.
- A monotonically ordered projection revision and the time at which the projection was issued and ceases to be fresh.
- Runtime registration status, authorized Organization scope and the Runtime key identifiers currently acknowledged by Platform; plus the Platform issuer/key identifiers Runtime needs to validate the projection and subsequent Platform-issued authorization contexts against its configured trust anchor.
- The Host registrations visible to that Runtime: Host identity, Organization, registered public-key identity/key identifiers, status, Project restrictions and Host trust revision.
- Explicit revocation/tombstone information sufficient to reject a Host or Runtime identity that was previously valid.
- A reference to the trust-policy revision under which the projection was produced.

The projection does not include private keys, secret values, general user credentials, Policy rules, Grant contents or reusable authorization contexts. Host manifests and health/capacity observations are not copied into the administrative trust projection; Runtime obtains those from authenticated Host sessions.

The projection is scoped to its intended Runtime audience. Runtime must reject a projection whose Platform issuer, audience, Platform instance or Organization scope does not match its registered identity. The Platform issuer trust anchor is provisioned independently through the trusted installation/enrollment process; a projection cannot bootstrap or replace the key used to authenticate itself.

### 4. Snapshot, change ordering and recovery

- Platform provides a complete snapshot and an ordered change stream (or equivalent ordered delivery mechanism) for trust changes. The transport is a Contracts/implementation choice; the ordering semantics are normative.
- Each change has a stable identity and a monotonically increasing sequence within its Platform trust stream. This watermark is independent of the Project journal cursor, Runtime operational-event source sequence and Execution sequence. Runtime persists the highest contiguous trust sequence it has applied.
- Runtime applies a change idempotently. Replaying the same change identity and payload has no additional effect. A duplicate identity with conflicting content is rejected and audited.
- Runtime never applies a change with a sequence lower than its current watermark. If it detects a gap, an invalid signature/authentication result, an unknown issuer or an inconsistent snapshot revision, it must stop advancing the projection and obtain a new complete snapshot.
- A snapshot establishes a new sequence watermark. Runtime must not combine a snapshot with deltas from a different Platform instance, Runtime audience or stream generation.
- Runtime records the projection revision/watermark used for each Host session, Assignment and relevant authorization decision so operational facts can be traced to the trust view under which they were accepted.

### 5. Freshness, revocation and failure behavior

- Every projection has an explicit freshness deadline. Numeric freshness duration, delivery retry intervals and maximum stale-authority window are deployment/security parameters that must be selected before production; they are not inferred here.
- If the trust projection is expired, unverifiable, or has an unresolved sequence gap, Runtime fails closed for new Host sessions and new Assignments. It does not treat cached trust as indefinitely valid.
- Runtime does not renew a Host Lease or deliver new secret material when the Host is known revoked, outside its Project restrictions, or no longer covered by a fresh trust projection.
- When Runtime receives a valid Host revocation, it prevents new Assignments immediately, revokes that Host's active session and Leases according to ADR-0082 fencing semantics, and rejects subsequent Host messages. A late Host result cannot revive a revoked or fenced attempt.
- When Runtime registration is suspended or revoked, Runtime stops accepting new Platform authorization contexts, stops new Assignments and begins a bounded drain of operational sessions. Existing context cannot be used to outlive its own expiry or the applicable offline policy.
- If Platform becomes unavailable, Runtime may continue only within the last fresh trust projection and the separately accepted offline policy. Once freshness expires, Runtime fails closed as above. Local co-location does not waive this rule.
- A trust projection update is not itself authorization to perform a Capability. Platform-issued bounded authorization context remains separately required under ADR-0078.

### 6. Key rotation and identity separation

- Runtime and Host key rotation are separate administrative operations and must not reuse key identities or private key material.
- A projection identifies keys by stable key identifiers and their status. A rotation may include an explicitly bounded overlap of old and new public keys, but the overlap duration and challenge protocol are deferred to the machine-identity contract.
- A revoked key is not accepted merely because it remains present in an older projection. Runtime applies the projection freshness and revocation watermark rules and fails closed when it cannot establish current status.
- Runtime does not forward its Platform credential or Platform-issued authorization context to a Host. Host authentication is independently verified; the Host receives only a Runtime-attenuated Assignment/Lease authority envelope under ADR-0078/0082.
- Trust projection, Authorization Context and Host Assignment authority are distinct contract objects with distinct audiences and purposes. They must not be collapsed into one bearer token.

### 7. Relationship to existing ADRs

- **ADR-0028:** preserved. This ADR defines registration and trust-distribution responsibilities but does not select the Runtime/Host machine-identity credential format, proof-of-possession protocol or enrollment transport. Revocable machine identity remains mandatory; Platform trust-envelope signing follows ADR-0092.
- **ADR-0078:** preserved. Runtime registration is a prerequisite for Platform issuance; a trust projection does not itself authorize an action.
- **ADR-0082:** preserved. Platform owns Host enrollment/trust; Runtime owns Host sessions, scheduling, Assignments, Leases, fencing and result disposition. This ADR defines how the administrative trust view reaches Runtime.
- **ADR-0083:** preserved. Contracts owns the schema and compatibility design for Runtime registration, trust snapshots, trust changes and Host identity references. Platform and Runtime retain semantic approval.
- **ADR-0091:** preserved. Runtime Trust Projection and revocation are explicit, versioned cross-product envelopes.
- **ADR-0092:** preserved. Platform signs trust projections using the accepted JCS/Ed25519 envelope and distributes signing-key trust independently of Runtime/Host machine identity.
- **ADR-0086:** preserved. Runtime trust and Host lifecycle changes are governance facts owned/audited by Platform; operational connection/session facts remain Runtime-owned.

No prior ADR is superseded. This ADR makes the trust-distribution semantics explicit without changing product ownership.

## Consequences

- Platform needs explicit Runtime registration, key lifecycle, Organization scope and an auditable trust-change history.
- Runtime needs a durable trust projection cache, contiguous sequence tracking, snapshot recovery, expiry enforcement and revocation handling.
- Signed trust-projection and revocation envelope schemas exist under Contracts governance. Complete Runtime/Host identity records and the ordered trust-change schema remain to be reconciled into the active contract package. Runtime/Host enrollment endpoints, machine-identity proof, transport and semantic conformance must be defined and tested before integration is production-ready.
- Runtime cannot accept Host sessions or create Assignments based solely on a Host-supplied manifest or an indefinitely cached registration.
- Operations must choose numeric freshness and offline limits, and test delayed, duplicated, reordered and missing trust updates, key rotation, Runtime revocation, Host revocation and Platform outage.
- No new wire schema, Runtime/Host machine-identity credential format, enrollment transport, code, migration or deployment topology is selected by this ADR. Platform trust-envelope cryptography is governed by ADR-0092.

## Alternatives considered

- **Let Runtime own Host enrollment and revocation.** Rejected because it moves organizational trust and Project restrictions out of Platform.
- **Let Hosts connect directly to Platform.** Rejected because it couples governance to operational sessions and conflicts with Runtime ownership in ADR-0082.
- **Let Runtime infer trust from a Host manifest or successful network connection.** Rejected because capabilities and connectivity are not administrative authorization.
- **Call Platform synchronously for every Host message or Lease operation.** Rejected because it turns Platform into an operational proxy and makes Runtime availability depend on per-message round trips.
- **Share Platform's database with Runtime.** Rejected because the trust projection is an explicit versioned contract, not permission for cross-product database access.
- **Use one credential for Runtime and Host.** Rejected because the two identities have different authority, scope and revocation lifecycles.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19, under the product owner's explicit delegation to review, accept or amend proposed ADRs and continue the architecture work. Acceptance covers Platform ownership of Runtime/Host registration and the versioned trust-projection semantics. Credential format, cryptographic details, numeric freshness/offline limits, wire schemas and implementation remain separate reviewed decisions.
