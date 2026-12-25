---
title: Runtime owns Execution Host coordination, Assignments and Leases
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0082. Runtime owns Execution Host coordination, Assignments and Leases

## Context

The accepted architecture defines the existing Worker model and protocol:

- [ADR-0013](0013-outbound-pull-based-workers-with-leases.md) requires outbound Worker connections, pull-based Assignments, renewable Leases, heartbeat and the same semantics for embedded Workers.
- [ADR-0024](0024-remote-worker-registration-identity-and-delivery.md) defines Organization-scoped Worker enrollment, key-based identity, revocation, per-Lease delivery, Project restrictions, secret delivery and local process control.
- [ADR-0029](0029-worker-protocol-over-websocket-and-protobuf.md) defines Protobuf over WebSocket, application acknowledgements, reconnect/resume and separate large-payload transfer.
- [ADR-0077](0077-multi-product-ecosystem-and-authority-boundaries.md) assigns Assignment scheduling, Lease lifecycle, Worker/Execution Host coordination and execution to Runtime, while Platform retains administrative registration and trust.
- [ADR-0078](0078-platform-issued-bounded-authorization-context.md) distinguishes Runtime identity from Host identity and limits Host authority to an attenuated Assignment/Lease context.
- [ADR-0079](0079-runtime-result-handoff-to-platform-evidence-and-project-journal.md) makes Runtime the authority for Host result validation, Lease fencing and accepted attempt disposition.

The legacy ADRs place the Worker connection and Lease protocol at the Platform boundary because Platform also owned the execution coordinator. That placement must change without weakening outbound connectivity, per-Host identity, revocation, Lease fencing, secret isolation or local/remote parity.

## Decision

Runtime owns the operational Execution Host boundary: Host sessions, capability/health observations, Assignment offers and pulls, Lease issuance and renewal, fencing, cancellation, result acceptance and Host coordination. Platform owns the administrative authority to enroll, restrict, trust and revoke Hosts. An Execution Host is an execution role within Runtime, not a separate product.

### 1. Platform authority over Host enrollment and trust

- Platform owns the canonical Host registration associated with an Organization, including its administrative identity, enabled/revoked state, allowed Project restrictions, labels, enrollment policy and registered public-key identity.
- Organization administrators create, restrict, rotate and revoke Host registrations through Platform governance operations. Enrollment remains explicit; there is no ambient or automatic discovery.
- Preserve ADR-0024's per-Host key identity and challenge-proof model. The Host proves possession of its enrolled private key; private key material remains with the Host. Platform remains authoritative for the registered public key and revocation state.
- Runtime consumes authenticated, versioned Host enrollment/trust information from Platform and validates Host identity at connection establishment. Runtime may cache the validated registration as an operational projection, but that cache is not a second enrollment authority.
- Runtime must reject unknown, disabled, revoked, wrong-Organization or Project-restricted Hosts. Revocation freshness and offline behavior must be bounded by the trust-distribution contract; an expired or unverifiable trust view fails closed for new Assignments.
- Platform does not schedule Steps, issue Leases, accept Host results or own Host heartbeat/session state.

### 2. Runtime owns Host connectivity and sessions

- Execution Hosts initiate outbound connections to Runtime. Runtime does not require inbound network access to a Host. This partially amends ADR-0013's Platform connection endpoint; its outbound-connectivity requirement remains.
- Preserve ADR-0029's WebSocket over TLS and Protobuf Worker protocol, including application-level acknowledgements, reconnect/resume and negotiated protocol major. The Runtime endpoint becomes the protocol peer; the Platform is not a message relay.
- Runtime owns connection sessions, last-acknowledged message state, heartbeat processing, observed capacity, health and transient Host availability.
- A Host reports its supported capabilities, Providers and Environment description. Runtime validates and uses these observations for scheduling; they do not grant organizational authority or expand the Host's enrolled Project restrictions.
- Runtime may expose Host inventory and health through Platform-authorized views, but Platform views are projections of Runtime operational facts plus Platform enrollment/trust records.
- The embedded/local Execution Host follows the same Assignment, Lease, fencing and result semantics as a remote Host. An in-process transport may avoid a network socket, but it must not bypass the contract or authorization checks.

### 3. Runtime owns Assignment and Lease lifecycle

