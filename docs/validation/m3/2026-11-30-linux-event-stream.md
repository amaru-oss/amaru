# Linux: the Project event stream over WebSocket (2026-11-30)

Refs #219, #18. Implements accepted [ADR-0075](../../architecture/adr/0075-serve-the-project-event-stream-over-websocket.md), after the [Workflow API record](2026-11-30-linux-workflow-api.md).

## Change

- **Dependency:** `github.com/coder/websocket` v1.8.15 (ISC) in `services/platform`, the library ADR-0029 accepted. Recorded in the services/platform README and AGENTS.md.
- **Journal:** `domain.EventPage.Last` is the snapshot's Project high-water mark, set by the fake and PostgreSQL stores and checked by `porttest.EventStream`. `Hello.lastSeq` uses it.
- **HTTP:** `httpapi.EventStreamHandler` serves `GET /v1/projects/{projectId}/events` behind the compact guard:
  - admission: `since` and `executionId` only, an upgrade request, `ProjectAccess.Events` before the upgrade, 64 streams per Instance and 8 per Project (429 `rate_limited`);
  - frames: `Hello`, then one `ResyncRequired` and a 1000 close, or `Event` frames polled every 250 ms in pages of up to 1000;
  - change rows map to the ADR-0074 §2 envelope, and Execution rows use the `listExecutionEvents` mapping; `wireEvent` gained an optional `correlationId`, and `executionId` is now omitted when empty;
  - `WatchSocket` and per-poll authorization close the socket with 1008; shutdown closes it with 1001; a failed store read or mapping closes it with 1011;
  - `CloseRead` (32 KiB), a 10 s write deadline per frame, a 30 s ping with a 10 s pong deadline;
  - diagnostics `events.stream` through `ProductConfig.Stream.Diagnose`, wired by `NewCompact` to the lifecycle diagnostics channel without blocking.
- **Composition:** `ProductConfig` requires `Version` for `Hello`. The product inventory now serves `events`.
- **HTTP owner:** shutdown now cancels stream requests first and waits up to 1 s before closing the remaining hijacked connections. Before, it closed them first, so no close frame could be sent.
- **Contract:** the `EventBase.seq` description and the `events` operation text say that `seq` may skip numbers and that a skip is not loss; the operation text also names the close codes and the 429. SDK types were regenerated.
- **SDK:** `EventStream` no longer reconnects on a skipped `seq`. The "gap" test became "a skipped seq is delivered on the same connection".
- **Served contract check:** `TestServedResponsesMatchTheContract` validates recorded stream frames (`status: 101`, `frame`) against `events/Frame.json`.

## Deviations from the ADR text

- **Slow client.** A write that misses its 10 s deadline makes the library close the TCP connection; cancelling a write's context does that in v1.8.15 (`setupWriteTimeout` in `conn.go`). The 1013 close is attempted but cannot reach a client whose socket is full. The client sees the connection end and resumes with `since`. The ADR's intent, no queue and no blocked writer, holds.
- **Diagnostic cause `internal`.** A store or mapping failure during a stream is reported as `error`/`internal` and closed with 1011. The ADR's list has no cause for that case.

Both need the owner's acknowledgement; neither changes the accepted ADR text.

## Evidence

**Unit and integration with fakes (default `make check`), on real loopback sockets with `coder/websocket` clients:**
- `TestEventStreamReplaysThenFollowsTheJournal`:
  - a native and a browser client receive Hello with the journal high-water mark;
  - the replayed Execution frames are byte-identical to the `listExecutionEvents` envelopes, and the left-out `cancel_requested` skips its number;
  - a live `agent.changed` frame reaches both, with `resource {type: project}`, `data {"ids":["reviewer"]}` and no `executionId`;
  - a reconnect with `since` gets the same frame; Project B's stream sees nothing of Project A.
