---
title: Experience hosts UI plugin components with scoped Platform authority
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders
---

# 0102. Experience hosts UI plugin components with scoped Platform authority

## Context

ADR-0005 requires UI extensions to run in an isolated client-side host and reach Platform only through its public API. ADR-0012 defines one signed plugin package with target-specific components, including `ui`, and says the same UI extension must work in Web and Desktop. ADR-0021 assigns package signature, publisher trust, permissions and compatibility checks to Platform. Accepted ADR-0089 assigns UI component hosting to Experience, while Platform remains the authority for grants and component enablement.

The ownership decision is clear, but the versioned handoff between Platform, Experience and a UI component is not defined. There is no canonical contract for an immutable UI component reference, its authorized Organization/Project scope, the capabilities available to the component, or how disablement/revocation affects an already loaded UI session. This must not be solved by passing a general Platform session or native Desktop authority into third-party code.

## Decision

Propose the following UI plugin boundary:

- Platform remains authoritative for publisher/package trust, immutable package version/digest, Organization installation, Project/component enablement, Grants, Policy, compatibility and revocation.
- Experience is the only product that loads and hosts `ui` components. It resolves an authorized component from a Platform-issued, versioned activation descriptor bound to Organization, Project where applicable, plugin installation, package/version/digest, component identity, compatibility range and the current grant/policy revision.
- A UI component is loaded from the exact immutable package digest authorized by Platform. Mutable version tags, arbitrary publisher URLs and caller-supplied package identities are not authority.
- UI code runs in an isolated client-side frame/sandbox in both Web and Desktop. It receives no native shell API, filesystem access, Runtime/Execution Host machine key, database credential, general Platform bearer token or unrestricted environment.
- Platform API access is mediated by Experience using a short-lived, audience-bound, component-scoped capability context. It binds the exact package/component digest, Organization/Project scope, allowed public API operations, Grant/Policy revision and expiry/revocation context. The component cannot mint, widen or transfer this context.
- A permission increase or package upgrade requires a new Platform authorization decision and a new activation descriptor. Revocation/disablement prevents refresh and causes Experience to terminate or quarantine the affected component session within the defined freshness bound; stale sessions cannot continue consequential API calls.
- Project Event subscription/replay uses an authorized public API contract and Platform Project cursor. UI components do not subscribe to Platform NATS or Runtime operational streams directly.
- Commands requested by UI components are ordinary authenticated API requests. Platform validates authorization, idempotency, Work/Approval rules and commits authoritative state. UI components do not write Project Events, Work state, Grants or Approvals directly.
- Experience owns frame lifecycle, UI resource isolation, origin/message validation, CSP and presentation. Platform owns the authorization decision. Neither boundary makes the UI component trusted code.

## Consequences

- Contracts needs an immutable UI activation descriptor and a scoped UI capability/session context, with compatibility, expiry and revocation semantics.
- Experience needs a secure loader, frame isolation, message validation, API mediation and session teardown behavior shared by Web and Desktop.
- Platform needs to expose authorized component activation state and revocation through a stable API; it does not load or execute UI code.
- Plugin UI and non-UI components share package identity and publisher trust, but not runtime credentials or execution hosts.
- Exact browser sandbox flags, CSP directives, postMessage framing, token TTLs and refresh intervals require security review and implementation evidence; they are not invented here.

## Alternatives considered

- **Load UI components directly into the Experience application origin/process.** Rejected because it expands the trusted computing base and risks ambient access to application state.
- **Give UI plugins a general Platform session or Desktop native API.** Rejected because it bypasses per-component Grants and makes Web/Desktop authority inconsistent.
- **Let UI components subscribe directly to NATS or Runtime event streams.** Rejected because Platform owns Project Event authorization/cursors and Runtime operational events are not a public UI feed.
- **Let Runtime host UI code alongside non-UI plugin execution.** Rejected because UI belongs to the client-side Experience boundary and must work identically in Web and Desktop.

## Acceptance criteria

- The same signed UI component package is loaded by Web and Desktop from the exact authorized digest.
- A component receives only the Organization/Project/API scope granted to that component; it cannot obtain native, database, Runtime or Execution Host credentials.
- Permission upgrade, package upgrade, disablement and revocation cannot silently preserve stale authority.
- Project Event access uses the authorized Platform API and cursor/replay contract.
- UI component commands cannot bypass Platform authorization, idempotency or authoritative Event commits.

## Approval

Accepted by: Ricardo Lüders on 2026-12-20 under the product owner's explicit delegation recorded in ADR-0095. Acceptance establishes the product boundary and security/contract invariants described above; exact schemas, implementation details and conformance evidence remain follow-up work where identified in OPEN_QUESTIONS.
