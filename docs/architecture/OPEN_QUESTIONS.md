# Open Architectural Questions

Questions that block or shape decisions are kept here permanently. Resolved questions are marked CLOSED in place and record the accepted ADR/decision; only unresolved decisions remain OPEN. Questions are never deleted. Headings keep their original text so links stay stable.

## Questions

### Q86. Cross-ecosystem backend implementation language

- **Question:** what implementation language should be used for Amaru-owned backend services and daemon/agent components, and how does that relate to independent Platform, Runtime and Brain architectures?
- **Existing decisions:** ADR-0084 accepts Rust for the Platform modular monolith only. The current Go implementation remains in the historical repository; no accepted ADR defines the target language across Runtime and Brain.
- **Proposal:** ADR-0104 proposes Rust for Amaru-owned Platform, Runtime, Brain and Environment Host backend components while preserving product/service boundaries and the TypeScript web stack.
- **Decision:** accept ADR-0104. Rust is the target language for Amaru-owned Platform, Runtime, Brain and Environment Host backend components; product boundaries and language-neutral contracts remain independent. **Status:** CLOSED as a language decision; framework/runtime/toolchain choices are implementation decisions and must be evidence-based.

### Q85. OpenAPI coverage and source of truth

- **Question:** which HTTP APIs are covered by canonical OpenAPI specifications, and how are specifications kept conformant with Rust handlers and TypeScript clients?
- **Existing decisions:** ADR-0004/0025 require versioned contracts; ADR-0083 assigns schema governance to Contracts. The current OpenAPI 3.1 corpus is not a complete inventory of Platform, Runtime, Brain and Host HTTP surfaces.
- **Decision:** accept ADR-0105. OpenAPI 3.1 is the canonical, maintained HTTP contract; non-HTTP protocols retain their native schema formats. **Remaining work:** complete each product's route inventory, target API versioning/compatibility policy and Rust/TypeScript conformance automation. This means compatibility between released versions of the new target APIs, not compatibility with unreleased legacy Platform/Brain APIs or a guarantee to preserve Amaru Lite's pre-1.0 API; accepted ADR-0112 governs legacy compatibility.
- **Decision:** accept ADR-0105. OpenAPI 3.1 is the canonical maintained contract for supported HTTP APIs; non-HTTP protocols retain native schemas. Every product must maintain a route-to-operation inventory and CI conformance guard. **Status:** CLOSED as an architecture decision; inventory and automation are implementation tasks tracked by Contracts epic [#588](https://github.com/amaru-oss/amaru/issues/588).

### Q83. Desktop and general-purpose CLI delivery scope

- **Question:** are desktop/Tauri and a general-purpose CLI current product deliverables or future options?
- **Existing decisions:** ADR-0003 establishes desktop as a client; ADR-0010 selects Web UI; ADR-0018 records Tauri v2 and an M8 schedule. Existing operational commands may be needed independently of a general-purpose CLI client.
- **Proposal:** ADR-0107 proposes keeping the TypeScript/React/shadcn/ui/Tailwind Web UI as the current client, deferring desktop and general-purpose CLI product surfaces, and retaining Tauri as a future candidate.
- **Decision:** accept ADR-0107. Web remains the current first-party client; Tauri and a general-purpose CLI are deferred, while required operator/lifecycle commands remain in scope. ADR-0018's former M8 schedule is no longer a commitment. **Status:** CLOSED.


### Q82. Experience UI plugin loading and scoped API authority

- **Question:** how does Experience load an immutable, authorized UI plugin component in Web and Desktop, isolate it from application/native authority, and mediate scoped Platform API access and revocation?
- **Existing decisions:** ADR-0005 requires an isolated client-side host and public API access; ADR-0012 defines target-specific signed plugin packages; ADR-0021 assigns package trust and Grants to Platform; ADR-0089 assigns UI hosting to Experience. No versioned UI activation descriptor or component-scoped API session contract exists in `packages/contracts`.
- **Decision:** accept ADR-0102's ownership and authority boundary: Experience loads immutable digest-bound UI components in an isolated client-side host; Platform owns activation, grants and revocation; API access is mediated by short-lived component-scoped authority and Project Events use the public API. **Remaining work:** activation/session schemas, sandbox/CSP/message/token details and revocation conformance.
- **Decision:** accept ADR-0116. Experience owns the isolated UI host and scoped API mediation; third-party UI components remain disabled until activation/session schemas, CSP/sandbox, token lifecycle and revocation conformance pass. **Status:** CLOSED as product/scope decision; contract and security implementation is a gated later milestone.


### Q81. Governance Audit read contract and retention

- **Question:** what is the authorized read/export contract for Platform governance audit, and what are its retention, correction, integrity and access-audit guarantees?
- **Existing decisions:** ADR-0086 makes Platform the sole authority for governance audit and keeps it distinct from the public Project journal and Runtime operational event stream. The cross-product contract design lists a separate Governance Audit read surface, but no versioned read schema/API or retention contract is present in `packages/contracts`.
- **Proposal:** define a separately authorized audit read model with explicit Organization/Project/Work/Approval scope, actor/sponsor and Policy references, stable audit cursor/pagination distinct from Project cursors and Runtime source sequences, retention/export rules, tamper-evidence/correction semantics and audit-of-audit access records. Do not expose Runtime operational telemetry as governance audit or reuse the Project journal as an audit substitute.
- **Decision:** accept ADR-0115. Platform remains the sole writer; initial delivery is append-only capture and narrowly authorized internal inspection. No public search/export until a separate read, retention and tamper-evidence contract is approved. **Status:** CLOSED as MVP scope decision; external read/export is deferred.

### Q80. Delivery Loop control and Runtime report contracts

- **Question:** how do Platform and Runtime exchange enable/pause/resume/cancel commands, application acknowledgements and operational phase reports without sharing persistence or conflating governance state with the Runtime controller?
- **Existing decisions:** ADR-0085 assigns opt-in, sponsor, Policy, Approval and the durable governance ledger to Platform; Runtime owns the controller, per-item phases, scheduling, recovery and side-effect coordination. The cross-product design describes command/report fields, and `DeliveryLoopLedger` has a read-model schema, but versioned control/ack/report envelopes are not yet defined. The current WorkPackage/UpdateWorkPackage contracts also reject the `deliveryLoop` opt-in property, and no enable/control write operation is declared.
- **Proposal:** define how Platform-owned opt-in is represented and versioned on WorkPackage, then define idempotent Platform→Runtime commands bound to Work Package/version, sponsor, Policy revision, Authorization Context and command identity; define Runtime acknowledgements that distinguish requested from applied state; define ordered Runtime reports with source identity/sequence and stable replay semantics. Define a versioned immutable Delivery Loop Policy snapshot/reference and bind effective attempt/restart ceilings to its revision/digest; expose sponsor, policy provenance, command identity, requested/applied control state and Runtime acknowledgement/report lineage in the Platform ledger. Platform stores a governance projection, not the authoritative Runtime phase machine.
- **Decision:** accept ADR-0117. Delivery Loop is post-foundation; Platform owns opt-in/governance and desired control, Runtime owns controller/applied state/recovery. Versioned idempotent command/ack/report contracts are required before its dedicated milestone. **Status:** CLOSED as ownership/scope decision; detailed contracts are deferred until that milestone.

### Q79. Plugin-host identity and non-UI plugin contracts

- **Question:** what are the exact versioned contracts and issuer/verifier rules for Platform plugin desired state, per-plugin-instance workload identity, authorized host-function requests, Project Event subscription/replay and plugin lifecycle reports?
- **Existing decisions:** ADR-0089 assigns package/publisher trust, installation, enablement and permissions to Platform; Runtime owns non-UI plugin execution and plugin-host lifecycle. ADR-0040 preserves one plugin-host process per Organization and one isolated plugin instance per plugin/Organization. ADR-0089 preserves one per-Organization supervisor and per-plugin/Organization instance isolation but its `process/instance` identity wording is ambiguous. Accepted ADR-0103 clarifies separate supervisor lifecycle identity and per-`logic`-plugin-instance workload identity; service/adapter identities remain bound to their Runtime/Host execution boundaries. Plugin-host identity must not reuse Runtime or Execution Host machine keys. The cross-product design sketches desired state, but no plugin schemas/fixtures exist in `packages/contracts`.
- **Decision:** accept ADR-0103's separation of supervisor lifecycle identity from per-plugin-instance workload identity. A supervisor credential never carries the union of plugin grants, and plugin code cannot access Runtime/Host machine keys. **Remaining work:** define the issuer/verifier and key/token lifecycle, desired-state revision binding, host-function request contract, Project Event subscription/replay and lifecycle reports. Plugins remain request producers, never Platform authority or direct Event writers.
- **Decision:** accept ADR-0116. Supervisor and plugin-instance identities remain separate; plugin code is a bounded request producer and never an authority issuer. Third-party non-UI plugin execution is deferred until host-function, issuer/verifier, credential lifecycle, subscription/replay and sandbox contracts pass conformance. **Status:** CLOSED as architecture/scope decision; implementation is deferred.

### Q78. Runtime source Event projection into Project journal and Evidence

- **Question:** which Runtime source Event types and payloads may Platform ingest, and how are they mapped into the versioned public Project Event contract and Evidence's payload-free `kind` projection?
- **Existing decisions:** ADR-0074 defines typed public Project Events and a single Platform cursor. ADR-0079 requires Runtime to report stable, ordered, redacted source Events through its outbox. **Accepted ADR-0098** establishes Platform ingestion, source identity/ordering, idempotent receipt handling and Platform cursor assignment; it also rejects blind cross-product database joins and arbitrary Event pass-through. However, `ExecutionResultReport.sourceEvents` still permits a generic Event type/data object, while the public `events/Event.json` is a closed union of typed Event schemas; the normative source-type allowlist and mapping are not yet complete.
- **Remaining decision:** define an explicit, versioned mapping from allowed Runtime source facts to public Project Event types/data and Evidence Event `kind`. Platform must validate and redact/project payloads before journal commit or Evidence projection. Unknown or unmapped source types need a defined reject/quarantine policy and must not silently become public Events. Do not expose raw prompts, Step inputs, answers or arbitrary Runtime payloads by default. The existing public Event union itself contains free-text fields such as `execution.output.data.text`, `execution.progress.data.message`, and `execution.step.data.reason/error.message`; these are not automatically safe just because they are already public API fields. The source report's generic `data` object is bounded only by a property count today, so the mapping must also impose per-type field, size and nesting limits.
- **Decision:** accept ADR-0114. Runtime source Events use a closed typed allowlist, Platform performs a versioned projection, free text is default-deny, and unknown/invalid events are quarantined. **Status:** CLOSED as projection policy; source union, mapping table and fixtures are Contracts implementation work.

### Q76. Cross-product transport and peer authentication

- **Question:** which transport and delivery model carries Runtime Trust Projection/Change, Authorization Context, Execution Dispatch, Result Report, Ingestion Receipt and scoped Artifact transfer, while mutually authenticating Platform↔Runtime and Runtime↔Host peers and binding each server identity to the expected audience?
- **Existing decisions:** ADR-0091 deliberately leaves transport neutral; ADR-0088 keeps NATS as Platform infrastructure and assigns Host delivery to Runtime, so Platform NATS must not be assumed to be the cross-product transport. ADR-0092 requires authenticated signed envelopes and bounded revocation freshness; ADR-0079 requires durable at-least-once report delivery and receipt replay.
- **Existing transport decision:** ADR-0029 already selects WebSocket + Protobuf for Runtime↔Host/Worker protocol. Do not reopen that transport-family choice under this question. Its server peer authentication/bootstrap, session lifecycle, message-level ordering/acknowledgement, reconnect/replay, backpressure and artifact transfer details still require conformance. **Platform↔Runtime transport remains unselected.**
- **Proposal:** Accepted [ADR-0110](adr/0110-standalone-runtime-issues-bounded-assignment-authority-to-remote-workers.md) defines the mode-discriminated Runtime-local Assignment authority for standalone remote Workers while preserving Platform-bound authority in managed mode. The remaining Q76 work is to specify and validate the exact wire encoding, peer identity/bootstrap, session lifecycle, ordering/acknowledgement, durable retry/replay, backpressure, artifact size/resume and credential freshness. Compare the Platform↔Runtime control/result transport against request/response and streaming needs, ordering/acknowledgement, durable retry/replay, backpressure, artifact size/resume, local co-location and remote deployment. Retain the accepted Runtime↔Host WebSocket/Protobuf family and avoid adding a broker unless the requirements justify it.
- **Decision:** accept ADR-0110 and ADR-0113. Standalone Assignment authority is Runtime-issued and mode-bound; Platform↔Runtime uses outbound Runtime-initiated mutual-TLS gRPC over HTTP/2 with Protobuf, durable replay and separate scoped HTTPS artifact transfer. Runtime↔Host remains WebSocket + Protobuf under ADR-0029. **Status:** CLOSED as architecture decision; credentials, message schemas and conformance are implementation work.

### Q73. Evidence bundle source after Runtime owns live Execution state

- **Question:** how should the accepted Project-scoped Evidence read compose historical Execution/Step/Event metadata after Runtime becomes the live authority for those records, without querying Runtime during a Platform Evidence read or claiming a distributed snapshot—and which fields may be captured/exposed without leaking raw Step inputs or losing Step identity?
- **Existing decisions:** ADR-0069/0071 define a bounded Platform-authorized Evidence read and metadata snapshot. ADR-0079 requires Platform to capture an immutable Execution summary and accepted result facts through the Runtime outbox/Platform receipt. **Accepted ADR-0099** amends the read boundary: Evidence reads use only Platform-captured immutable Runtime snapshots, never a live Runtime query or cross-product join; Runtime per-Execution Event sequence remains distinct from the Platform Project cursor; incomplete capture must be represented honestly; raw Step inputs remain excluded by default.
- **Remaining decision:** define the versioned allowlisted snapshot projection and field-level redaction (especially optional prompt, Step input, answer/review text and other potentially sensitive fields); specify the mapping from source `stepExecutionId` to public Workflow `stepId`; and define which captured report/snapshot version is authoritative across retries and later Execution transitions. ADR-0099 explicitly leaves these details open and does not authorize exposing raw source objects. Proposed [ADR-0111](adr/0111-evidence-uses-a-dedicated-redacted-execution-projection.md) identifies a concrete schema conflict: `ExecutionEvidence.metadata.execution` and `ExecutionResultReport.executionSnapshot` reuse `Execution.json`, which permits `input.prompt` and nested `StepExecution.input/answer/reviews`. ADR-0111 proposes a dedicated Evidence-only projection and default-deny text fields; if accepted, it partially amends ADR-0071 item 8's reuse of `Execution.json` for `metadata.execution` while preserving the rest of the bounded read contract. It is not accepted.
- **Decision:** accept ADR-0111. Evidence uses a dedicated default-deny DTO; text-bearing fields are excluded by default; a report-bound immutable map explicitly binds Runtime Step Execution IDs to Workflow Step IDs; snapshot selection uses accepted contiguous report provenance. **Status:** CLOSED as disclosure/identity decision; schema and conformance work remain.

### Q70. Authored project assets and engine workspace materialization

- **Question:** how should Amaru manage artist-authored Unreal/Unity models, textures, audio sources and other binary project inputs, and any engine code Ricardo includes in RustFS scope? The owner clarified this material workflow in the 2026-11-14 M3 orchestration conversation. Authored assets are not necessarily generated outputs or Git-managed files; ownership or storage must not be inferred from the file extension or its location in an engine workspace.
- **Existing boundary:** [ADR-0017](adr/0017-content-addressed-artifact-store-filesystem-or-s3.md) defines immutable output blobs and Platform-owned Artifact versions/history, including producing Step attribution; [ArtifactVersion](../../services/platform/internal/domain/artifact.go) requires Execution/Step/attempt identities. This fits per-Execution generated outputs, not independent artist check-ins. [ADR-0043](adr/0043-project-definitions-in-git-teams-and-operational-state-in-platform.md) places specified `.amaru/` definitions in Git and operational metadata in PostgreSQL; it does not decide where every authored asset or engine source tree lives. Neither ADR defines asset checkout, engine hydration or collaborative binary editing. Their existing decisions remain accepted; this workflow is **open**, not covered by those decisions.
- **Recommendation (proposed direction, not an accepted domain):** evaluate a separate Asset Library/version domain for reusable authored inputs: stable asset identity, immutable revisions/content hashes, human authorship, dependency metadata and Project/Organization access, with optional links from an Execution's pinned inputs to exact asset revisions. An output could be explicitly promoted into the library with provenance; being stored in the same blob backend would not make it the same domain. Compare this with references to an existing external asset/version system before building another one. Do not fabricate producing Executions for human edits or automatically promote generated output into authored history.
- **Workspace decisions required:** define a reproducible manifest binding code revision, asset revisions, engine/version and logical engine paths; choose eager/selective hydration, hash verification/cache behavior and offline/missing-content handling. Define dirty-file conflict/refusal and write-back/check-in behavior before replacing local engine files. Evaluate exclusive edit leases/locks for non-mergeable assets, including acquisition authority, stale holders, renewal/expiry, disconnected editors, owner override and conflicting check-ins; bucket object lock is not a collaborative edit-lock protocol. Keep Worker access confined and permission checked; hashes alone grant no access. Pin all required inputs in Evidence without applying generated-output retention blindly to authored source assets.
- **Source and byte-store boundary:** GitHub-managed project source retains its Git revision, branching, merge and review semantics; RustFS is a candidate Artifact byte store, not a replacement for that source authority. ADR-0017 names RustFS as the reference S3-compatible backend and keeps output versions/history in the Platform; that accepted design does not establish a deployed RustFS integration. Whether authored binary assets or engine code belong in GitHub-managed source, an external asset system or a byte store needs an explicit product/architecture decision. Neither file extension nor workspace location determines ownership.
- **RustFS assessment (official docs reviewed 2026-11-14):** RustFS offers S3-compatible object storage and [object versioning](https://docs.rustfs.com/en/administration/data/object/versioning), which preserves multiple versions of an object key. Its [S3 compatibility matrix](https://docs.rustfs.com/en/reference/s3-compatibility) describes a tested subset of S3, marking only selected versioning and Object Lock behavior as tested, limited to cases in its implemented test lists. This is not a claim of complete S3 compatibility or full versioning/Object Lock coverage. Object-key versions alone do not define Amaru asset identity, human authorship, engine manifests, dependencies, collaboration/edit ownership or product history semantics; those remain product decisions even if bytes share a backend. This documentation review is not real validation: no RustFS deployment, feature or engine integration was tested, and this question makes no new RustFS commitment.
- **Decision:** accept ADR-0118. The initial implementation does not create an Asset Library or collaborative binary editing/locking system. Git retains source authority; generated outputs remain Artifacts; authored assets are deferred pending representative workflows. **Status:** CLOSED as MVP scope decision; a future authored-asset product requires a separate ADR before implementation.

### Q69. Public Evidence read contract

- **Question:** which versioned route, public response projection, completeness/availability vocabulary, access/error mapping and single-query limits should #124 expose?
- **Evidence:** #19 head `5cf51aa0eec42bbbb3b4e59ec38d4fcacf3ff453` has internal transaction-aware metadata reads but no authorized public Evidence route. The #18 application/HTTP authority composition is on a separate integration branch. Accepted ADR-0069 requires contract review before exposure and does not approve a new wire shape.
- **Proposal:** [ADR-0071](adr/0071-project-scoped-evidence-read-contract.md) recommends one Project-scoped read with an explicit public metadata projection/digest, separate blob availability, honest completeness, generic scoped errors, and proposed 10,000-record/16-MiB/30-second limits. No endpoint, schema or fixture is implemented by the proposal.
- **Owner:** Ricardo Lüders. **Status:** closed on 2026-12-01: [ADR-0071](adr/0071-project-scoped-evidence-read-contract.md) was accepted by Claude Code under the owner's standing delegation of 2026-12-01, with refinements recorded in its item 8. #124/#19 implementation remains open.

### Q68. Project-scoped Work contract and unresolved mappings

- **Question:** how should the Work mappings that [accepted ADR-0070](adr/0070-project-scoped-work-command-contract.md) leaves open be resolved? (Its four contract choices and atomic boundaries were approved on 2026-11-22.)
- **Evidence:** #191 comment on 2026-11-14 and source inspection at `159f38d` show optional create owner, unallocated display prefixes, no reopen-reason input/Event history, and no Work command keys/versions. The ADR links exact schemas/domain sources and maps follow-up surfaces.
- **Open evidence gaps:** WorkOwner has no principal reference, so accountable human identity/reassignment cannot be inferred. Public workflowId/external/deliveryLoop fields exceed the current Work domain model; their validation, storage and command normalization need source-backed mapping before exposure, without silently dropping fields. The accepted start-only dependency rule requires a visible signal on prerequisite regression, but the exact typed Event mapping and recipient behavior remain unresolved. Do not invent wire fields for these gaps.
- **Owner:** Ricardo Lüders. **Status:** open. ADR-0070 was accepted by Ricardo Lüders on 2026-11-22; that approval does not resolve these remaining mappings. Accepted [ADR-0076](adr/0076-map-work-workflow-links-delivery-loop-and-dependency-regression.md) (Ricardo Lüders, 2026-12-01) maps `deliveryLoop` (removed until the delivery loop), `workflowId` (a validated reference), `external` (output only, never set) and dependency regression (`regressedDependents` on the reopen Event), leaving only principal-linked responsibility open; it does not gate the Work API. No Work implementation, full #191/#18 acceptance or issue closure is claimed.

### Q66. Public Project inspection and unavailable clone responses

- **Question:** how should authenticated attach/list/detail map required config/Git metadata when existing wire descriptions conflict with committed-definition placement and the current Git inspector, and how should an unavailable attached clone affect list/detail?
- **Decision:** [ADR-0067](adr/0067-public-project-inspection-and-error-mapping.md) adopts one hardened read-only Git inspector, committed `.amaru/config.yaml` metadata, omission of optional branch/remote/repository output, redacted failures and an all-or-error Project list. Correct stale contracts in the implementation change; no legacy readers or fabricated metadata.
- **Owner:** Ricardo Lüders. **Status:** closed; explicitly approved in the repository task conversation on 2026-11-13: “Proposal on PR #352 accepted. Update and merge.” See [PR #352](https://github.com/rluders/amaru/pull/352) and ADR-0067 Approval. PR #351 is merged; internal clone provenance is implemented, but this public resource implementation remains pending under #191/#18.

**Q64 was closed by owner approval of ADR-0065 on 2026-11-12; discovery/import stays in M7 and settings product composition remains pending.** Q63 was closed by owner approval of ADR-0064 on 2026-11-12; #191 discovery-settings implementation and verification remain pending.** Q62 was closed by owner approval of ADR-0063 on 2026-11-12; #335 implementation merged in PR #337 and the merged Linux check passed. Q61 was closed by owner approval of ADR-0062 on 2026-11-12; #191 implementation and verification remain pending. Q60 was closed by owner approval of ADR-0058 on 2026-11-12; EXE-005 implementation and contract verification remain pending. Q59 (2026-10-27) records delegated domain decisions. Q55 (raised by WP-M1-05) was closed on 2026-10-26 by ADR-0046; Q56–Q58 (raised by WP-M1-04) were closed the same day by ADR-0048. Two passes on 2026-10-25 closed every question:

**Q71 (numbered Q61 until 2026-12-01, when it was renumbered because main had used Q61 for the Project-scope question) closed by explicit owner approval of ADR-0069 on 2026-11-13 (America/Sao_Paulo); ART-002 implementation and acceptance remain open.** Q60 was closed by owner approval of ADR-0058 on 2026-11-12; EXE-005 implementation and contract verification remain pending. Q59 (2026-10-27) records delegated domain decisions. Q55 (raised by WP-M1-05) was closed on 2026-10-26 by ADR-0046; Q56–Q58 (raised by WP-M1-04) were closed the same day by ADR-0048. Two passes on 2026-10-25 closed every question:
- **First pass, Q1–Q22 and W1–W4.** A product-owner planning session answered or delegated each question and accepted ADRs 0014–0039. Owner answers are kept as given, with spelling normalized. Where the owner delegated an answer ("you can decide"), Claude decided under that delegation and the decision was accepted in the same session.
- **Second pass, Q23–Q54.** A full sweep of the planning documents found questions that had been left implicit: choices deferred to spikes, contradictions between ADRs, unset numeric targets, and design questions recorded only as feature "risks". The owner delegated all of them in the planning prompt ("make the most defensible decision"). Significant ones are accepted ADRs 0040–0043, which supersede 0020, 0019, 0014 and 0027. Reversible ones are decided in the document named in each entry. No first-pass owner answer was overturned. Two were refined:
  - The owner's "WebAssembly" answer (Q6/Q14) now also requires a separate process (Q23).
  - Q13's metadata split now keeps Teams out of Git (Q27).

### Q65. Active clone selection and durable Project location

- **Question:** which clone supplies local Project definitions and informational root when two clones share one Project key, and how does that choice survive restart without changing existing Execution provenance?
- **Evidence:** ProjectStore persists identity/display metadata only; Attacher returns an existing Project for a second clone; WorkflowReader depends on a trusted location callback. The public Project resource requires a root and inspection metadata. No production persisted clone lookup is implemented.
- **Decision:** [ADR-0066](adr/0066-platform-owned-active-project-clone.md): one Platform-owned active local binding per compact Instance/Project; explicit authenticated reattachment selects it atomically; preserve shared state, validate identity at use and pin each Execution's location. Public inspection mapping remains a follow-up, not fabricated metadata.
- **Owner:** Ricardo Lüders. **Status:** closed on 2026-11-12 by explicit approval of PR #348. #191/#18/M3 remain open. Runtime implementation and validation are pending.

### Q64. Tool-native Skill discovery milestone and Project isolation acceptance

- **Question:** should #191 pull actual tool-native Skill discovery into M3 despite FEAT-SKL-003 being scheduled for M7, or should its settings acceptance stop at isolated Platform persistence and product composition?
- **Status:** closed on 2026-11-12 by Ricardo Lüders' explicit approval of PR #344. [Accepted ADR-0065](adr/0065-tool-native-skill-discovery-remains-m7.md) keeps discovery/import in M7, carries forward ADR-0064's settings semantics and replaces only its M3 actual-discovery prerequisite. All other #191/#18 gates remain.
- **Evidence:** PR #343 merged settings SDK integration; the feature catalog schedules opt-in import for M7; the immutable Skill store has no file discovery/import mapping. No scanner or import behavior is claimed.

### Q63. Project discovery settings storage and authority

- **Question:** does the existing `importClaudeSkills` resource write a Git settings file, enter committed configuration, or persist a Project preference in Platform state? How do concurrent unversioned patches behave?
- **Evidence:** the API/schema descriptions name inconsistent settings-file paths; accepted ADRs put execution configuration in `.amaru/config.yaml`, while ADR-0049 explicitly defers the old settings model. No settings handler/store is implemented on #18 integration `4f91807`.
- **Decision:** [ADR-0064, now superseded by accepted ADR-0065](adr/0065-tool-native-skill-discovery-remains-m7.md), originally recorded in [ADR-0064](adr/0064-project-discovery-settings-live-in-platform-state.md): default-off, Project-scoped Platform preference with atomic partial updates; discovery grants no trust or execution authority. Keep the existing boolean wire shape and committed configuration separate; write fresh without predecessor import.
- **Owner:** Ricardo Lüders. **Status:** closed by explicit approval in the repository task conversation on 2026-11-12, recorded in [PR #338](https://github.com/rluders/amaru/pull/338). Settings implementation and verification remain pending. #191/#18/M3 remain open.

### Q62. Terminal Execution aggregation and mixed Step outcomes

- **Question:** how does ordinary Step failure stop remaining work and settle its parent when other Steps are leased, awaiting Approval, interrupted or timed out? How does it race with explicit cancellation and human resume?
- **Evidence:** #334 exposed a parent remaining `running` after final Step failure and restart; [#335](https://github.com/rluders/amaru/issues/335) records the reproduction. The predecessor stops on failure, but the accepted durable model preserves human waits and permits multiple held Steps.
- **Decision:** [accepted ADR-0063](adr/0063-terminal-execution-aggregation-and-failure-drain.md): drain a failed run, preserve human waits, let committed explicit cancellation take precedence, and aggregate atomically after all Steps end. Includes explicit pre-start completion transitions and a resume guard during drain.
- **Owner:** Ricardo Lüders. **Status:** closed; Ricardo Lüders explicitly approved ADR-0063 in the repository task conversation on 2026-11-12 ("Accept the proposed. Update and merge."); recorded in [PR #336](https://github.com/rluders/amaru/pull/336). Runtime implementation merged in [PR #337](https://github.com/rluders/amaru/pull/337) at `4f91807`; merged-result Linux `make check` passed. [Lifecycle evidence](../validation/m3/2026-11-12-linux-execution-aggregation.md) records the implemented scope and limits. #18/#191 stay open.

### Q61. Public Project scope and ambiguous secret names

- **Question:** where must public resource ownership be enforced before reads, mutations and command replay, and does a missing Project secret implicitly select an Organization secret with the same name?
- **Evidence:** internal Execution/Approval access is by ID; configuration layers have precedence but no Project ownership; no secrets port exists on the #18 integration base `007f694`. Existing Event filtering is scoped but does not authorize its caller. Source links and the full implementation/verification sequence are in [accepted ADR-0062](adr/0062-project-bound-public-operations-and-secret-resolution.md).
- **Decision:** explicit authorized Project operations around trusted internal stores, Project-selected configuration and exact secret visibility without fallback. Preserve ADR-0058 command namespaces. This adds no encrypted backend or multi-Organization support.
- **Owner:** Ricardo Lüders. **Status:** closed; explicitly approved in the repository task conversation on 2026-11-12 (see ADR-0062 Approval and [PR #330](https://github.com/rluders/amaru/pull/330)). [#191](https://github.com/rluders/amaru/issues/191) implementation and acceptance remain pending.

### Q71. Durable Evidence capture and authorized bundle reads

- **Question:** how do Usage/check/diff/log/workspace reports reach durable Evidence, and what Project/Organization access and read-consistency guarantee does one bundle query provide?
- **Evidence:** #19 head `0ff1ef010f258edca005ebb373b785c588ebc326` has a sequential Reader, explicit recorder gaps, Usage schemas without the Worker-result/coordinator/persistence path, and no public Evidence composition. See [accepted ADR-0069](adr/0069-durable-evidence-capture-and-authorized-bundle-reads.md) for exact source spans, alternatives, failure modes and review findings.
- **Decision:** Platform-owned capture, beginning with an end-to-end Usage slice; atomic completion/capture before acknowledgement; a scoped public service with one metadata read transaction and separately stated blob availability. M3 includes the headless authorized public read foundation and full test-Execution query; M4 connects real check/review producers and the user-facing audit walkthrough. Usage alone does not complete ART-002. The direction is accepted; the bounded internal Usage capture slice is implemented with [Linux evidence](../validation/m3/2026-11-13-linux-art-002-usage-capture.md). Public exposure, remaining recorders and consistent bundle reads remain unimplemented.
- **Owner:** Ricardo Lüders. **Status:** closed; explicitly approved in the repository task conversation on 2026-11-13 (America/Sao_Paulo): “You need to change the proposal to approved. Update, merge, and continue the orchestration.” Approval covers capture identity/direction, atomic completion/Usage/outbox before acknowledgement, scoped authorization, consistent metadata with separate blob availability and Usage-first sequencing. Public wire contracts and implementation remain separate reviewed work; late enrichment, unrelated proposals and milestone changes are not approved. See ADR-0069 Approval for scope and owner article page citations. Keep #124 and #19 open; no acceptance criterion is marked complete.

### Q60. Command idempotency conflicts and retention

- **Question:** what happens when a command key is reused with a different request, and when may deduplication records expire? [EXE-005 #157](https://github.com/rluders/amaru/issues/157) explicitly requires clarification before exposing the affected public contract.
- **Decision:** reject conflicting reuse; keep durable original outcomes with no automatic expiry in M3. Resolve production deletion and Organization isolation before their public exposure. Full scope, source evidence, alternatives and implementation follow-ups: [accepted ADR-0058](adr/0058-command-idempotency-conflicts-and-retention.md).
- **Owner:** Ricardo Lüders. **Status:** closed; explicitly approved in the repository task conversation on 2026-11-12 (see ADR-0058 Approval).

### Q55. Project key and Linked-repository placement
- **Question:** [ADR-0043](adr/0043-project-definitions-in-git-teams-and-operational-state-in-platform.md) keys a Project by repository but does not say how the key is derived, and does not say whether Linked repositories are committed definitions. Also open: what happens to a Team slug that committed definitions still reference when the Team is renamed or deleted.
- **Why it matters:** two clones, forks, renamed remotes and repositories without a remote must resolve to the right Project, and Executions must be attributable to it.
- **Evidence required:** a second clone against one Platform and a Cloud fetch at a commit (M3 validation, [ADR-0043](adr/0043-project-definitions-in-git-teams-and-operational-state-in-platform.md)); a review of the options in [AMARU_DIRECTORY §5.1](AMARU_DIRECTORY.md#51-project-key).
- **Decision:** normalized remote URL plus root commit, with a committed Project id as the fallback for repositories without a remote; Linked repositories are committed in `.amaru/repositories.yaml` with absolute paths kept in the Platform; Team slugs are immutable and guarded against deletion while referenced. Accepted by the product owner on 2026-10-26. → [ADR-0046](adr/0046-project-key-is-the-normalized-remote-plus-root-commit.md)

### Q56. What happens to a decided Approval and to a retried Step when Evidence changes
- **Question:** raised by [POLICY_AND_APPROVAL_SHAPES](POLICY_AND_APPROVAL_SHAPES.md) (WP-M1-04), which could not decide it from the ADRs.
  - [ADR-0036](adr/0036-approvals-bind-to-evidence-and-gate-work.md) invalidates **pending** Approvals when bound Evidence changes and keeps **decided** ones attached to what they saw. [DOMAIN_MODEL §4](DOMAIN_MODEL.md#4-key-relationships-and-rules) says an Approval "is void" when its subject changes. These differ for an `approved` record.
  - [ADR-0042](adr/0042-durable-execution-with-explicit-restart-semantics.md) retries an idempotent Step as a new Lease. [ADR-0006](adr/0006-human-authorization-for-consequential-actions.md) says an Approval authorizes one occurrence. It is unstated whether the retry reuses the original Approval, and how "first use of a secret" ([rule 12](../security/SECURITY_MODEL.md#baseline-rules)) is remembered afterwards.
- **Why it matters:** an approved push or pull request must neither run unapproved on changed content nor ask the human twice for the same occurrence after a crash.
- **Evidence required:** a crash-injection case on fakes (approved, then interrupted) and an agreed reading of DOMAIN_MODEL §4/§5.5.
- **Decision:** accepted by the product owner on 2026-10-26 → [ADR-0048](adr/0048-approval-reuse-uncovered-capabilities-and-policy-defaults.md). An `approved` or `rejected` record is immutable and never voided; validity is checked at use time against the evidence digest, and a changed digest means a new `requested` Approval with `replaces`; an Approval covers one occurrence (Step Execution id, Capability, resource) and an idempotent retry of it reuses the Approval while the digest is unchanged; secret first use is remembered per (Capability, secret name, Project). DOMAIN_MODEL §4 is reworded. Original recommendation: an `approved` record is immutable; validity is checked at use time against the evidence digest; an idempotent retry of the same occurrence reuses the Approval while the digest is unchanged; DOMAIN_MODEL §4 is reworded to match.
- **Unblocked:** Approval contract in WP-M2-01 and WP-M3-04.

### Q57. How does Policy treat a Capability no rule covers, and who is the requester of a triggered Execution
- **Question:** raised by [POLICY_AND_APPROVAL_SHAPES](POLICY_AND_APPROVAL_SHAPES.md) (WP-M1-04).
  - [ADR-0037](adr/0037-one-policy-evaluates-capabilities-grants-and-approvals.md) ends resolution with "anything else is denied" yet says missing authority parks the item (`needs_grant`) instead of failing. It is unstated whether an uncovered, non-approvable request is `deny` (Step `refused`) or a park, and how an explicit `deny` differs.
  - Webhooks, schedules and the delivery loop have no human requester. [ADR-0036](adr/0036-approvals-bind-to-evidence-and-gate-work.md) bars service accounts from approving and [ADR-0038](adr/0038-roles-teams-and-separation-of-duties.md) defines separation of duties against the initiator and the Agent's human sponsor, but nothing names the sponsor of a Trigger.
- **Why it matters:** the delivery loop must park, not stall or fail; separation of duties needs a defined initiator for unattended runs.
- **Evidence required:** a decision table (explicit deny, uncovered, approvable) reviewed with the loop's `needs_grant` phase; the Trigger principal and sponsor rule.
- **Decision:** accepted by the product owner on 2026-10-26 → [ADR-0048](adr/0048-approval-reuse-uncovered-capabilities-and-policy-defaults.md). Explicit `deny` gives reason `policy.explicit_deny` and the Step ends `refused`; uncovered and non-approvable gives `deny` with reason `policy.uncovered`, parked as `needs_grant` in the delivery loop; a Trigger is a `trigger` principal with a required human sponsor. Original recommendation: explicit `deny` refuses the Step; uncovered and non-approvable parks as `needs_grant` with decision `deny` recorded; a Trigger is a principal of kind `trigger` with a named human sponsor who is the initiator for separation of duties.
- **Unblocked:** Policy contract in WP-M2-01, Trigger shapes in WP-M7 and the delivery loop in WP-M3.

### Q58. Policy defaults versus the MVP never-merges rule, and what a Project may tighten
- **Question:** raised by [POLICY_AND_APPROVAL_SHAPES](POLICY_AND_APPROVAL_SHAPES.md) (WP-M1-04).
  - [Baseline rule 2](../security/SECURITY_MODEL.md#baseline-rules) says the Platform never merges pull requests in the MVP; rule 12 lists merging as `require_approval`. Is there a merge Capability in the MVP catalog at all?
  - Rule 12 does not name opening a pull request, which UC-1 gates on an approval. Is it a "write to an external tracker"?
  - [ADR-0039](adr/0039-configuration-scopes-and-resolution-order.md) lets lower scopes only tighten security-relevant keys, while Policy rules live at Organization scope ([AMARU_DIRECTORY §3.1](AMARU_DIRECTORY.md)). Which keys can Project configuration tighten, and is shorter retention "tighter"?
- **Why it matters:** the default list is a security baseline; its interpretation must not drift between contracts and code.
- **Evidence required:** product-owner reading of rules 2 and 12; review of the key table in [POLICY_AND_APPROVAL_SHAPES §8](POLICY_AND_APPROVAL_SHAPES.md#8-configuration).
- **Decision:** accepted by the product owner on 2026-10-26 → [ADR-0048](adr/0048-approval-reuse-uncovered-capabilities-and-policy-defaults.md). No merge Capability in the MVP (`scm.pr.merge` reserved, default `deny`); `scm.pr.create` is `require_approval`; a Project may only add approval requirements, narrow allowlists, shorten retention and expiry, and make gates stricter. Original recommendation: no merge Capability in the MVP catalog (default `deny`, `require_approval` once added); treat opening a pull request as approvable; Project config may add approval requirements, narrow allowlists, shorten retention and expiry, and nothing else.
- **Unblocked:** default rule set and configuration contract in WP-M2-01.

### Q59. Open domain gaps left by WP-M3-01
- **Question:** the Step, Work Item and Work Package gaps listed in [DOMAIN_MODEL §5.2–5.3](DOMAIN_MODEL.md#5-lifecycles): resume of `interrupted` and `timed_out`, reopening `done`, the `<PROJECTKEY>` format, Work Package transitions, the assignee model, cross-Project dependencies and continuous dependency checks.
- **Decision:** decided by Claude under the product owner's delegation on 2026-10-27 ("I leave the human decisions for you"). `interrupted` and `timed_out` are resumed or abandoned by a human or a named Policy rule; `done` is reopened by a human with a reason; `<PROJECTKEY>` stays 2–10 `A–Z`/`0–9` starting with a letter; Work Package `planned → active → completed`, `cancelled` final, human-only; the owner is human and the assignee a typed `human|agent|team` reference when a feature needs it; cross-Project dependencies are rejected by the service layer; the dependency check stays start-only with a visible Event on regression (not built). Amends ADR-0042 and ADR-0044 (dated amendments).
- **Not decided:** the dispositions of `hook`, `trust`, `grant`, `settings` and `playbook` ([ADR-0049](adr/0049-adapt-the-prototype-domain-and-ports-into-services-platform.md)); they depend on the Policy and Approval work.
- **Unblocked:** Execution recovery and the Work store.

A new question is added here with **why it matters**, **evidence required** and **what it blocks**, and is closed by an ADR.

## Validation register

Decisions that rest on assumptions name how they are checked. Each check is a roadmap task; a failed check reopens the decision through a superseding ADR.

| ID | Assumption | Decision | Checked at | If false |
|---|---|---|---|---|
| A1 | prototype Runtime components can be adapted faster than reimplemented. | [ADR-0011](adr/0011-platform-adapted-from-earlier-internal-runtime.md) | M3 (first migration ADR) | Reimplement the coordinator with prototype tests as specification. |
| A2 | A bundled, supervised PostgreSQL works without admin rights on Windows, macOS and Linux and survives crashes and upgrades. | [ADR-0015](adr/0015-postgresql-is-the-only-database-bundled-in-compact-installs.md) | M1 spike | Install PostgreSQL as an installer-managed service (one-time admin consent, the user operates nothing) on the affected OS, through a superseding ADR ([Q30](#q30-fallback-if-bundled-postgresql-fails)). |
| A3 | Users accept a browser UI for the local MVP. | [ADR-0010](adr/0010-local-mvp-client-is-a-web-ui.md) | M4 validation | Bring Desktop (M8) forward. |
| A4 | The earlier prototype design system can be reused with modest change. | [ADR-0010](adr/0010-local-mvp-client-is-a-web-ui.md) | M4 | Rebuild components on shadcn directly. |
| A5 | Outbound pull Workers, run inside an interactive session, satisfy Windows/UE5 use cases. | [ADR-0024](adr/0024-remote-worker-registration-identity-and-delivery.md) | M5 UE5 pilot | Add a session-broker design or keep a person at the machine. |
| A6 | A single manifest with targeted components is manageable for plugin authors. | [ADR-0012](adr/0012-plugin-package-with-targeted-components.md) | M6 example plugins | Allow multi-package plugins with a parent manifest. |
| A7 | Licensing permits moving MIT prototype code into Amaru. | [ADR-0026](adr/0026-fair-code-community-license-with-commercial-licensing.md) | **Resolved 2026-10-25**: sole copyright holder consents; no third-party authors in either repository. | — |
| A8 | Unreal MCP servers expose enough editor functionality for useful agent work. | [ADR-0035](adr/0035-agents-run-beside-environment-hosted-tools.md) | M5 UE5 pilot | Fall back to command-line engine Capabilities (build, test, commandlets). |
| A9 | Embedded NATS JetStream fits compact installs (footprint, Windows file locking). | [ADR-0016](adr/0016-nats-jetstream-message-bus-embedded-in-compact-installs.md) | M1 spike | Replace the embedded bus in compact mode with an in-process implementation of the `Bus` port. |
| A10 | Javy-built QuickJS Wasm in a separate plugin-host process performs well enough for plugin `logic` (cold start < 50 ms, memory cap enforced, crash isolated), and Javy keeps supporting WASI-free modules. | [ADR-0040](adr/0040-plugin-logic-runs-in-a-separate-plugin-host-process-built-with-javy.md) | M6 spike | Move heavy logic to `worker-adapter` components; revisit the toolchain or runtime. |
| A11 | The name "Amaru" is clear for use as a trademark. | [Q34](#q34-product-name-and-trademark) | Before the first public release (owner task, WP-M1-01) | Rename through an ADR before any public release. **Status 2026-10-26: accepted by the product owner after review (no rename); no register search was performed.** A preliminary public-source search found no register result (registers not searchable by the agent) and found other software named Amaru, one in developer tooling for AI agents: [name search](investigations/2026-10-26-amaru-name-search.md). |
| A12 | `embedded-postgres` v2, built mainly for tests, works as a production supervisor with `LocalProvider` over bundled binaries. | [Q28](#q28-postgresql-supervisor-library) | M1 spike | In-house supervisor of the same bundled binaries (start, health, stop, kill on owner death). |
| A13 | Container start-up per Lease is cheap relative to Step time. | [ADR-0041](adr/0041-isolation-tiers-for-plugins-providers-and-steps.md) | M5 | A per-Execution warm pool within one Organization, through a new ADR. |
| A14 | The initial numeric targets (Lease and heartbeat, timeouts, slots, replay window, latency, scale, retention) fit real use. | [Q43](#q43-retention-and-redaction-defaults), [Q44](#q44-initial-numeric-operating-targets) | The milestone named per target in [NFRs](../product/NON_FUNCTIONAL_REQUIREMENTS.md) | Change the number in the NFR document with its evidence; the requirement stays. |
| A15 | The compact installer increment stays ≤ 120 MB per OS and idle memory ≤ 300 MB. | [ADR-0015](adr/0015-postgresql-is-the-only-database-bundled-in-compact-installs.md), [ADR-0016](adr/0016-nats-jetstream-message-bus-embedded-in-compact-installs.md) | M1 spike | Trim the bundled PostgreSQL build (drop unused extensions and locales); if that is not enough, raise the budget in NFR-34 with evidence. |

## Validation spikes

Spikes no longer choose technologies; they validate accepted decisions. Each ends with a short report in `docs/architecture/investigations/` (created with the first report) and, if a check fails, a superseding ADR.

1. **M1 — storage and execution**: bundled PostgreSQL + embedded NATS + own state machine run the [representative Workflow](ARCHITECTURE.md#15-representative-workflow-execution) with a forced crash in each Step state on three OSes ([ADR-0042](adr/0042-durable-execution-with-explicit-restart-semantics.md), [ADR-0015](adr/0015-postgresql-is-the-only-database-bundled-in-compact-installs.md), [ADR-0016](adr/0016-nats-jetstream-message-bus-embedded-in-compact-installs.md)).
2. **M4: local Web authentication** security review ([ADR-0034](adr/0034-local-web-client-authentication-with-launch-code-and-cookie.md)) and usage capture from agent CLIs ([ADR-0033](adr/0033-usage-and-cost-telemetry-model.md)).
3. **M5 — remote Worker and UE5 pilot**: second machine, forced disconnects, Windows process trees, MCP gateway on a Windows VM ([ADR-0024](adr/0024-remote-worker-registration-identity-and-delivery.md), [ADR-0029](adr/0029-worker-protocol-over-websocket-and-protobuf.md), [ADR-0035](adr/0035-agents-run-beside-environment-hosted-tools.md)).
4. **M6 — plugin sandbox and signing** ([ADR-0040](adr/0040-plugin-logic-runs-in-a-separate-plugin-host-process-built-with-javy.md), [ADR-0041](adr/0041-isolation-tiers-for-plugins-providers-and-steps.md), [ADR-0021](adr/0021-plugin-packaging-signing-permissions-and-compatibility.md)).
5. **M7 — upgrade and restore drill**, OIDC ([ADR-0023](adr/0023-self-hosted-oci-image-atlas-migrations-operator-owned-backup.md), [ADR-0028](adr/0028-identity-local-accounts-oidc-and-opaque-tokens.md)).
6. **M8 — Tauri sidecar, signing and updater** ([ADR-0018](adr/0018-desktop-shell-is-tauri-v2.md)).
7. **M9 — cross-tenant isolation test** ([ADR-0022](adr/0022-cloud-tenancy-row-level-isolation-by-organization.md)).

## Closed
### Q74. Runtime and Host machine-identity enrollment and proof of possession

- **Question:** how do Runtime and Execution Hosts mutually authenticate operational sessions using locally generated machine keys bound to the correct mode-specific authority (Platform-managed registration or standalone Runtime-local registration), prove possession to their peer, rotate keys and recover from compromise without making Platform a synchronous Host-session broker? In particular, how does a Host authenticate the Runtime endpoint before sending proof or receiving an Assignment/secret?
- **Existing decisions:** ADR-0024 defines one-time Host enrollment and Ed25519 challenge identity for the former Worker-to-Platform topology. ADR-0082 assigns live Host sessions to Runtime. ADR-0095 governs Platform-managed Runtime/Host registration and trust projections. Accepted ADR-0109 partially amends ADR-0095 for standalone mode: the local operator authorizes Worker enrollment and standalone Runtime owns its local Worker trust lifecycle. Accepted ADR-0096 defines the mode-specific enrollment and proof-of-possession semantics. ADR-0092 keeps Platform envelope-signing keys separate from machine-identity keys.
- **Decision:** accept ADR-0096. Managed mode uses Platform-issued registration-bound one-time enrollment and trust projections; standalone mode uses explicit local-operator approval and Runtime-local Worker registration/trust. Runtime and Worker identities remain distinct, locally generated Ed25519 keys prove possession through purpose/issuer/audience/mode-bound challenges, and key rotation/revocation fail closed. Enrollment authority never moves to the Worker itself.
- **Remaining work:** exact wire schemas, transport/peer authentication, numeric TTL/overlap values and conformance tests remain under Q76. Runtime/Platform integration must fault-test replay rejection, rotation, revocation, freshness and reconnect.
- **Status:** closed by delegated ADR acceptance on 2026-12-20.

### Q84. Broker-neutral ecosystem event integration

- **Question:** how should durable asynchronous events be integrated across products without making an external broker a prerequisite for standalone Runtime?
- **Existing decisions:** ADR-0016 assigns NATS JetStream to Platform messaging; ADR-0088 separates Runtime Host delivery; ADR-0079 defines durable Runtime outbox and Platform receipts.
- **Decision:** accept ADR-0106. Event contracts and durability/idempotency/ordering semantics are broker-neutral and outbox/inbox-backed. Platform may continue using NATS for its own infrastructure; standalone Runtime must not require an external broker. Transport selection for each cross-product boundary remains Q76.
- **Status:** closed by delegated ADR acceptance on 2026-12-20; transport and per-boundary deployment details remain open under Q76.

### Q72. Project journal storage and cursor ownership across Platform/Runtime boundary

- **Question:** how can the Platform retain one authoritative per-Project journal and WebSocket replay cursor when Runtime owns live Execution state and operational Event source sequences, without a foreign key or transaction crossing product databases?
- **Existing decisions:** ADR-0074 defines one Project journal cursor and originally commits Execution Events in the same transaction as Execution state. ADR-0077/0087 move durable Execution to Runtime. ADR-0079 requires Runtime outbox reporting and Platform-owned journal ingestion with a Platform receipt; it explicitly requires decoupling the Project journal from Runtime-private Execution Event storage.
- **Decision:** accept ADR-0098. Platform-native Project mutations retain same-transaction journal writes. Runtime facts enter only through the authenticated, idempotent ADR-0079 report/receipt handoff; Platform assigns Project cursor values in its own ingestion transaction. No cross-product foreign key or shared transaction is permitted.
- **Remaining work:** source identity, report-to-cursor mapping, replay schema and migration/conformance tests remain implementation work; public Event projection/allowlist remains tracked by Q78.
- **Status:** closed by delegated ADR acceptance on 2026-12-20.

### Q75. Runtime report-stream identity and gap scope

- **Question:** what is the scope of `ExecutionResultReport.payload.sourceStreamId` and its `sourceSequence`, and what should Platform do when a report-stream sequence is missing?
- **Existing decisions:** ADR-0079 requires stable report identity, source ordering and idempotent outbox delivery. ADR-0098/0099 separate report-level ordering from per-Execution Event ordering and Evidence `seq`.
- **Decision:** accept ADR-0100. Each Execution owns one durable report stream with a stable ID and contiguous report-level sequence; gaps block only later reports for that Execution. Event-level sequence remains independent. Exact duplicates replay the original receipt; conflicting fingerprints fail permanently.
- **Remaining work:** transport, retention, retry/backoff numbers and conformance tests remain implementation/contract work.
- **Status:** closed by delegated ADR acceptance on 2026-12-20.

### Q77. Runtime audience selection and dispatch routing

- **Question:** when one Platform governs multiple registered Runtime instances, how is the target Runtime selected for a Project/Execution Dispatch, and which inputs are authoritative for that selection?
- **Existing decisions:** ADR-0093 requires every signed Execution Dispatch to bind one exact Runtime audience; ADR-0095 defines Platform-owned Runtime registrations and Organization scope. Runtime owns Host selection, Assignment and Lease scheduling, not Platform-side Runtime placement.
- **Decision:** accept ADR-0101. Platform uses explicit Project-to-Runtime placement when configured, otherwise the Organization default; it validates eligibility and signs the exact Runtime audience into Execution Dispatch. No dynamic capacity scheduler or silent rerouting is introduced. Pre-consumption reassignment revokes and reissues; post-consumption recovery creates a new Execution with explicit lineage.
- **Remaining work:** placement schema, operator UX, delivery retry and conformance tests remain implementation work.
- **Status:** closed by delegated ADR acceptance on 2026-12-20.

### Q88. Runtime deployment and container execution baseline

- **Question:** how do standalone Runtime operation, Platform fleet governance, local container execution and optional remote Environment Workers compose without making Platform or a Worker mandatory?
- **Existing decisions:** accepted ADR-0077 defines product authority; accepted ADR-0082 assigns live Host coordination and Assignment/Lease ownership to Runtime. Amaru Light currently has Podman/Docker provider code for its bot/container runner, while agent CLI turns are spawned as child processes through src/process.rs. The target moves per-Assignment execution into containers; #270 adds optional remote Host capacity to that model.
- **Owner answer:** standalone Runtime remains independently operable; local per-Assignment container execution is the default with Podman preferred and Docker/compatible providers supported; remote Environment Workers are optional and do not require Platform.
- **Decision:** accept ADR-0109. Keep Platform fleet governance distinct from one Runtime coordinating local execution and optional remote Workers. Container isolation/provider implementation and conformance remain required work.
- **Status:** closed by explicit product-owner decisions on 2026-12-20; implementation and provider/isolation conformance remain outstanding.

### Q89. Standalone Runtime remote Worker trust and Assignment authority

- **Question:** can a remote Environment Worker be enrolled and authorized by a standalone Runtime without Platform, and if so, what local trust bootstrap, machine identity, revocation, Assignment authorization and recovery contracts apply?
- **Existing decisions:** ADR-0082 assigns live Host sessions, Assignments and Leases to Runtime and administrative enrollment/trust to Platform. ADR-0095/0096 define Platform-owned Runtime/Host registration and machine identity for the managed ecosystem. Worker v2 Assignment currently binds authority to Platform Dispatch and Authorization Context.
- **Resolution:** accepted ADR-0109 and ADR-0110 establish the Platform-free trust/authorization owner and mode-specific Assignment authority: standalone Runtime is the local trust authority after explicit operator approval. The current Worker v2 managed-mode contract requires a separately discriminated standalone authority variant; its exact wire representation and peer/enrollment protocol are implementation/contract work under Q76, not unresolved product decisions.
- **Owner answer:** “A, sem dúvida”: standalone Runtime must support remote Environment Workers without requiring Platform.
- **Decision:** accept ADR-0109 and ADR-0110. In standalone mode, the local operator explicitly approves Worker enrollment; each Worker has its own bounded identity/credentials; Runtime owns authorization, revocation, connectivity, Assignment/Lease dispatch and recovery. In Platform-managed mode, Platform may govern administrative enrollment and organizational trust, while Runtime retains live execution authority. Both modes preserve the same bounded Assignment/Lease semantics. Exact enrollment handshake, credential lifecycle and wire schemas remain implementation/contract work under Q76.
- **Status:** closed by explicit product-owner decision on 2026-12-20; protocol, security and conformance implementation remain outstanding.


### Q87. Runtime persistence engine compatibility

- **Question:** how can Runtime preserve durable Execution, outbox, idempotency, Lease/fencing and restart semantics while retaining SQLite as a first-class standalone backend and supporting PostgreSQL as an operator-selected alternative?
- **Existing decisions:** ADR-0042/0044 define durability and restart guarantees. ADR-0087 assigns the durable state machine to Runtime. Amaru Light's standalone persistence path is SQLite.
- **Owner answer:** SQLite remains the first-class Runtime persistence backend; PostgreSQL is an optional operator-selected substitute.
- **Decision:** Accept ADR-0108. Preserve ADR-0087's Runtime ownership, independent persistence boundary and all durability, transaction/outbox, idempotency, Lease/fencing, timer, restart and no-unsafe-replay guarantees. Require both adapters to pass the same semantic conformance suite; no forced engine migration.
- **Status:** closed by explicit product-owner decision on 2026-12-20; implementation and cross-engine conformance validation remain pending.
### Q67. Platform process readiness and shutdown ownership
- **Question:** should Lane supervise the first production Platform process, and which owner keeps storage/messaging alive while HTTP, embedded Worker and background work stop?
- **Owner answer:** “Proposal at PR #358 is approved.”
- **Decision:** use one Lane v2.1.0 lifecycle owner at the Platform composition root with completion-based startup readiness, explicit storage/messaging/resource ownership, bounded cancellation and join, pre-bound HTTP/Auth/discovery ownership, and secret-safe diagnostics. Preserve Coordinator and Worker business lifecycle semantics. → [ADR-0068](adr/0068-platform-process-readiness-and-bounded-shutdown.md)
- **Status:** closed by explicit owner approval on 2026-11-13; implementation and production failure-matrix validation remain pending under #18/M3. No milestone exit claim.

### Q1. Durable workflow technology
- **Question:** Keep a hand-written durable state machine (the prototype's model), or adopt a durable execution engine (Temporal, Restate, DBOS, Hatchet, a database-backed queue)?
- **Owner answer:** "Temporal is way too overpower, let's use Postgres."
- **Decision:** Amaru's own durable state machine, adapted from the prototype, persisted in PostgreSQL with timers, Approval waits, idempotency keys and a transactional outbox. → [ADR-0014](adr/0014-durable-execution-on-own-state-machine-over-postgres.md), superseded by [ADR-0042](adr/0042-durable-execution-with-explicit-restart-semantics.md) (restart rule only, [Q26](#q26-restart-semantics-for-non-resumable-steps))

### Q2. Queue and messaging strategy
- **Question:** Does the Platform need a message broker or a database-backed work queue, and from which deployment onward?
- **Owner answer:** "NATS, 'cause it can handle idempotency easily and have nice performance and scalability." In the closing session the owner chose NATS from day one, embedded in compact installs.
- **Decision:** NATS JetStream in every deployment, embedded in-process for compact/single-node, external cluster for multi-instance. PostgreSQL stays the source of truth (outbox → JetStream with `Nats-Msg-Id`; idempotent consumers; leases in PostgreSQL). → [ADR-0016](adr/0016-nats-jetstream-message-bus-embedded-in-compact-installs.md)
- **Note:** JetStream dedup is limited to a time window (default 2 minutes), so end-to-end idempotency still relies on PostgreSQL keys; this is part of the decision, not a reservation.

### Q3. Database and persistence strategy
- **Question:** Which storage per deployment: files, SQLite, PostgreSQL? One engine or adapters?
- **Owner answer:** "Postgres." In the closing session the owner chose a bundled PostgreSQL for compact installs.
- **Decision:** PostgreSQL is the only engine; compact installs ship pinned PostgreSQL binaries supervised by the Platform. NFR-34 restated as "no service the user installs or operates". → [ADR-0015](adr/0015-postgresql-is-the-only-database-bundled-in-compact-installs.md)

### Q4. Artifact and object-storage strategy
- **Question:** Where do generated and remote Artifacts live, and how are large outputs from remote Workers transferred?
- **Owner answer:** "RustFS is a good alternative, 'cause it can handle artifacts versions/history."
- **Decision:** Content-addressed `ArtifactStore` with versions/history in PostgreSQL; filesystem adapter for compact, S3-compatible adapter with **RustFS** as the reference backend (bucket versioning on) for self-hosted and Cloud; resumable uploads. → [ADR-0017](adr/0017-content-addressed-artifact-store-filesystem-or-s3.md)
- **Where the answer was refined:** RustFS is not mandatory in compact installs (NFR-34) and history is owned by the Platform so it does not depend on one product's versioning; RustFS GA (1.0, Apache-2.0) and MinIO's end of maintenance were verified on 2026-10-25.

### Q5. Desktop framework
- **Question:** Tauri v2, Electron, Wails, or Web-only?
- **Owner answer:** "Tauri v2 seems pretty mature, Electron is terrible and Wails is too immature."
- **Decision:** Tauri v2 thin shell with the Platform as sidecar, at M8. → [ADR-0018](adr/0018-desktop-shell-is-tauri-v2.md)

### Q6. Plugin sandboxing and execution isolation
- **Question:** How are plugin code and Provider processes isolated?
- **Owner answer:** "I would say, WebAssembly is a good stuff, and server deployments could be even better."
- **Decision:** Fixed tiers per target: `ui` in sandboxed iframes, `logic` in Wasm, adapters and Providers as separate processes, server/Cloud Steps in rootless per-Step containers never mixing Organizations. → [ADR-0019](adr/0019-isolation-tiers-for-plugins-and-providers.md), superseded by [ADR-0041](adr/0041-isolation-tiers-for-plugins-providers-and-steps.md) ([Q23](#q23-where-plugin-logic-executes), [Q25](#q25-container-granularity-and-environment-sandbox-class))

### Q7. Plugin distribution, signing, permissions and compatibility
- **Question:** How are plugins packaged, signed, discovered, granted permissions and checked for compatibility?
- **Owner answer:** "SDK + API versioning. Not sure, we need to investigate."
- **Decision:** `amaru.plugin/v1` manifest with `engines` ranges (API major + SDK major) and declared permissions granted per Organization; packages distributed as OCI artifacts or files; cosign signatures (keyless or private PKI, offline verification); unsigned only in developer mode. → [ADR-0021](adr/0021-plugin-packaging-signing-permissions-and-compatibility.md)

### Q8. Cloud tenant isolation
- **Question:** Tenancy model and isolation of secrets and Artifacts.
- **Owner answer:** "Row-level isolation. Every tenant has its own Workspace with multiple projects, this is how we scope secrets and artifacts."
- **Decision:** Shared Platform and PostgreSQL with RLS by `organization_id` plus app-level scoping; per-Organization envelope keys and artifact prefixes; single-tenant vendor Worker leases. The owner's "Workspace" is the glossary's **Organization** (term confirmed in the closing session). → [ADR-0022](adr/0022-cloud-tenancy-row-level-isolation-by-organization.md)

### Q9. Self-hosted installation, upgrades, backup and recovery
- **Question:** What does an operator install, and how are upgrades, migrations, backup and restore done?
- **Owner answer:** "Container image. We use database migration tool (Atlas), and the rest is responsibility of the person that handles the self-host."
- **Decision:** One OCI image (Platform + `worker` subcommand), reference compose; migrations authored with Atlas Community Edition, embedded and applied by the Platform; forward-only with expand/contract; backup/restore owned by the operator with documented scope. → [ADR-0023](adr/0023-self-hosted-oci-image-atlas-migrations-operator-owned-backup.md)

### Q10. Remote execution environments
- **Question:** How do remote Workers register, authenticate, obtain the project revision, receive secrets, run interactive tools and report back?
- **Owner answer:** "VMs and remote machines need to be registered by workspace or projects, configuration should be provided manually by user. You can spike and decide the best approach here."
- **Decision:** Manual registration per Organization (optionally per Project) with one-time enrollment tokens and Ed25519 Worker keys; Git checkout at commit SHA; per-Lease in-memory secrets; Worker inside the interactive session; Job Objects on Windows. → [ADR-0024](adr/0024-remote-worker-registration-identity-and-delivery.md)

### Q11. API compatibility and versioning
- **Question:** Versioning of the API, SDK, provider and Worker protocols; event transport for remote clients.
- **Owner answer:** "Additive only changes, breaking changes introduce new version. Propose other versioning for the rest."
- **Decision:** `/v1` additive-only, breaking → new major with 12-month overlap; `amaru.<kind>/vN` schemas; Protobuf `amaru.<kind>.vN` with `buf breaking`; handshake negotiation; semver SDKs; WebSocket event stream with resumable cursor. → [ADR-0025](adr/0025-api-and-protocol-versioning-policy.md)

### Q12. Licensing and commercial boundaries
- **Question:** Community license and commercial boundary.
- **Owner answer:** "Fair-code usage from draft Amaru Community License 1.0."
- **Decision:** Platform under the Amaru Community License 1.0 (fair-code, source-available) with separate commercial licensing; contracts and SDKs under Apache-2.0; CLA for contributions; prototype code reusable (sole copyright holder). The LICENSE text, legal review and trademark search are roadmap tasks owned by the product owner (legal review dropped 2026-10-26, [WP-M1-01](WORK_PACKAGES.md#wp-m1-01-license-texts-in-effect)). → [ADR-0026](adr/0026-fair-code-community-license-with-commercial-licensing.md)

### Q13. Project metadata location
- **Question:** Where does Amaru keep per-Project state?
- **Owner answer:** "You can choose the best approach, don't need to keep compatibility with the prototype."
- **Decision:** Definitions committed under `.amaru/`; operational state (including Work Items) in the Platform; Executions record the definition revision. → [ADR-0027](adr/0027-project-definitions-in-git-operational-state-in-platform.md), superseded by [ADR-0043](adr/0043-project-definitions-in-git-teams-and-operational-state-in-platform.md) (Teams only, [Q27](#q27-where-teams-live))

### Q14. Sandbox for TypeScript plugin logic
- **Question:** How does plugin `logic` run?
- **Owner answer:** "Pick up the most secure option."
- **Decision:** QuickJS compiled to WebAssembly, run by wazero with Amaru-only host functions, no WASI filesystem/network, memory and CPU limits. → [ADR-0020](adr/0020-plugin-logic-runs-in-quickjs-on-wazero.md), superseded by [ADR-0040](adr/0040-plugin-logic-runs-in-a-separate-plugin-host-process-built-with-javy.md) ([Q23](#q23-where-plugin-logic-executes), [Q24](#q24-plugin-logic-build-toolchain))

### Q15. Identity and authentication model
- **Question:** Local accounts vs OIDC, machine identities, sessions, Desktop with several Instances.
- **Owner answer:** "Pick up the best approach."
- **Decision:** Local accounts (argon2id) + OIDC for self-hosted, OIDC only in Cloud; server-side browser sessions; PKCE/device flow for Desktop and CLI with keychain storage; Worker keys and hashed, revocable service tokens; no long-lived JWTs. → [ADR-0028](adr/0028-identity-local-accounts-oidc-and-opaque-tokens.md)

### Q16. Worker protocol transport
- **Question:** Which transport carries the Worker protocol?
- **Owner answer:** "Strong preference to use WebSocket with Protobuf (don't use gorilla/websocket here, it is deprecated)."
- **Decision:** Protobuf frames over WebSocket via `github.com/coder/websocket`, application-level acks and resumption, large payloads over HTTP. → [ADR-0029](adr/0029-worker-protocol-over-websocket-and-protobuf.md)
- **Note:** `gorilla/websocket` is not formally deprecated; it is low-activity (last release v1.5.3, 2024-06, verified 2026-10-25). It stays excluded.

### Q17. Knowledge scope and retrieval
- **Question:** What Amaru indexes as Knowledge, lexical vs semantic, where the index lives.
- **Owner answer:** "Your choice. I don't know."
- **Decision:** Committed Markdown docs, ADRs, Skills, Playbooks, Artifact notes and `.amaru/` definitions (not source code); lexical PostgreSQL full-text search per Project; semantic retrieval only if evaluation proves lexical insufficient, opt-in per Organization. → [ADR-0030](adr/0030-knowledge-is-lexically-indexed-project-documentation.md)

### Q18. Future of the Obsidian plugin
- **Question:** Retire, keep as prototype-only, or rebuild as an Amaru integration?
- **Owner answer:** "Obsidian plugin is retired."
- **Decision:** Retired; no Amaru Obsidian client; FEAT-CLI-013 dropped. → [ADR-0031](adr/0031-obsidian-plugin-is-retired.md)

### Q19. Migration source branch
- **Question:** Which commit of the earlier implementation is the migration baseline?
- **Owner answer:** The development branch that holds the latest commit (verified: well ahead of the default branch, nothing behind it).
- **Decision:** Baseline is one pinned commit of that branch; prototype findings F-27, F-39, F-40, F-41 become Amaru acceptance tests instead of the prototype prerequisites. → [ADR-0032](adr/0032-migration-baseline-is-a-pinned-commit.md)

### Q20. Cost and usage telemetry model
- **Question:** How usage and cost are captured, how unknowns are represented and how cost is attributed.
- **Owner answer:** "You can decide."
- **Decision:** Usage records per Step Execution with nullable values and `reported`/`estimated`/`unknown` provenance, versioned price table, roll-up to Work Items including failed attempts. → [ADR-0033](adr/0033-usage-and-cost-telemetry-model.md)

### Q21. Local Web client authentication
- **Question:** How a browser tab authenticates to the loopback Platform safely.
- **Owner answer:** "You can decide."
- **Decision:** One-time launch code exchanged for an HttpOnly SameSite=Strict session cookie; Host allowlist against DNS rebinding; Origin and CSRF checks; per-OS-user instance. → [ADR-0034](adr/0034-local-web-client-authentication-with-launch-code-and-cookie.md)

### Q22. Agent placement relative to Environment-hosted tools
- **Question:** Does the agent run on the Worker next to the tools, or elsewhere with MCP proxied?
- **Owner answer:** "You can decide."
- **Decision:** On the Worker, beside the tools, behind a Worker-side MCP gateway that enforces Policy and audits calls; editor Environments leased exclusively. Epic's UE 5.8 MCP plugin is loopback-only and unauthenticated (verified 2026-10-25). → [ADR-0035](adr/0035-agents-run-beside-environment-hosted-tools.md)

### Carried over from the prototype
These came from the earlier implementation's roadmap. No product-owner answer was recorded; they were resolved under the session's delegation.

### W1. Approval model
- **Question:** Who approves, how an Approval relates to Work Item status, what Evidence it binds to (prototype Q2).
- **Decision:** Human-only, role-authorized Approvals bound to specific Evidence, invalidated when Evidence changes; Work Item "awaiting approval" is derived. → [ADR-0036](adr/0036-approvals-bind-to-evidence-and-gate-work.md)

### W2. Capability permission model
- **Question:** How requested Capabilities, Grants and Approvals form one Policy (prototype GAP-09).
- **Decision:** One Policy function returning allow / require_approval / deny; requests are never authority; deny wins; missing authority parks the item. → [ADR-0037](adr/0037-one-policy-evaluates-capabilities-grants-and-approvals.md)

### W3. Teams
- **Question:** Roles and enforced separation of duties across humans and Agents (prototype ADR-019).
- **Decision:** Fixed Organization roles, Teams of humans and Agents, per-gate separation of duties, required reviewer Teams; Agents never approve. → [ADR-0038](adr/0038-roles-teams-and-separation-of-duties.md)

### W4. Configuration scopes
- **Question:** Which settings are deployment, Organization, user or Project level, and the resolution order (prototype Q8).
- **Decision:** Deployment < Organization < Project (`.amaru/config.yaml`) < user preferences, with locks from higher scopes and no secrets in Project configuration. → [ADR-0039](adr/0039-configuration-scopes-and-resolution-order.md)

### Second pass (2026-10-25)
Implicit questions found in the planning documents during the second sweep. The owner delegated each one in the planning prompt ("make the most defensible decision"), and Claude decided them. Each entry gives the question, the decision and where the decision now lives.

### Q23. Where plugin logic executes
- **Question:** ADR-0019 and ADR-0020 ran Wasm `logic` inside the Platform, but ADR-0009, the security model, NFR-18 and the PRD said plugin hosts are always separate processes. Which one holds?
- **Decision:** A separate `amaru plugin-host` process, one per Organization, supervised by the Platform. Native or third-party code never runs in the Platform. → [ADR-0040](adr/0040-plugin-logic-runs-in-a-separate-plugin-host-process-built-with-javy.md), [ADR-0041](adr/0041-isolation-tiers-for-plugins-providers-and-steps.md)

### Q24. Plugin logic build toolchain
- **Question:** Javy or the Extism JS PDK? ADR-0020 deferred this to the M6 spike.
- **Decision:** Javy with an Amaru Javy plugin. It produces a module with no WASI imports and only Amaru host calls. The Extism JS PDK needs the Extism kernel ABI, which ADR-0020 already rejected (verified 2026-10-25). → [ADR-0040](adr/0040-plugin-logic-runs-in-a-separate-plugin-host-process-built-with-javy.md); validation A10

### Q25. Container granularity and Environment sandbox class
- **Question:** ADR-0019 said "per Step (or per Lease)". Who decides whether an Environment is sandboxed?
- **Decision:** One container per Lease (per Step attempt), never reused. The Environment sandbox class is `container` or `none`, set by an Owner or Admin. Default: `container` on servers and Cloud, `none` on workstations. Policy can require `container`. → [ADR-0041](adr/0041-isolation-tiers-for-plugins-providers-and-steps.md); validation A13

### Q26. Restart semantics for non-resumable Steps
- **Question:** ADR-0014 said these Steps "follow their retry Policy", but the resilience view says they end `interrupted`. Which applies?
- **Decision:** Waiting Steps keep waiting. Steps with a `Resumable` remote job resume. Idempotent Steps retry as a new Lease. Every other Step ends `interrupted` and is never re-run automatically. A lost Worker follows the same rule, so there is no separate `lost` state. → [ADR-0042](adr/0042-durable-execution-with-explicit-restart-semantics.md)

### Q27. Where Teams live
- **Question:** ADR-0027 committed Teams to Git, but ADR-0038 Teams gate Approvals. With Teams in Git, repository write access would grant approval authority.
- **Decision:** Teams are Organization-scoped Platform state. Definitions reference them by slug. → [ADR-0043](adr/0043-project-definitions-in-git-teams-and-operational-state-in-platform.md)

### Q28. PostgreSQL supervisor library
- **Question:** ADR-0015 deferred the choice between `embedded-postgres` and an in-house supervisor to the M1 spike.
- **Decision:** `fergusstrange/embedded-postgres` v2 (MIT, no third-party dependencies). It uses `LocalProvider` over the installer-bundled binaries, a persistent data directory, and its owner-pipe supervisor to stop PostgreSQL if the Platform dies (README verified 2026-10-25). Fallback: an in-house supervisor. → [TECHNOLOGY_BENCHMARK §3](TECHNOLOGY_BENCHMARK.md#3-persistence-and-object-storage), WP-M1-02; validation A12

### Q29. Compact PostgreSQL listener
- **Question:** ADR-0015 said "Unix socket or a random loopback port". Which one, on which OS?
- **Decision:** A Unix socket in the per-user state directory on Linux and macOS. On Windows, a random loopback port with a generated SCRAM password kept in the user-only state file. → [DATA_ARCHITECTURE §4](DATA_ARCHITECTURE.md#4-consistency-rules), [DEPLOYMENT](DEPLOYMENT.md)

### Q30. Fallback if bundled PostgreSQL fails
- **Question:** The roadmap named an installer-managed service as the fallback, while the register named a "documented prerequisite".
- **Decision:** One fallback: an installer-managed PostgreSQL service on the affected OS. It needs one-time admin consent and the user operates nothing. Adopting it requires a superseding ADR. → validation A2, [ROADMAP M1](ROADMAP.md#m1-decisions-and-spikes)

### Q31. TypeScript SDK generator
- **Question:** WP-M1-03 left the generator open.
- **Decision:** `openapi-typescript` with `openapi-fetch` (MIT, OpenAPI 3.1, runtime-free types; verified 2026-10-25). The event-stream client is hand-written on the generated types. → [TECHNOLOGY_BENCHMARK §8](TECHNOLOGY_BENCHMARK.md#contracts-typescript-sdk-generation), FEAT-API-003

### Q32. Provider protocol name and prototype compatibility
- **Question:** The glossary called the prototype's provider protocol a "candidate", and FEAT-CAP-003 asked for a decision on a compatibility shim.
- **Decision:** `amaru.provider/v1`, adapted from the prototype provider protocol in M2. No shim: prototype Providers are ported. → [GLOSSARY](../product/GLOSSARY.md), FEAT-CAP-003

### Q33. Contract versions before the first release
- **Question:** The roadmap kept the contract at `0.x` until M4, while ADR-0025 uses `/v1` with additive-only changes.
- **Decision:** The URL major is `/v1` from M2. The contract package stays `0.x` and may break until the Local MVP release. It becomes `1.0.0` at M4, and ADR-0025's additive-only rule applies from then on. → [ROADMAP M2](ROADMAP.md#m2-contracts-v0), WP-M1-03

### Q34. Product name and trademark
- **Question:** The name "Amaru" waits on a trademark search.
- **Decision:** The product is named Amaru. The search is an owner validation task before the first public release. A conflict leads to a rename through an ADR. Preliminary search 2026-10-26 (not a clearance; official registers not searched; overlaps found): [name search](investigations/2026-10-26-amaru-name-search.md). Product owner decided 2026-10-26: no issues, name kept. → validation A11, WP-M1-01

### Q35. Desktop sidecar bundling
- **Question:** ADR-0018 bundles the Platform as a sidecar, but the architecture and client views called local supervision "optional".
- **Decision:** Desktop always bundles the sidecar and starts it only when the user runs a local Instance. A Desktop connected only to remote Instances never starts it. → [ARCHITECTURE §5](ARCHITECTURE.md#5-desktop-and-web-clients), [CLIENTS §3](CLIENTS.md#3-desktop-client-m8)

### Q36. Approval as a Step type or a Step state
- **Question:** The domain model said human approvals are Steps, but it also had a Step state `awaiting_approval`.
- **Decision:** Both, with distinct roles. `approval` is a Step type. `awaiting_approval` is the single waiting state, used both by Approval Steps and by Policy-required approvals before any Step starts. → [DOMAIN_MODEL §5.2](DOMAIN_MODEL.md#52-step-execution)

### Q37. Work Item identifiers
- **Question:** How are Work Items identified across Projects and Instances (FEAT-WRK-001 risk)?
- **Decision:** A ULID internally and a display key `<PROJECTKEY>-<n>` unique per Instance. Links across Instances use the Instance URL plus the ULID. → [DOMAIN_MODEL §3](DOMAIN_MODEL.md#3-entities-and-responsibilities), FEAT-WRK-001

### Q38. Workflow version storage, two clones and Cloud
- **Question:** Where are old Workflow versions kept once definitions live in Git? How do two clones and Cloud read them?
- **Decision:**
  - Versions are the Git history of `.amaru/`.
  - Each Execution stores the commit SHA, the content hash and an immutable snapshot of the definitions it ran, so resuming never depends on Git.
  - A Project is keyed by repository, and each Execution records which clone ran it.
  - Cloud fetches definitions at a commit.
  → FEAT-WFL-002, [DATA_ARCHITECTURE §1](DATA_ARCHITECTURE.md#1-data-classes), WP-M1-05

### Q39. Evidence ordering
- **Question:** How is Evidence ordered across parallel branches and remote Workers (FEAT-WFL-006 risk)?
- **Decision:** By the per-Execution Event `seq` the Platform assigns, never by Worker clocks. → FEAT-WFL-006, [DOMAIN_MODEL §3](DOMAIN_MODEL.md#3-entities-and-responsibilities)

### Q40. Repository credential scope
- **Question:** What credential does a linked repository use (FEAT-PRJ-004 risk)?
- **Decision:** One scoped credential per repository: a GitHub App installation token or a per-repository deploy key. It is delivered per Lease and never stored on the Worker. Hosts without per-repository tokens fall back to a user token, and the fallback is flagged in Evidence. → FEAT-PRJ-004

### Q41. Agent identity
- **Question:** What identity does an Agent have (FEAT-AGT-005 risk "identity model")?
- **Decision:**
  - Agents are Organization principals without a login.
  - They act only through Executions and are attributed to a human sponsor.
  - They never hold credentials or an Organization role, and never approve.
  → [DOMAIN_MODEL §7](DOMAIN_MODEL.md#7-resolved-domain-questions), FEAT-AGT-005

### Q42. Default consequential actions
- **Question:** Which actions need an Approval by default (WP-M1-04 "consequential-action list")?
- **Decision:** Without a standing Grant, these return `require_approval`:
  - `git.push` to a shared remote
  - merging a pull request
  - deploys
  - writes to external trackers
  - egress outside the Organization allowlist
  - deleting files outside the worktree
  - installing or upgrading a plugin
  - a Capability's first use of a secret

  Only an Owner or Admin can lower these, by Grant. → [SECURITY_MODEL rule 12](../security/SECURITY_MODEL.md#baseline-rules)

### Q43. Retention and redaction defaults
- **Question:** The architecture said retention and redaction "must be designed before the MVP", and ADR-0017 and the data view disagreed on scope.
- **Decision:** Retention is an Organization Policy setting per data class. Defaults:
  - audit records: kept indefinitely (Cloud: at least 1 year)
  - logs: 30 days
  - intermediate Artifacts: 90 days
  - Artifacts referenced by an Approval or an accepted Work Item: kept while referenced
  - event replay window: 7 days compact, 30 days server and Cloud

  Per-Lease secret values are redacted on the Worker, then patterns are scanned again on the Platform. → [DATA_ARCHITECTURE §5](DATA_ARCHITECTURE.md#5-retention-and-redaction); validation A14

### Q44. Initial numeric operating targets
- **Question:** Several NFRs and resilience rules said "set later": Lease and heartbeat periods, reconcile interval, timeouts, slots, latency, scale, availability and installer size.
- **Decision:** Initial targets, each with the milestone that validates it:
  - heartbeat 10 s, Lease 30 s (M5)
  - reconcile 30 s
  - Step timeouts: agent 60 min, tool or check 30 min, Organization maximum 8 h
  - slots: global, per Project (default 2) and per Environment, checked before publish so fairness does not depend on JetStream
  - Step transition overhead p95 < 50 ms; local API p95 < 200 ms; first UI load < 2 s (M4)
  - 50 users, 20 Workers and 20 concurrent Steps per server instance (M7)
  - 99.9 % Cloud API availability (M9)
  - installer increment ≤ 120 MB, idle memory ≤ 300 MB (M1)
  → [NFRs](../product/NON_FUNCTIONAL_REQUIREMENTS.md), [RESILIENCE §2](RESILIENCE.md#2-requirements); validations A14, A15

### Q45. Local distribution form
- **Question:** The local release was described as "archive or installer".
- **Decision:** Signed per-OS archives from M4, with no admin rights needed. Native installers ship with Desktop at M8. → [DEPLOYMENT §2](DEPLOYMENT.md#2-operations), FEAT-OPS-001

### Q46. Local command-line scope and `amaru backup`
- **Question:** The CLI was planned for M7, but launch codes, migrations, backup and import are needed earlier. ADR-0023 says Amaru ships no backup system.
- **Decision:**
  - The Platform binary ships local operator subcommands from M3/M4: `open`, `migrate`, `backup`, `admin check`, `worker` and `plugin-host`.
  - FEAT-CLI-012 at M7 is the remote API client.
  - `amaru backup` is supported for compact installs only; server backup stays with the operator.
  → [DEPLOYMENT §4](DEPLOYMENT.md#4-resolved-deployment-points), FEAT-CLI-012

### Q47. Self-approval rule
- **Question:** FR-44 and FEAT-REV-007 said "an actor cannot approve its own work", while ADR-0038 makes this per gate.
- **Decision:** ADR-0038 applies:
  - The rule is configured per gate: the approver differs from the initiator and from the Agent's human sponsor.
  - Agents never approve.
  - The rule is disabled in single-user compact installs, and the disabling is recorded.
  → PRD FR-44, FEAT-REV-007

### Q48. External tracker items before Signals, and Artifact paths
- **Question:** FR-3 sent inbound tracker items to Signals, which are unscheduled (P2). FR-30 still spoke of project-relative Artifact paths.
- **Decision:**
  - Inbound tracker items create linked Work Items until Signals ship; after that they land as Signals for triage.
  - Artifacts are content-addressed. Output reaches the Project tree only through an explicit Step.
  → [PRD §13](../product/PRD.md#13-assumptions-risks-open-questions), FR-30

### Q49. Engine features versus P2 features
- **Question:** The Knowledge index, Approval expiry and schedules are treated as core in some views but are P2 in the catalog. Compensation was "later".
- **Decision:**
  - The engine supports Approval `expired` and timer rows from M3. Policy-configured expiry (FEAT-REV-008) and schedule triggers (FEAT-WFL-010) stay P2.
  - Knowledge references resolve by path at a commit until the index (FEAT-PRJ-007, P2) ships.
  - There is no saga compensation: failure edges route to explicit cleanup Steps.
  → [DOMAIN_MODEL §7](DOMAIN_MODEL.md#7-resolved-domain-questions), [RESILIENCE](RESILIENCE.md), PRD FR-14

### Q50. Secrets scope versus encryption key
- **Question:** "Per-Project and per-user" secrets in the security model and catalog seemed to contradict ADR-0022's per-Organization key.
- **Decision:** A secret is visible at Organization or Project scope, and every secret is encrypted with the per-Organization data key. User credentials for clients live in the OS keychain (ADR-0028), not in the secrets port. → [SECURITY_MODEL](../security/SECURITY_MODEL.md#trust-boundaries), FEAT-POL-007

### Q51. Unreal MCP server choice
- **Question:** FEAT-ENV-009 used a community server "only if" Epic's plugin is unavailable, which left the rule unclear.
- **Decision:** Epic's Unreal MCP plugin for engine versions that ship it (UE 5.8+). A community server only for older engine versions, behind the same Worker-side gateway. → [EXECUTION_ENVIRONMENTS §4](EXECUTION_ENVIRONMENTS.md#4-environment-hosted-tools-and-mcp)

### Q52. Skill context budget
- **Question:** FEAT-SKL-004 had no default budget, and its benefit was "hard to measure".
- **Decision:** 8,000 tokens of Skills and Knowledge per Agent Step by default, configurable per Agent. The benefit is measured as cost per accepted change from usage records (ADR-0033). → FEAT-SKL-004

### Q53. Shared UI package timing
- **Question:** The client view said package names are "indicative" and packages "may start inside `apps/web`".
- **Decision:** UI code starts inside `apps/web` at M4. `packages/app` and `packages/ui` are extracted at M8, when Desktop is their second consumer. → [CLIENTS §1](CLIENTS.md)

### Q54. Prototype migration details
- **Question:** The migration plan left these open:
  - whether migrated components are frozen
  - history-preserving import versus fresh import
  - what happens to media providers
  - how Obsidian plugin code (SDK reconnect logic, React Flow editor) is treated after ADR-0031
  - how the prototype's hooks file maps
  - whether its dispositions were "hypotheses"
- **Decision:**
  - Components are frozen in the prototype when they migrate.
  - Default to a fresh import with provenance; a migration ADR may choose history-preserving import with a reason.
  - Pandoc and ffmpeg become M6 example plugins. The other media providers are retired.
  - Obsidian plugin code is reimplemented with the old code as a behavioral reference.
  - Inbound hooks become Workflow webhook Triggers, and outbound hooks become Project webhook configuration. Secrets and consent are re-entered by a human.
  - The dispositions are the plan of record. Each migration ADR (ADR-0007) confirms its own.
