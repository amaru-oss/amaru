# Architecture Decisions

Amaru records significant decisions as Architecture Decision Records (ADRs) in [`adr/`](adr/). This file is the convention and the index. The convention itself is [ADR-0001](adr/0001-record-architecture-decisions.md).

## Convention

- **File:** `adr/NNNN-lowercase-title.md`, numbered sequentially, never renumbered or reused. Start from the [template](adr/0000-template.md).
- **Frontmatter** (single-line `key: value` pairs, checked by `make docs-check`):
  - `title`: the decision, as a short phrase
  - `status`: one of the statuses below
  - `date`: `YYYY-MM-DD` of the last status change
  - `deciders`: who approved it — **required when `accepted`**
  - optional: `supersedes`, `superseded-by` (ADR numbers)
- **Statuses:**
  | Status | Meaning |
  |---|---|
  | `proposed` | Written and recommended; not approved. Nothing may be built *only* on its authority. |
  | `under-investigation` | Evidence is being gathered (spike, research). |
  | `accepted` | Approved by a named human decider. Recorded where and when. |
  | `rejected` | Considered and declined; kept for the record. |
  | `superseded` | Replaced by a later ADR (`superseded-by`). |
  | `deprecated` | No longer applies, not replaced. |
- **Acceptance rule:** an ADR becomes `accepted` only with an explicit, recorded human approval (who, when, where). An agent never marks its own proposal accepted. Asking for an investigation is not approval of its outcome.
- **Change rule:** an accepted ADR is not edited in substance; write a new ADR that supersedes it. Typos and links may be fixed.
- **Index:** every ADR has exactly one row below, whose status matches the file (`make docs-check` enforces this).
- **Scope:** significant, hard-to-reverse choices (boundaries, contracts, dependencies on infrastructure, security model, licensing). Unresolved questions live in [OPEN_QUESTIONS](OPEN_QUESTIONS.md) until there is enough evidence for an ADR. Procedure: the `adr-authoring` Skill (`.agents/skills/adr-authoring/SKILL.md`).

## Index

