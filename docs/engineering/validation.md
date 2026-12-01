# Validation

What can be checked locally today, and how to report it.

## Commands

| Command | What it does | Needs |
|---|---|---|
| `make check` | Runs all of the below. | Go ≥ 1.27, or Go ≥ 1.21 with `GOTOOLCHAIN=auto` (downloads 1.27) |
| `make fmt` | Fails if any Go file under `tools/doccheck`, the spike, `packages/contracts` or `services/platform` is not `gofmt`-formatted. | Go |
| `make vet` | `go vet` on `tools/doccheck`. | Go |
| `make test` | Unit tests of `tools/doccheck` (`-count=1`). | Go |
| `make contracts-test` | `go vet` and tests in `packages/contracts`: every schema parses and has a unique `$id`, every `$ref` resolves, `operationId`s are unique, no prototype names remain, and the route-drift guard (`routeguard`). Also validates the shared fixture corpus (`fixtures/manifest.json`, schemas and Worker Protobuf) in Go: declared outcome and error id per fixture, manifest and directory in sync, coverage of each area, no secret-like values or prototype names in fixtures (API-002). | Go, `buf` |
| `make contracts-proto` | In `packages/contracts`: `buf lint`, `buf format -d --exit-code`, and `buf breaking` against `baseline/worker-v1.binpb`. | `buf` (verified with 1.69.0) |
| `make contracts-ts` | In `packages/contracts`: `pnpm install --frozen-lockfile`, `tsc --noEmit`, the same fixture corpus validated with Ajv (Draft 2020-12) and `@bufbuild/protobuf`, and a parity check: Go and TypeScript each write one `fixture<TAB>outcome` line per fixture and the two files must be identical. | Node >= 22.18, pnpm (verified with Node 25.7, pnpm 11.5) |
| `make sdk-ts` | In `packages/sdk`: `pnpm install --frozen-lockfile`, the staleness check (regenerates `src/generated/schema.ts` from `packages/contracts/openapi` with `openapi-typescript` and fails if the committed file differs), `tsc --noEmit` (includes compile-time checks that unknown routes and missing parameters are type errors), and unit tests of the typed client (fake `fetch`) and the event stream (fake sockets: cursor resume, gap, resync, backoff, give-up). On Linux it also builds the test-only Go auth/Project fixture and runs two generated SDK clients over loopback with real temporary Git Projects and fake storage; see the [Project SDK record](../validation/m3/2026-11-13-linux-prj-002-project-sdk.md). | Node ≥ 22.18, `pnpm`; Go and Git for the Linux SDK integration |
| `make platform-test` | In `services/platform`: `go vet` for the host and, as an early signal only, for Windows and macOS; `go vet -tags pg` (compile check of the PostgreSQL tests) and `go test` of the domain state machines (every state pair against the documented lifecycle) and the architecture test (core imports no OS, process, network, vendor or adapter package). | Go |
| `make platform-test-pg` | In `services/platform`: `go test -tags pg`, the PostgreSQL-backed adapter tests (the coordinator crash-injection matrix and Linux child-process kill suite, the Worker-interface assignment suite, the idempotent-command and concurrency-limit suites and the `ExecutionStore` behavior suite against PostgreSQL; migration runner: fresh and repeated apply, forward upgrade, downgrade refusal, rollback and retry of a failing file, out-of-order refusal, concurrent runners, lock timeout). Needs `AMARU_TEST_PG`, a DSN whose role may create databases; it first installs the SDK's pinned dependencies (`pnpm install --frozen-lockfile`), because the SDK PostgreSQL fixture runs Node against the SDK; **not part of `make check`** (`make check` only compiles them with `go vet -tags pg`). Linux only so far. | Go, a PostgreSQL server, Node and pnpm |
| `make docs-check` | Runs `doccheck` on the repository: relative links and anchors, unclosed fences and empty Mermaid blocks, ADR names/frontmatter/numbering and the DECISIONS index, Skill frontmatter and `.claude/skills` symlinks. | Go |

`doccheck` is offline: it does **not** check external URLs, Mermaid syntax (only that blocks are non-empty and closed), spelling, or whether prose is true. Those need review (`documentation-maintenance` Skill).

No hosted CI is configured; local results are not CI results.

The [POL-003 continuation assessment](../validation/m3/2026-11-14-linux-pol-003-assessment.md) inventories existing Grant/Approval Audit writes, missing expiry/Policy mutation semantics and the #135 prerequisite absent from #16. Its fake-backed checks do not establish persistence-failure rollback or complete POL-003 acceptance. The [POL-003 audit record](../validation/m3/2026-12-01-linux-pol-003-audit.md) adds PostgreSQL forced-failure atomicity for every audited write and the [ADR-0077](../architecture/adr/0077-audit-reasons-and-scope-for-authority-changes-in-m3.md) reason rules.

