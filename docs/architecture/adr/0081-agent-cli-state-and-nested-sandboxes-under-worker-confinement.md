---
title: Agent CLI state lives in the attempt's scratch directory, and a CLI whose own sandbox cannot nest in Worker confinement is refused
status: accepted
date: 2026-12-01
deciders: Claude Code under the product owner's explicit delegation
---

# 0081. Agent CLI state lives in the attempt's scratch directory, and a CLI whose own sandbox cannot nest in Worker confinement is refused

## Context
- **Accepted decisions.** [ADR-0057](0057-confine-agent-writes-to-the-worktree-with-landlock-in-a-launch-helper.md) confines every agent process tree with Landlock to its writable roots: the Worktree, plus roots the Provider declares, which are "a Policy matter, not a default". [ADR-0078](0078-adapt-the-prototype-claude-agent-provider-into-the-worker-providers.md), [ADR-0079](0079-adapt-the-prototype-codex-agent-provider-into-the-worker-providers.md) and [ADR-0080](0080-adapt-the-prototype-opencode-agent-provider-into-the-worker-providers.md) adapted the three agent CLIs on top of it. ADR-0079 forbids `--sandbox danger-full-access` and any wider Codex sandbox.
- **The recorded real run** ([2026-12-01 record](../../validation/m3/2026-12-01-linux-cap-002-real-cli.md); Fedora 43, kernel 7.3.6, Landlock ABI 11) found:
  1. **Claude 2.1.333** works with only the Worktree or the scratch directory writable.
  2. **Codex 0.172.0** needs its whole home `~/.codex` writable. Narrower subdirectories fail.
  3. **Inside that, Codex runs no command.** Its own command sandbox (bubblewrap) cannot write `/proc/self/uid_map` under Landlock. Reproduced directly: `bwrap: setting up uid map: Permission denied` under the launch helper; the same command works unconfined. Codex reads files only through commands, so a confined Codex Step cannot read the Worktree. It still uses tokens: 51,467 input tokens in the recorded run.
  4. **OpenCode 1.18.32** needs its data directory (`~/.local/share/opencode`: log, `opencode.db`, snapshots) writable.
  5. The host's OpenCode default model provider is not reachable. `opencode models` lists `opencode/*-free` models, which need no stored credential.
