---
title: Standalone Runtime issues bounded Assignment authority to remote Workers
status: accepted
date: 2026-12-21
deciders: Ricardo Lüders
---

# 0110. Standalone Runtime issues bounded Assignment authority to remote Workers

## Context

Accepted ADR-0109 requires standalone Runtime to support optional remote Environment Workers without Platform. The local operator is the trust authority; Runtime owns Worker enrollment, authorization, revocation, connectivity, Assignment/Lease dispatch and recovery.

Accepted ADR-0096 defines mode-specific machine identity and proof-of-possession semantics. Accepted ADR-0094 defines the current Worker v2 AssignmentAuthorization, but that authority is explicitly bound to Platform Execution Dispatch and Platform Authorization Context. The current v2 schema therefore describes Platform-managed remote execution; it cannot be reused unchanged for standalone remote Workers without fabricating Platform authority.

Standalone Runtime already has its own local authentication/configuration and single-installation project/workspace context. It must not emulate Organization-wide Platform Policy, invent Platform IDs, or require a Platform-issued Execution Dispatch merely to authorize a local operator's work on an enrolled remote Worker.

This ADR proposes the missing standalone Assignment authority boundary. It does not select the Platform↔Runtime transport or the final Runtime↔Worker TLS/pinning/bootstrap mechanism; those remain under Q76.

## Decision

Propose a mode-specific authority model that preserves one Runtime-owned Assignment/Lease lifecycle while keeping Platform-managed and standalone authority distinct.

### 1. Authority source is explicit and mode-bound

- **Platform-managed mode:** retain ADR-0094. Platform issues the Execution Dispatch and Authorization Context; Runtime validates them and attenuates the authority to one Worker Assignment.
- **Standalone mode:** Runtime is the sole operational authority for the Assignment. It derives the bounded grant from the authenticated local operator/request, Runtime-local authorization/configuration and the immutable execution inputs it accepted. The grant is issued by that Runtime installation and is not a Platform Authorization Context.
- Every Assignment identifies exactly one authority mode and issuer. A managed Assignment cannot be interpreted as standalone, and a standalone Assignment cannot be accepted as Platform-managed or by another Runtime installation.
- No standalone envelope may invent a Platform Dispatch ID, Platform Authorization Context ID, Organization registration or Platform trust-projection revision.

### 2. Standalone authority is bounded to one Worker attempt

A standalone Assignment authority must bind, at minimum:

- the issuing Runtime installation and exact authenticated Worker audience;
- canonical local Project/workspace scope as known to that Runtime, without implying a Platform Project identity;
- Assignment, Execution, Step, attempt and Lease identities;
- the current fencing token and finite Lease/authority expiry;
- exact Capability and permitted operation/resource scope;
- immutable input/configuration snapshot digests and the idempotency key;
- the local authorization/configuration revision and the initiating local authority reference needed for audit attribution;
- the Runtime-local revocation epoch or equivalent freshness state.

The exact field names and serialization are Contracts work. The schema must make the authority mode unambiguous and must reject missing, mixed or cross-mode authority.

### 3. Runtime remains the sole issuer and enforcer

- Only Runtime may create, attenuate, renew or revoke a standalone Assignment authority.
- The Worker proves its own enrolled machine identity and verifies that the Assignment audience matches that identity and the authenticated Runtime peer.
- The Worker validates all repeated Assignment, Project/workspace, Execution, Step, attempt, Lease, fencing, Capability, resource and expiry bindings before accepting work.
- The Worker cannot widen scope, select a different Project/workspace, change the Capability/resource set, mint authority, or convert local authority into Platform authority.
- A standalone Assignment authority is valid only for its issuing Runtime installation, enrolled Worker, exact attempt and Lease. It is never portable to another Runtime or reusable as a Platform credential.

### 4. Preserve the common execution lifecycle

- Local and remote execution use the same Runtime-owned Assignment, Lease, fencing, idempotency, cancellation, result-disposition and recovery semantics.
- Runtime persists Assignment/Lease state and revocation/fencing state durably before dispatching work.
- A revoked Worker, expired Lease, stale fencing token or invalid authority fails closed. Late results cannot revive a revoked or fenced attempt.
- Standalone Runtime continues to operate without Platform, an external broker or a remote Worker; remote Workers remain optional capability extensions.
- Workload containers still execute through the Podman-first provider strategy under ADR-0109 and never receive the host container-runtime socket/API.

### 5. Protocol and migration boundary

- Keep the existing Platform-managed v2 AssignmentAuthorization semantics unchanged.
- Add a separately discriminated standalone Runtime-local authority variant to the negotiated Worker contract before standalone remote Worker implementation. Do not make Platform fields optional and then infer the mode from their absence.
- Do not silently downgrade a standalone remote Assignment to Worker v1; the peer must negotiate a contract major/version that can validate the complete standalone authority.
- The exact Protobuf oneof/message shape, signing/protection mechanism, server identity bootstrap, credential TTL/rotation and reconnect behavior remain Q76 contract/security decisions.
- Shared fixtures must include valid and invalid examples for both authority modes, including cross-mode replay, wrong Runtime/Worker audience, wrong local Project/workspace, stale fencing, expiry, revoked key and mismatched snapshot digest.

## Consequences

- Contracts must define a mode-discriminated Assignment authority and conformance fixtures for managed and standalone remote execution.
- Runtime needs a durable local authorization/authority issuer backed by operator-approved Worker enrollment and local trust state.
- Worker implementations must validate the issuer/mode/audience binding before accepting an Assignment.
- Platform-managed Assignment authority and its trust projection remain unchanged.
- Q76 remains open for transport, peer authentication, wire serialization and credential lifecycle; this ADR does not claim the standalone remote Worker protocol is implemented.

## Alternatives considered

- **Require Platform for every remote Worker:** rejected because it contradicts accepted ADR-0109 and makes Platform mandatory for standalone execution.
- **Reuse Platform Dispatch/Authorization Context in standalone mode:** rejected because it fabricates Platform authority and requires a Platform identity/trust relationship that standalone mode explicitly does not have.
- **Use an unsigned Assignment because Runtime and Worker are on a private network:** rejected because network location is not identity or authorization and does not prevent replay, cross-Runtime use or stale Lease acceptance.
- **Let the Worker decide local permissions from its own configuration:** rejected because it moves Assignment authority and scheduling out of Runtime and allows the Worker to widen its own scope.
- **Run a full independent Runtime on every remote machine:** rejected as the default distributed-execution model; one Runtime coordinates optional bounded Workers under ADR-0109.

## Acceptance criteria

- Managed and standalone Assignments have explicit, mutually exclusive authority modes.
- Standalone authority is issued only by the enrolled Runtime installation and is bound to one authenticated Worker, local Project/workspace, Execution/Step/attempt, Lease/fencing token, Capability/resources, snapshots and expiry.
- A standalone authority cannot be accepted by Platform or another Runtime; a managed authority cannot be reinterpreted as standalone.
- Runtime restart/recovery preserves authority, Lease and fencing state without unsafe replay.
- Revocation, expiry, wrong audience, stale fencing, cross-mode replay and snapshot mismatch fail closed.
- The same lifecycle and container semantics apply to local and remote execution.

## Approval

Accepted by: Ricardo Lüders on 2026-12-21 under the delegated architecture process. The authority boundary is settled; exact Protobuf fields, transport, peer authentication and credential lifecycle remain governed by ADR-0113 and contract implementation.
