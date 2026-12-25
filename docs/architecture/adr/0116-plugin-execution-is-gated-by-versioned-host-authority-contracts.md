---
title: Plugin execution is gated by versioned host authority contracts
status: accepted
date: 2026-12-21
deciders: Ricardo Lüders
---

# 0116. Plugin execution is gated by versioned host authority contracts

## Decision

- Accepted ADR-0102/0103 ownership and identity boundaries remain normative: Platform owns publisher/package trust, installation, activation, grants and revocation; Runtime owns non-UI plugin workload execution and lifecycle; Experience owns UI plugin hosting.
- Plugin supervisor identity and each plugin-instance workload identity remain distinct. A supervisor credential never aggregates plugin grants. Plugin code never receives Runtime or Environment Host machine credentials.
- Plugins are request producers, not authority issuers, Policy evaluators, direct Project Event writers or owners of product persistence.
- Host functions are mediated by a typed, versioned capability contract. Each request is bound to plugin instance, Organization/Project scope, grant revision, operation, resource, idempotency key and expiry. The host revalidates authority on every consequential call; plugin-side checks are not trusted.
- Plugin Event subscriptions are read-only, scoped, cursor-based and replayable only within the authorized retention window. Lifecycle reports are emitted by the supervisor and cannot assert Platform governance outcomes.
- **Third-party plugin execution is not part of the first implementation milestone.** First-party built-in integrations may use the same host-function interfaces internally, but do not require the full third-party package/publisher ecosystem. Non-UI plugin execution and third-party Experience UI components remain disabled until issuer/verifier, credential rotation/revocation, sandbox/CSP, host-function error/idempotency and subscription/replay contracts pass conformance.
- No plugin runtime is permitted to bypass Podman-first container isolation for workload execution.

## Consequences

The identity and authority architecture is settled. The exact contracts and sandbox conformance are implementation gates, not reasons to keep product ownership undecided. Third-party plugin delivery is a later milestone.

## Approval

Accepted by: Ricardo Lüders on 2026-12-21 under the delegated architecture process.
