---
title: Platform authorization contexts use short-lived Ed25519 signatures and revocable records
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0092. Platform authorization contexts use short-lived Ed25519 signatures and revocable records

## Context

[ADR-0028](0028-identity-local-accounts-oidc-and-opaque-tokens.md) rejects long-lived bearer JWTs and requires machine credentials to be scoped, expiring and revocable. It permits short-lived signed Platform tokens only when backed by revocable server-side records.

[ADR-0078](0078-platform-issued-bounded-authorization-context.md) requires Runtime to validate Platform-issued authorization context locally, with explicit issuer/audience/scope/expiry and bounded revocation freshness, but deliberately leaves token format, signing algorithm, key distribution and revocation transport open.

[ADR-0091](0091-cross-product-contracts-use-explicit-versioned-envelopes.md) accepts separate Runtime Trust Projection and Authorization Context envelopes and requires local validation without a per-operation Platform authorization proxy.

## Decision

Platform issues a short-lived, scope-bound signed authorization decision envelope. The envelope uses a canonical JSON payload with a detached Ed25519 signature and is backed by a revocable Platform-side issuance record. It is not a general-purpose API token, user session or long-lived JWT.

### 1. Signed envelope format

- The signed payload is canonicalized using JSON Canonicalization Scheme (JCS), RFC 8785.
- Platform signs the canonical payload bytes using Ed25519. The signature is detached from the payload and encoded using base64url without padding.
- The envelope metadata identifies the fixed algorithm (Ed25519), Platform signing key ID and canonicalization version. The signing input is domain-separated and binds the envelope type, schema/version identity, canonicalization version, key ID and canonicalized payload bytes. The signature is detached from the transmitted payload but authenticates both payload and metadata; unknown algorithms or canonicalization versions fail closed.
- The payload includes the context identity, issuer, intended Runtime audience, Organization/Instance, principal/sponsor, explicit Project/Work/Workflow/operation scope, permitted Capabilities/resources, Policy revision, Grant/Approval references, issue/not-before/expiry times and revocation epoch as required by ADR-0078/0091.
- Runtime verifies the signature against a trusted Platform public key, then validates issuer, audience, scope, validity, Policy/Grant/Approval references and known revocation state. Signature validity alone is never sufficient authorization.
- The same signing envelope is used for Platform Runtime Trust Projections and other Platform-issued trust/authorization snapshots where a signed payload is required. Product-specific semantic validation remains separate.

### 2. Platform signing keys and rotation

- Each Platform deployment has a signing-key set with unique key IDs. Private signing keys remain in the Platform's protected key store/KMS/HSM boundary and are never delivered to Runtime or Host. These signing keys are distinct from Runtime and Execution Host machine-identity keys; key material is not reused across identity purposes.
- Platform publishes a versioned public trust-key set containing key ID, algorithm, public key, key status and validity interval. Initial trust is established during explicit Runtime enrollment/installation bootstrap using an operator-provisioned Platform key fingerprint or an authenticated channel whose Platform identity is already pinned. Runtime pins the trust set and refreshes it through an authenticated Platform trust endpoint or an equivalent versioned trust-distribution contract. Trust-set updates are authenticated by an already trusted key; an untrusted response cannot replace the trust anchor.
- Runtime accepts only known keys that were active for the signed payload's issue time and audience. Unknown or revoked key IDs fail closed. A retired key may verify only contexts issued during its active interval that remain within their own validity; retirement prevents new signatures but does not silently invalidate an otherwise valid in-flight context. Emergency compromise revocation invalidates all contexts signed by that key.
- Key rotation allows a bounded overlap during which old and new public keys are both available for verification. New contexts use the new signing key after activation. The trust-set update is signed by the currently trusted key and names the next key's activation/retirement interval. Emergency compromise revokes the key and invalidates contexts signed by it according to the revocation policy; recovery from loss of the current trust anchor requires explicit operator re-enrollment.
- Signing-key rotation and Runtime trust-key refresh are auditable Platform governance operations. A Runtime cannot add or replace a Platform trust key on its own.

### 3. Revocable issuance records

- Platform persists a record for each issued Authorization Context: context ID, payload digest, signing key ID, audience, Organization/Project/Work scope, Policy revision, issue/expiry time and current revoked/active state.
- Revocation is represented by a monotonic revocation epoch at the relevant Organization/Instance scope plus explicit revocation facts for contexts, Grants or Approval decisions where needed.
- Runtime maintains the latest verified revocation epoch and relevant revocation facts for its scope. It rejects a context known to be revoked, issued under an obsolete Policy/Grant version or bound to an older epoch.
- A signed context is not revocable merely by changing the signed payload; Platform revokes the server-side issuance record and publishes the corresponding revocation fact.
- Revocation transport and refresh cadence are versioned Contracts. This ADR does not select NATS, polling, WebSocket or another transport.