- Runtime is the sole authority for creating, offering, assigning, renewing, expiring, cancelling and fencing Assignments and Leases.
- Hosts pull eligible Assignments over their authenticated Runtime session. Runtime selects work using Host capability, health, capacity, Organization/Project restrictions and the bounded authority supplied for that work.
- Every Assignment is bound to one canonical Project, Execution/Step occurrence, Host identity, attempt, Lease identity and bounded authorization envelope. The Host receives only the minimum context needed for that Assignment and Lease.
- Runtime persists Assignment/Lease transitions with the durable Execution state they govern. A Lease renewal, expiry, reassignment or cancellation must be serialized against result acceptance so a stale Host cannot commit an obsolete attempt.
- Runtime owns Lease fencing and decides whether a Host result is accepted for the current attempt. A Host acknowledgement is sent only after Runtime has durably committed the result disposition and required outbox entry under ADR-0079.
- A duplicate delivery for the same Assignment/Lease/result identity is idempotent. A conflicting payload or stale Lease/attempt is rejected and cannot overwrite an accepted result.
- Platform may impose administrative fleet limits or revoke a Host/Runtime trust relationship, but it does not mutate Runtime's Lease tables or independently decide whether a result belongs to the current attempt.

### 4. Authority attenuation, secrets and execution isolation

- Platform remains the authority for Policy, Grants, Project access, Host enrollment and secret authorization. Runtime validates the Platform-issued bounded context and attenuates it to the exact Assignment/Lease under ADR-0078.
- A Host never receives the Runtime's full Platform-issued authorization context, a general user session or a reusable Project-wide credential.
- Secret material is delivered only for the authorized Step/Assignment and intended Host. Preserve ADR-0024's in-memory-only handling and Lease-end cleanup requirements; secret values must not enter Host manifests, logs, Events, Evidence, result reports or diagnostic metadata.
- The Host may execute only the assigned Step within its declared isolation tier and resource boundary. A capability advertisement is descriptive, not permission to perform an arbitrary action.
- Host output and claims are untrusted input until Runtime validates the session, Assignment, Lease, attempt, payload and result contract. Runtime-produced reports are then subject to Platform ingestion validation under ADR-0079.
- Runtime identity, Host identity, human principal and Agent/sponsor attribution remain distinct. A Host is not a human approver and cannot approve consequential actions.

### 5. Relationship to the existing ADRs

This ADR partially amends the ownership and endpoint placement in:

- **ADR-0013:** outbound Host connectivity, pull-based Assignment, renewable Lease, heartbeat and embedded/remote parity are preserved; Runtime replaces Platform as the operational protocol peer and Lease authority.
- **ADR-0024:** Platform remains authoritative for Organization-scoped Host enrollment, public-key registration, Project restrictions and revocation. Runtime owns Host connection sessions and per-Lease delivery/operational state. The existing key-based identity and secret-handling intent remain.
- **ADR-0029:** the WebSocket/Protobuf protocol and reliability semantics are preserved; Runtime becomes the protocol endpoint. The protocol's product ownership and versioned schema governance follow ADR-0083.
- **ADR-0077/0078/0079:** Runtime owns operational Host/Assignment/Lease state, Platform owns trust and authorization authority, and Runtime validates/fences results before the durable Platform handoff.

No existing ADR is wholly superseded by this decision. Their implementation placement changes only to the extent stated above.

## Consequences

- Runtime needs Host session management, authenticated enrollment validation, operational Host state, Assignment scheduling, durable Lease state and fencing tied to Execution transitions.
- Platform needs Host registration, public-key lifecycle, administrative restrictions and revocation publication, without acquiring the operational scheduler or Lease state machine.
- Contracts must define the Host enrollment/trust projection, challenge/session handshake, capability and health messages, Assignment/Lease lifecycle, fencing identifiers, result acknowledgements and compatibility behavior.
- Deployments must provide a bounded trust/revocation freshness policy. Exact TTLs, retry intervals, heartbeat thresholds, concurrency limits and offline windows are not selected here.
- Local and remote Hosts must pass the same semantic conformance suite, including duplicate delivery, stale Lease, disconnect/reconnect, revocation, cancellation and result replay.
- No implementation code, wire schema, database migration, new repository or deployment topology is authorized by this ADR.

## Alternatives considered

- **Keep Platform as the Worker protocol peer and Lease authority.** Rejected because it makes Platform an execution coordinator after ADR-0077 moved that responsibility to Runtime.
- **Move Host enrollment and revocation entirely into Runtime.** Rejected because Host trust and Organization/Project restrictions are administrative authority owned by Platform.
- **Let Hosts connect directly to the Platform and forward results to Runtime.** Rejected because it couples the governance control plane to operational execution and creates a second result path.
- **Let Hosts write Evidence, Artifacts or Project Events directly to Platform.** Rejected because Hosts are not the authority for accepted execution attempts or Project-scoped durable records; ADR-0079 requires Runtime validation and Platform capture.
- **Use a separate Host product/repository immediately.** Rejected because Host is initially an execution role inside Runtime and does not yet have an independent product lifecycle.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19, under the product owner's explicit delegation in the architecture continuation: "revise as proposed ADRs, accept them, or make changes and continue". Acceptance covers the Platform/Runtime Host, Assignment and Lease authority boundary; exact protocol fields, trust freshness parameters and implementation remain for Contracts and implementation design.
