---
title: Platform governs plugin packages; Runtime executes non-UI components
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0089. Platform governs plugin packages; Runtime executes non-UI components

## Context

The existing plugin architecture separates package governance from several execution targets:

- [ADR-0012](0012-plugin-package-with-targeted-components.md) defines one signed package with targeted components such as UI, logic, service, Worker adapter and local adapter.
- [ADR-0021](0021-plugin-packaging-signing-permissions-and-compatibility.md) assigns publisher trust, signature verification, manifest validation, permissions and compatibility to Platform governance.
- [ADR-0035](0035-agents-run-beside-environment-hosted-tools.md) places Agent execution beside Environment-hosted tools.
- [ADR-0040](0040-plugin-logic-runs-in-a-separate-plugin-host-process-built-with-javy.md) places logic components in an isolated plugin-host process, originally started and supervised by Platform.
- [ADR-0041](0041-isolation-tiers-for-plugins-providers-and-steps.md) defines isolation tiers for logic, adapters, Providers and container-class Steps.
- [ADR-0062](0062-project-bound-public-operations-and-secret-resolution.md) requires explicit Project scope and governed secret resolution.
- [ADR-0077](0077-multi-product-ecosystem-and-authority-boundaries.md) assigns Provider/plugin execution lifecycle to Runtime while Platform retains governance and trust.
- [ADR-0082](0082-runtime-owns-execution-host-assignment-and-lease.md) assigns operational Host coordination to Runtime.
- [ADR-0088](0088-nats-remains-platform-infrastructure-runtime-owns-host-delivery.md) keeps Platform NATS internal; it is not an implicit cross-product plugin-event transport.

The legacy design places the plugin-host process beside Platform because Platform also owned execution coordination. That process placement conflicts with the accepted Platform/Runtime boundary. Plugin trust and authorization must remain Platform-owned, while execution of non-UI plugin code must follow Runtime's execution and isolation boundary.

## Decision

Platform owns plugin package governance and authorization. Runtime owns the lifecycle and execution of all non-UI plugin components. Experience owns UI component hosting. Brain may advise or consume plugin-produced information but does not execute untrusted plugin code or grant permissions.

### 1. Platform owns package governance and desired state

Platform remains authoritative for:

- Plugin catalog/registry references, package identity, publisher identity and signature/trust verification.
- Manifest validation, declared component targets, API/protocol compatibility and package version policy.
- Organization installation, upgrade, enable/disable and removal decisions.
- Per-Organization and per-Project component enablement, Grants, Capability permissions, Policy evaluation and Approval requirements.
- Secret references and authorization to resolve/deliver secret material.
- Audit records for publisher trust, package installation/upgrade, permission changes, enablement and revocation.

Platform produces an authenticated, versioned desired-state/authorization snapshot for Runtime. It binds at least Organization, Project where applicable, plugin package identity/version/digest, component identity/target, granted host functions/Capabilities, secret references, policy revision, audience and validity/revocation context.

Platform does not load third-party plugin code into its own process, run the plugin-host process, start Provider/adapter processes or own plugin execution health/restart state.

### 2. Runtime owns non-UI plugin execution

Runtime validates the Platform-issued package/trust/authorization snapshot and owns activation, process supervision, sandbox enforcement, resource limits, crash recovery, health, plugin-scoped key-value state and deactivation for non-UI components.

Target ownership is:

| Component target | Execution owner | Isolation/lifecycle |
|---|---|---|
| logic | Runtime | Separate amaru plugin-host process packaged with and supervised by Runtime, one per Organization with enabled logic components, preserving ADR-0040's process isolation and component-level identity. Runtime supplies only enabled components and bounded host functions. |
| service | Runtime | Separate service process/container under the isolation tier defined by ADR-0041; container-class execution is scoped to the authorized Lease/operation. |
| worker-adapter | Runtime Execution Host | Runs beside the assigned Host/Step under the Worker/Host isolation tier; no direct Platform database or governance access. |
| local-adapter | Runtime's embedded/local Execution Host | Runs under the same Assignment/Lease and bounded authorization semantics as remote Host execution. |
| ui | Experience | Runs in the client-side UI sandbox/iframe; Platform authorizes its API capabilities. Runtime does not host UI code. |

Provider binaries and Provider protocol invocations remain Runtime-owned under ADR-0083/0088. An adapter may request a Provider operation only through the versioned Runtime protocol and its authorized Capability.

### 3. Plugin Host identity and authority

- The per-Organization plugin-host process is a Runtime-managed supervisor/execution boundary, not the Runtime product identity, an Execution Host identity, a human principal or an Agent identity. Its internal process/session identity authenticates the supervisor to Runtime control and lifecycle APIs only; it is not exposed to plugin code and does not itself grant the union of all hosted plugins' capabilities.
- Each isolated plugin instance (one plugin installation/component instance per Organization, as preserved by ADR-0040) receives a separate, least-privilege workload identity/authority binding to Organization, installation, package/version/digest, component identity, enabled host functions and Project scope where applicable. Multiple plugin instances sharing the per-Organization supervisor must never share this plugin workload identity or credential.
- The plugin-instance identity is distinct from Runtime and Execution Host machine identities. Whether Platform issues the instance credential directly or Runtime derives a short-lived session credential from a Platform-signed desired-state grant, including key/token lifecycle and proof format, remains open under Q79; either design must preserve the per-instance isolation and prevent the supervisor from widening authority.
- Runtime validates the Platform-issued trust/authorization snapshot before process start and before consequential host-function calls. The supervisor may route a request only under the calling plugin instance's identity and grant; it cannot substitute its own process identity for plugin authority. Expired, revoked, mismatched or insufficient authority fails closed.
- Plugin key-value state is Runtime-owned, namespaced by Organization, plugin package/version and component. A plugin cannot read another plugin's state or treat its private state as authoritative Work, Project, Policy, Approval or Evidence. State migration across package versions is explicit and versioned; retention/backup details remain Contracts/operations work.
- A plugin component receives no general Project session, broad Platform bearer token, database credential, private signing key or unrestricted environment. Secret values are delivered only for the authorized operation and are redacted from output/events.
- Plugin code cannot create Grants, approve actions, change publisher trust, alter its own permissions, mutate Work state directly or write Project journal Events. It submits versioned command requests through authorized host functions; Platform validates and commits authoritative state/events.
- Runtime may suspend/deactivate an instance on revocation, policy change, resource exhaustion or integrity failure. Platform remains the authority for the revocation/desired-state decision; Runtime owns the operational stop/drain outcome and reports it.

