---
title: Adapt the prototype Codex agent provider into the Worker providers, refusing requested writes and tools it cannot enforce
status: accepted
date: 2026-12-01
deciders: Ricardo Lüders
---

# 0079. Adapt the prototype Codex agent provider into the Worker providers, refusing requested writes and tools it cannot enforce

## Context
- [ADR-0007](0007-reuse-of-earlier-internal-code-is-a-separate-activity.md) bars moving code from the earlier internal implementation until a human approves a migration ADR for that component. This is the draft migration ADR for the `provider/codex` package of its Runtime (`runtime/internal/provider/codex`; `MADR-provider-codex`, issue #81, sub-issue of WP-M3-05 / #17). CAP-002 (#127), AGT-003 (#113), POL-005 (#189) and POL-006 (#190) move this code and are gated on this ADR ([delivery §8](../../engineering/delivery.md#8-human-approval-gates)). The sibling drafts are [ADR-0078](0078-adapt-the-prototype-claude-agent-provider-into-the-worker-providers.md) (Claude) and [ADR-0080](0080-adapt-the-prototype-opencode-agent-provider-into-the-worker-providers.md) (OpenCode).
- **Source (read 2026-12-01):** the prototype Runtime repository named in #81, baseline commit **`c8a2f6e983beba59edc446f36df2f442edaa9855`** ([ADR-0032](0032-migration-baseline-is-a-pinned-commit.md)). The package directory has tree id `1cdef0c452b352fe5dc46189e8ab5e32747385b4` and two files: `codex.go` (135 lines, blob `2a2ed406`) and `codex_test.go` (150, blob `8cacf9da`). It imports the prototype `domain`, `ports`, `provider/probe` and **`provider/cliagent`**.
- **Shared dependency `cliagent`.** `runtime/internal/provider/cliagent` (tree `bfd28480da195c2f8d6c4ba1cf0018d3df2c5304`; one file `cliagent.go`, 160 lines, blob `c8c12e03`, no tests of its own) owns the process lifecycle of the Codex and OpenCode adapters: `Start`, the line pump, cancel, failure classification (`cancelled`, `agent_error`, `process_error`, `output_error`, `exit_error` with a 2 KiB stderr tail, `protocol_error`), `Stdin` (instructions ahead of the task) and `Snippet`. A recorded failure is never replaced by a later success (`cliagent.go:87`). No migration issue names `cliagent`; it is tested only through the Codex and OpenCode tests.
- **Prototype tests run (2026-12-01):** `cd runtime && GOFLAGS=-mod=readonly go test -count=1 -v ./internal/provider/claude/ ./internal/provider/codex/ ./internal/provider/opencode/` at `c8a2f6e`, Go `go1.27.0 linux/amd64`. Outcome: `ok` for all three packages; the 4 top-level tests of this package passed, none skipped. They use the prototype's fake resolver and fake runner with captured `codex exec --json` text; **no real `codex` CLI was started**. The checkout was not modified.
- **What the package does** (read from the source at `c8a2f6e`):
  - `Start` (`codex.go:53-67`) resolves `codex`, builds argv from a fixed list (`codex.go:51`: `exec`, `--json`, `--sandbox read-only`, `--skip-git-repo-check`, `--ephemeral`), adds `--model` only after `domain.ValidModel`, appends `-` and sends instructions and the task on stdin through `cliagent.Stdin`. `TestSuccessIsReadOnlyAndStdinOnly` asserts the read-only sandbox, the trailing `-`, stdin delivery and that no argv contains `dangerously`, `--full-auto` or prompt text.
  - **The sandbox is always read-only.** `Start` never reads `WorkspaceWrite`, `WorkspaceCommands` or `MCP`. The prototype's step code refuses MCP and workspace commands for this provider, because it implements neither `ToolIsolator` nor `ShellConfiner` (`runtime/internal/app/steps.go:217-224`, `236-241`), but nothing refuses a requested **workspace write**: a write-requiring Step runs read-only and may report success without having written.
  - **Parser** (`codex.go:87-120`): maps `thread.started`, `item.started` / `item.completed` (`agent_message`, `command_execution` with exit code, `error`), `turn.completed` (success) and `turn.failed` / `error` (failure, unwrapping a nested API error message). Malformed or unknown lines are ignored.
  - **Usage is dropped.** The captured fixture's `turn.completed` line carries `"usage":{"input_tokens":1,"output_tokens":1}` (`codex_test.go:42`); the `event` struct has no usage field, so the tokens are lost.
  - `Probe` runs `codex --version` and takes the last field.
  - **Tool isolation is ambient.** The prototype spike `docs/spikes/codex-tool-isolation.md` (2026-10-06) found that a private `CODEX_HOME` hides the user's MCP servers and that `-c` overrides cannot; whether login, skills and AGENTS discovery follow `CODEX_HOME` was left unverified, so the adapter stayed `ambient`.
- **Conflicts with Amaru.**
  - **A read-only run is not a successful write.** #127 and #190 require that a requested write or tool restriction is enforced or the Step is refused before start; silently running read-only is the defect to remove.
  - **Write confinement is the Worker's** (`ProcSpec.Confine`, Landlock, refusal on `ErrConfinementUnavailable`; [ADR-0057](0057-confine-agent-writes-to-the-worktree-with-landlock-in-a-launch-helper.md), [`ports/process.go`](../../../services/platform/internal/ports/process.go)). Landlock would let the Worker confine a Codex process that writes, but the prototype has no write mode for Codex and no tested vendor mode that writes; this ADR does not invent one.
  - **Ambient isolation versus AGT-003.** #113 says an Agent must not inherit undeclared tools, MCP configuration or credentials from the host; an `ambient` Codex run reads the user's Codex configuration.
  - **Stderr reaches the error detail** unredacted.
- **Amaru target (read 2026-12-01, this branch):** as in ADR-0078: the process port and `worker/osproc` (ADR-0053, ADR-0057), the Worker `Runner` ([`worker/embedded/worker.go`](../../../services/platform/internal/worker/embedded/worker.go)), `ValidModel`, `WorktreeWrite`, `WorktreeCommands` ([`domain/agent.go`](../../../services/platform/internal/domain/agent.go)), `ToolIsolation` ([`domain/agent_snapshot.go`](../../../services/platform/internal/domain/agent_snapshot.go)), [`UsageReport.json`](../../../packages/contracts/schemas/UsageReport.json) and [`UsageSource.json`](../../../packages/contracts/schemas/UsageSource.json). Not present: the agent Provider port, an agent-run Capability, usage in the Worker `Result`.
- **Unverified:** every flag and event shape above is described as the prototype uses it (its header cites a check against codex-cli on 2026-10-04); none is verified against a current Codex CLI. The drafting host has `codex-cli 0.172.0` installed (`codex --version`, 2026-12-01); no run was made with it. Whether `turn.completed` still carries `usage`, and whether it carries cached tokens or cost, is unverified. macOS and Windows are unverified.

## Decision
1. **Component and source.** Migrate `runtime/internal/provider/codex` (`codex.go`, `codex_test.go`) at commit `c8a2f6e` (ADR-0032) for the parts in item 4, **and** `runtime/internal/provider/cliagent/cliagent.go` at the same commit as the shared lifecycle helper of this ADR and ADR-0080. Whichever of the two is accepted first moves `cliagent`; the owner confirms that these two ADRs cover it (item 8). No later commit is used.
2. **Disposition: Adapt (confinement refusal, usage parsing).** The prototype is a behavioral reference and migration source. The adapted packages live in the Worker providers, depend only on `ports` and `domain`, and are canonical from their first commit. Vendor flags and the event parser stay in the Codex package.
3. **History option: fresh import with provenance** (default), as in ADR-0054 and ADR-0056: source commit, tree ids and blob ids recorded here and in `services/platform/PROVENANCE.md`. No `git subtree` or `filter-repo`.
4. **File and function disposition.**

   | Source | Disposition | Target / note |
   |---|---|---|
   | `codex.go` `Start`: lookup, fixed read-only flags, `--model` after `ValidModel`, `-` and stdin | Adapt | Used only for a Step that requests no write and no tools beyond the read-only set. Started through the Amaru `ProcessRunner` with a non-nil `Confine` whose only writable root is a per-Step temporary directory (the Worktree is not writable), refused on `ErrConfinementUnavailable` |
   | Requested `WorktreeWrite` (prototype: ignored) | **Fix: refuse** | The adapter declares worktree write **not enforceable**; the Step is refused before any process starts, with a typed POL-006 reason. A write mode needs a later ADR backed by a recorded real run |
   | Requested `WorktreeCommands` and MCP servers | **Fix: refuse in the adapter** | Declared not enforceable; refused before start. The prototype refused them only in step code |
   | Approval bypass and wider sandbox flags | **Not added** | No `--dangerously-bypass-approvals-and-sandbox`, `--full-auto` or wider `--sandbox` value; a test checks argv |
   | `parse`, `reason`, `event` | Adapt, **with usage** | `turn.completed` usage becomes a `UsageReport`: token counts present → `reported`; absent → `unknown`, never `0`. Cost and cached tokens are `unknown` unless the real run shows them |
   | `Probe`, `lastField`, `probe` package | **Not moved here** | Provider health is CAP-005 (#131) |
   | `Info()` | Adapt | Capability id defined by #127 |
   | `cliagent.go` (`Start`, `pump`, `Cancel`, `fail`, `Stdin`, `Snippet`, `tailBuffer`) | Adapt | Shared by Codex and OpenCode. Maps to the Worker `Result` and `OutcomeCancelled`; the stderr tail passes through Amaru redaction ([`domain/redact.go`](../../../services/platform/internal/domain/redact.go)); the parser contract gains an optional usage result |
   | `codex_test.go` (4 tests) | Adapt | See item 5 |
   | Prototype ADR-023, `docs/spikes/codex-tool-isolation.md` | Reference only | Cited, not copied |

5. **Tests.** All run in `make check` with a fake resolver and fake `ProcessRunner`; none needs the real CLI or a paid API.
   - **Move (adapted):** success is read-only and stdin-only with no bypass flag; failures (turn failed with unwrapped API message, nonzero exit with stderr, no terminal event); model validated (`--sandbox=danger-full-access` as a model is refused) and cancel; missing executable.
   - **New:** (a) a Step with `WorktreeWrite` is refused with the POL-006 reason and the fake runner records zero process starts; (b) the same for `WorktreeCommands` and for MCP servers; (c) a read-only Step starts with `Confine` that excludes the Worktree; (d) `ErrConfinementUnavailable` from the runner gives a typed refusal; (e) `turn.completed` with usage gives a `UsageReport` that validates against `UsageReport.json`; (f) without usage, every field is `unknown`; (g) an unknown or malformed event line is ignored; (h) a failure followed by a success event stays a failure; (i) argv and env contain no prompt, instruction text or secret; (j) `cliagent` lifecycle tests of its own (cancel, unreadable stream, stderr redaction), since the prototype has none.
6. **Isolation record.** The Agent snapshot records `ambient` for Codex runs. Whether an `ambient` Provider may run an agent Step at all under AGT-003 is item 8. A private Codex home for strict isolation is out of scope until the open points of the prototype spike are verified by a recorded run.
7. **Renames** follow the [glossary term map](../../product/GLOSSARY.md#2-term-mapping-from-predecessor-repositories): Runtime → Worker, Workspace (agent worktree) → Worktree, `WorkspaceWrite` / `WorkspaceCommands` → `WorktreeWrite` / `WorktreeCommands`. No `weave` identifier is carried except in `PROVENANCE.md`.
8. **Decided by the owner on 2026-12-01 (as proposed here).** (a) That ADR-0079 and ADR-0080 together cover `cliagent` (alternative: a separate migration ADR). (b) Whether an `ambient` Provider may run read-only agent Steps in M3, given #113 forbids inheriting undeclared host tools; proposed: allowed only for read-only Steps without MCP, with `ambient` shown on the Step, until isolation is verified.
9. **Real validation is separate.** A dated run with the exact `codex --version`, host OS, kernel and Landlock ABI records: the read-only flags are accepted, a read-only Step cannot write the Worktree, and the `turn.completed` usage shape. Fixtures for tests (e) and (f) are captured from it.
10. **Gate.** No file from the source is added until this ADR is `accepted` with a recorded approval. Met on 2026-12-01: this ADR is accepted, so the implementing issues may move the listed files; issue #81 can close.

## Readiness criteria
| # | Criterion | State | Evidence |
|---|---|---|---|
| 1 | Exact source commit and component | **Met** | `c8a2f6e`, tree `1cdef0c4` (`codex`) and `bfd28480` (`cliagent`); blobs in Context; read 2026-12-01 |
| 2 | Behavior inventory refreshed, tests run | **Met (unit level, fakes)** | `GOFLAGS=-mod=readonly go test -count=1 -v ./internal/provider/claude/ ./internal/provider/codex/ ./internal/provider/opencode/` in the prototype `runtime/` at `c8a2f6e`, Go 1.27.0 linux/amd64, 2026-12-01: `ok`, 4 of 4 tests passed in this package, none skipped. `cliagent` has no tests of its own. No real CLI involved |
| 3 | Accepted Amaru target and boundary decisions | **Met** | ADR-0007, 0013, 0032, 0033, 0035, 0041, 0053, 0057 accepted. POL-006 refusal is specified in #190, not implemented |
| 4 | Existing Amaru contracts and fixtures | **Partial** | Present: process port, `worker/osproc`, `UsageReport.json`, `UsageSource.json`, domain `ValidModel`, `WorktreeWrite`, `WorktreeCommands`, `ToolIsolation`. Missing: agent Provider port, agent-run Capability, usage in the Worker `Result` (#127) |
| 5 | Self-contained Amaru behavior tests | **Met by plan** | Item 5 |
| 6 | Real validation | **Not met (gap accepted by the owner)** | No real run; `codex-cli 0.172.0` is installed on the drafting host, version only. Item 9 lists what to record |
| 7 | Licensing and provenance | **Met** | The source is MIT, © Ricardo Lüders, and the holder consents to relicensing ([ADR-0026](0026-fair-code-community-license-with-commercial-licensing.md)). No license file or text is changed |
| 8 | Recorded owner approval | **Met** | Product owner accepted component (including `cliagent`), disposition, commit and history option on 2026-12-01 (Approval section) |

## Consequences
- **Easier:** Codex read-only runs keep a tested parser and stdin-only delivery; usage tokens are recorded instead of dropped.
- **Harder:** Codex cannot run write Steps, worktree commands or MCP in M3; a Workflow that asks for them on Codex is refused, not degraded. Adding a write mode needs a new ADR and a real run.
- **Security:** no silent scope mismatch: requested writes and tools are refused before any process starts; no approval-bypass flag; Worktree protected by OS confinement even on read-only runs; stderr redacted.
- **Maintenance:** single owner; prototype frozen; `cliagent` gains its own tests. Vendor drift shows up only in recorded real runs.
- **Follow-up:** record the real run; revisit strict isolation through a private Codex home once verified.

## Alternatives considered
- **Move unchanged:** keeps the silent read-only substitution for requested writes, which #127 and #190 forbid.
- **Add a Codex write mode now, relying on Landlock:** Landlock would confine the writes, but the vendor flags for a writing run are not verified and the prototype never tested one; deferred to a later ADR with evidence.
- **Leave refusal to step code only, as the prototype did for MCP:** splits the enforcement declaration from the adapter that knows it; #127 asks each Provider to declare what it enforces.
- **Inline `cliagent` into each adapter:** duplicates the lifecycle and failure classification in two packages.

## Approval
Proposed by: Claude Code (Opus 5.5), 2026-12-01, for #80/#81/#82 under #17. Approved by: Ricardo Lüders on 2026-12-01 in the M3 delivery conversation ("Accept all ADRs."), accepting the decision, the proposed answers to item 8 and the open real-validation gap (readiness criterion 6); recorded in the PR that sets this status.
