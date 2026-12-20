---
title: Plugin supervisor and plugin instance identities are distinct
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders
---

# 0103. Plugin supervisor and plugin instance identities are distinct

## Context

ADR-0040 preserves one isolated plugin-host process per Organization and one plugin instance per plugin per Organization. Accepted ADR-0089 moves process supervision to Runtime and requires bounded plugin-host identity, but its phrase "process/instance" leaves an important cardinality ambiguity: a shared supervisor process may host multiple isolated plugin instances, and a single process credential must not become the union of every plugin's granted authority.

This is a security boundary, not merely naming. A compromise of one plugin instance must not let it invoke another plugin's host functions, read its private state, or inherit the supervisor's lifecycle authority. This decision concerns the `logic` target hosted under ADR-0040; it does not define one universal identity for `service`, `worker-adapter` or `local-adapter` targets, whose authority remains bound to their own Runtime process/container or Execution Host/Lease boundary under ADR-0089.

## Decision

The accepted design defines two distinct identity/authority layers:

1. **Per-Organization supervisor identity**
   - Authenticates the Runtime-managed plugin-host process to Runtime lifecycle/control APIs.
   - Is not exposed to plugin code and carries no union of plugin host-function grants.
   - May start, stop, isolate and report lifecycle of plugin instances, but cannot invoke a plugin's privileged host functions on its behalf without that instance's authority.
   - Is not the Runtime product identity, Execution Host identity, human principal or Agent identity.

2. **Per-plugin-instance workload identity**
   - One identity per `logic` plugin instance per Organization, preserving ADR-0040's cardinality; it is not one identity per shared supervisor process. Other component targets use their target-specific Runtime/Host execution authority and do not inherit this identity.
   - Is bound to Organization, installation identity, immutable package/version/digest, enabled component set and permitted host functions. Project scope is included only where the grant is Project-specific; otherwise each consequential request carries its own bounded Project authorization.
   - Is used for every plugin-originated host-function call, Event subscription and command request. The supervisor cannot substitute its own identity or combine identities.
   - Has independent enable/disable, revocation and package-upgrade lifecycle. A new package digest/activation does not inherit the prior instance's credential implicitly.
   - Is distinct from Runtime and Execution Host machine keys. Plugin code receives neither those keys nor a reusable general-purpose bearer credential.

The exact credential issuer/verifier and wire representation remain open under Q79. Two acceptable design families for further evaluation are: Platform issues a plugin-instance credential directly; or Runtime derives a short-lived session credential from a Platform-signed, digest-bound desired-state grant. Either must prove the exact instance binding, preserve revocation/freshness and prevent the supervisor from widening scope. This ADR does not choose between them.

## Consequences

- Runtime must enforce a strict mapping between plugin instance identity, isolated instance memory/state and host-function requests.
- Platform desired-state/authorization must identify the exact plugin installation, package digest, enabled component set, grants and revocation state.
- Contracts must distinguish supervisor lifecycle authentication from plugin-instance workload authority; a generic `pluginHostId` must not ambiguously represent both.
- Tests must prove that one plugin cannot impersonate another, call ungranted functions through the supervisor, access another plugin's KV namespace or continue after its own revocation/upgrade.
- This decision does not change ADR-0040's process/instance cardinality, ADR-0089's Platform/Runtime/Experience ownership split or the plugin sandbox engine.

## Alternatives considered

- **One credential for the per-Organization supervisor and every hosted plugin.** Rejected because compromise of one plugin would expose the union of all Organization plugin capabilities.
- **One machine identity per component process, even when the host process is shared.** Rejected as an implementation fiction unless components actually have separate authenticated processes; identity must follow the real isolation boundary.
- **Give each plugin a Runtime or Execution Host machine key.** Rejected because those identities have different trust domains and broader operational meaning.
- **Let the supervisor call host functions under its own identity.** Rejected because it bypasses per-plugin attribution, least privilege and revocation.

## Acceptance criteria

- The per-Organization supervisor cannot exercise plugin business capabilities solely through its lifecycle identity.
- Every plugin-originated request is attributable to exactly one plugin instance and validated against that instance's Platform-authorized grant.
- Two plugin instances in the same supervisor cannot share credentials or private state.
- Disabling/revoking/upgrading one plugin instance does not widen or silently preserve another instance's authority.
- No Runtime or Execution Host machine key is exposed to plugin code.

## Approval

Accepted by: Ricardo Lüders on 2026-12-20 under the product owner's explicit delegation recorded in ADR-0095. Acceptance establishes the product boundary and security/contract invariants described above; exact schemas, implementation details and conformance evidence remain follow-up work where identified in OPEN_QUESTIONS.