| ADR | Title | Status | Date |
|---|---|---|---|
| [0001](adr/0001-record-architecture-decisions.md) | Record architecture decisions as ADRs | accepted | 2026-10-24 |
| [0002](adr/0002-one-platform-multiple-deployment-models.md) | One Platform, multiple deployment models | accepted | 2026-10-25 |
| [0003](adr/0003-desktop-is-a-client.md) | Desktop is a client, not the owner of execution state | accepted | 2026-10-25 |
| [0004](adr/0004-shared-versioned-contracts.md) | Shared, versioned contracts across deployments and clients | accepted | 2026-10-25 |
| [0005](adr/0005-plugin-extensibility-independent-of-desktop.md) | Plugin extensibility independent of the desktop framework | accepted | 2026-10-25 |
| [0006](adr/0006-human-authorization-for-consequential-actions.md) | Explicit human authorization for consequential actions | accepted | 2026-10-24 |
| [0007](adr/0007-reuse-of-earlier-internal-code-is-a-separate-activity.md) | Migration of the prototype implementation is a separate, approval-gated activity | accepted | 2026-10-24 |
| [0008](adr/0008-incremental-monorepo-layout.md) | Monorepo layout introduced incrementally, by evidence | accepted | 2026-10-25 |
| [0009](adr/0009-modular-monolith-platform-with-separate-worker-role.md) | The Platform is a modular monolith with a separate Worker role | accepted | 2026-10-25 |
| [0010](adr/0010-local-mvp-client-is-a-web-ui.md) | The Local MVP client is a Web UI served by the Platform | accepted | 2026-10-25 |
| [0011](adr/0011-platform-adapted-from-earlier-internal-runtime.md) | The Platform core is adapted from the prototype Runtime | accepted | 2026-10-25 |
| [0012](adr/0012-plugin-package-with-targeted-components.md) | A plugin is one package of components with declared targets | accepted | 2026-10-25 |
| [0013](adr/0013-outbound-pull-based-workers-with-leases.md) | Workers connect outbound, pull assignments and hold leases | accepted | 2026-10-25 |
| [0014](adr/0014-durable-execution-on-own-state-machine-over-postgres.md) | Durable execution is Amaru's own state machine persisted in PostgreSQL | superseded | 2026-10-25 |
| [0015](adr/0015-postgresql-is-the-only-database-bundled-in-compact-installs.md) | PostgreSQL is the only database; compact installs bundle and supervise it | accepted | 2026-10-25 |
| [0016](adr/0016-nats-jetstream-message-bus-embedded-in-compact-installs.md) | NATS JetStream is the message bus, embedded in compact installs | accepted | 2026-10-25 |
| [0017](adr/0017-content-addressed-artifact-store-filesystem-or-s3.md) | Artifacts live in a content-addressed store on the filesystem or S3-compatible storage | accepted | 2026-10-25 |
| [0018](adr/0018-desktop-shell-is-tauri-v2.md) | Amaru Desktop is a Tauri v2 shell over the Web client | accepted | 2026-10-25 |
| [0019](adr/0019-isolation-tiers-for-plugins-and-providers.md) | Plugins and Providers run in fixed isolation tiers | superseded | 2026-10-25 |
| [0020](adr/0020-plugin-logic-runs-in-quickjs-on-wazero.md) | TypeScript plugin logic runs in QuickJS compiled to WebAssembly on wazero | superseded | 2026-10-25 |
| [0021](adr/0021-plugin-packaging-signing-permissions-and-compatibility.md) | Plugins are signed OCI-distributed packages with declared permissions and engine ranges | accepted | 2026-10-25 |
| [0022](adr/0022-cloud-tenancy-row-level-isolation-by-organization.md) | Cloud tenancy is shared infrastructure with row-level isolation per Organization | accepted | 2026-10-25 |
| [0023](adr/0023-self-hosted-oci-image-atlas-migrations-operator-owned-backup.md) | Self-hosted ships as an OCI image with Atlas-authored migrations and operator-owned backup | superseded | 2026-10-25 |
| [0024](adr/0024-remote-worker-registration-identity-and-delivery.md) | Remote Workers are enrolled per Organization with key-based identity and per-Lease delivery | accepted | 2026-10-25 |
| [0025](adr/0025-api-and-protocol-versioning-policy.md) | APIs and protocols are versioned by major with additive-only changes | accepted | 2026-10-25 |
| [0026](adr/0026-fair-code-community-license-with-commercial-licensing.md) | Amaru uses a fair-code community license with separate commercial licensing | accepted | 2026-10-25 |
| [0027](adr/0027-project-definitions-in-git-operational-state-in-platform.md) | Project definitions live in Git under .amaru/; operational state lives in the Platform | superseded | 2026-10-25 |
| [0028](adr/0028-identity-local-accounts-oidc-and-opaque-tokens.md) | Identity uses local accounts and OIDC, server-side sessions and revocable opaque tokens | accepted | 2026-10-25 |
| [0029](adr/0029-worker-protocol-over-websocket-and-protobuf.md) | The Worker protocol is Protobuf over WebSocket using coder/websocket | accepted | 2026-10-25 |
| [0030](adr/0030-knowledge-is-lexically-indexed-project-documentation.md) | Knowledge is project documentation indexed lexically in PostgreSQL | accepted | 2026-10-25 |
| [0031](adr/0031-obsidian-plugin-is-retired.md) | The prototype Obsidian plugin is retired, with no Amaru Obsidian client | accepted | 2026-10-25 |
| [0032](adr/0032-migration-baseline-is-a-pinned-commit.md) | The migration baseline is a pinned commit of the earlier internal implementation | accepted | 2026-10-25 |
| [0033](adr/0033-usage-and-cost-telemetry-model.md) | Usage and cost are recorded per Step Execution with explicit provenance | accepted | 2026-10-25 |
| [0034](adr/0034-local-web-client-authentication-with-launch-code-and-cookie.md) | The local Web client authenticates with a one-time launch code and a loopback session cookie | accepted | 2026-10-25 |
| [0035](adr/0035-agents-run-beside-environment-hosted-tools.md) | Agents run on the Worker beside Environment-hosted tools, behind a Worker-side MCP gateway | accepted | 2026-10-25 |
| [0036](adr/0036-approvals-bind-to-evidence-and-gate-work.md) | Approvals are human decisions bound to specific Evidence that gate Steps and Work Item acceptance | accepted | 2026-10-25 |
| [0037](adr/0037-one-policy-evaluates-capabilities-grants-and-approvals.md) | One Policy evaluation combines requested Capabilities, Grants and Approvals | accepted | 2026-10-25 |
| [0038](adr/0038-roles-teams-and-separation-of-duties.md) | Fixed roles, Teams of humans and Agents, and per-gate separation of duties | accepted | 2026-10-25 |
| [0039](adr/0039-configuration-scopes-and-resolution-order.md) | Configuration resolves deployment, Organization, Project and user scopes in a fixed order | accepted | 2026-10-25 |
| [0040](adr/0040-plugin-logic-runs-in-a-separate-plugin-host-process-built-with-javy.md) | Plugin logic runs as Javy-built QuickJS Wasm on wazero in a separate plugin-host process | accepted | 2026-10-25 |
| [0041](adr/0041-isolation-tiers-for-plugins-providers-and-steps.md) | Plugins, Providers and Steps run in fixed isolation tiers, restated | accepted | 2026-10-25 |
| [0042](adr/0042-durable-execution-with-explicit-restart-semantics.md) | Durable execution is Amaru's own state machine in PostgreSQL, with explicit restart semantics | accepted | 2026-10-25 |
| [0043](adr/0043-project-definitions-in-git-teams-and-operational-state-in-platform.md) | Project definitions live in Git under .amaru/; Team membership and operational state live in the Platform | accepted | 2026-10-25 |
| [0044](adr/0044-restart-semantics-clarifications-from-the-m1-spike.md) | Clarify ADR-0042 restart semantics for unstarted Steps, embedded Workers, timeouts, fenced results and attempts | accepted | 2026-10-26 |
| [0045](adr/0045-compact-installs-have-a-bundled-and-a-slim-flavor-on-one-engine.md) | Compact installs come in a bundled and a slim flavor on one PostgreSQL engine; heavy work runs on remote Workers | accepted | 2026-10-26 |
| [0046](adr/0046-project-key-is-the-normalized-remote-plus-root-commit.md) | A Project is keyed by normalized remote URL plus root commit; Linked repositories are committed definitions; Team slugs are immutable | accepted | 2026-10-26 |
| [0047](adr/0047-migrate-the-prototype-protocol-into-packages-contracts.md) | Adapt the prototype protocol into packages/contracts by fresh import with provenance | accepted | 2026-10-26 |
| [0048](adr/0048-approval-reuse-uncovered-capabilities-and-policy-defaults.md) | Approval reuse and validity, uncovered Capabilities and Triggers, and Policy defaults and tightening | accepted | 2026-10-26 |
| [0049](adr/0049-adapt-the-prototype-domain-and-ports-into-services-platform.md) | Adapt the prototype domain, ports and architecture test into services/platform by fresh import with provenance | accepted | 2026-10-26 |
| [0050](adr/0050-reimplement-the-prototype-stores-as-postgresql-adapters.md) | Reimplement the prototype stores as PostgreSQL adapters, with the prototype tests as specification | accepted | 2026-10-27 |
| [0051](adr/0051-migrations-run-with-goose-over-an-embedded-directory-with-a-sha256-manifest.md) | Ordered, immutable, checksum-verified embedded migrations (historically implemented with Go Goose) | superseded in part by ADR-0120; integrity requirements retained | 2026-10-27 |
| [0052](adr/0052-adapt-the-prototype-execution-manager-into-the-execution-coordinator.md) | Adapt the prototype execution manager into the Execution coordinator, on durable PostgreSQL state | accepted | 2026-10-27 |
| [0053](adr/0053-adapt-the-prototype-process-and-path-code-into-the-worker-os-layer.md) | Adapt the prototype process, executable-lookup and environment code into the Worker OS layer | accepted | 2026-10-28 |
| [0054](adr/0054-adapt-the-prototype-remote-job-http-helpers-into-the-worker-providers.md) | Adapt the prototype remote-job HTTP helpers into the Worker providers, and write remote-job resume in Amaru | accepted | 2026-10-28 |
| [0055](adr/0055-write-policy-grants-and-project-trust-in-amaru-with-the-prototype-as-reference.md) | Write Policy evaluation, Grants and Project trust in Amaru, with the prototype grant and trust types as reference | accepted | 2026-10-28 |
| [0056](adr/0056-adapt-the-prototype-git-worktree-provider-into-the-worker-providers.md) | Adapt the prototype git worktree provider into the Worker providers, without its commit-scratch and force-push parts | accepted | 2026-10-28 |
| [0057](adr/0057-confine-agent-writes-to-the-worktree-with-landlock-in-a-launch-helper.md) | Confine agent writes to the worktree with Landlock, applied by a launch helper, and refuse the Step when it cannot be enforced | accepted | 2026-10-28 |
| [0058](adr/0058-command-idempotency-conflicts-and-retention.md) | Command idempotency rejects conflicting reuse and has no automatic expiry in M3 | accepted | 2026-11-12 |
| [0059](adr/0059-adapt-the-prototype-http-handlers-to-the-platform-public-api.md) | Adapt selected prototype HTTP handlers to the Platform public API | accepted | 2026-11-12 |
| [0060](adr/0060-adapt-the-prototype-auth-and-discovery-for-compact-installs.md) | Adapt selected prototype auth and discovery helpers for compact installs | accepted | 2026-11-12 |
| [0061](adr/0061-local-browser-authentication-wire-contract.md) | Define the compact browser authentication wire contract | accepted | 2026-11-12 |
| [0062](adr/0062-project-bound-public-operations-and-secret-resolution.md) | Bind public operations and secret resolution to an authorized Project | accepted | 2026-11-12 |
| [0063](adr/0063-terminal-execution-aggregation-and-failure-drain.md) | Aggregate terminal Executions and drain failed runs without discarding human waits | accepted | 2026-11-12 |