- **After this decision**, the recorded run passed for Claude and for OpenCode (`opencode/big-pickle`), with read-only and write Steps; Codex was refused before start. See the record.
- **Kernel documentation** ([Landlock userspace API](https://docs.kernel.org/userspace-api/landlock.html), kernel 7.4.0-rc5, read 2026-12-01). Its "Current limitations" section states that sandboxed threads cannot change filesystem topology with `mount(2)` or `pivot_root(2)`, and that `chroot(2)` is not denied. **Unverified:** this was read from a summary of the page, not quoted verbatim. Bubblewrap needs mounts even after its uid map is written.
- **Forces.**
  - A writable CLI home holds the CLI's configuration and credentials (`config.toml`, `auth.json`, `AGENTS.md`, `opencode.db`). An agent that can write there can change what later runs load: their permissions, MCP servers and instructions. That is persistence across runs, against the hermetic-run goal of #113 (AGT-003).
  - Reads are not restricted by Landlock, so a writable home adds tampering, not disclosure.
  - Credentials have no Platform-managed path yet: the secrets port is #163 (POL-007).
  - Rule 7 of [AGENTS.md](../../../AGENTS.md) forbids weakening the security baseline.

## Decision
1. **No CLI home is a writable root.** An agent Step never gets the user's own CLI state, configuration or credential directories (such as `~/.codex`, `~/.claude`, `~/.config/*` or `~/.local/share/*`) as writable roots.
   - The Worker's per-attempt scratch directory is writable in **every** agent Step: alone in a read-only Step, beside the Worktree in a write Step.
   - A Provider points its CLI's state, cache and data directories into the scratch directory through the CLI's documented environment variables.
   - The scratch directory is Worker-owned and removed with the attempt, so nothing an agent writes there reaches a later run.
   - Configuration that stays in the user's home is read-only to the agent. The run is recorded as `ambient`, as before.
   - `WithStateRoots` (#528) is removed.
2. **OpenCode** gets `XDG_DATA_HOME`, `XDG_STATE_HOME` and `XDG_CACHE_HOME` under the scratch directory.
   - Its configuration (`XDG_CONFIG_HOME`) stays the user's and is read-only.
   - An inline configuration (`OPENCODE_CONFIG_CONTENT`) denies `bash`, `webfetch`, `websearch` and `external_directory`, and `edit` in a read-only Step. Without this, OpenCode's shell, which has network access, was available to read-only Steps: the recorded run showed a read-only Step calling `bash`. That is the same egress item 4 rejects for Codex.
   - Repository configuration is not loaded (`OPENCODE_DISABLE_PROJECT_CONFIG`), for the reason of ADR-0078 item 8.
   - Session sharing (an upload) and self-update are disabled.
   - A permission OpenCode rejects is reported as a `denial` output item.
   - Credentials stored in the data directory are therefore not available. A model that needs none works (`opencode/*-free`). A credentialed model waits for #163 and fails with OpenCode's own error until then.
   - No credential file is copied by the Worker.
3. **Codex is refused before start**, with the new refusal reason `confinement.command_sandbox`. Its command sandbox cannot nest in Worker confinement, and it needs a writable CLI home, which item 1 forbids. A Codex Step therefore uses no tokens and cannot report a misleading `succeeded`.
   - The adapter, its parser and its tests stay, so the refusal can be lifted by a later decision.
   - `WithVerifiedCommandSandbox()` exists only for the real-run harness that reproduces this finding. No Worker configuration sets it.
4. **Rejected for Codex:**
   - `--sandbox danger-full-access` under Landlock: it would give agent commands unrestricted network while reads are unrestricted, so a repository's or the user's secrets could leave the host. That weakens the baseline.
   - Allowing writes under `/proc` for namespace setup: it would widen the confinement to all of procfs, and mounts would still be denied (Context).
5. **Claude is unchanged.** It already runs with no CLI-home root. Writes it attempts to its own state are denied and did not fail the recorded run.

## Consequences
- **Easier:**
  - Agent runs cannot persist changes to a CLI's configuration, credentials or instructions.
  - The scratch directory is the single place for per-run state, and it is cleaned with the attempt.
  - Codex Steps cost nothing until they can work.
- **Harder:**
  - In M3, OpenCode runs only models that need no stored credential.
  - Codex is not available in M3.
  - Each CLI's state redirection must be verified by a recorded run (Claude: none needed; OpenCode: item 2, recorded 2026-12-01).
- **Follow-up:**
  - #163 (Platform-managed credentials for agent CLIs);
  - #113 (per-Step configuration isolation, which would turn `ambient` into `strict`);
  - #189 (worktree commands: Claude's vendor sandbox is also bubblewrap and will meet the same limit).
- **Revisit when:**
  - Codex ships a command sandbox that nests in Landlock (for example a Landlock-only mode), or can run commands without one while the Worker restricts the network;
  - the Worker gains a namespace-based confinement that can host bubblewrap;
  - a CLI documents a credential source the Worker can provide without copying a file.

## Alternatives considered
- **Writable CLI homes as declared state roots** (#528 as recorded). Lost: it lets an agent alter later runs' configuration and credentials (item 1).
- **Per-run home with a copy of the user's credential file.** Lost: the Worker would handle and duplicate credentials outside a secrets mechanism, and #163 is the place to design that.
- **Keep Codex enabled and accept that it cannot read files.** Lost: it spends tokens and reports success for work it could not do.
- **Codex with `danger-full-access`.** Lost: network egress for agent commands (item 4).
- **Writes to `/proc` allowed.** Lost: broad, and does not make bubblewrap work (item 4).

## Approval
Proposed by: Claude Code (Opus 5.5), 2026-12-01, under #127 and #17, after the recorded real run of PR #528.

Accepted by: Claude Code on 2026-12-01, under the product owner's explicit delegation in the M3 delivery conversation: "You call. Rationale and take decisions for 1, 2 and 3. Consider pros and cons." That delegation covers this decision (items 1–3 of that request: Codex under confinement, agent-writable CLI homes, and validating OpenCode on the host without changing its configuration). The product owner may revise or supersede it.
