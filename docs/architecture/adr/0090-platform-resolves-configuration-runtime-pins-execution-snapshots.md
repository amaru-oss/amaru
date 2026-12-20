---
title: Platform resolves configuration; Runtime pins immutable execution snapshots
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0090. Platform resolves configuration; Runtime pins immutable execution snapshots

## Context

[ADR-0039](0039-configuration-scopes-and-resolution-order.md) defines Deployment, Organization, Project and User configuration scopes, their precedence and the rule that lower scopes may tighten but not loosen security-relevant settings. [ADR-0062](0062-project-bound-public-operations-and-secret-resolution.md) requires explicit Project binding and exact secret resolution without ambient fallback.

The accepted ecosystem architecture separates Project definition/Work authority from execution:

- Platform owns Project identity, Git-backed Project definition trust, Work, Policy and Grants ([ADR-0077](0077-multi-product-ecosystem-and-authority-boundaries.md), [ADR-0081](0081-platform-project-work-ownership-and-runtime-workflow-snapshots.md)).
- Platform issues bounded authorization context; Runtime validates and enforces it locally ([ADR-0078](0078-platform-issued-bounded-authorization-context.md)).
- Runtime pins an immutable Workflow snapshot per Execution and owns durable execution state ([ADR-0081](0081-platform-project-work-ownership-and-runtime-workflow-snapshots.md), [ADR-0087](0087-runtime-owns-durable-execution-and-restart-recovery.md)).
- Rust Platform remains a modular monolith and does not absorb Runtime execution or operational configuration ([ADR-0084](0084-rust-platform-modular-monolith-and-dependency-boundaries.md)).
- Platform governs plugin packages while Runtime executes non-UI components ([ADR-0089](0089-platform-governs-plugins-runtime-executes-non-ui-components.md)).

ADR-0039 predates the product split and does not specify which product resolves each scope or how the effective Project configuration reaches Runtime without ambient context or mutable re-resolution.

## Decision

Platform is the authority for Organization and Project configuration semantics and resolves the effective execution configuration. Runtime owns only its product/deployment operational configuration and consumes an explicit immutable execution snapshot issued by Platform. Experience owns user-facing preferences, which never participate in execution configuration.

### 1. Scope ownership

| Scope | Authority and storage | Allowed contents |
|---|---|---|
| Deployment | Operator-managed, product-scoped configuration. Platform owns Platform deployment settings; Runtime owns Runtime deployment settings. A compact installation may package both namespaces in one operator file, but each product reads only its own settings and credentials. | Platform: database, NATS, Artifact storage, identity/KMS and API settings. Runtime: Runtime database, Host listeners/pools, process isolation, operational resource defaults, telemetry and internal scheduling parameters. |
| Organization | Platform-owned configuration and Policy state. | Organization defaults, Roles/Teams, Provider connection references, shared Agents/Skills, quotas, budgets, retention, allowed Capabilities, trust and security ceilings. |
| Project | Git-backed Project configuration and definitions. Platform validates and resolves the trusted Project revision. | Workflow definitions/defaults, Local Checks, Knowledge globs, Project Agents and other explicitly declared Project behavior. Project configuration cannot grant authority or weaken Organization/Deployment security controls. |
| User | Experience-owned presentation preferences. | Theme, layout, editor/view preferences and other UI-only choices. User preferences are excluded from execution resolution even though ADR-0039 retains User as the most specific presentation scope. |

A single operator configuration file may contain both Platform and Runtime deployment namespaces, but it does not create shared configuration ownership. Each product has its own validated schema, environment, credentials and lifecycle.

### 2. Precedence and non-overridable authority

- Preserve ADR-0039's scope order for keys declared overridable: Deployment, then Organization, then Project, then User. User scope applies only to presentation and never to execution.
- The most specific applicable value wins only when the owning schema declares that key overridable. Higher-scope locked values remain authoritative. Organization and Project Agents/Skills coexist; a Project definition with the same ID overrides the Organization definition only within that Project, preserving ADR-0039.
- Security-relevant values may be tightened by lower scopes but never loosened. This includes egress/network policy, secret access, isolation tier, allowed Capabilities, resource ceilings, approval requirements, data retention, trust and audit controls.
- Platform Policy is not an ordinary configuration layer. Grants, Approvals, quotas, budgets, separation of duties and authorization decisions remain Platform-owned authority and cannot be overridden by Project YAML or Runtime deployment settings.
- Runtime may apply stricter operational limits than the Platform-issued ceiling, but it cannot raise a quota, widen a Project scope, add a Capability, lengthen an authorization validity window or weaken an isolation requirement.
- A missing value is not permission. No product may infer a default that broadens authority or falls back to a different scope for secrets.

### 3. Platform resolution and immutable Execution configuration

Before authorizing a Work dispatch, Platform resolves the effective configuration against explicit inputs:

- canonical Organization and Project identity;
- trusted Git revision and content digest of the Project definition/configuration;
- Work Package and Work Item identity/version;
- Workflow identity, selected immutable revision and content digest;
- applicable Organization configuration and Policy revision;
- explicitly referenced secret names/scopes, without secret values.

