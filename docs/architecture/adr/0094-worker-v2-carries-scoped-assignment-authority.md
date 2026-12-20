---
title: Worker protocol v2 carries canonical Project scope and attenuated Assignment authority
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders
---

# 0094. Worker protocol v2 carries canonical Project scope and attenuated Assignment authority

## Context

Accepted architecture decisions move Host sessions, Assignment scheduling, Lease lifecycle and result fencing to Runtime while preserving Platform ownership of Project access, Policy, Grants, Host enrollment and revocation:

- [ADR-0077](0077-multi-product-ecosystem-and-authority-boundaries.md) assigns operational execution and Host coordination to Runtime.
- [ADR-0078](0078-platform-issued-bounded-authorization-context.md) requires Runtime to validate Platform-issued bounded context and attenuate it for each Host.
- [ADR-0082](0082-runtime-owns-execution-host-assignment-and-lease.md) requires every Assignment to bind a canonical Project, Execution/Step occurrence, Host, attempt, Lease and bounded authorization envelope.
- [ADR-0083](0083-contracts-owns-cross-product-schemas-and-governance.md) requires major-version namespaces, additive-only evolution within a major, explicit unknown-field behavior and compatibility tests.
- [ADR-0093](0093-platform-work-dispatch-binds-immutable-execution-inputs.md) defines the signed Platform Execution Dispatch and immutable plan/configuration/input snapshots.

The current `amaru.worker.v1` Assignment has no canonical Project identity, Platform dispatch reference, immutable configuration/plan snapshot digests or attenuated Assignment authorization envelope. [WORKER_PROTOCOL §8](../WORKER_PROTOCOL.md#8-open-points-for-the-runtimehost-contract-reconciliation) records these gaps.

Adding optional fields to v1 and assuming old Hosts ignore them is not a safe compatibility strategy. An old receiver may ignore a security-critical field and continue executing, or reject it under strict parsing. Unknown-field and unknown-oneof behavior is not yet normative. ADR-0025/0083 do not permit syntax alone to decide compatibility.

## Decision

Introduce a separately negotiated Worker protocol major, `amaru.worker.v2`, with a scope-complete Assignment. Keep v1 unchanged.

### 1. Version and migration boundary

- The canonical v1 package and wire messages remain unchanged. Do not add Project/authorization fields to `amaru.worker.v1.Assignment`.
- The new major is `amaru.worker.v2`, with its own Envelope and Assignment message. It imports unchanged v1 handshake, Lease, event, result and control message types where their semantics remain valid.
- Host negotiation continues through `Hello.protocol_versions`; Runtime selects the highest mutually supported major under ADR-0025/0083.
- Runtime must not downgrade a Platform-dispatched Execution to v1 when the Host lacks v2. It fails closed or selects another eligible v2 Host.
- v1 remains a legacy compatibility path subject to ADR-0025's previous-major support window. It is not eligible for new Platform-governed Assignments that require the ADR-0078/0082 authority envelope.
- Platform does not negotiate operational Host sessions; Runtime owns that decision.

### 2. Canonical v2 Assignment binding

Every v2 Assignment carries:

- stable Assignment identity and canonical Project ID;
- Platform Execution Dispatch ID;
- Execution, Step and attempt identity;
- Runtime-issued Lease identity, fencing token and expiry;
- immutable Execution Configuration Snapshot digest;
- exactly one plan snapshot digest: Workflow Snapshot or direct Execution Input Snapshot;
- the digest of the exact resolved `inputs_json` bytes;
- Capability, idempotency key, Project revision and Grant references;
- a required AssignmentAuthorization envelope.

The Assignment's Project and Dispatch references are explicit. A Host must not infer Project scope from repository paths, labels, checkout directories, ambient configuration or Grant IDs.

### 3. Attenuated Assignment authorization

`AssignmentAuthorization` contains only:

- repeated Assignment, Project, Dispatch, Execution, Step, attempt, Lease, fencing-token and Capability identity;
- Platform Authorization Context ID and digest;
- Policy revision;
- permitted operation and exact resource scope;
- Runtime-issued expiry and revocation epoch;
- the intended authenticated Host audience.

It is not the full Platform Authorization Context, a user session, a reusable Project credential or a bearer token. It is meaningful only inside its enclosing v2 Assignment, on the authenticated Runtime session, for that Host, Project, Assignment, Lease and attempt.

Runtime verifies the Platform context and performs the attenuation. The Host checks that every repeated Assignment/Project/Dispatch/Execution/Step/attempt/Lease/fencing/Capability field matches the enclosing Assignment, the audience matches its authenticated identity, Project matches its enrolled restrictions, the authorization expiry does not exceed the Lease expiry, and the revocation epoch is acceptable. The Host does not evaluate Platform Policy or expand its authority.

Grant IDs remain references only. Secret values are delivered only through the existing scoped SecretDelivery flow and never appear in Assignment or authorization metadata.

### 4. Local/remote parity and result semantics

The embedded/local Host uses the same v2 Assignment and authorization semantics as a remote Host. In-process transport does not bypass Project scope, snapshot binding, Lease fencing or authorization checks.

The v2 Envelope reuses unchanged v1 message types for AcceptAttempt, Lease renewal/release/revocation, StepEvents, Result/ResultAck, Cancel, SecretDelivery and protocol errors. Their existing attempt identity, fencing, acknowledgement and redaction semantics remain. Runtime remains authoritative for accepted result disposition and the ADR-0079 outbox handoff.

## Consequences

- Contracts maintains v1 and v2 schemas side by side; v1 remains unchanged.
- Runtime must negotiate protocol majors and must not fall back to v1 for a Platform-dispatched Assignment.
- Host SDKs/implementations must validate the required v2 Assignment fields and attenuated authorization envelope before accepting work.
- Shared fixtures and Protobuf compatibility checks cover both majors. Required-field presence and scope checks need semantic conformance in addition to Protobuf parsing.
- A v2 release requires producer/consumer tests for negotiation, missing scope, wrong Host audience, wrong Project, stale revocation epoch, Lease expiry, snapshot mismatch, duplicate Assignment, stale result and local/remote parity.
- No new repository, service, database migration, implementation code or deployment topology is authorized by this ADR.

## Alternatives considered

- **Add optional scope fields to v1 Assignment.** Rejected because an old Host can ignore security-critical fields or reject them, and receiver behavior is not yet normative.
- **Treat the v1 fields as implicitly scoped by the authenticated connection.** Rejected because the Project, dispatch, immutable snapshots and attenuated authorization must be explicit and auditable.
- **Send the full Platform Authorization Context to the Host.** Rejected because Hosts must receive only minimum Assignment/Lease authority.
- **Create a separate Host product or repository.** Rejected because Host remains an execution role within Runtime under ADR-0082.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-20 under the product owner's explicit delegation in the architecture continuation: "revise as proposed ADRs, accept them, or make changes and continue". Acceptance covers the v2 compatibility boundary and required Assignment authority fields; exact transport limits and implementation remain Contracts/Runtime conformance work.
