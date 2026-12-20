---
title: Platform selects a stable Runtime audience before issuing Execution Dispatch
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders
deciders: Ricardo Lüders
---

# 0101. Platform selects a stable Runtime audience before issuing Execution Dispatch

## Context

ADR-0093 requires every signed Execution Dispatch to bind one exact Runtime audience. ADR-0095 makes Runtime registration and Organization scope Platform-owned. Runtime owns Host selection, Assignment and Lease scheduling; it must not choose or rewrite the Platform audience after dispatch issuance.

Q77 leaves open how Platform selects a Runtime when an Organization has multiple registrations, how Projects are placed, and what happens when a target is unavailable. Dynamic capacity-aware routing would introduce a scheduler and mutable placement semantics into Platform before there is evidence that they are needed.

## Decision

Propose explicit, static Runtime placement as the initial routing policy.

- Platform owns the authoritative placement mapping. The initial resolution order is an explicit Project-to-Runtime binding, otherwise the Organization's configured default Runtime. No placement is inferred from a caller-supplied Runtime ID, Host address, Provider preference, repository, or network topology.
- The selected Runtime must have an active Platform registration and be authorized for the Organization and canonical Project under its current trust record. Platform resolves eligibility immediately before dispatch issuance and signs the exact selected Runtime audience into the immutable Execution Dispatch.
- Platform does not perform capacity-aware Runtime scheduling in the initial model. Runtime remains responsible for selecting a suitable Execution Host and managing its Assignments/Leases.
- If no eligible Runtime is configured, Platform does not mint a dispatch. It returns a stable routing failure and leaves the request not-dispatched; it must not silently choose an arbitrary Runtime. If the selected Runtime is temporarily unreachable after audience selection, Platform must not reroute: it either retains the same dispatch as pending delivery or returns a retryable delivery failure. The durable delivery/queue behavior is part of Q76's transport decision.
- Once issued, a dispatch is bound to its Runtime audience. Delivery retries target that same Runtime and reuse the same dispatch identity. A different Runtime cannot consume or reinterpret it.
- If the target must change before consumption, Platform revokes the unconsumed dispatch and issues a new dispatch with a new identity and the new Runtime audience, preserving the immutable input/configuration snapshots where still valid and rechecking authorization/eligibility.
- If the original dispatch has already been consumed, Platform must not replay the same Execution authority to another Runtime. Recovery or reassignment requires a separately authorized new Execution/dispatch and explicit lineage; it is not transparent rerouting.
- Runtime registration, suspension, revocation and Project allowlist changes remain Platform governance decisions. Runtime health/capacity observations may inform an operator but do not grant Platform permission to bypass registration or placement policy.

## Consequences

- Platform needs a small, auditable placement mapping and a deterministic resolver before dispatch signing.
- The first implementation can support one default Runtime per Organization and add explicit Project overrides only when a real deployment requires them.
- Multi-Runtime load balancing, failover automation and capacity-aware placement remain deferred; they must not be smuggled into Runtime Host scheduling.
- Dispatch replacement must preserve the one-time-consumption and revocation semantics of ADR-0093 and must be visible in lineage/audit.
- This proposal does not select Platform↔Runtime transport or peer authentication; Q76 remains separate.

## Alternatives considered

- **Let Runtime choose its own audience after receiving an unsigned request.** Rejected because Runtime cannot mint or widen Platform authority and the dispatch audience must be signed by Platform.
- **Use dynamic capacity-aware Runtime routing in Platform from day one.** Rejected because it adds a scheduler, mutable routing decisions and availability coupling without a current requirement.
- **Let a caller choose any registered Runtime ID.** Rejected because registration alone does not authorize Project placement and would make caller input an authority source.
- **Silently reroute an existing dispatch after issuance.** Rejected because it breaks audience binding, one-time consumption and audit lineage.
- **Use a single global Runtime forever.** Rejected as a permanent constraint; explicit Organization/Project placement supports multiple deployments without requiring dynamic routing now.

## Acceptance criteria

- Runtime audience is selected by Platform from authoritative placement and trust state before signing.
- An ineligible or unconfigured Runtime cannot receive a valid dispatch.
- Retries preserve the same audience and dispatch identity.
- Pre-consumption reassignment revokes the old dispatch and creates a new one; post-consumption reassignment creates a new Execution with explicit lineage.
- Runtime Host scheduling remains independent of Platform Runtime placement.

## Approval

Accepted by: Ricardo Lüders on 2026-12-20 under the product owner's explicit delegation recorded in ADR-0095. Acceptance establishes the stated architecture boundary and invariants; the implementation, conformance and separately identified open contract details remain required work.