### 4. Bounded offline validation

- Runtime validates signatures and scope locally; it does not call Platform for every internal state transition or low-risk operation.
- Context expiry and revocation freshness are both bounded. Runtime must enforce a finite maximum context lifetime and a finite maximum age for its cached revocation state.
- If Runtime cannot refresh trust/revocation state before the configured freshness bound expires, it refuses new dispatches and consequential operations that require fresh authority. It may continue only already-authorized operations explicitly permitted by the offline Policy and still within context validity.
- A per-occurrence Approval cannot be inferred from a signed Authorization Context. The Approval reference must still match the exact occurrence and Evidence digest; Policy may require an online check before the consequential action.
- Numeric context TTL, clock-skew tolerance, revocation refresh interval and offline grace are deployment/security parameters that must be selected, documented and fault-tested before production. This ADR requires finite bounds but does not invent numeric values.

### 5. Attenuation and identity separation

- Runtime may derive an attenuated Assignment/Lease context for one Host attempt or a plugin-component context for one plugin instance. It may not widen the Platform-signed scope, extend validity or add Capabilities/resources.
- The Host/plugin-host receives only the attenuated context or a session-bound reference. It never receives the full Platform-signed Authorization Context or Platform signing public/private key material beyond the public trust information required for verification.
- Runtime identity, Execution Host identity, plugin-host identity, human principal, Agent and sponsor remain distinct. A valid signature does not allow one identity to impersonate another.
- Secret values are never included in the signed context. Secret references remain separately scoped and are resolved/delivered under ADR-0062/0082/0089.

### 6. Relationship to prior ADRs

- **ADR-0028:** preserved. Human sessions and machine identities remain revocable; long-lived bearer JWTs remain rejected. This ADR specifies the permitted short-lived signed Platform decision envelope, backed by a revocable server-side issuance record.
- **ADR-0078:** refined. Local signature validation uses JCS-canonicalized payloads and Ed25519; key distribution, revocation epochs and finite freshness/expiry bounds are required. Numeric limits and transport remain deferred.
- **ADR-0091:** refined. Runtime Trust Projection and Authorization Context use the same cryptographic envelope mechanism while retaining distinct semantic validation and authority.
- **ADR-0083:** preserved. Contracts defines the canonical payload/signature metadata, trust-key set and revocation schemas and their compatibility behavior.

No prior ADR is wholly superseded.

## Consequences

- Platform requires protected signing-key storage, public key publication, issuance records, revocation state and audit for key lifecycle.
- Runtime requires local JCS/Ed25519 verification, trusted key-set refresh, revocation-epoch tracking, bounded offline behavior and fail-closed handling.
- Contracts must define the signed envelope, trust-key set, revocation facts, key rotation overlap, signature errors and conformance fixtures.
- Security tests must cover tampering, wrong audience, wrong Organization/Project, expired context, revoked context, stale revocation epoch, unknown/retired key, key rotation overlap, Runtime offline beyond freshness bound, replay and scope attenuation.
- No implementation code, key material, schema, endpoint, KMS configuration, numeric TTL or revocation transport is changed by this ADR.

## Alternatives considered

- **Long-lived stateless JWT.** Rejected by ADR-0028 because revocation and Policy changes cannot be enforced within a bounded time.
- **Opaque bearer token requiring Platform lookup for every operation.** Rejected as the default because it creates a synchronous authorization dependency for Runtime's internal operations, contrary to ADR-0078.
- **HMAC shared secret between Platform and Runtime.** Rejected because every Runtime verifier would possess material capable of minting Platform contexts.
- **Unsigned context plus trusted transport alone.** Rejected because the context must remain verifiable when queued, replayed or validated locally outside a single live connection.
- **Let Runtime sign Platform authorization.** Rejected because Runtime is an enforcement point, not the organizational authorization authority.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19 under the explicit instruction to continue reviewing, accepting or amending architecture decisions. Acceptance covers JCS canonicalization, detached Ed25519 signatures, Platform-side revocable issuance records and bounded local verification. Exact schema, key-store integration, numeric TTLs and revocation transport remain Contracts/security implementation work.
