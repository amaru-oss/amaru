---
title: Machine identities enroll with one-time proof of possession and separate key lifecycles
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders
---

# 0096. Machine identities enroll with one-time proof of possession and separate key lifecycles

## Context

The accepted architecture separates Platform administrative trust from Runtime operational execution:

- [ADR-0024](0024-remote-worker-registration-identity-and-delivery.md) establishes one-time Host enrollment, locally generated Ed25519 keys, challenge proof and revocation.
- [ADR-0028](0028-identity-local-accounts-oidc-and-opaque-tokens.md) requires machine credentials to be scoped, expiring and revocable; long-lived bearer credentials are not an acceptable substitute.
- [ADR-0082](0082-runtime-owns-execution-host-assignment-and-lease.md) makes Platform authoritative for Host enrollment and public-key identity while Runtime owns Host sessions and Leases.
- [ADR-0092](0092-platform-authorization-contexts-use-ed25519-and-revocable-records.md) defines Platform signing keys and signed trust/authorization envelopes, distinct from machine-identity keys.
- [ADR-0095](0095-platform-owns-runtime-registration-and-versioned-trust-projections.md) requires separate Runtime and Host machine identities, but explicitly leaves enrollment transport, proof of possession and machine-identity credential format open.

The canonical trust projection contracts now carry Runtime/Host records, key identities and revocation tombstones. They do not define how a key becomes bound to a registration, how Runtime proves its identity to Platform, or how a Host proves its identity to Runtime. [WORKER_PROTOCOL §8](../WORKER_PROTOCOL.md#8-open-points-for-the-runtimehost-contract-reconciliation) records this remaining gap.

The existing Host challenge in ADR-0024 was designed when Worker connected to Platform. Under ADR-0082/0095, Host operational sessions terminate at Runtime. Enrollment authority remains Platform-owned, but operational Host authentication must be verifiable by Runtime from a fresh Platform trust projection without making Platform a synchronous session broker.

## Decision

Runtime and Host are separate machine identities with separate Ed25519 key pairs, credentials and revocation lifecycles. The enrollment authority is mode-specific:

- **Platform-managed mode:** Platform remains the sole authority that creates, scopes, activates, suspends, rotates and revokes Runtime and Host registrations, as established by ADR-0095.
- **Standalone mode:** the local operator explicitly authorizes enrollment; the standalone Runtime creates and governs its own local Worker registrations, identities, scope, activation, rotation and revocation. No Platform registration, trust projection or Platform-issued Authorization Context is implied or required. This standalone authority is limited to that Runtime installation and cannot be used to assert identity or authority in a Platform-managed deployment.

Neither Runtime nor Host may enroll itself or inherit the other's identity.

### 1. Registration and one-time enrollment

- An authorized enrollment authority creates a pending registration before enrollment: Platform in managed mode, or the standalone Runtime following explicit local-operator approval. The registration fixes subject kind, stable ID, authority/deployment scope and, where applicable, Organization and Project restrictions.
- The enrollment authority issues a high-entropy, one-time token bound to that exact pending registration, subject kind, authority instance and permitted scope. It stores only a verifier/hash, enforces a finite expiry, supports revocation and consumes the token atomically once.
- Runtime/Host generates its Ed25519 key pair locally. The private key never leaves that machine or its protected key store. A public key is not trusted merely because it is presented with a valid enrollment token.
- Enrollment uses a fresh challenge from the mode's enrollment authority and proof of possession before the public key is activated. Token redemption, challenge consumption, key registration and activation audit are one atomic operation within that authority's persistence boundary. A replayed, expired, revoked, cross-subject or already-consumed token/challenge is rejected.
- Platform issues and verifies enrollment challenges in managed mode; standalone Runtime issues and verifies Worker enrollment challenges in standalone mode. Enrollment challenges are purpose-bound and cannot be reused as operational session challenges.
- Pending registrations are not distributed as active trust records. A Runtime/Host becomes visible as active only after the relevant authority has verified proof of possession and committed the active key identity.

### 2. Challenge proof and authenticated sessions

The proof-of-possession payload is canonicalized using JCS and signed with Ed25519. It is domain-separated from Platform envelope signatures and from every other machine-identity purpose. It binds at least:

- Protocol purpose and version, using a domain-separated purpose appropriate to the mode and direction. Managed-mode purposes include `runtime_enrollment`, `host_enrollment`, `runtime_platform_session` and `host_runtime_session`; standalone Worker enrollment and operational authentication use distinct standalone purpose values and issuer/audience bindings. A standalone proof must never be accepted as Platform-managed enrollment or vice versa. A verifier rejects a proof whose purpose does not match its issuer, subject kind, deployment mode and audience. A generic enrollment/session purpose is not valid.
- Challenge ID and unpredictable server-generated nonce.
- Authority instance ID and subject kind/ID; Platform instance ID is additionally bound in managed mode.
- Key ID, algorithm and the fingerprint of the exact registered public key.
- Intended verifier/audience (Platform for managed Runtime/Host enrollment and Runtime Platform session; the specific standalone Runtime for standalone Worker enrollment and operational session).
- Issued-at and expiry timestamps.

The verifier checks the signature against the public key in the authoritative registration or the latest valid trust projection/local trust store, checks exact purpose/issuer/subject/audience/scope/mode binding, and consumes the challenge once. Managed-mode `runtime_enrollment` and `host_enrollment` are Platform-issued and Platform-verified; `runtime_platform_session` is Platform-issued and Platform-verified for a Runtime subject; managed `host_runtime_session` is Runtime-issued and Runtime-verified for a Host subject. Standalone Worker enrollment and operational-session proofs are issued and verified by the standalone Runtime using distinct purpose values and its local trust store. The purpose is included in the domain-separated signing input, not merely carried as descriptive metadata. Because a fingerprint alone cannot verify a signature, the signed Runtime Trust Projection must make the corresponding public key available to Runtime (or identify an equally authenticated key-resolution contract); the proposed canonical MachineKeyIdentity therefore carries the Ed25519 algorithm and raw public key as well as its SHA-256 fingerprint. Runtime verifies that the fingerprint matches the supplied public-key bytes before use. Challenge state is short-lived and bound to the connection/session that requested it. A challenge from another connection, audience, subject, key or Platform instance is invalid. Reconnect always requires a fresh challenge; an old proof is not a resumable credential.

Challenge issuance follows the verifier boundary, not one global issuer:
- **Enrollment challenge:** Platform issues and verifies it for Runtime or Host registration in managed mode; standalone Runtime issues and verifies Worker enrollment challenges in standalone mode. Its purpose is enrollment/key activation only.
- **Runtime control-session challenge:** Platform issues it and verifies Runtime proof when Runtime establishes or re-establishes its authenticated control relationship.
- **Host operational-session challenge:** Runtime issues a fresh challenge on the Host connection and verifies Host proof using the registered public key and status/scope from its latest fresh, authenticated Platform trust projection. This challenge is bound to that Runtime audience and connection/session; Platform does not synchronously broker the operational handshake. The Host must independently authenticate the Runtime endpoint before sending proof or accepting Assignments/SecretDelivery, using a transport identity cryptographically bound to that exact registered Runtime audience.

A Runtime-issued Host session challenge only authenticates possession of an already activated Host key for that bounded Runtime session. It cannot create, activate, rotate or widen a Platform registration. Conversely, a Platform enrollment challenge cannot be replayed or reinterpreted as a Host operational-session challenge. Each purpose has distinct domain separation and versioned proof semantics.

- **Runtime ↔ Platform:** Runtime proves possession of its registered key to Platform when establishing or re-establishing its authenticated control relationship. The Platform identity is independently pinned during installation/enrollment bootstrap; a Runtime Trust Projection cannot bootstrap or replace the Platform trust anchor used to verify it.
- **Host ↔ Runtime:** Host proves possession of its registered key directly to Runtime during the operational handshake. In managed mode, Runtime verifies key status and Organization/Project restrictions from its latest fresh, authenticated Platform trust projection. In standalone mode, Runtime verifies the locally enrolled Worker identity, status and locally configured scope from its own durable trust store. Before sending proof or accepting Assignments/SecretDelivery, Host also authenticates the Runtime server identity through the selected transport; the peer identity must be bound to the exact Runtime audience using a trust anchor established during the corresponding managed or operator-approved standalone enrollment. The versioned, domain-separated challenge proof binds Runtime audience, Host identity, key ID, deployment/authority instance and session; it does not silently reinterpret v1 ChallengeResponse bytes or change v1 behavior. The concrete server-authentication, certificate/pinning and bootstrap mechanism remains open under Q76.
- Successful proof authenticates only the machine identity and the bounded session audience. It does not grant Project access, Capability authority, Policy permission or Approval. Those remain governed by ADR-0078/0092/0093/0094.
- Subsequent session messages are bound to the mutually authenticated connection/session and protected by the selected transport. A session must be terminated when its identity is revoked, its trust projection expires, or the authenticated key is no longer valid. Exact transport framing and session resumption mechanics remain Contracts work.

### 3. Key lifecycle and rotation

- Each registration may have multiple key identities to support controlled rotation. Key IDs are stable within the subject registration; fingerprints identify the exact public key. Runtime and Host keys are never shared or reused for Platform envelope signing, plugin-host identity, user identity or another machine.
- Routine rotation requires proof of possession of the new key and authorization by the current registered key or an explicit recovery operation by the relevant authority (Platform in managed mode; the local operator/standalone Runtime in standalone mode). Managed mode publishes key status through the versioned trust projection/change stream; standalone mode persists and distributes trust changes within that Runtime's own trust boundary.
- During a configured overlap, both old and new keys may be active for authentication. The overlap must be finite, observable and bounded by deployment policy. At its end, the relevant authority revokes the old key and records/publishes a tombstone (Platform trust stream in managed mode; Runtime-local durable trust state in standalone mode). Numeric overlap duration is an operational/security parameter, not selected here.
- Suspected compromise or lost-key recovery is an explicit authority operation. Platform performs it in managed mode; the local operator authorizes it in standalone mode. The authority may revoke the compromised key immediately without proof from it, then require fresh enrollment or an independently authorized replacement-key ceremony. Recovery must be audited and cannot reactivate the revoked key.
- A revoked key is never accepted because it remains in a stale local cache. Runtime fails closed when it cannot establish current trust within ADR-0095's freshness bound.

### 4. Scope and revocation effects

- In managed mode, Runtime identity is bound to one Platform instance and its explicitly authorized Organization set; Host identity is bound to one Organization and its explicit Project access rule. In standalone mode, Worker identity is bound to one standalone Runtime authority instance and its locally configured scope. Co-location, network reachability, Host manifests and Runtime configuration do not widen these scopes.
- Platform revokes or suspends managed registrations and keys. Runtime consumes those changes through ADR-0095's signed, ordered trust stream. In standalone mode, Runtime applies operator-authorized local revocation and persists it in its own trust store; there is no Platform trust stream.
- Host revocation prevents new sessions/Assignments, terminates the authenticated Host session and invalidates its active Leases under ADR-0082 fencing rules. Late results cannot revive revoked or fenced attempts.
- Runtime suspension/revocation prevents new Platform authorization contexts and dispatches and initiates the bounded operational drain required by ADR-0095.
- In managed mode, trust freshness expiry, sequence gaps, invalid signatures, unknown keys or inability to verify the Platform trust anchor fail closed for new sessions and Assignments. In standalone mode, invalid/missing local trust state, unknown keys or failed operator-authorized revocation/rotation state checks fail closed. No static shared secret, Host credential or human session is a fallback.

### 5. Relationship to existing ADRs

- **ADR-0024:** preserved and refined. Its one-time Host enrollment and locally generated Ed25519 identity remain. Platform is the enrollment authority in managed mode; standalone Runtime is the local enrollment authority after operator approval. Runtime is the operational Host-session verifier in both modes.
- **ADR-0028:** preserved. Machine identities remain distinct, scoped and revocable; no long-lived bearer machine token is introduced.
- **ADR-0082:** refined. Platform enrollment and Runtime operational challenge/session verification are separate phases.
- **ADR-0092:** preserved. Platform envelope-signing keys remain separate from Runtime/Host machine-identity keys; JCS/Ed25519 is reused only with distinct domain separation and purpose.
- **ADR-0095:** refined for managed mode. Platform remains the canonical authority for managed registrations and trust projections. Standalone Runtime-local Worker enrollment/trust is governed by accepted ADR-0109 and does not require or fabricate a Platform trust projection.
- **ADR-0094:** preserved. A successfully authenticated Host session still receives only the scoped v2 Assignment authority; authentication is not authorization.

This ADR does not select an HTTP route, WebSocket message layout, TLS/mTLS profile, hardware key store, numeric token/challenge TTL, rotation overlap or offline grace. Those are implementation/security parameters that must be specified and fault-tested before production.

## Consequences

- Platform needs pending registration and one-time token lifecycle, challenge issuance/consumption, key activation/rotation/recovery and audit operations.
- Runtime needs a Platform-authenticated machine session and Host challenge verification against its durable trust projection.
- Host enrollment is no longer conflated with the Runtime operational handshake; Host does not connect to Platform for every operational session.
- Contracts must define challenge request/response envelopes, the public-key-bearing MachineKeyIdentity projection and conformance cases for replay, expiry, wrong audience, wrong subject, wrong key, cross-Platform use, rotation overlap, revocation and reconnect.
- Production readiness requires tests for Platform outage, stale trust projection, sequence gaps, key compromise, Host revocation with active Lease and Runtime revocation with active sessions.
- No implementation code, endpoint, Protobuf field, schema, migration or deployment topology is changed by this proposal.

## Alternatives considered

- **Let Runtime enroll and revoke Hosts in Platform-managed mode:** rejected because it transfers administrative Organization/Project trust out of Platform. Standalone Runtime-local enrollment is a separate, explicitly accepted mode under ADR-0109 and cannot assert Platform organizational authority.
- **Make Hosts connect directly to Platform for operational sessions:** rejected because it couples Host execution availability to Platform and bypasses Runtime ownership of Host sessions.
- **Use one credential for Runtime and Host:** rejected because the identities have different audiences, scopes and revocation lifecycles.
- **Trust a public key presented with an enrollment token without proof of possession:** rejected because a token alone does not prove control of the corresponding private key.
- **Use long-lived bearer tokens or static shared secrets:** rejected because they are difficult to bind to one machine identity and safely revoke, and conflict with ADR-0028.
- **Reuse Platform envelope-signing keys as machine keys:** rejected because compromise and rotation domains must remain independent.

## Approval

Accepted by: Ricardo Lüders on 2026-12-20 under the product owner's explicit delegation recorded in ADR-0095. Acceptance establishes mode-specific enrollment authority, one-time challenge/proof-of-possession semantics, distinct machine identities, key rotation/revocation and fail-closed trust behavior. Exact wire schemas, transport/peer authentication, numeric TTL/overlap values and conformance remain follow-up work under Q76.
