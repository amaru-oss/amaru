# Compact Project access boundary

[ADR-0062](../architecture/adr/0062-project-bound-public-operations-and-secret-resolution.md) is accepted following owner approval in [PR #330](https://github.com/rluders/amaru/pull/330). `coordinator.ProjectAccess` implements the first #191 application slice around existing Execution operations. It does not implement a product HTTP server or complete [#191](https://github.com/rluders/amaru/issues/191).

Construct `NewProjectAccess` with the existing coordinator, the Instance's attached Project store and `localauth.Auth.Principal`. Every call rechecks authentication and attached Project identity. The shared Project lookup retains the pre-IO human identity and refuses a replacement administrator before returning authority. Compact composition has one configured Organization; its local administrator has owner access to those Projects. No membership database or multi-Organization authorization is implemented. The authentication callback is a trusted composition dependency, never a principal decoded from a request body or headers. A custom callback must enforce current authorization on every call.

`Auth.Principal` accepts only context established by that Auth instance's guarded downstream dispatch. Credential-free health/root requests and another Instance's context confer no identity. It refuses cancelled requests, logged-out/expired browser sessions and shutdown native contexts. Identity is the Instance-local `local-administrator`; session IDs and bearer values never become domain actor IDs. Origin/CSRF checks still precede authenticated dispatch.

`ProjectAccess` uses the coordinator's own authoritative store, preserving the trusted internal APIs for scheduling and recovery. It refuses invalid/unattached Project selectors before resource lookup. A foreign or missing Execution/Approval returns exactly `domain.ErrNotFound` with no returned child records, replay outcome or cursor. Approval ownership checks both its Project and its gating Execution. Ownership is checked before calling command replay or Evidence's context/artifact/audit readers. Existing stores already preserve immutable Execution Project identity; this slice changes no persisted storage contract, migration or transaction semantics. A read-only `ports.EvidenceReader` keeps the coordinator dependent only on domain/ports; trusted composition supplies the existing Evidence reader.

Manual Submit derives Project, principal and trigger from the trusted boundary. Cancel derives the human Actor and ActorID; Approval decisions derive their principal. Existing coordinator Policy, Approval, version checks, atomic writes and `(command name, key)` command namespace remain in force. Same-key requests for different Projects conflict; they do not receive independent records. A current owner can replay the same request after state changes; a revoked session cannot replay it.

## Operation inventory and remaining composition

Inspected against `packages/contracts/openapi/openapi.yaml` and the [coordinator command inventory](command-idempotency.md). This is an application/source mapping, not a claim that these HTTP routes are served.

| Public operation family | This slice | Remaining delivery gate |
|---|---|---|
| Execution create; Workflow run | Authorized manual `Submit`; `RunWorkflow` loads a named committed Workflow through `ports.ProjectWorkflowSource`, then binds Project/actor before replay | Agent/Skill/Environment resolution and wire-to-domain mapping; do not pass client definitions directly into the internal Submit request |
| Execution detail/cancel | Project-bound `Execution` and `Cancel`; guarded HTTP adapter ([below](#guarded-execution-http-adapter)) | SDK acceptance; `workflowId`, `providerId`, inputs and outputs are not mapped |
| Execution definition/Evidence | Ownership before pinned definition return or Evidence assembly | Public mapping; direct Artifact version/content application access now checks ownership (below) |
| Project and Execution Event replay | Project authorization plus ownership of any Execution filter before the existing journal read; trusted clock/window; guarded HTTP adapter for `listExecutionEvents` ([below](#execution-event-replay-over-http)); the `events` WebSocket re-authorizes before the upgrade and on every poll ([event stream](event-stream.md#websocket-delivery-adr-0075)) | Public shapes for omitted journal kinds |
| Approval detail/decision | Project-bound `Approval` and `DecideApproval` before replay; Project-bound `Approvals` list by state; guarded HTTP adapter for `listApprovals`/`getApproval`/`decideApproval` ([below](#guarded-approval-http-adapter)) | Product startup wiring and SDK/product acceptance |
| Project list/detail/attach | Existing Project/attach components are unchanged | Authenticated product composition |
| Execution list | `ExecutionStore.ProjectExecutions` and `ProjectAccess.Executions`; guarded HTTP adapter ([below](#guarded-execution-http-adapter)) | Pagination (the contract defines none); production entrypoint |
| Work Packages/Items and dependencies | Authorized `WorkPackages`/`WorkPackage`/`WorkItems`/`WorkItem`/`CreateWorkPackage`/`UpdateWorkPackage`/`CreateWorkItem`/`UpdateWorkItem` over `WorkService` and `ports.WorkStore` (fake and PostgreSQL); guarded HTTP adapter ([below](#guarded-work-http-adapter)) | Principal-linked owners (Q68); Work delete; the delivery-loop ledger route |
| Agent catalog | Authorized `Agents`/`Agent`/`CreateAgent`/`UpdateAgent`/`DeleteAgent` over `AgentDefinitions`, with authorization rechecked after the call; guarded HTTP adapter ([below](#guarded-agent-http-adapter)) | Organization Agents; Skill/Playbook/MCP fields |
| Workflow catalog | Authorized `Workflows`/`WorkflowDefinition`/`WorkflowSource`/`CreateWorkflow`/`UpdateWorkflow`/`DeleteWorkflow` over `WorkflowDefinitions` (working tree); `Workflow` still reads the committed definition for runs; guarded HTTP adapter ([below](#guarded-workflow-http-adapter)) | Working-tree runs; `triggers[]` |
| Team CRUD | None | Teams (PostgreSQL, ADR-0043) |
| Project settings | Authorized `Settings` / `UpdateSettings` and Platform persistence (ADR-0064) | Guarded settings HTTP adapter (below); settings SDK fixture composition below; full product composition remains pending; tool-native discovery/import is M7 (ADR-0065) |
| Artifact list/detail/content; delivery-loop query | `ArtifactVersions` filters by producing Execution ownership; `ArtifactContent` opens only an exact owned version | Public list/detail mapping and HTTP/SDK composition remain; delivery-loop implementation remains M4 |
| Health/auth, Provider/Capability discovery | Existing auth subset remains; identity now available to composition | Product startup, authenticated discovery and applicable protocol mapping |
| Grant and trust mutations (internal command inventory) | Existing trusted commands unchanged | Any future public exposure must authorize the target Project/Grant before replay; never expose raw coordinator methods |

Event stream and Evidence reader passed to application calls are trusted deployment dependencies. They must use the same authoritative Instance data as the coordinator. Event replay windows are deployment configuration, never client input. The Evidence reader retains its existing sequential-read consistency limits. Neither auth nor this boundary stores product state or changes Worker/Provider contracts.

## Committed Workflow selection

`attach.WorkflowReader` implements `ports.ProjectWorkflowSource`, reusing the Attacher's hardened, bounded Git process path and existing strict `workflowdef` parser. Trusted composition supplies the same Instance's Project clone store; the reader captures its persisted active root. It checks the root's current Project identity, refuses shallow clones, requires a full lowercase commit ID naming a commit, and checks its root commit against the current history using ADR-0046's smallest-root rule. Missing/foreign content returns bare `ErrNotFound`. Only a regular committed `.amaru/workflows/<id>.yaml` blob is read; symlinks, path selectors, mismatched IDs, invalid/oversized definitions and unknown format versions are refused. Repository/parser errors omit raw diagnostics and values. Working-tree edits are not loaded, repository content is not executed, and no Project file or operational record is written by loading.

`ProjectAccess.Workflow` checks live authentication and attached Project membership before calling the trusted source and again after source IO. `RunWorkflowRequest` carries only the command key, Workflow ID, explicit commit ID and variable overrides. `RunWorkflow` loads that definition and rechecks authentication before coordinator Submit, retaining the human identity captured before loading for both checks and command attribution. A replacement human ID is refused before returning a definition or reaching command replay/mutation. Post-source authorization failure takes precedence over source errors; otherwise source errors propagate without partial content. Existing validation, Policy/Approval, snapshot pinning and atomic command outcomes are reused. The explicit revision keeps retries stable after HEAD changes; changing it with an existing key conflicts. Loading makes no trust decision and grants no execution permission. Draft definitions can be queried but cannot run. No cache is introduced, so Projects and revisions share no mutable definition entry.

The requested Git object must remain available to load before replay. If it is removed, this application call fails closed; the existing Execution's persisted snapshot remains queryable. Product HTTP replay semantics still require composition acceptance.

The compact clone-location lookup uses the persisted binding described below, never a public path parameter. Execution clone provenance is recorded as described below; product composition still needs the HTTP contract mapping. This internal application request is not a new wire contract. Other definition types remain pending. Discovery settings now use the Platform store described below; the wider execution configuration format remains proposed. Neither slice introduces configuration-file syntax or changes `ResolveConfig` precedence. Public Environment selection also remains a separate gate.

## Evidence and limits

[Linux validation record](../validation/m3/2026-11-12-linux-prj-002-access.md) covers two registered Projects, matching Step names, foreign/missing IDs, replay, conflicting keys, child-read ordering, cursor withholding, concurrent duplicate cancellation and authentication revocation. The tests compose the real auth guard and application boundary with fake stores. They establish application behavior, not a running public API, real Project attachment, durable-adapter restart or full two-client transport acceptance.

The [committed Workflow validation record](../validation/m3/2026-11-12-linux-prj-002-workflows.md) adds two attached temporary Git Projects with matching Workflow/Step names, separate pinned definitions, foreign commit/root rejection, concurrent old-revision replay and invalid-content isolation. It does not exercise dispatch or a public transport.

The current state of every #191 criterion, with what remains and who owns it, is in [#191 acceptance evidence](#191-acceptance-evidence).

## Independent Step progress

`TestProjectsProgressIndependently` composes the actual coordinator and single-slot embedded Worker with fake storage and Runner outcomes over both in-process and JSON serialization links. One Project retains a pending `git.push` Approval while another Execution in that Project fails, reports a fake unavailable Provider, or panics. A second Project completes its Step, then completes another after coordinator/Worker recreation over retained fake state. Matching Step names stay separate. Default Policy remains active; trust is an explicit test-only precondition.

Every result is delivered twice and both accepted/duplicate acknowledgements are observed. Existing Step records, Approvals and Events remain unchanged after restart and unrelated work; each completed Step has one terminal Event. This is fake-backed integration evidence for Step progress, not real Provider discovery, a remote transport, durable process recovery or public API acceptance. See the [Linux progress record](../validation/m3/2026-11-12-linux-prj-002-progress.md).

**On PostgreSQL with the real process owners (2026-12-01).** `TestPostgresProjectsProgressIndependently` runs `Storage`, `Schema`, `Recovery`, `Session` and the embedded Worker under `Lifecycle` with a test Runner and one slot per Project. Project A waits for an Approval, fails on an unavailable fake Provider, holds its only slot with a stuck Step and queues another behind it (`limit:project`). Project B completes meanwhile; each Project lists only its own Executions, and Project A's Execution and command key are refused through Project B. After a restart on the same database, the stuck Step is `interrupted`, Project A's queued Step runs, Project B completes more work, and the waiting, failed and completed Executions are unchanged ([PostgreSQL progress record](../validation/m3/2026-12-01-linux-prj-002-progress-postgres.md)).

The verification identified the missing terminal parent aggregation tracked in [#335](https://github.com/rluders/amaru/issues/335). The subsequent [Execution completion fix](execution-lifecycle.md) implements accepted ADR-0063, with separate regression and PostgreSQL evidence. The original #334 slice changed no runtime behavior and did not establish full lifecycle acceptance. #191 remains open for its other gates.

## Project discovery settings

[ADR-0064](../architecture/adr/0064-project-discovery-settings-live-in-platform-state.md), approved in PR #338 and superseded with its settings semantics retained by [accepted ADR-0065](../architecture/adr/0065-tool-native-skill-discovery-remains-m7.md), is implemented at the domain/store/application layers for the existing `importClaudeSkills` switch. `ports.SettingsStore` is implemented by the existing fake and PostgreSQL Project stores. Settings belong to the attached Project identity within this Instance; clones of the same identity share the preference. An attached Project with no settings row reads false; a missing Project returns bare `ErrNotFound`. There is no repository importer, user-wide fallback or settings file write.

Trusted composition supplies the Instance's settings adapter to `ProjectAccess.Settings` / `UpdateSettings`, like the existing Evidence reader dependency. Every operation authenticates the current owner and checks attachment before accessing settings. The unversioned patch accepts an explicit boolean, including false, and repeated requests recheck authorization. Empty typed patches are invalid. `domain.ParseUpdateSettings` additionally rejects unknown fields, null, non-boolean and malformed JSON at the HTTP boundary; application callers use the typed patch. The settings HTTP adapter authorizes before decoding/access and uses this strict parser rather than permissive struct decoding.

After a successful settings write, the application rechecks attachment and the original human identity before returning the saved settings. Revocation, cancellation or a replacement owner withholds the response; an already committed update remains committed. Storage errors retain precedence. The [settings write authority record](../validation/m3/2026-11-15-linux-prj-002-settings-write-authority.md) covers fake-backed identity cases and logout through the real HTTP/session adapters. Authorization is separate from commit and response delivery.

The [PostgreSQL logout/write record](../validation/m3/2026-11-15-linux-prj-002-settings-postgres-logout.md) adds the same session regression against the actual PostgreSQL Project/settings adapter. A second session and a recreated pool observe the committed value after the first session's response is denied. This is adapter integration evidence, without product startup or a database process restart.

PostgreSQL reads default false without inserting a preference. One upsert atomically writes the existing field and returns only after commit; concurrent first writes serialize, with the last committed explicit value retained. A failed statement rolls back. The fake serializes updates under its Project mutex. The additive migration creates `project_settings` with a Project foreign key, leaving identity, trust, configuration and prior records unchanged. No dependency or infrastructure is added. No settings-change Event, expected-version conflict or original-outcome replay is promised.

Enabling this preference grants no trust, Capability or execution authority: the settings path changes only its own boolean. Actual Skill discovery has not been wired to it. Committed execution configuration remains separate under ADR-0039. Contract descriptions and generated SDK now describe Platform storage; shared fixtures cover explicit false, null, string and unknown-field updates. The SDK fake-fetch test checks selected Project paths and false preservation, not a serving Platform API.

Shared fake/PostgreSQL conformance covers two Projects with matching names, defaults, independent updates, repeated patches, missing Projects, invalid/cancelled no-write paths, concurrent first writes and final-value reads after adapter recreation. PostgreSQL tests additionally exercise statement rollback and upgrading an existing database without inventing preferences. Application tests cover foreign/invalid Project refusal and rejected writes after session revocation or loss of owner role. See the [Linux settings record](../validation/m3/2026-11-12-linux-prj-002-settings.md).

Remaining M3 gates: startup wiring and full SDK product acceptance, including rejected/foreign writes leaving settings and trust unchanged. Actual discovery at two attached roots and unchanged content-trust requirements are M7 gates under ADR-0065. Multi-Organization authorization, actual PostgreSQL server restart/process kill and native macOS/Windows settings runs are not validated here. #191/#18/M3 remain open. The independent Worker shutdown cancellation defect [#339](https://github.com/rluders/amaru/issues/339) is fixed by merged PR #341, with merged-result Linux `make check` passing.


## Guarded settings HTTP adapter

`httpapi.SettingsHandler` implements the existing `GET` and `PATCH /v1/projects/{projectId}/settings` resource through `localauth.Auth.Handler` and `ProjectAccess`. Trusted composition supplies access bound to that same Auth and Instance stores. Clients percent-encode the complete Project key as one path segment; remote keys containing slashes and `#`, and local `id:` keys, are covered. No alternate identity or root-path lookup is introduced.

Both methods authenticate and perform an authorized settings read before responding or decoding a body. PATCH accepts JSON only, bounds the body to 4 KiB, uses `ParseUpdateSettings`, then rechecks current authorization in `UpdateSettings` before the atomic write. The preflight deliberately adds one read to PATCH so a missing/unattached Project is refused before body consumption, without a second public authorization API. A concurrent update does not use the preflight value: the authoritative store applies the explicit patch. Fixed error envelopes map invalid input to 400, authorization failure to 403, absent Project to 404 and unexpected store errors to 500, without raw diagnostics. Auth middleware supplies its existing 401/Host/Origin/CSRF rejection and protocol/security headers.

Tests cover two fake-attached Projects with matching names; native and browser clients, false/default/repeated updates, encoded selectors, no dispatch/body reads for rejected auth or Project access, logout, revocation during body IO, malformed/oversized/failed body reads, redacted store failure, the six shared patch fixtures and the owned resource's OpenAPI route inventory. Two native HTTP clients also exercise an actual loopback listener. These Go tests establish HTTP integration with fake storage; the SDK fixture evidence is recorded below. Product startup, actual browser execution and PostgreSQL HTTP integration remain unvalidated. Tool-native Skill discovery/import remains M7. The full contract's other routes remain unserved. See the [Linux settings HTTP record](../validation/m3/2026-11-12-linux-prj-002-settings-http.md). #191/#18/M3 remain open.

## Settings SDK integration

`packages/sdk/test/auth.test.ts` builds the existing test-only Go fixture with the `authfixture` tag. The fixture composes the same Auth instance, ProjectAccess and fake Project settings store with the real settings HTTP handler; health retains its existing auth guard. The generated SDK runs native bearer and cookie/CSRF clients over actual loopback HTTP. Two same-name registered Projects (remote and local keys) exercise default false, explicit false, repeated updates, concurrent independent Project writes and cross-client reads. Missing Project reads/updates, anonymous reads, SDK refusal of mutations without CSRF, server rejection of wrong CSRF and post-logout reads/updates are checked; rejected operations leave settings unchanged.

The [Linux SDK record](../validation/m3/2026-11-12-linux-prj-002-settings-sdk.md) distinguishes this integration evidence from product startup, actual browser execution, real Git attachment, PostgreSQL HTTP/restart and full-resource SDK acceptance. Node injects Cookie/Origin and storage is fake. No discovery runs, trust grants, configuration syntax, dependency or infrastructure is introduced. #191/#18 remain open for the inventory's other gates.

## Discovery scheduling decision accepted

After merged PR #343, Ricardo Lüders approved [ADR-0065](../architecture/adr/0065-tool-native-skill-discovery-remains-m7.md) in PR #344. Tool-native discovery/import remains FEAT-SKL-003/M7. ADR-0065 supersedes ADR-0064, retaining its implemented settings semantics and replacing only its M3 actual-discovery prerequisite. M3 still requires isolated settings through authenticated product composition and rejected/foreign writes that cannot mutate either Project or create trust. Setting the boolean currently discovers nothing and grants no trust. No scanner, importer or new file grammar is implemented; all other #191/#18 gates remain open.

## Project-bound Artifact versions and content

`ProjectAccess.ArtifactVersions` authorizes the selected attached Project before index access, then checks every version's producing Execution against the coordinator's authoritative store. Only owned versions are returned, including when two Projects use the same Artifact ID. Missing, foreign-only and orphaned histories return bare `ErrNotFound` with no metadata. Existing immutable, globally assigned Artifact version numbers are preserved; filtering does not renumber versions or promise hidden numbering gaps.

`ArtifactContent` selects an exact owned version and opens its stored content hash through the trusted Instance BlobStore. Callers cannot use this operation to open a raw hash. Foreign or unknown versions never reach blob storage. Authorization is rechecked after index IO and after blob open; a revoked call receives no metadata or reader, and an already opened reader is closed. The authorized caller owns and closes a returned reader; continuous revocation of an ongoing stream is not implemented by this application operation. Storage errors return no partial result.

The fake-backed regression covers matching names, mixed histories, owned content, foreign/missing/orphaned versions, rejected credentials, revocation during both reads, dependency failures and unchanged history. This slice adds no storage mutation, migration, runtime dependency or new public contract. The inherited public Artifact schema describes Project-relative note paths; mapping it to versioned runtime Artifacts remains a reviewed contract/composition gate. These application methods are not serving HTTP endpoints. See the [Linux Artifact access record](../validation/m3/2026-11-12-linux-prj-002-artifacts.md). #191/#18/M3 remain open for the operation inventory's remaining gates.

## Exact-scope secret reference resolution

`coordinator.SecretResolver` implements the metadata lookup portion of accepted ADR-0062. Trusted Instance composition supplies the configured Organization, `ProjectAccess` and a `ports.SecretIndex`; request input supplies only the selected Project and an internal `domain.SecretReference`. There is no public reference schema or route in this slice. Authentication and attached Project membership are checked before lookup and again after index IO, including explicit Organization references.

A name-only or explicit Project reference checks exactly `(Organization, Project, name)`. An explicit Organization reference checks exactly `(Organization, name)`. Each resolution makes one index call; absent Project names never fall back to another Project, an Organization or a user name. Names remain case-sensitive and are not trimmed or aliased. Empty names, invalid UTF-8, NUL, unknown visibility and invalid Project selectors are refused without index access. Missing or inaccessible metadata returns bare `ErrNotFound`; backend failures return bare `ErrSecretUnavailable`, withholding raw diagnostics and any partial result.

The index reports existence only. Neither it nor this resolver accepts, decrypts, returns or delivers a value. A resolved `SecretIdentity` is a lookup key, never a permission, Grant or Approval. Policy and first-use Approval bound to the selected identity/Capability, an encrypted production backend, redaction and authorized assignment delivery remain **unimplemented in this slice**. There is no production index adapter or runtime composition yet. Existing configuration precedence, Workflow syntax, coordinator dispatch and Worker messages are unchanged. Fake metadata tests do not establish secret delivery or complete #191/#18. See the [Linux validation record](../validation/m3/2026-11-12-linux-prj-002-secret-resolution.md).

## Authenticated secret metadata lifecycle

The [Linux authentication regression record](../validation/m3/2026-11-12-linux-prj-002-secret-auth.md) composes real compact authentication with `ProjectAccess` and `SecretResolver`. Two browser sessions and a native context resolve exact metadata identities for two same-name fake-attached Projects; Project misses do not fall back to another Project or Organization. Explicit Organization references still require an attached Project and current Instance authentication.

Deterministic index callbacks revoke a session, reach its exact absolute expiry, cancel the request, or close the Instance before the resolver's final authorization check. The resolver withholds the identity and a later rejected lookup does not reach the index. Logout/request cancellation leaves independent clients usable; browser expiry leaves native access usable; shutdown rejects both. Background and foreign-Instance contexts cannot reach the index. This is in-process test composition, not a product secret HTTP endpoint, SDK/browser execution, persisted attachment, Policy/first-use Approval or value delivery. Every production secret gate above remains open.

## Active clone selection decision

[Accepted ADR-0066](../architecture/adr/0066-platform-owned-active-project-clone.md) addresses the missing persisted Project-to-clone lookup: one Platform-owned active local binding, selected by explicit authenticated reattachment without changing shared Project state or existing Execution provenance. [Q65](../architecture/OPEN_QUESTIONS.md#q65-active-clone-selection-and-durable-project-location) is closed by the owner’s explicit approval of PR #348. The first implementation slice below adds storage and internal attach selection; the complete authenticated attach boundary remains pending; immutable Execution provenance is implemented below. Project list/detail/attach still need reviewed public config/Git metadata mapping in addition to a real root; no placeholder fields or endpoints are provided.


## Atomic local clone registration

**Implemented and locally tested (internal adapters only).** `ports.ProjectCloneStore` extends the existing Project-only store without changing its callers. `RegisterClone` creates a Project and selects its `domain.ProjectClone` in one transaction, or preserves the existing Project metadata and replaces only the active root. Store validation checks matching keys and nonempty, NUL-free roots; trusted attach owns native path validation and canonicalization. `ActiveClone` returns the selected root or `ErrNotFound` when no binding exists. The binding grants no trust or permission.

The fake serializes writes under its store lock. PostgreSQL locks the Project row until commit and stores the binding in `project_clones`, with unique Project/root constraints. Registration failures roll back both new Project and binding writes. A root currently selected by another Project returns `ErrExists`; it is not reassigned. Replacing a Project's active root releases the prior root's active ownership. Concurrent registrations of the same Project serialize through commit; request/response order does not select the root. Settings and other operational tables remain separate and unchanged.

`Attacher.Attach` now resolves the inspected root's symlinks to an absolute native path and calls atomic registration after its existing bounded read-only Git validation. Same-root repeats are idempotent; explicitly attaching a second clone sharing the same key selects it and preserves the original name/time/settings. Internal attach continues to accept relative paths for its existing callers; a future public attach handler must enforce the public absolute-root contract. Neither attach nor the store authenticates a caller: production composition must authorize before entry. No endpoint is added here.

Amaru is unreleased. Following the owner’s clarification on PR #349, `project_clones` is created in the initial `20261027120000_projects.sql` schema. There is no legacy upgrade, backfill or downgrade path for clone bindings. Existing development databases are outside this compatibility scope; this change does not reset or modify them automatically.

The [Linux validation record](../validation/m3/2026-11-12-linux-prj-002-clone-binding.md) covers both adapters, real temporary Git clones, PostgreSQL connection-pool reopen, collision/rollback, concurrent commit order, blocked-writer cancellation and fresh schema creation. Authorized persisted Workflow lookup and identity revalidation at use are implemented in the next section. Immutable Execution clone provenance, full process/server restart, public inspection/error mapping and HTTP/SDK composition remain follow-ups under #191/#18. A persisted root is neither proof that the directory still exists nor protection against concurrent filesystem replacement. No full clone-boundary, M3 completion or cross-platform runtime validation is claimed.


## Persisted Workflow clone selection

**Implemented and locally tested (internal application/adapter composition).** `WorkflowReader` resolves `ActiveClone` through the same `ProjectCloneStore` used by its Attacher. The arbitrary Location callback is removed, without a compatibility alias under the pre-v1.0 rule. Public callers select a Project key and committed revision; they cannot supply a root. `ProjectAccess.Workflow` authenticates and checks attached membership before invoking the reader, then repeats authorization after source IO before returning content or a source error. `RunWorkflow` retains its additional authorization at Submit.

The reader captures one binding for the operation, checks the returned Project key and absolute root, and retains its existing bounded read-only Git, current Project identity, commit ancestry and regular-blob validation. A reattach during lookup affects later reads; it cannot switch the root during the captured operation. Missing bindings, moved roots, changed identity and commits absent from the selected clone fail without falling back to another clone or the working directory. Lookup failures return a fixed missing-resource error without backend diagnostics; request cancellation is preserved internally. No binding, settings, trust or repository content is written by a Workflow read.

The [Linux validation record](../validation/m3/2026-11-13-linux-prj-002-workflow-clone.md) covers real Git with fake binding storage, real compact authentication lifecycle checks, and a PostgreSQL pool reopen followed by a clone-only Workflow read. The Auth lifecycle tests use a callback source; the Git isolation tests use a controlled authentication callback. This is composable application evidence, not a running product HTTP/SDK endpoint. Execution clone provenance and durable-definition recovery are now implemented at the internal boundary described below. Authenticated public attach, public inspection/error mapping, process/server restart and all other #191/#18 gates remain open. Canonical root revalidation does not establish immunity to concurrent filesystem replacement. Linux is validated; other OS runtime behavior is not.


## Immutable Execution clone provenance

**Implemented at the internal application/store boundary:** the trusted Workflow source returns `ports.ProjectWorkflow`, containing both the parsed definition and the exact `ProjectClone` captured by that read. `ProjectAccess` checks the returned Project key and withholds both definition and provenance after authorization loss. `RunWorkflowRequest` still has no root field. It records the selected root as `DefinitionPin.CloneRoot` alongside the commit, content hash and canonical snapshot, in the same atomic Execution/Step/command-outcome write. Internal submissions without a Git source continue to support explicit definitions or Steps; they do not fabricate local provenance.

The fake store preserves the pin on Commit; the PostgreSQL immutable-pin trigger also protects the clone root from direct SQL updates. Reattachment affects new operations only. Clone selection is server-owned state and is excluded from the Submit intent fingerprint: the same authorized command/content replay returns its original Execution and root even after reattach, while a new key uses the newly captured root. The active clone must still supply the requested content before `RunWorkflow` reaches replay; it fails closed otherwise. Changing requested revision, definition, variables or attribution retains the existing conflict behavior.

Recovery reads the stored pin, snapshot and Step inputs, without resolving the current active clone or reloading Git. A missing original directory therefore does not prevent reading an already durable definition. This does not implement Provider filesystem access or recovery of inputs that were never persisted; future consumers needing the original source must validate that original location or fail/wait, never substitute the current active root. The local path is internal operational provenance, never a remote Worker instruction or a new public contract field.

Shared fake/PostgreSQL tests cover pin persistence, refused mutation, replay and new-key selection. The real temporary Git/PostgreSQL test reattaches another clone without the requested revision, deletes the original clone, closes/reopens the connection pool and reconstructs the coordinator, then reads the original durable definition and provenance. This is integration-tested on Linux, not a process/server restart or full product/Provider validation. [Validation record](../validation/m3/2026-11-13-linux-prj-002-execution-clone.md). The initial definition schema is updated directly under the pre-v1 no-legacy rule; existing development databases are not reset or upgraded.

## Public Project inspection decision

PR #351 merged into #18 at `7e303c8c632444a1fbd8df087bdb8cbb91660063`, completing the internal immutable clone-provenance slice described above. The owner approved the public mapping review required by ADR-0066 rule 7 on 2026-11-13 in [PR #352](https://github.com/rluders/amaru/pull/352). [Accepted ADR-0067](../architecture/adr/0067-public-project-inspection-and-error-mapping.md) and [Q66](../architecture/OPEN_QUESTIONS.md#q66-public-project-inspection-and-unavailable-clone-responses) record the contract differences and approved inspection, required metadata, optional-field omission and failure behavior. Q66 is closed by that explicit approval. The application and HTTP adapter slices below implement that mapping; full product server composition remains pending.


### Read-only inspection adapter

`Attacher.Inspect` implements the first ADR-0067 slice: an absolute directory is inspected with the existing hardened Git process adapter, returning canonical repository root, identity, suggested name and committed config presence. It needs neither a Project store nor a clock and performs no registration or clone lookup. `Attacher.Attach` reuses that result before its existing atomic registration; stored metadata is still preserved on reattach. Internal Attach retains relative-path normalization; Inspect rejects relative roots.

Config presence means a regular committed `.amaru/config.yaml` blob, including an empty file; absent config is false. Symlinks, trees, malformed YAML, extra YAML documents and oversized output fail instead of pretending absence. Config mode and bytes are read using the same captured commit object, and dirty working-tree config is ignored. Git stdout over 1 MiB is rejected after draining/waiting, rather than parsing a truncated prefix. Parsing still reads only the existing identity/name subset, not the full future Project config grammar.

Linux integration tests use real temporary Git repositories, fake binding storage, and the race detector. They cover no repository writes, operation without storage/clock, root validation, config variants and unchanged selection/metadata after failed inspection. Existing attach/Workflow consumers run through the same suite. This adapter grants no authorization, exposes no HTTP resource and does not implement list/detail binding revalidation or public error redaction. Those later slices are described below; full product acceptance remains under #191/#18. Filesystem replacement races, native non-Linux behavior and full product validation are not established.

Validation on 2026-11-13 (Linux x86_64, Go 1.26.0, Git 2.56.0): `make check` passed, including 346 identical Go/TypeScript fixture outcomes and 42 SDK tests. From `services/platform`, `go test -race -count=1 -v ./internal/attach` passed all 16 top-level tests with no skips. Restoring the prior stdout truncation made `TestCommittedConfigInspection/oversized` fail by accepting the config; the corrected implementation passes. PostgreSQL tests were compile-checked by `make check`, not executed for this adapter-only change; storage/schema behavior is unchanged.

### Authorized Project application operations

**Implemented at the internal application boundary:** `ProjectAccess.AttachProject`, `Project` and `Projects` use the same compact human administrator check as existing Project operations. `ports.ProjectInspector` carries the existing native Git inspection result across that boundary; the coordinator imports no attach adapter, native path or process package. Native root checks remain in attach. There is no new dependency, storage schema or public wire type.

Attach checks authority before inspection, after inspection, immediately before atomic `RegisterClone`, and before returning. Attach, detail and list retain the starting human ID across every recheck, including nested clone inspection; a different valid administrator is refused with no returned result. It uses the authoritative Project store already bound to `ProjectAccess`, preserves stored metadata, and maps foreign root ownership to conflict. Inspection failure prevents registration. A committed registration remains committed if the final authority check fails; a subsequent authorized retry can explicitly select the clone again. Live authorization and the store commit are separate operations, not an atomic revocation guarantee. The [resource identity record](../validation/m3/2026-11-14-linux-prj-002-resource-identity.md) covers replacement identities and retained commits with fake-backed unit tests.

Detail/list read each Project's persisted binding once, inspect that captured root, and require both the Project identity and canonical root to match. A reattach during inspection affects later operations, without another binding lookup or substitution in the current result. Unknown/malformed IDs are not found. Missing bindings, invalid repositories/config and identity/root mismatches are conflicts. Other store/process failures propagate for the future handler's internal-error mapping. Lists return all inspected Projects sorted by stored name then key, or no results; reads never register or select clones. Authority and cancellation are checked after blocking store/inspection work and before returning results.

The inspector now distinguishes Git command rejection/unusable repository input from executable resolution, process startup and I/O failures. Missing/non-directory roots are invalid input. This avoids turning unavailable Git into a client error. Diagnostics remain internal; the HTTP adapter below classifies and redacts them.

Tests cover pre-I/O authorization, revocation/cancellation during inspection, revocation immediately before registration and after commit, preserved metadata/settings, failed inspection/store writes, foreign ownership, one captured binding across reattach, unknown/unavailable/mismatched roots, list ordering/ties and all-or-error behavior. Real temporary Git repositories plus fake storage verify attach, reattach, read-only inspection, replaced/deleted clone rejection and explicit reattach recovery. These are Linux unit/integration tests, not a composed product server or two authenticated clients.

The HTTP adapter slice below adds handlers, contract/fixture/generated SDK alignment and two-client loopback tests. Full product server and milestone completion remain under #191/#18. PostgreSQL runtime tests and native non-Linux validation are not rerun for this application-only change; existing store behavior is unchanged. Concurrent filesystem replacement immunity and full Provider recovery remain unvalidated.

Validation on 2026-11-13 (Linux x86_64, Go 1.26.0, Git 2.56.0): final `make check` passed (346 identical Go/TypeScript fixture outcomes; 42 SDK tests), and from `services/platform`, `go test -race -count=1 ./internal/coordinator ./internal/attach ./internal/adapter/localauth` passed all three packages. The initial full check failed existing cancellation regressions because the extracted helper checked `ctx.Err` before the trusted transport guard; the correction restores guard-error precedence and retains cancellation checking before I/O. Local results are not CI. Trail reports four lexical conflicts in this section: no Execution fingerprint changes, authorization bypass, schema upgrade or native path validation in storage was introduced; these are explained in the PR.


### Public Project HTTP adapter

**Implemented and integration-tested at the adapter boundary:** `httpapi.ProjectsHandler` serves `POST /v1/projects`, `GET /v1/projects` and `GET /v1/projects/{projectId}`. Its constructor creates ProjectAccess with the same Auth instance and authoritative ProjectCloneStore. The existing Host/Origin/session/CSRF guard wraps all routes. Attach rechecks live authority before reading its bounded JSON body and after body I/O, then delegates to the application checks around inspection and registration. The body permits exactly one nonempty `root` string, rejecting duplicate, unknown and case-folded keys, trailing data and oversized input. Native absolute-root/repository validation stays in the inspector.

Successful responses use stored identity/name plus the captured canonical root, committed config presence/path (`.amaru/config.yaml`) and `git.present: true`. Optional branch, remote and repositories fields are omitted. Empty lists are arrays; application sorting and all-or-error behavior are retained. Invalid attach input is 400 `invalid_request`, foreign root ownership and unavailable known clone inspection are 409 `conflict`, unknown/malformed IDs are 404 `not_found`, and other operational failures are 500 `internal`. Errors contain only a fixed message and code. Existing guard responses keep their status/code; no diagnostic, input path or partial list is returned on failure.

Contracts now describe bounded read-only Git and committed config semantics, use `.amaru/repositories.yaml` for linked repository descriptions, and remove the stray OpenAPI attach-response key. Shared Project fixtures and generated SDK types are aligned in the same change, with no old-path reader or compatibility layer. Optional-field schema support is retained without claiming the adapter emits those fields. SDK tests consume the shared required-only Project fixture and exercise attach/detail/list and typed errors through fake fetch; these are not a real SDK-to-product-server run.

The Linux loopback integration test uses real temporary Git repositories with fake Project storage and two separate HTTP clients: native bearer and browser session/Origin/CSRF. It verifies two distinct Projects, config inspection despite dirty edits, omitted optional fields, name/key list ordering, mutual detail reads, isolated settings readback, retry and second-clone selection with preserved metadata/settings, foreign ownership, all-or-error redaction, deleted selected clone without fallback, explicit reattach recovery and logout rejection. Separate tests cover pre-I/O guards, strict/shared body fixtures, body read failure, authority loss during body/inspection/after commit, redacted process/store failures, unknown IDs, missing binding and empty lists.

This is an adapter composition test, not a production startup implementation, PostgreSQL HTTP integration or full #191/#18 acceptance. Existing PostgreSQL binding/provenance evidence is unchanged. Work/definition/Provider/secret and product startup/Event composition gates remain open. Native non-Linux runs, real Providers, filesystem replacement immunity and full config grammar are not established by this slice.


Validation on 2026-11-13 (Linux x86_64, Platform Go toolchain 1.27.0, Git 2.56.0): `make check` passed, including 346 identical Go/TypeScript fixture outcomes, 44 SDK tests, Platform tests and architecture checks. From `services/platform`, `go test -race -count=1 ./internal/adapter/httpapi` passed, including real Git/native-and-browser loopback tests (no skips). Local results are not CI. PostgreSQL tests were compile-checked, not executed; no store/schema implementation changed. Windows/macOS vet checks passed as early signals, not native runtime evidence.

Trail exits 1 on five lexical documentation matches. This slice preserves the product-wide no-legacy rule until Amaru v1.0, leaves Workflow post-I/O authorization and Execution fingerprints untouched, keeps native checks outside storage, and checks the trusted transport guard before cancellation through existing ProjectAccess. No new compatibility, schema upgrade or authorization bypass is introduced.

### PostgreSQL HTTP integration evidence

The [#191 Linux PostgreSQL HTTP record](../validation/m3/2026-11-13-linux-prj-002-http-postgres.md) extends the public Project adapter evidence above. The same real Git/two-client loopback cases now run against PostgreSQL with `go test -race -count=1 -tags pg ./internal/adapter/httpapi` from `services/platform` and a disposable `AMARU_TEST_PG` database server. They cover persisted Project/settings isolation, clone selection and rejected writes, including settings rejection after logout. Separate pool/adapter recreation checks authenticated detail/settings readback; database-trigger failures verify first-attach and replacement-selection rollback with redacted HTTP errors.

This is integration-tested adapter composition on Linux, not product startup, SDK/product acceptance or process/server restart. Default `make check` retains the fake-backed cases and compiles/vets the tagged test; it does not execute PostgreSQL tests. The preceding historical no-PostgreSQL-runtime statements describe their original slices. Remaining #191/#18 gates are unchanged.

### Project SDK integration with real Git

The [Linux Project SDK record](../validation/m3/2026-11-13-linux-prj-002-project-sdk.md) extends the earlier settings SDK fixture to actual attach/list/detail HTTP requests. The generated TypeScript SDK uses native bearer and cookie/CSRF clients against the existing test-only Go fixture, with real Git inspection and fake Platform storage. Two same-name Projects use remote-derived and committed local identities. Tests cover empty/list/detail readback, encoded selectors, settings isolation and concurrent updates, dirty config, replacement-clone selection/retry with preserved metadata/settings, typed redacted conflicts with no partial list, explicit recovery and rejected reads/writes after logout while native access remains usable.

This is integration-tested SDK/HTTP/Git composition, included in Linux `make sdk-ts` / `make check`. Node injects Cookie/Origin; no native browser, PostgreSQL SDK composition, production startup or server restart is established. The preceding PostgreSQL HTTP evidence uses Go clients, independently of this SDK fixture. Work/remaining definitions, secret/Provider integration, Execution/Event public transport and the inventory's other product gates remain open under #191/#18; #20 remains blocked by #16–#19. No runtime, contract, schema, dependency or architecture decision changes.

The [SDK authority regression record](../validation/m3/2026-11-13-linux-prj-002-sdk-authority.md) extends this fixture with rejected registration and clone-reselection cases. Native readback verifies that rejected writes preserve registered Projects, active roots and settings. This adds test evidence only; the remaining acceptance gates above stay open.


### Project SDK operational log capture

The [Linux SDK log capture record](../validation/m3/2026-11-13-linux-obs-001-sdk-projects.md) extends the existing two-client real-Git fixture with stdout/stderr capture through clean shutdown. Every actual SDK HTTP response has one structured operational record with a fresh trusted correlation and matching status/outcome; concurrent response order is not assumed. Captured channels exclude the exercised administrator secret, launch code, session cookie/value, CSRF token, roots, Project keys and untrusted correlation/Origin input. Unexpected stderr and non-JSON stdout fail the regression without printing captured credentials.

This is integration-tested test-fixture composition under #170, with fake storage and Node-injected Cookie/Origin. It does not add product startup, PostgreSQL SDK, Provider, Execution/Event transport or native non-Linux evidence. #170/#191/#18 and M3 remain open for their outstanding gates.

The [rejected-auth diagnostic record](../validation/m3/2026-11-13-linux-obs-001-rejected-auth.md) extends this capture to distinct invalid bearer, launch-code, CSRF and session-cookie values, including the encoded launch query. Rejection responses and both diagnostic channels must omit those values; rejected logout must preserve the legitimate session. This adds Linux test-fixture evidence for #170/#92, with the same product and platform limits above.


### Committed Workflow dispatch isolation

The [Linux Workflow dispatch record](../validation/m3/2026-11-13-linux-prj-002-workflow-dispatch.md) connects real Git attachment and Project-selected committed Workflow loading to actual coordinator/embedded Worker dispatch with fake persistence and Provider outcomes. Two Projects with matching Workflow/Step identifiers remain separate while one has invalid committed content, a pending Approval and a failed Execution. Healthy work completes before and after coordinator/Worker object recreation; original pins and prior Execution/Step/Event/Approval snapshots remain unchanged. Explicit test-owner hash-pinned Workflow trust is required; default Policy remains active.

This is integration evidence for the application-to-Worker path, not public Workflow HTTP/SDK, production Provider/secret delivery, PostgreSQL/process restart or full #191 acceptance. The linked record refreshes native blockers, designated bases and remaining gates for #92/#170/#191/#219 and #16/#17/#19 after merged PR #373. Work/dependency mutation isolation, other definitions and product composition remain open. No Workflow reconciliation or change Event semantics are introduced.


### Project slot saturation isolation

`TestCommittedWorkflowsProgressIndependently` now uses two embedded Worker slots and an explicit one-slot-per-Project coordinator limit. A channel holds the affected Project's first Runner while a second Execution from that Project queues ahead of healthy work. Healthy work completes before release; the queued Step retains `limit:project` and has not reached the Runner. Releasing the first Runner allows both affected Executions to fail independently. Prior Execution/Step/Event/Approval snapshots, including the newly queued Execution, remain unchanged after coordinator/Worker recreation.

This extends the committed Workflow composition evidence under accepted ADR-0062 without changing runtime, contracts or default limits. See the [Linux saturation record](../validation/m3/2026-11-14-linux-prj-002-slot-isolation.md) for checks, the negative probe and remaining Work contract decisions. Fake storage and fake Provider outcomes do not establish PostgreSQL, product startup, public Workflow transport or full #191/#18 acceptance.

### Two Projects through `amaru serve`

The `amaru serve` SDK test runs two attached Projects through the real process over PostgreSQL ([record](../validation/m3/2026-12-01-linux-prj-002-two-projects-serve.md)).
- **Same-named definitions:** Project B creates an Agent with Project A's id and gets its own revision history, and adds a Workflow file with Project A's Workflow id, which the background rescan records with its own revisions.
- **Work:** Project B gets its own key prefix. Project A cannot depend on Project B's Item, and Project A's command key sent to Project B is `conflict`.
- **Event streams:** a follower of each Project sees only that Project's changes, live and after a restart.
- **Unavailable folder:** while Project A's attached folder is moved away, Project A's folder-backed reads (list, detail, Agents, Workflows, a Work `workflowId` check) answer `conflict` without detail (ADR-0067), while its settings and Work stay readable. Project B keeps reading, writing and streaming, and the background rescan keeps recording Project B's edits and logs one fixed `definitions`/`rescan_failed` record that names no folder. When the folder returns, Project A answers again with its definitions unchanged.

## #191 acceptance evidence

State on 2026-12-01, after the #191 gap audit. Evidence levels follow [validation](validation.md#evidence-levels).

| #191 requirement | Evidence | Level |
|---|---|---|
| Settings isolated per Project | The `amaru serve` SDK test sets Project A and Project B differently and reads both back across a restart; Project A's settings stay readable while its folder is unavailable ([serve record](../validation/m3/2026-11-30-linux-serve-sdk-contract.md), [two-Project record](../validation/m3/2026-12-01-linux-prj-002-two-projects-serve.md)) | real-validated |
| Executions isolated per Project | `ProjectAccess` tests (foreign ids, replay, conflicting keys, cursors; [access record](../validation/m3/2026-11-12-linux-prj-002-access.md)); PostgreSQL with the real owners lists each Project's own Executions and refuses the other Project's id and key ([PostgreSQL progress record](../validation/m3/2026-12-01-linux-prj-002-progress-postgres.md)); `amaru serve` answers 404 for foreign ids | integration-tested (PostgreSQL); real-validated for reads only |
| Event streams isolated per Project | A follower of each Project through `amaru serve` sees only its own changes, live and after a restart ([two-Project record](../validation/m3/2026-12-01-linux-prj-002-two-projects-serve.md)) | real-validated (change Events); Execution Events with fakes |
| Work and definitions scoped by Project; similarly named definitions | Same-named Agents and Workflows keep separate revisions through `amaru serve`; Work keys, Packages and dependencies stay in their Project; a cross-Project dependency or command key is refused ([two-Project record](../validation/m3/2026-12-01-linux-prj-002-two-projects-serve.md), [Work API record](../validation/m3/2026-12-01-linux-work-api.md)); same-named committed Workflows dispatch separately ([dispatch record](../validation/m3/2026-11-13-linux-prj-002-workflow-dispatch.md)) | real-validated (definitions, Work); integration-tested (dispatch) |
| One Project's failure, wait or saturation does not stop others | PostgreSQL with the real owners: Approval wait, unavailable fake Provider, slot saturation and restart in Project A while Project B completes ([PostgreSQL progress record](../validation/m3/2026-12-01-linux-prj-002-progress-postgres.md)); `amaru serve`: Project A's folder unavailable while Project B reads, writes, streams and is rescanned ([two-Project record](../validation/m3/2026-12-01-linux-prj-002-two-projects-serve.md)); fakes: Runner panic and invalid committed content ([progress record](../validation/m3/2026-11-12-linux-prj-002-progress.md), [dispatch record](../validation/m3/2026-11-13-linux-prj-002-workflow-dispatch.md)) | integration-tested (PostgreSQL); real-validated for definitions |
| F-10: two Projects with the same secret name | Exact `(Organization, Project, name)` resolution with no fallback, with real authentication ([resolution record](../validation/m3/2026-11-12-linux-prj-002-secret-resolution.md), [auth record](../validation/m3/2026-11-12-linux-prj-002-secret-auth.md)) | integration-tested (fake index) |

**Owned elsewhere, not #191 gaps:**
- Running Executions in `amaru serve` and real Provider unavailability need a production Step runner and Provider selection ([#17](https://github.com/rluders/amaru/issues/17)); ADR-0073 composes no Execution stage until then.
- The production secret backend, value delivery and first-use Policy belong to POL-007 ([#163](https://github.com/rluders/amaru/issues/163)); #191's rule, resolve by Project plus name and never fall back, holds at the resolver.
- Public `createExecution` and `runWorkflow` routes stay pending under #18 (see [Product handler assembly](#product-handler-assembly)).

**Not validated for #191:** a browser client, crash injection (as opposed to a graceful stop), macOS, Windows and CI. Closing #191 is the product owner's call.

## Work contract proposal (#191)

[ADR-0070](../architecture/adr/0070-project-scoped-work-command-contract.md) is **accepted** (Ricardo Lüders, 2026-11-22): omitted human-kind owner, Instance-unique allocated display prefixes, explicit reopen reason/history, and command keys plus optimistic versions. It specifies immutable Project ownership, same-Project dependencies and atomic Work/outcome/Event writes under accepted ADR-0058. [Q68](../architecture/OPEN_QUESTIONS.md#q68-project-scoped-work-contract-and-unresolved-mappings) tracks the unresolved principal, optional-field and dependency-regression mappings. Acceptance authorizes implementation of the approved choices; nothing is implemented yet, so this is not public Work behavior. Schemas, fixtures, SDK, application and storage remain unchanged; #191/#18/M3 remain open.

## Authority loss during query IO

The existing application queries for Execution (including its pinned definition),
Approval, Evidence, Event replay and settings recheck live authority and attached
Project membership after a successful storage read. Project lookup itself
rechecks the administrator after IO. Revocation or request cancellation observed
by that final check returns no records or cursor; failed reads also return zero
results even if a dependency supplies partial data with its error. Workflow and
Artifact queries retain their existing post-IO checks.

The [Linux query authority record](../validation/m3/2026-11-14-linux-prj-002-read-authority.md)
covers deterministic fake-backed regressions. This is no atomic guarantee between
the final authority check and response delivery, and does not change mutation
transaction semantics. It adds no public Evidence route, snapshot authorization
or wire contract; ADR-0071 is outside this #18 slice. Product/Provider, Work and
secret-delivery acceptance remain open under #191/#18/M3.

The [HTTP session read record](../validation/m3/2026-11-14-linux-prj-002-settings-session-io.md)
adds integration evidence with the actual authentication/session and settings
handlers: logout during the storage read withholds GET data and rejects PATCH
before consuming its body or writing. A second live browser session retains
access to the unchanged, isolated settings. Storage is fake and requests use
in-process HTTP recorders; this is not a real browser or product-server run.

## Authority loss during mutation resource IO

`Cancel`, `DecideApproval`, `ResumeStep` and `AbandonStep` refresh Project
authorization after successful resource ownership reads and before handing the
command to the coordinator. Approval decisions cover both the Approval read and
its gating Execution read. A revoked session, cancelled request or authenticated
human ID that differs from the pre-read identity is refused with an empty outcome
and no replay. Successful commands retain the original authenticated actor;
request-body actors confer no authority.

Resource errors retain precedence: storage failures propagate, and missing or
foreign resources still return `domain.ErrNotFound` before any coordinator replay
lookup or mutation. This additional check is **not atomic with the database
commit**; authority may change after the check or during coordinator IO. No
transaction, contract, public route or Work command scope changes.

The [Linux mutation resource IO record](../validation/m3/2026-11-14-linux-prj-002-mutation-session-io.md)
records deterministic fake-backed tests and their limits. ADR-0070 was
proposed and untouched at that time (accepted 2026-11-22); full #191/#18/M3 acceptance remains open.


The [Linux Project lookup identity record](../validation/m3/2026-11-14-linux-prj-002-lookup-identity.md)
extends this guard to the Project lookup itself, before resource access or command
attribution. Fake-backed tests reproduce replacement-identity reads and Submit,
preserve storage/not-found error precedence, and check original-actor positive
controls. This does not bind identity across every separate operation or make
authorization atomic with response delivery or database commit.


The [Workflow identity record](../validation/m3/2026-11-14-linux-prj-002-workflow-identity.md)
covers reads, fresh runs and replay across source IO and final submission
authorization. These are deterministic fake-backed tests, without atomic
session authorization/commit or new public Workflow routes.


The [query identity record](../validation/m3/2026-11-14-linux-prj-002-query-identity.md)
extends Execution/pinned definition, Approval, Evidence, Event, settings and
Artifact reads to compare the final authorized human ID with the original ID.
A different valid owner receives no data or cursor; Artifact content opened
before rejection is closed. Evidence and content retain their nested ownership
checks and capture identity before those checks as well as the later reader IO.
Storage/missing/foreign-resource error precedence is unchanged. These fake-backed
unit tests do not establish continuous session validity or atomic authorization
with response delivery. Project inspection/list/attach operations and mutations
are outside this bounded read slice; #191/#18/M3 acceptance remains open.

## Guarded Approval HTTP adapter

`httpapi.ApprovalsHandler` serves `GET /v1/projects/{projectId}/approvals/{approvalId}` and `POST .../decision` through compact authentication and `ProjectAccess` (2026-11-22, Refs #191/#197/#18). The decision path checks Project ownership before reading the body, decodes `DecideApproval` strictly (unknown fields, a second document, a wrong media type or a body over 8 KiB are `invalid_request`) and takes the decider from the session, never from the body. A changed Evidence digest, a decided Approval and a reused idempotency key are `conflict`; foreign and missing Approvals return the same `not_found`. A same-key replay returns the original body.

The adapter maps stored Approvals to `Approval.json` without inventing data. Agent hashes are recorded as bare SHA-256 hex and are rendered in the `sha256:` Digest form. A `definition` item is described only when the owning Execution's pin is that exact committed definition; its commit is the pin's revision and `dirty` is false. A voided Approval (the contract requires the voiding Event id, which is not recorded), an uncommitted definition, an unknown Evidence kind and an agent or trigger requester without a sponsor return `internal`. Approval ids are now ULIDs, as `Ulid.json` requires. The Platform bounds rationale at 1000 bytes; the contract states 1000 characters, so multi-byte text near the limit can be refused as `invalid_request`.

Evidence: [Linux Approval HTTP record](../validation/m3/2026-11-22-linux-approval-http.md). Integration-tested with fake stores, real compact authentication and in-process requests; the seeded response is the shared fixture `Approval/valid-platform-requested.json`, validated in Go and TypeScript. Not established: production startup wiring, PostgreSQL-backed HTTP, a browser client, or macOS/Windows runs. #191/#18/M3 remain open.

`GET /v1/projects/{projectId}/approvals` (`listApprovals`) is served by the same handler (2026-11-22). `ProjectAccess.Approvals` authorizes the Project, reads the `ExecutionStore.ProjectApprovals` query (one state, newest request first, then id descending; indexed on Project, state and request order) and rechecks identity after the read; a row from another Project or state fails the read rather than being filtered. `state` defaults to `requested`; an unknown, empty or repeated `state` is `invalid_request`, and an unknown Project is `not_found`. The response is unpaginated, as the contract defines it. One Approval that cannot be represented (today only a voided one) fails the whole list as `internal` instead of being dropped. Evidence: [Linux listApprovals record](../validation/m3/2026-11-22-linux-list-approvals.md); the seeded response is the shared fixture `ApprovalList/valid-platform-requested.json`. The store query is conformance-tested against the fake and PostgreSQL 16.

## Guarded Execution HTTP adapter

`httpapi.ExecutionsHandler` serves `GET /v1/projects/{projectId}/executions/{id}` (`getExecution`) and `POST .../cancel` (`cancelExecution`) through compact authentication and `ProjectAccess` (2026-11-22, Refs #191/#18). Cancel checks Project ownership before reading the body and decodes `CancelExecution` strictly: an unknown field, a second document, a wrong media type, a body over 8 KiB, a missing or empty key, a key over 128 characters or a reason over 4000 characters is `invalid_request`. The actor comes from the session, never from the body. A reused key with another request and a new cancel of an ended Execution are `conflict`; foreign and missing Executions return the same `not_found`. Both operations answer with the Execution as read after the command, so a same-key replay returns the current state without signalling Workers again.

Under the owner's delegation (2026-11-22), `Execution.json` no longer requires `capability` and `providerId`: a domain Execution is a Workflow run, and `steps` describes what it runs. Before v1 the contract changes directly ([rule 10](../../AGENTS.md)). The adapter maps without inventing data:

- `steps` is always present, in planned order. `stepId` is the Workflow step id (the domain Step id without its `<execution id>.` prefix); `name` and `type` come from the pinned definition. A Step submitted without a Workflow names only a Capability, so it is described as a `tool` step named by its id. Skipped and refused Steps are not `executable`.
- `capability` is set only when the Execution has exactly one Step. `workItemId` is set when the Execution was started for a Work Item (ADR-0082; no public request sets it yet). `providerId`, `input`, `outputs` and `checkout` are not recorded on the domain Execution and are omitted.
- `workflowId` is omitted: domain Workflow ids are slugs, and `WorkflowId.json` requires `WF-<digits>`. Reconciling the two is open.
- A Step with an Agent snapshot, a Step missing from the pinned definition, a failed Execution or Step without an error, and an ended one without `endedAt` return `internal`. No product path binds an Agent snapshot yet.

Evidence: [Linux Execution HTTP record](../validation/m3/2026-11-22-linux-execution-http.md). Integration-tested with fake stores, real compact authentication and in-process requests; the seeded responses are the shared fixtures `Execution/valid-platform-workflow.json` and `Execution/valid-platform-single-step.json`, validated in Go and TypeScript. `createExecution` remains unserved; `listExecutionEvents` is served by a separate handler (below). Not established: production startup wiring, PostgreSQL-backed HTTP, a browser client, or macOS/Windows runs. #191/#18/M3 remain open.

`GET /v1/projects/{projectId}/executions` (`listExecutions`) is served by the same handler (2026-11-22). `ProjectAccess.Executions` authorizes the Project, reads the `ExecutionStore.ProjectExecutions` query (newest first by creation time, then id descending; indexed on Project and creation order), reads each Execution with its Steps and rechecks identity after the reads. An Execution of another Project, or a Step of another Execution, fails the read rather than being filtered. The contract defines no query parameters, so any parameter is `invalid_request` rather than silently ignored; an unknown Project is `not_found`. The response is unpaginated, as the contract defines it, and each Execution is a separate read, so the list is not one snapshot. One Execution that cannot be represented fails the whole list as `internal`. Evidence: [Linux listExecutions record](../validation/m3/2026-11-22-linux-list-executions.md); the seeded response is the shared fixture `ExecutionList/valid-platform.json`. The store query is conformance-tested against the fake and PostgreSQL 16.

### Execution Event replay over HTTP

`httpapi.ExecutionEventsHandler` serves `GET /v1/projects/{projectId}/executions/{id}/events` (`listExecutionEvents`) through compact authentication and `ProjectAccess.Events` (2026-11-22, Refs #191/#18). The Event stream and replay window are trusted composition inputs; the client supplies only `limit` (1–1000, default 1000) and `after` (a Project cursor, default 0), each once and as plain digits. Any other parameter is `invalid_request`; foreign and missing Executions return the same `not_found`.

Under the owner's decisions (2026-11-22), the contract changed directly before v1 ([rule 10](../../AGENTS.md)): `limit` is capped at the replay core's 1000, and `EventList` carries an optional `resync` (the `ResyncRequired` shape) with no events and no `nextCursor` when the cursor cannot be served. The adapter maps journal entries without inventing data:

- `seq` is the Project cursor. The event `id` is derived: the event time's Unix milliseconds, then 80 bits of SHA-256 over the Project id and cursor, in ULID text form. It is the same on every read and unique per Project cursor, but carries no randomness; the journal stores no event id.
- `execution.waiting`, `execution.completed` and `execution.cancelled` keep their names with the state entered (`completed` → `succeeded`). `execution.failed` carries the Execution's recorded error; a failed Execution is terminal, so the record read after the page holds the error written with the event.
- Step entries become `execution.step` with the state entered (`step.started` → `running`; leased, succeeded, failed, timed out, interrupted and cancelled keep their state). A failed Step carries its recorded error, read the same way. `stepId` is the Workflow step id.
- Retries, resumes, deferrals, rejected attempts, remote job records, cancel requests, stale results and Approval decisions have no faithful public shape (Approval decisions lack the Approval id and evidence digest; stale results lack fencing tokens). They are omitted, so `seq` values can skip; `nextCursor` still advances past them.
- An unknown kind, an entry of another Execution, a Step outside the Execution, a failure whose record is not failed or lacks its error, and an entry without a time fail the page as `internal` rather than being dropped.

Evidence: [Linux listExecutionEvents record](../validation/m3/2026-11-22-linux-execution-events.md). Integration-tested with fake stores, real compact authentication and in-process requests; the responses after a real cancel and for a recorded failed run are the shared fixtures `events/v1/EventList/valid-platform-cancelled.json` and `valid-platform-failed.json`, validated in Go and TypeScript. Not established at the time: Project-wide replay, the WebSocket stream, production startup wiring, PostgreSQL-backed HTTP, a browser or SDK client, or macOS/Windows runs. #191/#18/M3 remain open. The WebSocket stream was added on 2026-11-30 ([event stream](event-stream.md#websocket-delivery-adr-0075)).

## Guarded Agent HTTP adapter

`httpapi.AgentsHandler` (2026-11-30, #219, [ADR-0074](../architecture/adr/0074-project-change-events-for-work-workflows-and-agents.md)) serves `listAgents`, `createAgent`, `getAgent`, `updateAgent` and `deleteAgent` behind the compact guard.

- **Storage:** definitions live in the active clone at `.amaru/agents/<id>.yaml`. Revisions and `agent.changed` Events are recorded by the Platform.
- **Rescan first:** every call runs under the Project's Agent lock, after a rescan, so an edit made on disk is recorded before the request is evaluated.
- **Request bodies:** limited to 128 KiB. Unknown fields, `null` members, trailing data and a non-JSON media type are refused with `invalid_request`. `updateAgent` requires `expectedRevision` and at least one field. `deleteAgent` requires exactly one positive `expectedRevision` query value.
- **`conflict` (409):**
  - a duplicate id, including a present file the Platform has not recorded;
  - a stale `expectedRevision`;
  - an edit of a deleted Agent;
  - a file on disk that no longer holds the recorded head (an unrecorded or invalid edit), which is never overwritten;
  - a delete of an Agent that a valid Workflow under `.amaru/workflows` still names.

  A refused request writes no file and emits no Event.
- **Responses:** an unknown, deleted or foreign Agent or Project answers `not_found`. A no-op patch returns the head unchanged without an Event. Create answers 201 and delete answers 204. The Agent body adds `revision` and `hash` to the definition.
- **Write order:** a write renames the file before it records the revision. A crash in between leaves a changed file that the next rescan records once.

Evidence:
- Unit: coordinator and HTTP tests, including the F-7 stale edit.
- PostgreSQL: `amaru serve` with the SDK fixture. See the [Agent API record](../validation/m3/2026-11-30-linux-agent-api.md).

## Guarded Workflow HTTP adapter

`httpapi.WorkflowsHandler` (2026-11-30, #219, ADR-0074) serves `listWorkflows`, `createWorkflow`, `getWorkflow`, `updateWorkflow`, `deleteWorkflow` and `getWorkflowSource` with the Agent adapter's rules: rescan first, strict bodies (here up to 1 MiB), and `conflict` for a stale revision, a deleted Workflow, a duplicate or an unrecorded or invalid file, which is never overwritten. For Agents and Workflows alike, an active clone whose definition directory cannot be listed (missing, unreadable or a symbolic link) answers `conflict`, as for Project reads. It never answers an empty catalog, and the cause is not disclosed.

**Owner decisions (2026-11-30):**
- Ids are slugs, optionally derived from the name.
- `type` and `layout` are part of the definition.
- Step ids are author-chosen slugs.
- `reviews` names a step id.
- `timeoutSeconds` is in the contract; the `tool` label is dropped; `trigger` steps are refused.
- A `draft` may have no steps, but `createWorkflow` defaults to `active`, so an empty create must say `draft`.
- Delete but no PUT.
- `getWorkflowSource` returns the stored YAML as `application/yaml`, valid or not, so an invalid edit can be read and fixed.
- `runWorkflow` stays pending: runs pin committed definitions, and working-tree runs are a separate decision.

Evidence: unit (coordinator and HTTP) and PostgreSQL `amaru serve` with the SDK fixture; see the [Workflow API record](../validation/m3/2026-11-30-linux-workflow-api.md).

## Guarded Work HTTP adapter

`httpapi.WorkHandler` (2026-12-01, Refs #219/#191/#18) serves `listWorkPackages`, `createWorkPackage`, `getWorkPackage`, `updateWorkPackage`, `listWorkItems`, `createWorkItem`, `getWorkItem` and `updateWorkItem` behind the compact guard, over `coordinator.WorkService` ([ADR-0070](../architecture/adr/0070-project-scoped-work-command-contract.md), [ADR-0076](../architecture/adr/0076-map-work-workflow-links-delivery-loop-and-dependency-regression.md)).
- Every mutation needs `idempotencyKey`; updates also need `expectedVersion` and at least one field. A null field, an unknown field (including the removed `deliveryLoop`) or a query parameter is `invalid_request`.
- `ProjectAccess` authorizes the Project, then the service checks that the target (the Package of a new Item, or the record to update) is in that Project before it looks up a recorded outcome. Another Project's Work is `not_found` and no outcome is disclosed.
- The fingerprint covers the actor, the Project, the target, the expected version and every normalized field. An omitted owner is `{"kind":"human"}`, absent text is empty, absent dependencies are `[]`, and `reopenReason` is trimmed. A replay returns the original outcome with the same status, even after later edits or a restart; the same key with another request is `conflict`.
- Then the version, the transition and the dependency graph are checked on the locked state, and `workflowId` must name a live Workflow of the Project (the same rescan-then-read as `getWorkflow`).
- Errors: a stale version, a reused key, a refused transition, an unmet dependency or no key left is `conflict`; a cycle, a foreign or missing dependency, an unknown `workflowId` or a bad reopen reason is `invalid_request`.
- Each commit writes one `work.package.changed` or `work.item.changed` Event with `change`, `version`, `status`, `previousStatus` when it changed, `actor {kind: human}`, the command key as `correlationId`, and on a reopen `reopenReason` and `regressedDependents`.
- `external` is never set, and Work cannot be deleted through the API.

Evidence: unit (coordinator and HTTP, with fakes) and PostgreSQL `amaru serve` with the SDK fixture; see the [Work API record](../validation/m3/2026-12-01-linux-work-api.md).

## Product handler assembly

`httpapi.ProductHandler` (2026-11-22, Refs #191/#18) assembles every served adapter — Projects, settings, Agents, Workflows, Work, Approvals, Executions, Execution Events and the event stream — behind one router bound to the Instance's Auth, with one `ProjectAccess` for the Project-scoped routes. It is the handler factory the Platform HTTP owner takes. A request matching no served route, including a served path with another method, answers `not_found` in the contract's error shape behind the transport guard. A test accounts for every OpenAPI operation as served here, served by the HTTP owner or auth (`/health`, `/auth/*`), or pending; the pending set is `createExecution`, `runWorkflow`, Teams, Artifacts, the delivery-loop ledger, Providers and Capabilities.

Evidence: [Linux product composition record](../validation/m3/2026-11-22-linux-product-handler-postgres.md). The Execution, cancel, Execution Event, Approval list, settings and Project routes are integration-tested over PostgreSQL 16 and real loopback through the actual Lifecycle, Storage, Schema, Recovery and HTTP owners, including a restart on the same database. `Recovery` now wires the PostgreSQL trust, grant, Skill and context stores ([Recovery Policy stores record](../validation/m3/2026-11-30-linux-recovery-policy-stores.md)). `amaru serve` runs the same composition as a real process ([serve record](../validation/m3/2026-11-30-linux-amaru-serve.md)): Project list and browser attach through the production Git inspector, with Host, Origin and CSRF rejections that change nothing. Not established: Approval decision over PostgreSQL HTTP, the SDK against the served process, an actual browser, or macOS/Windows runs.