Platform produces a versioned immutable Execution Configuration Snapshot. The snapshot records effective values, source-scope provenance, locked-key origin, schema/version identifiers and a digest. It is bound to the Platform-authorized Work dispatch reference and bounded authorization context.

Runtime validates the snapshot's audience, Project/Work/Workflow identity, version, digest and authorization binding, then pins that exact snapshot to the Execution. Runtime does not read the Project Git repository, resolve Organization/Project configuration from ambient environment variables or merge mutable configuration sources at execution time.

A configuration or Workflow change affects only a newly authorized dispatch and new Execution. An already-created Execution continues with its pinned snapshot. A changed Work version or stale dispatch is rejected at the Platform command boundary; Runtime never silently upgrades an in-flight Execution to a newer configuration.

The Execution Configuration Snapshot is distinct from Runtime deployment configuration. Runtime listener ports, Host pool sizes, database credentials, telemetry exporters and process-level defaults are not copied into Project snapshots. Only execution-effective values explicitly authorized by Platform are bound to an Execution.

### 4. Secrets and external connections

- Configuration stores secret references, never secret values. A reference includes its explicit scope and exact name; no implicit fallback from Project to Organization, Deployment or User is permitted.
- Platform resolves and authorizes each secret reference under ADR-0062 and the applicable Policy/Grant/Approval. Runtime receives only the short-lived value or credential material required for the exact authorized operation.
- Secret material is not included in the Execution Configuration Snapshot, Workflow snapshot, Project Git content, Events, logs, governance audit, Usage records or Evidence bundles.
- Provider connection definitions and credentials remain Platform-governed references. Runtime receives only the bounded connection/secret material for an authorized Provider invocation; it cannot enumerate or retrieve unrelated Organization secrets.
- Plugin components receive only the secret references and host functions granted for their package/component/Organization/Project scope under ADR-0089.

### 5. Evidence, provenance and observability

- Runtime records the Execution Configuration Snapshot identity/digest and the exact Workflow revision with the durable Execution state.
- Runtime reports the snapshot digest and relevant source references through the authenticated result handoff under ADR-0079.
- Platform captures the immutable snapshot metadata/provenance in the durable Evidence record and makes the effective configuration scope inspectable to authorized reviewers.
- Evidence and audit contain references, digests and redacted classifications only; they never contain secret values or reusable credentials.
- A consumer can determine which Deployment/Organization/Project values were effective and why without reading mutable current configuration or reconstructing it from ambient environment.

### 6. Relationship to prior ADRs

- **ADR-0039:** partially amended to assign resolution ownership: Platform resolves Organization/Project execution configuration; Runtime owns only Runtime deployment/operational configuration; User preferences remain UI-only. Scope precedence and security-tightening rules are preserved.
- **ADR-0062:** preserved. Project-bound operations and exact secret resolution remain explicit; no ambient Project or secret fallback is introduced.
- **ADR-0078/0081:** clarified. Platform binds the resolved config and Workflow snapshots to the Work dispatch authorization; Runtime validates and pins them per Execution.
- **ADR-0084/0087:** preserved. Rust Platform owns Project configuration resolution; Runtime owns its independent execution persistence and consumes explicit snapshots.
- **ADR-0089:** preserved. Plugin desired state and permissions are Platform-governed; Runtime receives a bounded component/config snapshot and executes non-UI components.

No prior ADR is wholly superseded. This decision specifies product ownership and the immutable handoff; exact schema fields remain Contracts work.

## Consequences

- Platform needs a deterministic configuration resolver that records provenance and produces a versioned snapshot bound to Work dispatch.
- Runtime needs snapshot validation and immutable pinning per Execution; it must not re-read mutable Project or Organization configuration during execution.
- Contracts needs schemas for the Execution Configuration Snapshot, provenance, dispatch binding and redacted secret references.
- Project configuration remains Git-backed and reviewable; Organization Policy and secrets remain Platform-governed.
- Runtime operational configuration can evolve independently without becoming a hidden override for Project or Organization policy.
- No implementation code, config schema, Project YAML field, database migration, API operation or deployment manifest is changed by this ADR.

## Alternatives considered

- **Let Runtime resolve Project configuration directly from Git.** Rejected because it would duplicate Project trust/validation and create ambient, mutable execution context outside Platform authorization.
- **Let Platform copy all Runtime operational settings into Project configuration.** Rejected because it merges product deployment ownership and exposes infrastructure details to Project authors.
- **Resolve configuration dynamically during every Step.** Rejected because one Execution could observe different policy/config revisions and become irreproducible.
- **Let User preferences override execution defaults.** Rejected because presentation preferences must not change workflow semantics, authority or resource policy.
- **Allow Project configuration to loosen Organization/Deployment security controls.** Rejected because Project authors cannot grant themselves authority or weaken higher-scope safeguards.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19 under the explicit instruction to continue reviewing, accepting or amending architecture decisions. Acceptance covers configuration scope ownership, Platform resolution, immutable Runtime Execution snapshots and explicit secret-reference semantics. Exact snapshot/dispatch schemas remain deferred to Contracts.