Native Linux TCP6 discovery and launch-code exchange have a [bounded integration record](../validation/m3/2026-11-20-linux-iam-001-ipv6-live.md). The test uses an adapter server and an explicit session cookie.

## Evidence levels
Use these words in reports and docs:
- **Unit-tested**: automated tests with fakes cover the behavior.
- **Integration-tested**: automated tests exercise real components together (real process, real files, real network on loopback).
- **Real-validated**: a recorded manual or end-to-end run against the real tool or service, with date, versions and result written down in the repo.
- **Not validated**: none of the above. Say so.

A test that was not run is not evidence. A green local run is not CI. A fake-backed test is not real validation.

## Reporting
State for each check: exact command, outcome (pass/fail, counts), and anything skipped and why (missing tool, no network, platform not available).

## Cross-platform validation (M3 and M4)

Status: **adopted for planning**, amended by the product owner on 2026-11-12. Linux is the required M3 acceptance platform; native macOS and Windows validation is best effort and missing evidence does not block M3 integration or exit. M4 retains its native three-OS exit requirements ([roadmap M3](../architecture/ROADMAP.md#m3-platform-core), [M4](../architecture/ROADMAP.md#m4-local-mvp), PRD §12, NFR-1). No hosted CI is planned, so the matrix is run on real machines and recorded. The M3 exception is an explicit owner scope decision, not evidence that other OSes work.

### Platforms
A run counts for an OS only when it executes natively on that OS: Linux (x86_64), macOS (Apple silicon) and Windows (x86_64, 10 or 11), on physical machines or full VMs. WSL, Docker on macOS or Windows, Wine and cross-compilation do not count for the OS they emulate; `GOOS=<os> go vet`/`go build` on another machine is a useful early signal, not evidence.

### What runs where
| Check | Linux | macOS | Windows | Notes |
|---|---|---|---|---|
| `make check` (fmt, vet, unit and architecture tests, `docs-check`, and the targets M2–M4 add: contract fixtures, SDK staleness, Web unit tests) | native | native | native | For M3, Linux is required and the other OSes are best effort; M4 still requires all three. On Windows, run it from Git Bash with GNU Make, or run the commands the Makefile target lists. |
| Storage, migration and start-up-lock tests on bundled PostgreSQL | native | native | native | Socket on Linux/macOS, loopback port + SCRAM on Windows (DEPLOYMENT). |
| Crash-injection suite, timeouts, restart recovery | native | native | native | Process and file-lock semantics differ per OS (WP-M3-03). |
| Process-tree cancel | native | native | native (best effort for M3) | Windows process-tree behavior (GAP-05) remains not validated until a native run is recorded. |
| Worktree tests (ENV-010) | native | native | native | Path and file-locking behavior. |
| Loopback authentication tests (Origin, Host, CSRF; ADR-0034) | native | native | native | Listener and browser-launch behavior. |
| Browser end-to-end tests (M4) | native | native | native | Chromium on each OS at least. |
| Automated accessibility checks (M4) | one OS | — | — | DOM-level; one OS is enough. |
| Recorded headless run with a real agent provider (M3 exit) | recorded | recorded | recorded | M3 requires a recorded Linux run; other OSes are best effort. WP-M3-05 still needs one recorded run per provider. |
| Install from the signed archive and recorded supervised run on a real Go repository (M4 exit, WRK-004, NFR-1) | recorded | recorded | recorded | No Docker and no admin rights. |

Checks that only read text (`docs-check`, gofmt, pure contract fixtures) give the same result everywhere; they still run in every OS's `make check`, which is cheap.

### Evidence
- **Same commit**: a milestone's OS evidence is for one commit on `main` (the exit candidate), or for the head of the integration PR when a Work Package's *Done when* names three OSes. A later change to code the run covered makes the record stale; re-run before closing.
- **Record**: one Markdown file per OS run under `docs/validation/<milestone>/`, named `<YYYY-MM-DD>-<os>-<scope>.md` (the directory is created with the first record). It states: date; commit SHA; OS name, version and architecture; machine kind (physical or VM); tool versions (`go version`, Node, PostgreSQL bundle, browser, agent CLI); the exact commands; pass/fail and counts per command; skipped or failing tests with the reason; who ran it. Logs too large for the record are attached to the GitHub comment and linked from the record; they must not contain secrets.
- **GitHub**: the person who ran it comments on the Work Package issue (or the exit issue) with the OS, the commit SHA and a link to the record, and ticks that OS in the issue's OS matrix checklist. The record itself is merged through a `docs/` PR.

### Blocking
- For remaining M3 Work Packages and the M3 exit, Linux evidence is required; missing macOS/Windows runs are recorded as **not validated**, not blockers. M4 Work Packages and the M4 exit (WP-M4-07) retain their native OS requirements; a missing or failing required OS blocks those criteria.
- Only the product owner may change an exit criterion, by changing the roadmap in a reviewed PR; a missing environment is never a reason to tick a box.

### Scope decision (product owner, 2026-10-28)
Historical decision, extended for M3 exit by the 2026-11-12 amendment below.
While the Platform is built on Linux, **Windows and macOS runs are deferred**: only best-effort compatibility is kept (code compiles and vets for both; no OS-specific claim is made). Work Packages whose *Done when* names three OSes may be integrated with Linux evidence only, and every Windows or macOS item is then recorded as **not validated** in the WP's validation record and its integration PR; nothing is described as working on those OSes. The deferred items stay owed: they are picked up before the M3 exit and are a blocker for the M3 exit issue unless the product owner changes the roadmap in a reviewed PR. First used by WP-M3-03 ([record](../validation/m3/2026-10-28-linux-wp-m3-03.md)): the Windows process-tree cancel is not validated.

### Coordination
- Before the first M3 integration PR, the product owner names in the M3 exit issue who provides each OS (person and machine or VM); likewise for M4 in WP-M4-07. Default owner for all three OSes is the product owner until they delegate an OS in a comment on the exit issue (decided 2026-10-25). The machine or VM used for each OS is listed in the issue before its first run.
- The contributor who opens an integration PR runs `make check` on Linux for remaining M3 work; macOS/Windows runs are best effort and their gaps stay recorded. Where M4 requires three OSes, request the other native runs and keep the PR open until the required records exist.
- If hosted CI is introduced later (by an ADR), its runs may replace the native `make check` rows, not the recorded runs.
- **Hosted runners (product owner decision, 2026-10-26, in the WP-M1-02 session):** GitHub-hosted runners (Linux, macOS Apple silicon, Windows) are accepted as the native environment for building and validating the Platform and the desktop app on macOS and Windows. They are full VMs, so they satisfy the native rule above; the record still names the runner image and states what a runner cannot show (for example Windows runners run as an administrator, so non-admin behavior is not shown). The first use is the scoped workflow `.github/workflows/spike-m1-02.yml` for WP-M1-02. Integrations that need a Windows or macOS machine with third-party software installed (for example an Unreal Engine MCP inside a VM) are a separate concern, deferred, and not a blocker for these Work Packages. Introducing a general CI pipeline still needs its own decision; this entry covers only what is named here.


### Scope decision (product owner, 2026-11-12)
The owner stated "Cross-platform is best effort only for now, our main target is Linux" and selected **All remaining M3** when asked whether this includes milestone exit. Linux checks remain required. Native macOS/Windows runs and recorded provider runs on those OSes are best effort and do not block remaining M3 work or M3 exit. Keep compatibility checks and record each unrun platform as **not validated**; do not mark it passed. This changes the earlier obligation to complete those runs before M3 exit, not the M4 criteria or the security baseline. See the amended [M3 roadmap](../architecture/ROADMAP.md#m3-platform-core).

## Work Item directory separation (ENV-010)

The [Linux ENV-010 directory-alias record](../validation/m3/2026-11-13-linux-env-010-directory-alias.md) covers refusal of aliased Work Item directories and the refreshed #19 queue. Provider directory separation and test-helper confinement evidence do not establish production Worker launch or enforced-root reporting.

## Embedded Worker boundary (ENV-001)

`make check` runs the coordinator assignment and cancellation suites over both the in-process link and a shared JSON serialization stand-in, plus `TestWorkerInterfaceParity` with the actual embedded Worker and a fake Runner. The latter checks success/failure, requested cancellation before result acknowledgement, duplicate-result deduplication, and restart recovery while the old Lease is still live (idempotent re-lease or non-idempotent interruption). Repeated reconciliation preserves settled state and Events. The Worker production package imports only the ports package within the module; the architecture test enforces that boundary.

These are fake-backed integration tests, not remote-worker or real-provider validation. The serialized link is not WebSocket/Protobuf and does not establish separate-process enrollment, reconnect or network behavior. Restart cases replace coordinator/Worker instances over a retained fake store; process-kill/PostgreSQL evidence belongs to the [EXE-002 record](../validation/m3/2026-11-12-linux-exe-002.md). See the [Linux ENV-001 record](../validation/m3/2026-11-12-linux-env-001.md) for commands and remaining limitations.

## Worker session shutdown

`make check` includes deterministic cancellation regressions for assignment, all Worker message handlers and sends. Session cancellation returns nil; unrelated store or transport failures remain observable. The Linux PostgreSQL reproduction, durability checks and limitations are recorded in the [Worker shutdown validation](../validation/m3/2026-11-12-linux-worker-shutdown.md).

The coordinator also captures its wake subscription before inspecting queued work. A deterministic fake-store regression submits after an empty queue snapshot and verifies assignment without another Offer or wake. Linux evidence and the distinction from the earlier independent-Project timeout are recorded in the [coordinator wake validation](../validation/m3/2026-11-13-linux-coordinator-wake.md).

## Concurrency limits (EXE-006)

The shared `LimitsSuite` runs over both in-process and JSON serialization links with the fake Execution store in `make check`, and against PostgreSQL in `make platform-test-pg`. It checks the default two slots per Project, independent Projects/Environments, global capacity, queued reasons and zero-as-uncapped configuration. For each scope, simultaneous Worker offers compete for one slot while the other two limits also apply. Success, failure and acknowledged cancellation free capacity once; a cancel request alone keeps the held slot. Duplicate results preserve Events and cannot admit an extra assignment. Startup reconciliation removes a lost running Lease; a repeated reconciliation does not release capacity again.

This is one coordinator serving multiple Worker sessions, not distributed scheduling across Platform processes. All leased/running Steps currently count, including non-agent Steps; agent-only accounting and per-Project overrides are not implemented. A zero limit means uncapped, not disabled; zero Worker credit is tested separately. Queued state/reasons are verified through the store, not a client UI. See the [Linux EXE-006 record](../validation/m3/2026-11-12-linux-exe-006.md) for evidence and limitations.

The [Linux ART-002 Step-attribution record](../validation/m3/2026-11-13-linux-art-002-step-attribution.md) covers rejection of unknown Step references in Evidence Events and Approval gates. It does not establish API access isolation or snapshot consistency.

## Usage capture (ART-002 bounded slice)

The [Linux Usage capture record](../validation/m3/2026-11-13-linux-art-002-usage-capture.md) covers Worker-result mapping, fenced attribution, atomic completion/capture/publication intent, replay conflicts and explicit unknown values. This does not establish public Event delivery, authorized API exposure, a consistent bundle snapshot or full ART-002 acceptance.


## Internal Evidence read scope (ART-002)

The [Linux read-scope record](../validation/m3/2026-11-14-linux-art-002-read-scope.md) covers one PostgreSQL transaction for all currently recorded bundle metadata, concurrent commits, audit pagination, cancellation and rollback. Lifecycle fakes run in `make check`; PostgreSQL cases require `make platform-test-pg`. This is internal metadata consistency evidence only: authorization, API exposure, blob availability and full ART-002 acceptance remain unvalidated.

The [audit-page validation record](../validation/m3/2026-11-14-linux-art-002-audit-pages.md) covers rejection of oversized, duplicate, descending and non-advancing pages by the Evidence Reader. This does not bound the total audit history or complete the ART-002 walkthrough.

The [Step-identity validation record](../validation/m3/2026-11-14-linux-art-002-step-identity.md) covers rejection of empty/duplicate Step IDs and duplicate contexts by the shared Evidence assembler. This does not establish new recorder or public API acceptance.

The [context-gap record](../validation/m3/2026-11-14-linux-art-002-context-gaps.md)
covers explicit per-Step and bundle reporting of absent recorded context,
including terminal Executions. It does not infer why context is absent or
establish recorder completeness or public API acceptance.

The [internal multi-Step walkthrough record](../validation/m3/2026-11-14-linux-art-002-multi-step-walkthrough.md) covers Coordinator/store/Reader composition with fake Worker results, context, explicit Artifact ingest, Approval/Audit, Usage, ordered Events and an explicitly cancelled terminal bundle. It records the #19 base's missing normal Execution completion, absent gated-Step context and remaining recorder gaps. It does not complete #124 or the parent #19 audit chain.

The [Artifact replay conflict record](../validation/m3/2026-11-14-linux-art-002-artifact-replay.md) covers fake/PostgreSQL capture-key replay rejection and changed-byte ingester retries with fake/filesystem blobs. It preserves original versions and exact replays; full ART-002 acceptance remains open.

The [bundle ownership record](../validation/m3/2026-11-14-linux-art-002-bundle-ownership.md) covers isolation of the assembled, hashed Evidence from later changes to its input records. It does not make the returned Go value immutable or complete ART-002 acceptance.

The [public read contract proposal record](../validation/m3/2026-11-14-linux-art-002-read-contract-proposal.md) records #400 exact-head review/merge and the next proposed decision in ADR-0071. It provides no runtime Evidence API acceptance; owner approval and implementation remain required.

The [Evidence API record](../validation/m3/2026-12-01-linux-art-002-evidence-api.md) covers `getExecutionEvidence` (ADR-0071): the projection, completeness, digest, availability, limits and error mapping, with fake stores and on PostgreSQL across two Projects.

The [definition integrity record](../validation/m3/2026-11-14-linux-art-002-definition-integrity.md)
covers rejection of damaged pinned Workflow definitions during internal Evidence
assembly and Reader error propagation. It does not establish definition
authenticity, public API access or complete ART-002 acceptance.

The [context integrity record](../validation/m3/2026-11-14-linux-art-002-context-integrity.md)
covers rejection of damaged recorded Step contexts during internal Evidence assembly
and Reader error propagation. It does not establish context authenticity, item-level
integrity, public access or complete ART-002 acceptance.

The [timeout Usage validation record](../validation/m3/2026-11-14-linux-art-002-timeout-usage.md) covers Worker-reported timeout capture/replay and refusal of late enrichment after a Platform-settled timeout. This is shared fake/PostgreSQL acceptance evidence for existing behavior, not full ART-002 acceptance.

### Local authentication (IAM-001)

Session-bound CSRF rejection and the current launch/session/Host/Origin/WebSocket
and Linux permission coverage audit are recorded in the
[IAM-001 session CSRF verification](../validation/m3/2026-11-13-linux-iam-001-session-csrf.md).
The default Auth tests reject another live session's valid token for mutations
and logout, preserve both sessions after rejection, and verify each own-token
positive control.

`make check` includes the compact auth/discovery Go tests, auth schema/fixture parity and SDK integration against a test-only Go loopback server. On Linux the discovery tests check native private modes and cross-process ownership. Real browser validation is separate: from `services/platform`, run `go test -tags browser -count=1 -run TestFirefoxLaunchSessionAndLogout -v ./internal/adapter/localauth`. It launches isolated native Firefox profiles, discards diagnostics that could include launch URLs and tests localhost/IPv4/IPv6 loopback cookie, CSRF and WebSocket revocation. The [IPv6 IAM-001 record](../validation/m3/2026-11-13-linux-iam-001-ipv6.md) records the native Linux Firefox IPv6 run and exact Host/Origin/session rejection coverage. Evidence and unvalidated composition/platform items: [2026-11-12 IAM-001](../validation/m3/2026-11-12-linux-iam-001.md).

The IAM-001 evidence matrix records each #92 criterion, its evidence level and the owner of each remaining gap.

OBS-001 HTTP log-error callback panic containment: [Linux regression record](../validation/m3/2026-11-14-linux-obs-001-callback-panic.md).

OBS-001 HTTP 101/final status capture: [Linux loopback regression record](../validation/m3/2026-11-14-linux-obs-001-upgrade-status.md).

OBS-001 records of the real `amaru serve` process (JSON, Instance and correlation ids, authorized Project ids, secret fixtures): [Linux serve log record](../validation/m3/2026-12-01-linux-obs-001-serve.md).

OBS-001 operational logging adapter evidence and remaining composition gates: [Linux record](../validation/m3/2026-11-12-linux-obs-001.md). `make check` includes secret-fixture capture, command/auth composition tests and [Worker Runner diagnostic tests](../validation/m3/2026-11-13-linux-obs-001-worker.md); it does not validate a running composed Platform server.

Project HTTP/settings composition has a PostgreSQL-tagged two-client test and pool-reopen/rollback checks: [#191 Linux evidence](../validation/m3/2026-11-13-linux-prj-002-http-postgres.md). Run `go test -race -count=1 -tags pg ./internal/adapter/httpapi` from `services/platform` with a disposable `AMARU_TEST_PG` server. Default checks run the shared fake-backed cases and only compile/vet the tagged test. This is adapter integration evidence, not product startup or database/process restart.

The opt-in `TestProjectsPostgresSDKRecreation` adds the actual TypeScript SDK to Project/settings HTTP and PostgreSQL composition. Install the SDK's existing locked dependencies with `cd packages/sdk && pnpm install --frozen-lockfile`, then run `go test -race -count=1 -tags pg -run TestProjectsPostgresSDKRecreation -v ./internal/adapter/httpapi` from `services/platform` with `AMARU_TEST_PG` set. It requires Node >=22.18 and Git; it is outside the default Node test glob and default Go tests. The existing disposable-database helper owns database creation/cleanup. No dependencies, production infrastructure or contracts are added. Evidence and limits: [SDK PostgreSQL record](../validation/m3/2026-11-13-linux-prj-002-sdk-postgres.md).

The same opt-in SDK PostgreSQL test also injects a database failure after clone insertion for reattachment and first attachment, checks fixed SDK errors and unchanged Project/settings state, then repeats readback with fresh owners. See the [SDK rollback record](../validation/m3/2026-11-13-linux-prj-002-sdk-rollback.md), including the refreshed M3 acceptance and designated queues.

## Platform process lifecycle

The #357 [accepted ADR-0068](../architecture/adr/0068-platform-process-readiness-and-bounded-shutdown.md) has [isolated Lane compatibility evidence and a production failure matrix](../validation/m3/2026-11-13-platform-lifecycle-proposal.md). This is not production bootstrap, PostgreSQL process restart or NATS/outbox validation. Lane v2.1.0 is pinned and used in operational diagnostic tests; the [bounded safe handoff](../validation/m3/2026-11-13-linux-lifecycle-diagnostics.md) is implemented, with product entrypoint composition still pending. Implementation must retain existing embedded Worker cancel-and-join/no-result and durable reconciliation tests.

The [lifecycle diagnostic consumer record](../validation/m3/2026-11-15-linux-lifecycle-diagnostic-consumer.md) adds reusable queue draining through the operational logger, with trusted identity, cancellation, safe sink failures and producer progress under a stalled sink. It runs in real Lane failure tests and HTTP lifecycle adapter composition; production entrypoint wiring and a process exit on stalled-consumer timeout remain unvalidated.

`internal/platform` now supplies the external storage pool and schema owners: real Lane tests with fake SQL connections in `make check`, plus `TestPostgresStorageSchemaLifecycle` in `make platform-test-pg`. The latter creates a fresh database, checks all migrations before dependent readiness, retains data through failed later-stage startup and owner recreation, and verifies pool closure with the operator-owned server still running. [Linux evidence](../validation/m3/2026-11-13-linux-storage-lifecycle.md) records the driver-panic/cleanup limits; product bootstrap and remaining lifecycle stages are still pending.

Recovery readiness is covered by `go test -race -count=1 ./internal/platform` from `services/platform`. The PostgreSQL-tagged `TestPostgresStorageSchemaLifecycle` now also runs recovery before dependent admission: a persisted ordinary running Step becomes interrupted, an idempotent running Step returns to queued, and a later fresh owner does not repeat state or Events. See [Linux recovery evidence](../validation/m3/2026-11-13-linux-recovery-lifecycle.md); owner/pool recreation is not process/server restart.

The HTTP/Auth/discovery owner is included in `make check`; on Linux, `go test -race -count=1 ./internal/platform -run TestHTTP` from `services/platform` exercises readiness-gated publication, native/browser settings requests, partial startup/competing-owner rollback, restart rotation, ordinary-request draining, hijacked connection closure and forced shutdown. [HTTP lifecycle evidence](../validation/m3/2026-11-14-linux-iam-001-http-lifecycle.md) distinguishes these Lane/loopback/fake-storage tests from production startup, browser and product Event acceptance. Linux tests also cover publication through the per-user default. The production entrypoint and `amaru open` remain unimplemented.

`Lifecycle` watchdog tests run with `go test -race -count=1 ./internal/platform`: stuck Start/readiness/Stop, healthy lifetime past startup expiry, cancellation ordering, failure classification, single-use ownership and pool retention through rollback. Driver-panic subprocesses use the watchdog with an uncancelled parent. [Linux evidence](../validation/m3/2026-11-13-linux-startup-watchdog.md) records the initial cancellation-ordering regression and its correction. Process exit, child reaping and the remaining product stages are not validated by these helpers.

`TestLifecycleAggregateShutdownBudget` uses disposable child processes to strand Start or Stop after healthy readiness. It verifies bounded deadline failure, closed admission, the same expired deadline for late Stops and rejection of in-process reuse. The harness maps that failure to a nonzero exit; production exit wiring and owned-child reaping remain unvalidated. See the [Linux shutdown-budget record](../validation/m3/2026-11-15-linux-aggregate-shutdown-budget.md).

On Linux, `TestLifecycleSignals` delivers SIGINT and SIGTERM both after aggregate readiness and while a child Lifecycle waits for startup readiness. Clean Stop, Stop error and Stop panic cases verify admission/cancellation ordering, joins, reverse cleanup, silent process channels and test-owned exit classification. Cooperative startup cases also verify that the later dependent stage never starts and readiness joins before cleanup finishes. Stuck Stop and uncooperative readiness cases verify deadline failure, the same expired cleanup deadline at the earlier stage and rejection of in-process reuse. These eighteen subprocess cases run in `make check`; they do not validate owned-child reaping. The `amaru serve` process is covered below. See the [Linux signal evidence](../validation/m3/2026-11-15-linux-lifecycle-signals.md), [startup signal evidence](../validation/m3/2026-11-15-linux-lifecycle-startup-signals.md), [signal shutdown-budget evidence](../validation/m3/2026-11-15-linux-signal-shutdown-budget.md) and [stranded readiness evidence](../validation/m3/2026-11-15-linux-signal-readiness-timeout.md).

`amaru serve` ([ADR-0073](../architecture/adr/0073-serve-the-compact-platform-from-one-composition-root.md)) has two test levels in `services/platform/cmd/amaru`. On Linux, `make check` runs its refusals: missing, blank, invalid and unreachable `AMARU_DATABASE_URL` exit 1 with static messages that leak no part of the connection string, and extra arguments exit 2. With a disposable `AMARU_TEST_PG` server, `go test -race -count=1 -tags pg -run TestServe ./cmd/amaru` from `services/platform` (also part of `make platform-test-pg`) starts the real command as a child process. Using only discovery and the public API, it checks health, native and browser authentication, Host/Origin/CSRF rejections that change nothing, and a real Git attach. It then checks SIGTERM exit 0 with publication removed, a restart on the same database with rotated credentials and retained Projects, SIGINT exit 0, and that stderr contains no secrets. `TestServeAnswersTheSDKWithinTheContract` drives the same process with the generated TypeScript SDK (`packages/sdk/test/serve.fixture.ts`) before and after a restart, then `TestServedResponsesMatchTheContract` in `packages/contracts` validates every captured response body against the schema OpenAPI declares for its operation and status, and every recorded `events` frame against `events/Frame.json`. Requires Git, Node and the SDK dependencies. Evidence: [serve record](../validation/m3/2026-11-30-linux-amaru-serve.md), [served contract record](../validation/m3/2026-11-30-linux-serve-sdk-contract.md).

Execution lifecycle owners are covered by `go test -race -count=1 ./internal/platform ./internal/coordinator ./internal/worker/embedded ./internal/arch` from `services/platform`. Tests exercise recovery/transport/Offer readiness, successful execution, failure on unexpected link exit, withheld readiness on failed initial Offer, bounded Worker join, open link through attempt cleanup and unchanged durable Execution/Steps/Events on process cancellation. A Coordinator regression reproduces return before receive-pump exit; join and panic/error propagation are covered separately. [Linux evidence](../validation/m3/2026-11-13-linux-execution-lifecycle.md) records scope and remaining process acceptance gates.

Operational sink panic containment has [Linux evidence](../validation/m3/2026-11-13-linux-log-sink-panic.md): repeated safe errors and loopback HTTP success/rejection/panic without raw server diagnostics. This covers the writer boundary, not complete product channel capture or recovery of partial log records.

HTTP response I/O failure diagnostics have [Linux evidence](../validation/m3/2026-11-14-linux-obs-001-response-io.md): injected write, short-write, flush and hijack failures retain their handler results and emit a static safe failure cause. Selected HTTP status does not prove delivery; buffered failures after handler return and direct hijacked-connection I/O remain outside this capture. The HTTP middleware records a deliberate `http.ErrAbortHandler` as `failed` with the fixed `response_aborted` cause. Unexpected handler panics still use the `panicked` outcome.

HTTP status after a recovered invalid-header panic has [Linux integration evidence](../validation/m3/2026-11-14-linux-obs-001-header-recovery.md): explicit headers, body writes and flushes retain matching wire/JSON status, correlation and secret omission. This covers handler recovery at the wrapper boundary; it does not prove network delivery or complete OBS-001 acceptance.

The actual Platform `Lifecycle` diagnostic queue/logger composition has
[fake-stage Linux evidence](../validation/m3/2026-11-14-linux-obs-001-lifecycle.md):
trusted drain identity, omitted raw failure data, preserved failure/admission
behavior and post-join queue drain, including nil/full queues. This test-only
coverage does not establish a running product bootstrap or complete OBS-001.

The [HTTP/Lifecycle diagnostic composition record](../validation/m3/2026-11-14-linux-obs-001-http-lifecycle-capture.md)
extends the real loopback/Auth/discovery/Project settings test with JSON parsing,
trusted per-request correlation, rejected-request fixtures and post-join Lifecycle
queue drain through the same logger. Run
`go test -race -count=1 -run '^TestHTTPDiscoveryAdmissionAndProductAuthentication$' ./internal/platform`
from `services/platform`. This is fake-storage component integration; production
entrypoint/consumer ownership and complete process-channel capture remain open.

The [Worker process-channel record](../validation/m3/2026-11-14-linux-obs-001-worker-channels.md) covers actual Lifecycle/Coordinator/session/Worker composition in child processes with fake storage/Provider, terminal state checks and stdout/stderr secret-fixture capture for success, failure, panic and explicit cancellation. It runs in `make check`; the child helper skips in the parent and executes once per scenario. This is integration evidence, not production startup or a real Provider run.

The [Project query authority record](../validation/m3/2026-11-14-linux-prj-002-read-authority.md) covers revocation/cancellation during existing query IO, zero results on read failure, and the #401 exact-head proposal review/merge. It does not implement a public Evidence route or complete #191/M3 acceptance.

The [settings session IO record](../validation/m3/2026-11-14-linux-prj-002-settings-session-io.md) covers actual session logout during the settings-store read through the HTTP handler, refusal before PATCH body consumption, and continued access by a second session. These are deterministic integration tests with fake storage, not browser, PostgreSQL or full #191 acceptance.

The [mutation resource IO record](../validation/m3/2026-11-14-linux-prj-002-mutation-session-io.md)
covers `ProjectAccess` Cancel, Approval decision, ResumeStep and AbandonStep
checks after blocking ownership reads. Its deterministic matrix includes fresh
mutations, replay, revocation, cancellation, changed human identity and preserved
storage/missing/foreign errors. These are fake-backed unit tests, without an
atomic authorization/commit guarantee or new public mutation routes.


The [Project lookup identity record](../validation/m3/2026-11-14-linux-prj-002-lookup-identity.md)
covers the shared Project authorization helper retaining the pre-lookup human ID.
Its fake-backed read/Submit matrix checks replacement-identity denial before
resource access or coordinator replay/mutation, original attribution, and error
precedence. This is unit evidence, not a new HTTP/session or PostgreSQL run.


The [Workflow identity record](../validation/m3/2026-11-14-linux-prj-002-workflow-identity.md)
covers original-human binding across committed source loading and submission,
including post-source error precedence and denial before replay or mutation.
It is fake-backed unit evidence, not a public Workflow HTTP/SDK or PostgreSQL run.


The [query identity record](../validation/m3/2026-11-14-linux-prj-002-query-identity.md)
covers original-human binding across Execution/Approval ownership, Evidence,
Event, settings and Artifact read IO, including closing denied Artifact content.
Run `go test -race -count=100 -run '^TestProjectReadAuthorityDuringIO$' ./internal/coordinator`
from `services/platform`. This is deterministic fake-backed unit evidence;
it adds no public route, PostgreSQL or product acceptance claim.

The [Project resource identity record](../validation/m3/2026-11-14-linux-prj-002-resource-identity.md)
covers Attach/Get/List retaining the original human through storage and inspection
rechecks, refusing replacement identities and preserving an already committed
attach. These are fake-backed unit tests, without atomic authorization/commit or
new public contracts.

## PostgreSQL execution lifecycle composition

From `services/platform`, with a disposable `AMARU_TEST_PG` server, run
`go test -race -count=1 -tags pg -run '^TestPostgresExecutionShutdownAndRecovery$' -v ./internal/platform`.
The test composes actual Storage/Schema/Recovery/Session/EmbeddedWorker owners
under Lifecycle with a fake Runner. It checks pool retention through attempt
cleanup, no shutdown Result or durable mutation, ordinary interruption versus
idempotent requeue, stable repeated recovery and a new fenced attempt preserving
its idempotency key. Default `make check` compiles/vets this opt-in test;
`make platform-test-pg` runs it. See the [Linux evidence and limits](../validation/m3/2026-11-15-linux-execution-postgres-lifecycle.md).
Owner recreation against a live PostgreSQL server is integration evidence;
process/server restart, real Provider behavior and production bootstrap remain
separate acceptance gates.

## PostgreSQL HTTP lifecycle composition

On Linux, from `services/platform` with a disposable `AMARU_TEST_PG` server, run
`go test -race -count=1 -tags pg -run '^TestPostgresHTTPWriteDrainsBeforeStorageCloses$' -v ./internal/platform`.
The test composes Storage/Schema/Recovery/HTTP under Lifecycle and uses the
existing authorized Project settings handler. It checks closed admission and
retained pool/publication during an in-flight write, successful commit through
ordinary request drain, resource closure after joins, and durable reads with
rotated credentials on fresh owner startup. Default Linux `make check`
compiles/vets this opt-in test; `make platform-test-pg` runs it. See the
[Linux evidence and limits](../validation/m3/2026-11-15-linux-http-postgres-lifecycle.md).
This is component integration with real PostgreSQL and loopback HTTP, not
production bootstrap, process/server restart or product Event delivery.

The same test includes `ordinary` and `forced` subtests. The forced case observes a real settings upsert blocked by a separate PostgreSQL transaction before shutdown. It checks deadline failure, canceled write, retained prior settings, resource joins and fresh-owner credential rotation. The shared test cleanup budget exceeds the unchanged five-second HTTP drain cap; this does not exercise aggregate cleanup exhaustion or process exit. See the [forced-drain evidence](../validation/m3/2026-11-15-linux-http-postgres-forced-drain.md).
