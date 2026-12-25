---
title: Runtime enforces bounded authorization context issued by Platform
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0078. Runtime enforces bounded authorization context issued by Platform

## Context

The accepted security model assigns authorization authority to the Platform and requires consequential actions to have a human Grant or per-occurrence Approval ([ADR-0006](0006-human-authorization-for-consequential-actions.md)). ADR-0037 defines one Policy evaluation over principal, Capability, resource scope and context. ADR-0028 distinguishes human identity from machine identity, requires revocable credentials and rejects long-lived bearer JWTs. ADR-0024 establishes enrolled Worker identity and per-Lease delivery.

The ecosystem architecture separates Platform governance from Runtime execution. Runtime therefore needs to enforce Platform decisions at execution and capability-use boundaries without becoming an independent source of organizational authority or requiring a synchronous Platform round trip for every internal operation.

The [proposed ecosystem trust model](../ecosystem/ECOSYSTEM_TARGET_ARCHITECTURE.md#5-platform-managed-trust-model-and-standalone-local-authority) identifies the required boundary but leaves the authorization envelope, revocation and outage semantics to an explicit decision.

## Decision

Platform remains the sole authority for organizational Policy, Grants, human Approval authority and issuance of authorization context. Runtime is responsible for validating and enforcing that context at operational boundaries.

The following rules apply:

1. **Platform-issued context.** Platform issues a bounded authorization context only to a registered and trusted Runtime identity. The context represents an authorization decision or a bounded set of decisions; it is not a general-purpose user session or an unrestricted service credential.
2. **Explicit binding.** Each context is bound to its issuer, intended Runtime audience, Organization/Instance, principal, Project or resource scope, permitted action/Capability scope, relevant Policy/Grant version or decision reference, issue and expiry times, and a unique identifier. Approval-dependent authority also references the specific Approval decision and the Evidence/occurrence to which it applies.
3. **Principal attribution.** Human, Agent, service and Runtime identities remain distinct. An Agent's request is not authority; Agent actions retain their sponsor/initiator attribution. Brain output cannot create or widen authorization.
4. **No ambient authority.** Runtime uses only explicit context associated with the command, execution or Assignment. Context from one Organization, Project, Runtime audience or action scope cannot be reused in another.
5. **Local enforcement.** Runtime validates issuer, audience, signature or trusted reference, expiry, scope, Runtime binding and known revocation/version state locally. It enforces the context at command acceptance, Assignment creation and capability-use boundaries. It does not re-evaluate organizational Policy as an independent authority.
6. **No privilege expansion.** Runtime may narrow Platform-issued authority for a particular Assignment, but cannot broaden the principal, resource, action, Capability, duration or Organization scope. The Execution Host receives only an Assignment- and Lease-scoped authorization envelope, not the full Platform-issued context.
7. **Approval remains human authority.** A context cannot substitute for an Approval required by Policy. Where authority depends on a per-occurrence Approval, the reference must bind to the approved Evidence and occurrence, and Runtime must revalidate that binding before the consequential action. A changed Evidence digest requires a new decision, consistent with ADR-0036.
8. **Revocation is explicit and bounded.** Platform publishes authorization revocations and relevant Policy/Grant version changes. Runtime tracks the latest known revocation/version state and rejects contexts known to be stale or revoked. Offline validation cannot provide instantaneous knowledge of a revocation; the maximum stale-authority window must therefore be bounded by context expiry and a separately defined offline policy.
9. **Platform unavailability fails closed where fresh authority is required.** Runtime does not mint or infer new authority when Platform is unavailable. It may continue only operations covered by still-valid context and the approved offline policy. A pending or required per-occurrence Approval cannot be bypassed and must fail closed if its authoritative decision cannot be obtained. A standing Grant may be honored only within its bounded context lifetime and the approved offline policy, unless the action's risk classification requires online reauthorization. This preserves ADR-0006's distinction between standing Policy grants and per-occurrence Approval.
10. **No per-operation authorization proxy.** Runtime does not call Platform synchronously for every internal state transition or low-risk operation. It validates bounded context locally and performs online checks only where the policy and risk classification require them.

Runtime identity is distinct from Worker/Execution Host identity. Platform enrollment and credentials for a Runtime must not reuse a Worker's enrollment credential or imply that the Runtime may act as a Host. Execution Hosts authenticate independently under their own enrollment and connection protocol; they receive only the attenuated Assignment/Lease-scoped context described above.

The authorization context must not contain secret values. Secret material is resolved and delivered through the separately governed secret-delivery flow, scoped to the intended Assignment and Host.

This decision does not select a wire representation, token format, signing algorithm, key-distribution mechanism, revocation transport or numeric expiry. Those choices require a Contracts and security design that conforms to these authority and failure semantics. In particular, it does not authorize long-lived stateless bearer JWTs or weaken ADR-0028's revocation requirements.

## Consequences

- Platform needs an auditable issuance and revocation model for Runtime-bound authorization contexts.
- Runtime needs local verification, bounded context storage, revocation/version tracking, fail-closed behavior for consequential actions and audit correlation to Platform decisions.
- Contracts must define the authorization context, revocation signal, decision references, Assignment attenuation and compatibility rules.
- Runtime and Execution Host identities must be independently authenticated. A Platform-issued Runtime context must not be forwarded unchanged to a Host.
- Deployments must define an explicit maximum context lifetime and maximum stale-authority window. These values cannot be inferred from this ADR and must be selected before production use.
- The risk taxonomy for actions requiring fresh online confirmation must be reconciled with ADR-0006 and Policy defaults in ADR-0037/0048. Consequential actions are not automatically equivalent to per-occurrence Approval: ADR-0006 also permits standing human Grants.
- Failure tests must cover Platform outage, Runtime restart, key rotation, expired context, revocation delivery delay, replay, audience mismatch, scope escalation, stale Policy versions and Host compromise.
- Local co-location may reduce transport complexity but must not bypass the same validation and authority rules.

## Alternatives considered

- **Synchronous Platform authorization for every operation.** Rejected as the default because it couples Runtime availability and latency to Platform for every internal transition. It may still be required for explicitly classified high-risk actions.
- **Long-lived stateless bearer tokens.** Rejected because revocation and Policy changes cannot be enforced within a bounded time, conflicting with ADR-0028 and least-privilege requirements.
- **Runtime maintains an independent copy of organizational Policy and Grants.** Rejected because it creates competing authority and drift between Platform and Runtime.
- **Trust Agent or Brain output as authorization.** Rejected because requests and recommendations are not human authority or Policy decisions.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19, under the product owner's explicit delegation in the architecture continuation: "revise as proposed ADRs, accept them, or make changes and continue". Acceptance covers the authority boundaries and semantics in this ADR; implementation, public schemas and deployment changes remain subject to subsequent reviewed work.