- `TestEventStreamFiltersOneExecution`: only the filtered Execution's frames; a later change row is not delivered.
- `TestEventStreamResyncsAnUnservableCursor`: `cursor_ahead` with `resumeFrom` 1, then a 1000 close, and the `resync` diagnostic.
- `TestEventStreamAdmission`: 7 malformed queries (400), unknown Project, unknown and foreign Execution (404), no upgrade (400), no credentials (401); a foreign Origin (403 from the guard); an allowed alias Origin naming another host (403 from the library); a browser upgrade without Origin (403).
- `TestEventStreamLimits`: with the limits lowered to 1 per Project and 2 per Instance, the next stream for a full Project and for a full Instance answers 429 with the `limit` diagnostic; closing a stream releases its slot. The defaults, 8 and 64, are not exercised.
- `TestEventStreamClosesWhenAuthorityIsLost`: logout closes the browser stream with 1008, and the change committed after logout is never sent to it; the native stream still receives it; closing Auth closes the native stream with 1008.
- `TestEventStreamClosesOnShutdownWithGoingAway`: 1001.
- `TestEventStreamPingsTheClient`: a reading client stays open across pings; a client that never reads is dropped.
- `TestEventStreamDropsASlowClient`: a client that does not read 20 KB frames is dropped after the write deadline, with the `slow_client` diagnostic, and its slot is released.
- `TestHTTPShutdownLetsStreamsCloseWithGoingAway` (HTTP owner): a stream that honours the cancellation closes with 1001; one that ignores it is closed at the transport after the grace, and shutdown completes.
- SDK `test/events.test.ts`: 48 tests pass, including the skipped-`seq` case.

**Integration on a real process (PostgreSQL 16.15, Linux, real loopback, Node 25.7.0):** `TestServeAnswersTheSDKWithinTheContract`.
- `write` phase: two SDK `EventStream` clients follow Project A from the start while the fixture changes Agents and Workflows. Both receive the same eight frames, in this order: `agent.changed code-reviewer` ×3, `agent.changed disk-agent`, `workflow.changed release-check` ×3, `workflow.changed hotfix`. `seq` strictly increases. The invalid on-disk edits produce no frame.
- `read` phase, after a restart: a client from cursor 0 receives the same eight frames, ids included, then the two deletes. A client resuming from the last write-phase cursor receives only the two deletes. A client with `since=1000000` gets `onResync` with `cursor_ahead` and `resumeFrom` equal to the last cursor.
- Every frame received is recorded and validates against `events/Frame.json`; the Go test checks that Hello, `agent.changed`, `workflow.changed` and `ResyncRequired` frames were recorded.
- Both phases log `{"operation":"events.stream","outcome":"ok","cause":"admitted"}` on stderr, and no secret appears in stderr or the captures.
- Node's built-in `WebSocket` sends the Authorization header through its non-standard `{ headers }` option and no Origin (probed separately on Node 25.7.0 before use).

**Negative controls (each failed as intended, then restored):**
- `WatchSocket` removed and authority errors classified as internal: the logout test fails with 1011 instead of 1008.
- `InsecureSkipVerify` set on `Accept`: the alias-Origin case upgrades (101) and the admission test fails.
- Change frames with `resource.type` `Project`: the served contract check rejects 28 recorded frames.
- Hello's `lastSeq` tag renamed: the SDK ignores the Hello and the fixture times out waiting for changes.
- The HTTP owner closing hijacked connections before cancelling streams: both clients see no close status and the shutdown test fails.

**Not validated:**
- a browser `WebSocket` against `amaru serve` (Firefox or Chromium);
- Execution frames over a real process: `amaru serve` has no Execution stage, so the real run carries change frames only; Execution frames are covered with fakes;
- the 64/8 limits and the 250 ms poll under load; the polling cost;
- `seq` skips over a real process (the real run has only change rows, which are never left out);
- the Work producers (ADR-0074 slice 4), and public shapes for left-out kinds;
- Node 22; macOS and Windows; CI.

## Commands and outcomes

Local Linux amd64, Go 1.27.0, Node 25.7.0. These are local results, not CI. PostgreSQL ran in a disposable Podman container (`docker.io/library/postgres:16-alpine`, 16.15) on `127.0.0.1:55492`.

| Command (from `services/platform` unless noted) | Outcome |
|---|---|
| `go test -count=1 -run TestEventStream ./internal/adapter/httpapi/` | PASS (10 tests) |
| `go test -race -count=10 -run TestEventStream ./internal/adapter/httpapi/` | PASS |
| `go test -race -count=3 -run TestHTTPShutdown ./internal/platform/` | PASS |
| `go test -race -count=3` on httpapi, localauth, ports, coordinator and domain | PASS |
| `pnpm run generate`, `check:generated`, `typecheck`, `test` (`packages/sdk`) | up to date; clean; 48 of 48 pass |
| `go test -count=1 ./` (`packages/contracts`) | PASS |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run TestServe -v ./cmd/amaru/` | PASS |
| Negative controls above | FAIL as intended; restored |
| `AMARU_TEST_PG=… go test -race -count=2 -timeout 20m -tags pg ./internal/platform/ ./cmd/amaru/` | PASS |
| `AMARU_TEST_PG=… make platform-test-pg` (repository root) | PASS (exit 0) |
| `make check` (repository root) | PASS (exit 0) |
| `make docs-check`; `git diff --check` | PASS; clean |