| [0064](adr/0064-project-discovery-settings-live-in-platform-state.md) | Store Project discovery settings in Platform state | superseded | 2026-11-12 |

| [0065](adr/0065-tool-native-skill-discovery-remains-m7.md) | Keep tool-native Skill discovery and import in M7 | accepted | 2026-11-12 |

| [0066](adr/0066-platform-owned-active-project-clone.md) | Persist the active Project clone in Platform state | accepted | 2026-11-12 |

| [0067](adr/0067-public-project-inspection-and-error-mapping.md) | Define public Project inspection and failure mapping | accepted | 2026-11-13 |

| [0068](adr/0068-platform-process-readiness-and-bounded-shutdown.md) | Gate Platform process readiness and bound shutdown with one lifecycle owner | accepted | 2026-11-13 |

| [0070](adr/0070-project-scoped-work-command-contract.md) | Define Project-scoped Work ownership, keys, reopening and command concurrency | accepted | 2026-11-14 |
| [0072](adr/0072-compact-linux-discovery-uses-one-per-user-state-directory.md) | Resolve compact Linux discovery from one per-user state directory | accepted | 2026-11-20 |
| [0073](adr/0073-serve-the-compact-platform-from-one-composition-root.md) | Serve the compact Platform with amaru serve from one composition root | accepted | 2026-11-30 |
| [0074](adr/0074-project-change-events-for-work-workflows-and-agents.md) | Record Work, Workflow and Agent changes as typed Events in the Project journal | accepted | 2026-11-30 |
| [0075](adr/0075-serve-the-project-event-stream-over-websocket.md) | Serve the Project event stream over WebSocket from the committed journal | accepted | 2026-11-30 |
| [0076](adr/0076-map-work-workflow-links-delivery-loop-and-dependency-regression.md) | Map Work Workflow links, the delivery-loop policy and dependency regression for the first Work API | accepted | 2026-12-01 |

