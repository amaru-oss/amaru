# Amaru Implementation Readiness

Status: **proposed execution plan**. This document translates the reconciled architecture and open ADRs into implementation order. It does not mark proposed ADRs accepted or claim that target capabilities already exist.

## 1. Product baseline and rewrite policy

The target architecture is a greenfield product design, not a compatibility port of the current Go implementation. Platform and Brain are unreleased products and are being rewritten; their existing code, APIs, schemas and repository layout are reference material only. Amaru Lite is pre-1.0 (targeting 0.2.0): preserve valuable workflows where practical, but compatibility is best-effort and breaking changes are explicitly allowed. See accepted ADR-0112.

- **Runtime / Amaru Lite:** retain the product's standalone value and use its daemon, Console/WebUI, local configuration/authentication, project/workspace context, ticket intake, Forge/Git/PR operations, workflows, agent sessions/drivers, checks, operational state and recovery behavior as discovery evidence. For each capability choose preserve, adapt, replace, defer or remove; do not assume preservation.
- **Platform:** independently deployable service with its own API and frontend for organizational authority, governance and optional fleet management. The current Go Platform implementation and repository are not compatibility constraints; rebuild from target ADRs and contracts. Platform does not absorb Runtime's scheduler, execution state machine, Host sessions or Console.
- **Brain:** separate advisory product; it cannot authorize or execute. Rebuild without legacy API, data or repository compatibility obligations.
- **Repository topology:** the current Amaru repository may remain the ADR/contracts/reference home during the transition, but target implementations may use new or reorganized repositories. No repository continuity requirement exists.
- **Compatibility:** no backward-compatibility promise exists for unreleased Platform/Brain. Lite is pre-1.0; minimize unnecessary breakage, but API, configuration, CLI, schema and data changes are permitted. Migration tools are explicit product choices, not automatic obligations.
- **Runtime Console:** remains in amaru-light. Platform UI is a separate enterprise/cross-Runtime interface.
- **Deployment forms:** standalone, headless and Runtime Console are forms of the same Runtime product. Platform-managed operation is an optional integration mode, not a synonym for headless.
- **Multiple Runtime instances:** may exist independently without Platform and remain isolated. Platform may govern a fleet but does not merge their execution state.
- **Environment Workers:** optional bounded execution endpoints for capabilities unavailable locally. They are not Runtimes and do not own workflow scheduling, Assignments/Leases or execution lifecycle.
- **Terminology:** Amaru Runtime is the product/execution plane; Runtime Coordinator is its operational daemon process; Execution Host is a machine/process endpoint; container is an Execution Strategy; Environment Worker is an optional remote Host; Agent Runtime/Agent Driver is the CLI/backend configuration (Claude Code, Codex, OpenCode, etc.) currently named `Runtime` in parts of Amaru Light. Do not perform a blind rename of persisted settings or APIs; follow the inventory/compatibility plan in Amaru Light #431.

## 2. Execution and persistence invariants

- The target Runtime executes each work Assignment in a container by default on the local host and on remote Workers. Podman is preferred; Docker and compatible providers are alternatives behind one Runtime-owned provider/strategy abstraction. This requires migrating the current agent CLI child-process path; do not claim per-Assignment container isolation is already implemented.
- Inspect the existing Podman/Docker provider code in Amaru Light `bot/src/runtime.rs` for reusable ideas and operational lessons. Reuse is optional; do not preserve its structure. The current `amaru-bot` runner can run a whole daemon/bot image, but that lifecycle is not automatically the same as per-Assignment isolation.
- Native-process/GUI/device access is an explicit capability exception, not the default or an automatic fallback.
- Workload containers never receive the host Podman/Docker socket/API or unrestricted host filesystem access. Mounts, resource limits, cancellation and crash cleanup are enforced by Runtime/Host.
- SQLite remains a first-class Runtime persistence backend; PostgreSQL is an optional operator-selected backend under accepted ADR-0108. The standalone product must remain low-friction, but legacy Lite schema/on-disk compatibility is not required under ADR-0112.
- Both persistence engines must pass the same semantic suite: durable transitions, transactional outbox, idempotency, Lease/fencing, timers, retry/recovery and no-unsafe-replay behavior.
- Standalone Runtime accepts local operator/API/Trigger requests and uses local configuration/authority to create immutable execution snapshots. It does not require Platform-issued Execution Dispatch or Authorization Context.
- Platform-managed Runtime consumes Platform-signed dispatch and bounded authorization envelopes. This is an optional mode layered on the same Runtime execution lifecycle.
- Standalone Runtime local execution requires no Environment Worker and no external message broker.

## 3. Target implementation technology

