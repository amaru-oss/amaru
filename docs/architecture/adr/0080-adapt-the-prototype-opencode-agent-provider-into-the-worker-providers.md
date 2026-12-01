---
title: Adapt the prototype OpenCode agent provider into the Worker providers, separating stream parsing from restrictions that need new enforcement
status: accepted
date: 2026-12-01
deciders: Ricardo Lüders
---

# 0080. Adapt the prototype OpenCode agent provider into the Worker providers, separating stream parsing from restrictions that need new enforcement

## Context
- [ADR-0007](0007-reuse-of-earlier-internal-code-is-a-separate-activity.md) bars moving code from the earlier internal implementation until a human approves a migration ADR for that component. This is the draft migration ADR for the `provider/opencode` package of its Runtime (`runtime/internal/provider/opencode`; `MADR-provider-opencode`, issue #82, sub-issue of WP-M3-05 / #17). CAP-002 (#127), AGT-003 (#113), POL-005 (#189) and POL-006 (#190) move this code and are gated on this ADR ([delivery §8](../../engineering/delivery.md#8-human-approval-gates)). The sibling drafts are [ADR-0078](0078-adapt-the-prototype-claude-agent-provider-into-the-worker-providers.md) (Claude) and [ADR-0079](0079-adapt-the-prototype-codex-agent-provider-into-the-worker-providers.md) (Codex), which also covers the shared `cliagent` helper this package uses.
- **Source (read 2026-12-01):** the prototype Runtime repository named in #82, baseline commit **`c8a2f6e983beba59edc446f36df2f442edaa9855`** ([ADR-0032](0032-migration-baseline-is-a-pinned-commit.md)). The package directory has tree id `57ea32923284417ee9b2b419ae93211e873f473a` and two files: `opencode.go` (118 lines, blob `7939d476`) and `opencode_test.go` (117, blob `4fbb6331`). It imports the prototype `domain`, `ports`, `provider/probe` and `provider/cliagent` (tree `bfd28480`, see ADR-0079).
- **Prototype tests run (2026-12-01):** `cd runtime && GOFLAGS=-mod=readonly go test -count=1 -v ./internal/provider/claude/ ./internal/provider/codex/ ./internal/provider/opencode/` at `c8a2f6e`, Go `go1.27.0 linux/amd64`. Outcome: `ok` for all three packages; the 3 top-level tests of this package passed, none skipped. They use the prototype's fake resolver and fake runner with a stream captured from opencode 1.18.32 on 2026-10-04 (`opencode_test.go:34`); **no real `opencode` CLI was started**. The checkout was not modified. There is **no cancel test** for this package.
- **What the package does** (read from the source at `c8a2f6e`):
  - `Start` (`opencode.go:43-56`) resolves `opencode`, builds argv `run --format json` (`opencode.go:41`), adds `--model` only after `domain.ValidModel` (a `provider/model` value), and sends instructions and the task on stdin through `cliagent.Stdin`. It never passes `--auto`; `TestSuccessNeverAutoApproves` asserts that argv has no `--auto` and no prompt text, and that `--auto` as a model is refused.
  - **No enforcement of its own.** `Start` never reads `WorkspaceWrite`, `WorkspaceCommands` or `MCP`. Its header says what the agent may do "is whatever the user's own OpenCode permission config allows". The prototype step code refuses MCP and workspace commands for it (it implements neither `ToolIsolator` nor `ShellConfiner`; `runtime/internal/app/steps.go:217-224`, `236-241`), but a requested **workspace write** is not refused, and a **read-only** Agent is not prevented from writing: both depend on the user's OpenCode configuration. The working directory is the project root; that does not confine writes.
  - **Parser** (`opencode.go:81-109`): `text` → message; `tool_use` → tool log line, plus a tool error when its state is `error`; `step_finish` with reason `stop` → success (`tool-calls` means more steps follow); `error` → failure with the error message or name. Malformed or unknown lines are ignored. Lifecycle, cancel and failure classification are `cliagent`'s (ADR-0079).
  - **No usage.** The parser reads no token or cost field, and the captured `step_finish` lines carry none, so the prototype gives no evidence of what OpenCode reports.
  - **Vendor state is not isolated.** The captured error line carries a `sessionID`; the adapter passes nothing that isolates OpenCode's configuration, credentials or session storage per run.
  - `Probe` runs `opencode --version`.
- **Conflicts with Amaru.** #127 and #190 require each requested write or tool restriction to be enforced or the Step refused before start. #113 requires a read-only Agent not to write and an Agent not to inherit undeclared tools or MCP configuration from the host. The prototype adapter meets none of these by itself. In Amaru, write confinement is the Worker's: `ProcSpec.Confine` with Landlock, refusal on `ErrConfinementUnavailable` ([ADR-0057](0057-confine-agent-writes-to-the-worktree-with-landlock-in-a-launch-helper.md), [`ports/process.go`](../../../services/platform/internal/ports/process.go)). Landlock confines filesystem writes of the process tree whatever OpenCode's own configuration says, but it does not restrict tools, commands, network or configuration reads ([security model](../../security/SECURITY_MODEL.md)).
- **Amaru target (read 2026-12-01, this branch):** as in ADR-0078: the process port and `worker/osproc` (ADR-0053, ADR-0057), the Worker `Runner` ([`worker/embedded/worker.go`](../../../services/platform/internal/worker/embedded/worker.go)), `ValidModel`, `WorktreeWrite`, `WorktreeCommands` ([`domain/agent.go`](../../../services/platform/internal/domain/agent.go)), `ToolIsolation` ([`domain/agent_snapshot.go`](../../../services/platform/internal/domain/agent_snapshot.go)), [`UsageReport.json`](../../../packages/contracts/schemas/UsageReport.json) and [`UsageSource.json`](../../../packages/contracts/schemas/UsageSource.json). Not present: the agent Provider port, an agent-run Capability, usage in the Worker `Result`.
- **Unverified:** the flags and event shapes above are described as the prototype uses them; none is verified against a current OpenCode CLI. That `opencode run` reads the prompt from stdin is what the adapter assumes; the test checks only the spec it hands to the fake runner. The drafting host has `opencode` 1.18.32 installed (`opencode --version`, 2026-12-01); no run was made with it. Whether OpenCode reports tokens or cost in its JSON stream, and how its configuration and session directory can be set per run, are unverified. macOS and Windows are unverified.

## Decision
1. **Component and source.** Migrate `runtime/internal/provider/opencode` (`opencode.go`, `opencode_test.go`) at commit `c8a2f6e` (ADR-0032) for the parts in item 4. `cliagent` moves under ADR-0079 (or under this ADR if it is accepted first). No later commit is used.
2. **Disposition: Adapt (confinement refusal, usage parsing).** The prototype is a behavioral reference and migration source. The adapted package lives in the Worker providers, depends only on `ports` and `domain`, and is canonical from its first commit. Vendor flags and the event parser stay in the OpenCode package.
3. **History option: fresh import with provenance** (default), as in ADR-0054 and ADR-0056: source commit, tree id and blob ids recorded here and in `services/platform/PROVENANCE.md`. No `git subtree` or `filter-repo`.
4. **What is reused and what needs new enforcement.** The stream parsing, argv construction, model validation and stdin delivery are reused. Every restriction is either enforced by the Worker or refused; none is taken from OpenCode's own configuration.

   | Source / requested restriction | Disposition | Target / note |
   |---|---|---|
   | `Start`: lookup, `run --format json`, `--model` after `ValidModel`, stdin | Adapt | Started through the Amaru `ProcessRunner` with explicit argv and env. Never `--auto` or another approval bypass; a test checks argv |
   | `parse`, `detail`, `event` | Adapt, **with usage** | Text, tool and error events as today. A `UsageReport` is always produced: a field the stream reports becomes `reported`, everything else `unknown`, never `0`. Which fields OpenCode reports is set by the real run (item 7) |
   | Requested `WorktreeWrite` | **New enforcement** | Allowed only with `ProcSpec.Confine` = the Worktree (plus Provider-declared roots, ADR-0057 item 4); refused before start on `ErrConfinementUnavailable` |
   | Read-only Agent (no `WorktreeWrite`) | **New enforcement** | Started with `Confine` whose only writable root is a per-Step temporary directory, so the Worktree is not writable; refused when confinement is unavailable |
   | Requested `WorktreeCommands` | **Refuse** | OpenCode has no verified command sandbox in the prototype; declared not enforceable; refused before start (#189) |
   | Requested MCP servers | **Refuse** | No strict tool isolation; refused before start (ADR-0035 gateway, #113) |
   | Host OpenCode configuration and sessions | **New work, not moved** | A per-Step configuration and data directory is the target; the mechanism is unverified. Until a recorded run shows one, the snapshot records `ambient` and item 8 applies |
   | `Probe`, `probe` package | **Not moved here** | Provider health is CAP-005 (#131) |
   | `Info()` | Adapt | Capability id defined by #127 |
   | `opencode_test.go` (3 tests) | Adapt | See item 5 |

5. **Tests.** All run in `make check` with a fake resolver and fake `ProcessRunner`; none needs the real CLI or a paid API.
   - **Move (adapted):** success without auto-approval (no `--auto`, no prompt on argv, model passed); failures (error event, tool steps without a final `stop`, nonzero exit with stderr); model validated (`--auto` as a model refused), missing executable.
   - **New:** (a) a write Step starts with `Confine` whose only writable root is the Worktree; (b) a read-only Step's `Confine` excludes the Worktree; (c) `ErrConfinementUnavailable` from the runner gives a typed refusal with zero process starts; (d) `WorktreeCommands` and MCP servers are refused with zero process starts; (e) cancel ends the run as cancelled (missing in the prototype); (f) an unknown or malformed event line is ignored; (g) a stream with no usage gives every `UsageReport` field `unknown`, and one with usage (from the real-run capture) gives `reported` values that validate against `UsageReport.json`; (h) argv and env contain no prompt, instruction text or secret.
6. **Renames** follow the [glossary term map](../../product/GLOSSARY.md#2-term-mapping-from-predecessor-repositories): Runtime → Worker, Workspace (agent worktree) → Worktree, `WorkspaceWrite` / `WorkspaceCommands` → `WorktreeWrite` / `WorktreeCommands`. No `weave` identifier is carried except in `PROVENANCE.md`.
7. **Real validation is separate.** A dated run with the exact `opencode --version`, its configuration, host OS, kernel and Landlock ABI records: the flags are accepted, stdin delivery works, a read-only Step cannot write the Worktree, a write Step cannot write outside it, and which usage fields the stream carries. Historical flags are not evidence.
8. **Decided by the owner on 2026-12-01 (as proposed here).** Whether an `ambient` Provider may run agent Steps in M3 while #113 forbids inheriting undeclared host tools (same question as ADR-0079 item 8b). Proposed: allowed for Steps without MCP or worktree commands, with `ambient` shown on the Step, until per-Step configuration isolation is verified.
9. **Gate.** No file from the source is added until this ADR is `accepted` with a recorded approval. Met on 2026-12-01: this ADR is accepted, so the implementing issues may move the listed files; issue #82 can close.

## Readiness criteria
| # | Criterion | State | Evidence |
|---|---|---|---|
| 1 | Exact source commit and component | **Met** | `c8a2f6e`, tree `57ea3292`, blobs in Context; `cliagent` in ADR-0079; read 2026-12-01 |
| 2 | Behavior inventory refreshed, tests run | **Met (unit level, fakes)** | `GOFLAGS=-mod=readonly go test -count=1 -v ./internal/provider/claude/ ./internal/provider/codex/ ./internal/provider/opencode/` in the prototype `runtime/` at `c8a2f6e`, Go 1.27.0 linux/amd64, 2026-12-01: `ok`, 3 of 3 tests passed in this package, none skipped. No cancel test exists. No real CLI involved |
| 3 | Accepted Amaru target and boundary decisions | **Met** | ADR-0007, 0013, 0032, 0033, 0035, 0041, 0053, 0057 accepted. POL-006 refusal is specified in #190, not implemented |
| 4 | Existing Amaru contracts and fixtures | **Partial** | Present: process port, `worker/osproc`, `UsageReport.json`, `UsageSource.json`, domain `ValidModel`, `WorktreeWrite`, `WorktreeCommands`, `ToolIsolation`. Missing: agent Provider port, agent-run Capability, usage in the Worker `Result` (#127) |
| 5 | Self-contained Amaru behavior tests | **Met by plan** | Item 5 |
| 6 | Real validation | **Not met (gap accepted by the owner)** | No real run; `opencode` 1.18.32 is installed on the drafting host, version only. Item 7 lists what to record |
| 7 | Licensing and provenance | **Met** | The source is MIT, © Ricardo Lüders, and the holder consents to relicensing ([ADR-0026](0026-fair-code-community-license-with-commercial-licensing.md)). No license file or text is changed |
| 8 | Recorded owner approval | **Met** | Product owner accepted component, disposition, commit and history option on 2026-12-01 (Approval section) |

## Consequences
- **Easier:** OpenCode keeps a tested parser and stdin delivery; filesystem write limits come from the Worker and do not depend on the user's OpenCode configuration.
- **Harder:** every OpenCode Step needs Landlock on Linux or is refused; worktree commands and MCP are refused; configuration and session isolation is new work with no prototype code to start from.
- **Security:** no auto-approval; requested restrictions are enforced by the Worker or refused before start; a read-only Agent cannot write the Worktree. Tool, command and network restrictions are not claimed.
- **Maintenance:** single owner; prototype frozen. Vendor drift shows up only in recorded real runs.
- **Follow-up:** record the real run; design per-Step configuration isolation once its mechanism is verified.

## Alternatives considered
- **Move unchanged:** relies on the user's OpenCode permissions for writes and tools, which #127, #113 and #190 forbid.
- **Refuse all OpenCode write Steps, as ADR-0079 does for Codex:** possible, but OpenCode has no fixed read-only vendor mode that conflicts with writing, and Landlock enforces the Worktree limit independently of the vendor; refusing would drop a working path without a security gain.
- **Generate an OpenCode permission config per run:** the mechanism and its precedence over the user's configuration are unverified; it would still be a vendor claim, not enforcement.

## Approval
Proposed by: Claude Code (Opus 5.5), 2026-12-01, for #80/#81/#82 under #17. Approved by: Ricardo Lüders on 2026-12-01 in the M3 delivery conversation ("Accept all ADRs."), accepting the decision, the proposed answers to item 8 and the open real-validation gap (readiness criterion 6); recorded in the PR that sets this status.
