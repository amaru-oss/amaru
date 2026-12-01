# M3: where to move next (handoff, 2026-12-01)

A snapshot written when the M3 work paused on 2026-12-01. It lists what was merged and where work resumes. It is not a status page that tooling keeps current. Check the issues and branches before acting on it, and delete or replace it once the work below is picked up.

## Branches at the pause

| Branch | Head | State |
|---|---|---|
| `main` | `e75801c` | Has #18 (WP-M3-06, #510) and #19 so far (#525). |
| `feat/16-wp-m3-04-policy-grants-and` | `3f3aa74` | `main` merged in (#527), so #124 is available for #197. |
| `feat/17-wp-m3-05-providers-and-context` | `64dcee9` | Contains #19 (#519) and `main` (#526); the agent Provider work is here. |
| `feat/19-wp-m3-07-worktrees-configuration-scopes` | `91e7771` | Merged to `main` (#525) but **#19 stays open**. |

**Merge order to `main`.** #17 contains #19, so #19's remaining work goes to `main` before #17, or together with it. Integration branches are merged with **merge commits**, never squashed: squash merges hid `main`'s history and caused spurious conflicts (fixed by #524 and #527).

## Next work, in order

1. **#127 CAP-002: wire agent Steps to the Providers.** The Providers exist on #17 (its `services/platform/README.md`, ADR-0078 to ADR-0081), but nothing calls them.
   - Add an agent-run Capability to `domain/catalog.json`.
   - Write a Worker Runner that maps an agent Step's Assignment to a `ports.AgentRequest`: the Worktree from `provider/worktree`, a per-attempt scratch directory, the assembled context (`AssembleContext`) and the Provider choice.
   - Map `AgentResult` (usage, `Confinement`) into `embedded.Outcome` and the Worker `Result`.
   - Map `AgentRefusal` to a refused Step with an Event (POL-006).
   - **This needs a design ADR first.** It overlaps #112 (Provider preference and resolution) and #113 (hermetic runs, tool scope).
2. **#190 POL-006 and #113 AGT-003.**
   - Most refusal behavior exists in the adapters. What remains is the refusal Event and recording a refused Step through the coordinator.
   - #113 also covers per-Step configuration isolation. Today every Provider reports `ambient` isolation.
3. **#163 POL-007 secrets port.** Credentialed OpenCode models, and any CLI credential the Worker should provide, wait for it (ADR-0081).
4. **#189 POL-005 worktree command sandbox.** Claude's vendor command sandbox is bubblewrap, which cannot run inside Landlock (see the record below). This needs a design; worktree commands are refused until then.
5. **#131 CAP-005 health and discovery, #128 CAP-003 external Provider protocol.** Not started.
6. **#16: #197 REV-003 (evidence-bound approvals)** can start now that #124 is on #16.
7. **#19:**
   - #124 gaps: a voided Approval returns 500 because `voidedBy` needs an Event id that is not recorded (needs a contract decision); the record limit is checked after the read; the shared mapper refuses agent Steps; `amaru serve` has no blob store.
   - #154 and #125 need Steps running through `amaru serve`, so they wait on item 1.

## Issues to close or update

The work for these is merged, but the issues are still open. Comments and closing were blocked for the agent earlier; check each issue's acceptance before closing.
- **#188 POL-003:** done in #513 under ADR-0077.
- **#18 and its children #92, #170, #191, #219:** the #18 integration PR #510 is merged. Its body lists each child's state and the remaining non-Linux limits.
- **#127:** keep it open until item 1 is done.

## Decisions taken under delegation, for review

- **ADR-0071:** Evidence read contract.
- **ADR-0077:** audit reasons and scope.
- **ADR-0081:** CLI state in the scratch directory; Codex refused because its sandbox cannot nest in Landlock; OpenCode's shell, web and repository configuration denied.

Each records its approval wording, and each can be revised or superseded. ADR-0078 to ADR-0080 were accepted by the owner directly.

## Evidence and how to rerun it

- **Real agent CLI runs:**
  - Record: [2026-12-01 real CLI record](https://github.com/amaru-oss/amaru/blob/feat/17-wp-m3-05-providers-and-context/docs/validation/m3/2026-12-01-linux-cap-002-real-cli.md) (on #17).
  - Rerun (uses agent subscriptions): `AMARU_REAL_CLI=claude,codex,opencode AMARU_REAL_CLI_MODEL_OPENCODE=opencode/big-pickle go test -count=1 -v ./internal/provider/realcli/` from `services/platform`.
  - Result: Claude 2.1.333 and OpenCode 1.18.32 are real-validated under Landlock; Codex is refused.
  - The host's own OpenCode default provider (`localhost:20128`) was not running, and its configuration was left unchanged.
- **Checks:** run `make check` and, with a PostgreSQL URL in `AMARU_TEST_PG`, `make platform-test-pg` on every head before merging. No CI runs on integration branches.
- **Known flaky test:** fixed on #17 (`worker/embedded` `TestFailureAndPanicAreReported`, #519). The fix is not yet on `main` or #19.