| [0069](adr/0069-durable-evidence-capture-and-authorized-bundle-reads.md) | Durable Evidence capture and authorized bundle reads | accepted | 2026-11-13 |
| [0071](adr/0071-project-scoped-evidence-read-contract.md) | Project-scoped Evidence reads use a bounded metadata envelope | accepted | 2026-12-01 |
| [0077](adr/0077-multi-product-ecosystem-and-authority-boundaries.md) | Amaru is a multi-product ecosystem with explicit authority boundaries | accepted | 2026-12-19 |
| [0078](adr/0078-platform-issued-bounded-authorization-context.md) | Runtime enforces bounded authorization context issued by Platform | accepted | 2026-12-19 |
| [0079](adr/0079-runtime-result-handoff-to-platform-evidence-and-project-journal.md) | Runtime hands execution results to Platform through an idempotent outbox | accepted | 2026-12-19 |
| [0080](adr/0080-platform-owns-approval-decisions-runtime-owns-execution-gates.md) | Platform owns Approval decisions; Runtime owns execution gates | accepted | 2026-12-19 |
| [0081](adr/0081-platform-project-work-ownership-and-runtime-workflow-snapshots.md) | Platform owns Project/Work authority; Runtime pins Workflow revisions | accepted | 2026-12-19 |
| [0082](adr/0082-runtime-owns-execution-host-assignment-and-lease.md) | Runtime owns Execution Host coordination, Assignments and Leases | accepted | 2026-12-19 |
| [0083](adr/0083-contracts-owns-cross-product-schemas-and-governance.md) | Contracts owns cross-product schemas, compatibility and release governance | accepted | 2026-12-19 |
| [0084](adr/0084-rust-platform-modular-monolith-and-dependency-boundaries.md) | Rust Platform is a modular monolith with explicit domain and adapter boundaries | accepted | 2026-12-19 |
| [0085](adr/0085-platform-governs-delivery-loop-runtime-owns-orchestration.md) | Platform governs the supervised Delivery Loop; Runtime owns orchestration | accepted | 2026-12-19 |
| [0086](adr/0086-platform-governs-audit-runtime-owns-operational-events.md) | Platform owns governance audit; Runtime owns operational event facts | accepted | 2026-12-19 |
| [0087](adr/0087-runtime-owns-durable-execution-and-restart-recovery.md) | Runtime owns durable Execution state and restart recovery | accepted | 2026-12-19 |
| [0088](adr/0088-nats-remains-platform-infrastructure-runtime-owns-host-delivery.md) | NATS remains Platform infrastructure; Runtime owns Host delivery | accepted | 2026-12-19 |
| [0089](adr/0089-platform-governs-plugins-runtime-executes-non-ui-components.md) | Platform governs plugin packages; Runtime executes non-UI components | accepted | 2026-12-19 |
| [0090](adr/0090-platform-resolves-configuration-runtime-pins-execution-snapshots.md) | Platform resolves configuration; Runtime pins immutable execution snapshots | accepted | 2026-12-19 |
| [0091](adr/0091-cross-product-contracts-use-explicit-versioned-envelopes.md) | Cross-product contracts use explicit trust, dispatch, report and receipt envelopes | accepted | 2026-12-19 |
| [0092](adr/0092-platform-authorization-contexts-use-ed25519-and-revocable-records.md) | Platform authorization contexts use short-lived Ed25519 signatures and revocable records | accepted | 2026-12-19 |
| [0093](adr/0093-platform-work-dispatch-binds-immutable-execution-inputs.md) | Platform Execution Dispatch binds immutable inputs and is signed, scoped and revocable | accepted | 2026-12-19 |
| [0094](adr/0094-worker-v2-carries-scoped-assignment-authority.md) | Worker v2 carries canonical Project scope and attenuated Assignment authority | accepted | 2026-12-20 |
| [0095](adr/0095-platform-owns-runtime-registration-and-versioned-trust-projections.md) | Platform owns Runtime registration and distributes versioned trust projections | accepted | 2026-12-19 |
| [0096](adr/0096-machine-identity-enrollment-and-proof-of-possession.md) | Machine identities enroll with one-time proof of possession and separate key lifecycles | accepted | 2026-12-20 |
| [0097](adr/0097-execution-dispatch-is-the-sole-platform-runtime-authority.md) | Execution Dispatch is the sole Platform-to-Runtime execution authority envelope | accepted | 2026-12-20 |
| [0098](adr/0098-platform-project-journal-ingests-runtime-facts.md) | Platform Project journal ingests Runtime facts without sharing Execution transactions | accepted | 2026-12-20 |
| [0099](adr/0099-evidence-reads-use-platform-captured-runtime-snapshots.md) | Evidence reads use Platform-captured Runtime snapshots, not live cross-product joins | accepted | 2026-12-20 |
| [0100](adr/0100-runtime-result-report-streams-are-partitioned-per-execution.md) | Runtime result-report streams are partitioned per Execution | accepted | 2026-12-20 |
| [0101](adr/0101-platform-selects-a-stable-runtime-audience-before-dispatch.md) | Platform selects a stable Runtime audience before issuing Execution Dispatch | accepted | 2026-12-20 |
| [0102](adr/0102-experience-hosts-ui-plugin-components-with-scoped-platform-authority.md) | Experience hosts UI plugin components with scoped Platform authority | accepted | 2026-12-20 |
| [0103](adr/0103-plugin-supervisor-and-plugin-instance-identities-are-distinct.md) | Plugin supervisor and plugin instance identities are distinct | accepted | 2026-12-20 |
| [0104](adr/0104-rust-is-the-target-language-for-amaru-backend-services.md) | Rust is the target implementation language for Amaru backend services | accepted | 2026-12-21 |
| [0105](adr/0105-openapi-is-the-canonical-contract-for-http-apis.md) | OpenAPI is the canonical contract for Amaru HTTP APIs | accepted | 2026-12-20 |
| [0106](adr/0106-event-integration-is-broker-neutral-and-outbox-backed.md) | Ecosystem event integration is broker-neutral and backed by durable producer state | accepted | 2026-12-20 |
| [0107](adr/0107-desktop-and-general-purpose-cli-surfaces-are-deferred.md) | Desktop and general-purpose CLI clients are deferred product surfaces | accepted | 2026-12-21 |
| [0108](adr/0108-runtime-supports-first-class-sqlite-and-optional-postgresql.md) | Runtime keeps SQLite first-class and supports PostgreSQL as an option | accepted | 2026-12-20 |
| [0109](adr/0109-runtime-standalone-and-podman-first-environment-workers.md) | Runtime remains standalone; Podman-first execution and optional remote Workers do not require Platform. Partially amends ADR-0095 and ADR-0094 for standalone Worker trust/Assignment authority. | accepted | 2026-12-20 |
| [0110](adr/0110-standalone-runtime-issues-bounded-assignment-authority-to-remote-workers.md) | Standalone Runtime issues bounded Assignment authority to remote Workers | accepted | 2026-12-21 |
| [0111](adr/0111-evidence-uses-a-dedicated-redacted-execution-projection.md) | Evidence uses a dedicated redacted Execution projection | accepted | 2026-12-21 |
| [0112](adr/0112-greenfield-rewrites-do-not-inherit-legacy-compatibility-obligations.md) | Greenfield rewrites do not inherit legacy compatibility obligations | accepted | 2026-12-20 |
| [0113](adr/0113-platform-runtime-transport-uses-outbound-mutual-tls-grpc.md) | Platform Runtime integration uses outbound mutual TLS gRPC | accepted | 2026-12-21 |
| [0114](adr/0114-runtime-source-events-use-an-allowlisted-platform-projection.md) | Runtime source Events use an allowlisted Platform projection | accepted | 2026-12-21 |
| [0115](adr/0115-governance-audit-remains-platform-owned-and-internal-until-read-contract.md) | Governance Audit remains Platform-owned and internal until its read contract is approved | accepted | 2026-12-21 |
| [0116](adr/0116-plugin-execution-is-gated-by-versioned-host-authority-contracts.md) | Plugin execution is gated by versioned host authority contracts | accepted | 2026-12-21 |
| [0117](adr/0117-delivery-loop-is-a-post-foundation-runtime-capability.md) | Delivery Loop is a post-foundation capability with Platform governance and Runtime control | accepted | 2026-12-21 |
| [0118](adr/0118-authored-binary-assets-remain-outside-the-initial-artifact-lifecycle.md) | Authored binary assets remain outside the initial generated Artifact lifecycle | accepted | 2026-12-21 |\n| [0119](adr/0119-work-owner-remains-display-only-until-principal-assignment.md) | WorkOwner remains display-only; principal-linked assignment is deferred | accepted | 2026-12-20 |\n| [0120](adr/0120-use-sqlx-migrations-with-service-private-histories.md) | Platform and Runtime use SQLx migrations with service-private histories | accepted | 2026-12-21 |\n| [0121](adr/0121-brain-owns-external-inference-providers.md) | Brain owns external inference providers; Runtime consumes advisory decisions | accepted | 2026-12-21 |