### 4. Logic component event and command flow

- Logic components consume only explicitly authorized Organization/Project Events through a versioned Platform event-subscription contract with an explicit Project cursor/replay position. They do not subscribe to Platform NATS subjects directly.
- Platform remains the source of Project journal Events and assigns Project cursors. Runtime may relay/mediate delivery to the plugin-host, but it does not become the Event authority.
- A plugin's request to create/update Work, publish a Project fact, request Approval, use a secret or invoke a consequential Capability is a command/request, not an Event. Platform authenticates, authorizes, validates idempotency and commits the resulting state and Event.
- Runtime plugin-host operational facts (process started/stopped, crash, resource limit, invocation outcome) are Runtime operational events. They reach Platform through the authenticated Runtime reporting boundary and are not written directly to the Project journal.
- The exact event-subscription transport and host-function schema are Contracts work. ADR-0088 explicitly rules out assuming Platform NATS as the cross-product transport.

### 5. Isolation and lifecycle invariants

- Preserve ADR-0019/0020/0040/0041's isolation tiers and engine constraints unless a later ADR explicitly changes them. This ADR changes product ownership, not the sandbox engine or isolation guarantee.
- No third-party native plugin code is loaded into Platform or Experience processes. UI code remains client-sandboxed; non-UI code runs under Runtime-managed process/WASM/container boundaries.
- Runtime does not execute a component merely because it exists in a signed package. Platform enablement, compatible target availability, bounded authorization and valid trust are required.
- A package upgrade changes the digest/version and creates a new immutable runtime activation snapshot. Running instances are drained/replaced according to explicit upgrade policy; they are not silently mutated in place.
- Plugin-host restart/recovery is Runtime-owned and must not replay non-idempotent side effects without the idempotency guarantees required by ADR-0042/0044/0087.
- Local, self-hosted and managed deployments use the same authority model. Deployment topology may co-locate processes but does not merge Platform governance and Runtime execution authority.

### 6. Relationship to prior ADRs

- **ADR-0012/0021:** preserved. Platform owns package, manifest, publisher trust, signatures, permissions, installation and compatibility.
- **ADR-0040:** partially amended. The plugin-host remains an isolated process per Organization, but Runtime—not Platform—starts, supervises and recovers it. Plugin host functions that mutate Platform state become authorized command requests; they do not directly emit authoritative Events.
- **ADR-0041:** partially amended for ownership. The isolation tiers remain; Runtime owns execution of logic, service, Worker-adapter and local-adapter components. Experience owns UI component hosting.
- **ADR-0035:** preserved. Agent execution remains beside the Environment-hosted tools under Runtime Host authority.
- **ADR-0077/0082/0083/0088:** clarified. Runtime owns non-UI plugin/Provider execution and Host lifecycle; Platform owns trust, Grants and governance; Contracts owns interfaces; Platform NATS is not a plugin event transport by assumption.

No prior ADR is wholly superseded. The amendments change plugin execution placement and preserve package governance and isolation guarantees.

## Consequences

- Runtime requires a per-Organization plugin-host supervisor identity plus a separate bounded workload identity and durable state boundary for each plugin instance.
- Platform requires a versioned desired-state/trust/authorization handoff and authorized event/command contracts; it remains the plugin registry and governance authority.
- Experience needs a separate UI component loading/sandbox contract; UI plugins do not run in Runtime.
- Contracts must define plugin manifest, component target, desired-state snapshot, host-function request, event subscription/replay, plugin-host identity and lifecycle report shapes.
- Existing plugin-host and isolation tests from the legacy Go implementation are behavioral evidence only; Runtime conformance must be tested independently.
- No implementation code, package manifest, schema, process supervisor, sandbox configuration or CI workflow is changed by this ADR.

## Alternatives considered

- **Keep the plugin-host process under Platform.** Rejected because it leaves non-UI plugin execution inside the governance product and conflicts with ADR-0077's Runtime execution boundary.
- **Move publisher trust, package installation and Grants into Runtime.** Rejected because Runtime is not the organizational authorization authority.
- **Store plugin execution KV state in Platform's Project/Organization domain tables.** Rejected because plugin-private execution state is not authoritative Project/Work state and must not couple Runtime recovery to Platform persistence.
- **Run every plugin target inside Runtime.** Rejected because UI code belongs in Experience and must remain isolated from server-side execution.
- **Let logic plugins write Project Events directly or publish to Platform NATS.** Rejected because plugins submit requests; Platform commits authoritative facts, and NATS is not the cross-product contract.
- **Load third-party native code into Platform or Experience.** Rejected because it breaks process isolation and expands the trusted computing base.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19 under the explicit instruction to continue reviewing, accepting or amending architecture decisions. Acceptance covers target-specific plugin ownership, Runtime plugin-host supervision, Platform package governance and Experience UI hosting. Exact event-subscription and host-function contracts remain deferred.