- Platform's backend remains Rust under accepted ADR-0084. A cross-ecosystem Rust target for Runtime, Brain and Environment Host components is proposed under ADR-0104 and is not yet an accepted implementation constraint.
- Web remains TypeScript, React, shadcn/ui and Tailwind CSS.
- Deferring Tauri desktop and a general-purpose CLI is proposed under ADR-0107; neither is a current implementation prerequisite until that product-scope decision is accepted.
- Every supported HTTP API has a maintained, versioned OpenAPI specification. Non-HTTP contracts use canonical JSON Schema, Protobuf, event-envelope or protocol definitions as appropriate.
- Existing Go implementation and validators are historical evidence, not the target backend or compatibility specification. Rewrite plans conform to target ADRs/contracts; legacy parity is required only for Lite behaviors explicitly selected for continuity.
- Contracts remain language-neutral and are validated by shared fixtures and Rust/TypeScript conformance suites.

## 4. Work that can start without Platform integration

These workstreams do not depend on resolving Platform↔Runtime transport or remote Worker trust:

1. Inventory Amaru Lite behavior, APIs, configuration, SQLite data/schema, container lifecycle, recovery and acceptance tests to support explicit preserve/adapt/replace/defer/remove decisions—not to create a blanket compatibility obligation.
2. Define the Runtime implementation workspace and internal module boundaries without importing Platform authority into Runtime, after the language decision is resolved.
3. Implement the standalone Runtime persistence contract with SQLite first-class and PostgreSQL optional under ADR-0108. Do not assume legacy Lite schema or in-place data compatibility; scope any import/conversion utility separately.
4. Move the current agent CLI child-process path to a provider abstraction for per-Assignment containers, Podman-first and Docker-compatible; reconcile the existing `bot/src/runtime.rs` provider code and validate cancellation/crash cleanup.
5. Route local work through the Runtime-owned execution lifecycle/Assignment model without requiring a separately deployed Worker.
6. Maintain a TypeScript/React Runtime Console as selected by the Runtime product design; define and version the target Runtime HTTP API with OpenAPI. Legacy API compatibility is not guaranteed.
7. Build language-neutral contract fixtures and the Rust/TypeScript conformance harness. Keep Go validation clearly transitional.

## 5. Work that is gated by cross-product decisions

| Workstream | Required decision/contract gate | What may proceed before the gate |
|---|---|---|
| Platform-managed Runtime dispatch and authorization | accepted ADR-0097/0101 and ADR-0078/0092/0093/0095; Q76 for peer authentication, transport and credential freshness | Platform domain/API design and standalone Runtime work |
| Runtime result → Platform journal/Evidence | accepted ADR-0098/0099/0100 and accepted ADR-0079/0098/0099/0100; Q73/Q78 remain for the Evidence-specific DTO/field redaction/Step identity/snapshot selection (proposed ADR-0111) and public Event allowlist/mapping | Runtime-local result persistence and standalone artifact/result behavior |
| Remote Environment Workers in Platform-managed mode | ADR-0082/0094/0095; Q76; managed Host identity, enrollment, transport, Assignment/Lease conformance | Local embedded Host and container execution |
| Remote Environment Workers with Platform absent | accepted ADR-0109 / closed Q89; proposed ADR-0110; local operator-approved enrollment, bounded Worker identity, revocation and Runtime-local Assignment authority (Q76) | Standalone local Runtime and local Podman execution |
| Non-UI plugin execution | accepted ADR-0103 and Q79; desired-state, per-instance identity, host-function and Event subscription contracts | Runtime Provider/plugin architecture that does not expose unapproved cross-product authority |
| Delivery Loop | ADR-0085 and Q80; Work opt-in, command/ack/report and recovery contracts | Core Runtime workflow/scheduler and Platform Work/Policy foundations |
| Governance Audit API/read/export | ADR-0086 and Q81; retention, integrity, cursor, access control and audit-of-audit | Internal audit record model, without exposing an unapproved public read contract |
| UI plugin loading | accepted ADR-0102 and Q82; immutable activation, sandbox/CSP and scoped API session | Core Web/Console UI and public APIs |

## 6. Recommended implementation sequence

### Phase A — Architecture and contract freeze

- Treat ADR-0097–0103, ADR-0105–0106 and ADR-0108–0109 as accepted architecture decisions, alongside the accepted ADR-0077–0095 baseline. ADR-0109 partially amends ADR-0095 for standalone Worker trust authority; managed-mode Platform trust remains unchanged.
- ADR-0104, ADR-0107, ADR-0110 and ADR-0111 remain proposed. ADR-0111 must be reviewed before changing the Evidence DTO or exposing additional captured text. Amend accepted decisions only through explicit successor ADRs.
- Finalize the standalone versus Platform-managed mode distinction in APIs and contract docs.
- Implement accepted ADR-0109's Q89 decision: standalone Runtime is the local trust authority for operator-approved remote Worker enrollment, bounded Worker identity, authorization and revocation.
- Keep Q73 open for the dedicated Evidence DTO, field redaction, Step identity and snapshot selection proposed by ADR-0111; keep Q78 open for public Event mapping; Q79–Q82 remain gated optional plugin/Delivery Loop/audit/UI work. Q76 remains the transport and peer-authentication gate for cross-product and remote Worker integration. Q83 and Q86 remain product-scope and cross-ecosystem language decisions; Q85 remains open for route inventory and conformance. None blocks the standalone local Runtime baseline.