ADRs 0002–0005 and 0008–0039 were accepted by the product owner on 2026-10-25 in the planning session that closed every question in [OPEN_QUESTIONS](OPEN_QUESTIONS.md). Where the owner delegated a question ("you can decide"), the ADR's Approval section says so. ADRs 0040–0043 were accepted the same day under the owner's delegation in a second planning pass that closed the residual questions Q23–Q54; they supersede 0020, 0019, 0014 and 0027 respectively, which stay in the log as `superseded`. ADRs 0044 and 0045 were drafted by an agent from the WP-M1-02 spike and accepted by the product owner on 2026-10-26.

## ADR backlog

[ADR-0047](adr/0047-migrate-the-prototype-protocol-into-packages-contracts.md) (migration of the prototype `protocol/`) was accepted on 2026-10-26. Expected future ADRs are the remaining **migration ADRs**, one per prototype component (M3–M4), each naming the baseline commit of [ADR-0032](adr/0032-migration-baseline-is-a-pinned-commit.md), and **superseding ADRs** if a validation check in the [validation register](OPEN_QUESTIONS.md#validation-register) fails. Implementation work that follows from the accepted ADRs is tracked in the [ROADMAP](ROADMAP.md).

## Relationship to the prototype ADRs

The earlier internal implementation has its own ADR-001…029 (two files numbered 009). They govern that codebase and are **not** Amaru decisions. They are evidence: an Amaru ADR that keeps, changes or drops a prototype decision cites it.

ART-002 #124 on #19 follows [accepted ADR-0069](adr/0069-durable-evidence-capture-and-authorized-bundle-reads.md), explicitly approved by Ricardo Lüders in the repository task conversation on 2026-11-13 (America/Sao_Paulo). Approval covers Platform-owned durable capture, atomic completion/Usage/outbox before acknowledgement, scoped authorization, consistent metadata reads with separate blob availability, and Usage-first M3 sequencing. It does not approve a new public wire contract, implementation, unrelated proposals or milestone changes. #124/#19 and unmet acceptance criteria remain open; [Q71](OPEN_QUESTIONS.md#q71-durable-evidence-capture-and-authorized-bundle-reads) is closed as a decision only. The ADR records the owner's exact instruction and local article page citations. ADR-0059–0068 are allocated on the #18 API integration branch and are absent from this base; 0069 was selected across fetched origin refs, not just this directory.

Numbering check for ADR-0070 (2026-11-14): fetched origin and inspected all available M3 integration refs and main histories. ADR-0069 is already accepted on #19 at `b9662a8` ([canonical file](https://github.com/rluders/amaru/blob/b9662a8/docs/architecture/adr/0069-durable-evidence-capture-and-authorized-bundle-reads.md)); it is absent from this #18 base. No 0070 or higher was found before this draft. Reserve 0070 here; do not duplicate or renumber 0069. The index lists files present on this branch, so no dangling 0069 row is added. On integration with #19/main, retain both canonical ADR files and both matching rows; reconcile additive index text if Git reports a conflict.
