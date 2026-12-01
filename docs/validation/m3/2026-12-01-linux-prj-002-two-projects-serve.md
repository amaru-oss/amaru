# Linux: two Projects through `amaru serve` (2026-12-01)

Refs #191, #18. Slice A of the [#191 gap audit](https://github.com/amaru-oss/amaru/issues/191): Project isolation and independent failure through the real process. It extends `TestServeAnswersTheSDKWithinTheContract` and its SDK fixture (`packages/sdk/test/serve.fixture.ts`); no Platform code changed.

## What the test does

Two temporary Git repositories are attached as Projects A and B. The fixture runs in two phases against the real `amaru serve` process on PostgreSQL, with a restart between them.

**Write phase:**
- A third SDK stream follows Project B from the start, next to the two followers of Project A.
- **Same-named definitions:**
  - Project B creates the Agent `code-reviewer`, the id Project A already uses at revision 3. Project B's Agent starts at revision 1, and Project A's is unchanged.
  - A person adds `.amaru/workflows/release-check.yaml` to Project B. Project A has a Workflow with the same id at revision 3, under another name. The background rescan records Project B's at revision 1, and each Project reads back its own.
- **Work:**
  - Project A's command key and body sent to Project B answer 409 `conflict`. The key namespace is Instance-wide and the Project is part of the fingerprint (ADR-0070 §4), so Project A's outcome is not disclosed.
  - Project B then gets prefix `P2` (`P2-1`, `P2-2`).
  - A Project A Item depending on Project B's Item is 400 `invalid_request`.
- **Unavailable folder:** Project A's attached folder is renamed away.
  - Project A's folder-backed reads answer 409 `conflict`, as ADR-0067 decides: the Project list (all-or-error), Project A's detail, its Agents, its Workflows, and a Work Item create whose `workflowId` needs a Workflow check.
  - Project A's settings and Work Items stay readable.
  - Project B's detail and Agents answer. A Workflow file added to Project B is recorded by the background rescan while Project A fails. Project B creates a Work Item linked to that Workflow.
  - After more than one rescan interval (2.5 s against the 2 s default), the folder is restored. Project A's Agents are unchanged, the list answers again, and each Project's `release-check` is its own.
  - Project B's follower saw exactly its five changes, in order: `agent.changed code-reviewer`, `work.package.changed`, `work.item.changed`, `workflow.changed release-check`, `work.item.changed`. Project A's followers saw exactly their own list, which the existing assertion checks.

**Read phase, after the restart:**
- Project B's Agents, Workflows and Work Items are unchanged.
- A new follower of Project B from cursor 0 replays exactly the saved five frames.

**Go assertions:**
- The write-phase stderr has `{"operation":"definitions","outcome":"error","cause":"rescan_failed"}`.
- No stderr names either attached folder.
- Every response and frame passes the served contract check.

## Evidence

**Integration on a real process** (PostgreSQL 16.15, Linux, real loopback, Node 25.7.0): `TestServeAnswersTheSDKWithinTheContract` PASS.

**Negative control (failed as intended, then restored):** `WorkflowDefinitions.RescanAll` was changed to return at the first failing Project. The fixture timed out waiting for the background rescan of Project B, so the test catches one Project's failure stopping another's rescan.

**Not validated:**
- running work through the process: no production Step runner exists (#17), so Executions are not exercised here;
- a Project folder replaced with a different repository (covered at the adapter level only);
- a browser client;
- macOS, Windows and CI.

## Commands and outcomes

Local Linux amd64, Go 1.27.0, Node 25.7.0. These are local results, not CI. PostgreSQL ran in a disposable Podman container (`docker.io/library/postgres:16-alpine`, 16.15) on `127.0.0.1:55492`.

| Command (from `services/platform` unless noted) | Outcome |
|---|---|
| `pnpm run typecheck` (`packages/sdk`) | clean |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run TestServeAnswersTheSDKWithinTheContract ./cmd/amaru/` | PASS |
| Negative control above | FAIL as intended; restored |
| `AMARU_TEST_PG=… go test -count=3 -tags pg -run TestServeAnswersTheSDKWithinTheContract ./cmd/amaru/` | PASS |
| `AMARU_TEST_PG=… make platform-test-pg` (repository root) | PASS (exit 0) |
| `make check` (repository root) | PASS (exit 0) |