### Phase B — Standalone Runtime baseline

- Produce a current Amaru Lite behavior/data/API discovery inventory before implementation, classifying each capability as preserve, adapt, replace, defer or remove. Under accepted ADR-0112 this inventory is a decision aid, not a compatibility promise. Use the existing [Light architecture overview](https://github.com/amaru-oss/amaru-light/blob/main/docs/architecture.md) and [configuration architecture](https://github.com/amaru-oss/amaru-light/blob/main/docs/configuration-architecture.md) as source material, not as a completed inventory: they describe components/lifecycle and settings ownership, but do not consolidate every public API route, SQLite table/migration, persisted setting, state transition, compatibility promise and acceptance test. [Light #431](https://github.com/amaru-oss/amaru-light/issues/431) covers the Runtime-versus-agent-driver naming/compatibility concern, not the full product migration inventory. `LEGACY_CAPABILITY_MAPPING.md` is an ownership mapping, not a substitute for this detailed Light inventory.
- Port the inventoried Light behavior into the selected Runtime implementation language only after the cross-ecosystem language decision in ADR-0104 is accepted; ADR-0084's Rust decision is Platform-specific and does not decide Runtime's language.
- Keep SQLite as a first-class persistence backend and preserve valuable standalone workflows, local authentication/configuration, ticket/workspace/Forge lifecycle and Runtime Console where selected; do not promise legacy schema/data/API compatibility.
- Migrate local agent/command execution to per-Assignment containers, with Podman preferred and Docker supported; the current CLI child-process path is not yet container-isolated.
- Establish the local Execution Host/provider abstraction and shared lifecycle tests without requiring remote Workers.

### Phase C — Platform foundations

- Implement Platform as an independently deployable Rust modular monolith.
- Build Organization/Instance identity, Project/Work authority, Policy/Grants, Approval records, configuration resolution and governance records according to accepted ADRs.
- Maintain a distinct Platform API/frontend; do not move Runtime Console or execution coordination into Platform.

### Phase D — Platform-managed Runtime integration

- Implement authenticated Platform↔Runtime transport, Runtime registration/trust, bounded authorization, signed dispatch and stable Runtime audience.
- Implement Runtime outbox and Platform idempotent result/Evidence/Project journal ingestion with source-to-public Event mapping and ordered receipts.
- Keep Platform NATS as Platform infrastructure; do not make it a Runtime standalone dependency.

### Phase E — Remote Environment Workers

- Implement the Runtime↔Worker protocol and Host trust/Assignment semantics after Q76 is resolved, using proposed ADR-0110 as the standalone authority design input.
- Preserve the same Assignment, Lease/fencing and container strategy semantics as local execution.
- Implement standalone Worker enrollment using the accepted ADR-0109 ownership model: operator approval, Worker-specific bounded identity, Runtime authorization and revocation. Define the handshake, credential lifecycle and schemas; preserve the same Assignment/Lease/container semantics.

### Phase F — Optional advanced integrations

- Implement plugin-host contracts, Delivery Loop controls, Governance Audit reads and UI plugin activation only after Q79–Q82 are resolved or explicitly deferred with bounded MVP scope.

## 7. Definition of implementation readiness

The architecture is ready to begin the **standalone Runtime baseline** when:

- ADR-0108, ADR-0109 and ADR-0112 are accepted;
- the current Lite behavior/data/API discovery inventory exists and supports explicit preserve/adapt/replace/defer/remove decisions; it is not a compatibility guarantee;
- SQLite durability/recovery invariants and Podman-first container lifecycle are testable;
- Runtime-local standalone execution is specified independently of Platform dispatch;
- OpenAPI and shared contract ownership/conformance rules are in place.

The architecture is ready for **Platform-managed integration** only when the remaining Q73/Q76/Q78 Evidence DTO/redaction/Step identity, machine-identity, transport/peer-authentication and public Event projection contracts have explicit decisions and conformance fixtures. Q72 (journal/cursor ownership), Q75 (report-stream partitioning) and Q77 (Runtime audience placement) are already decided by accepted ADRs 0098, 0100 and 0101. Remote Worker operation without Platform is architecturally accepted by ADR-0109; implementation still requires the enrollment/credential protocol and conformance tests.

No phase authorizes a forced database migration, a mandatory Platform deployment, a mandatory Environment Worker, a mandatory external broker, a move of Runtime Console into Platform, or a rewrite of the Web UI in Rust.
