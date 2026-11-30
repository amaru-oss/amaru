---
title: Serve the Project event stream over WebSocket from the committed journal
status: accepted
date: 2026-11-30
deciders: Ricardo Lüders
---

# 0075. Serve the Project event stream over WebSocket from the committed journal

## Context

The contract operation `events` (`GET /v1/projects/{projectId}/events`) is a WebSocket upgrade with one stream per Project. Its frames are:
- `Hello` first, then `Event` frames with increasing `seq`;
- `since=<seq>` to replay;
- one `ResyncRequired` frame when the cursor cannot be served;
- an optional `executionId` filter.

Native clients authenticate with a bearer header. Browsers use the session cookie with an allowed Origin. Query tokens are refused, and sessions close their sockets on expiry or logout. The route is still pending. ADR-0074 §5 requires this ADR before transport code.

Verified at integration commit `c0b444d` (2026-11-30):

| Area | State |
|---|---|
| Journal | `ports.EventStream.ReadEvents` reads one consistent committed page per call, in Project cursor order, with the replay window and `ReplayResync` rules. It holds Execution rows and, since ADR-0074, `agent.changed` and `workflow.changed` rows ([event-stream](../../engineering/event-stream.md)). There is no push or notification path, and NATS is not implemented ([ADR-0016](0016-nats-jetstream-message-bus-embedded-in-compact-installs.md)). |
| Public mapping | `httpapi/execution_events.go` maps Execution rows to `Event` envelopes (`eventID`, `wireStreamEvent`) for `listExecutionEvents`. Seven journal kinds have no faithful public shape and are left out; their cursor is skipped. Change rows have no mapping yet. |
| Auth | `localauth.Auth.Handler` already checks Host, the Origin of browser upgrades and query tokens. The comment on `Handler` says a WebSocket handler must use `WatchSocket` for the socket's lifetime. |
| Library | [ADR-0029](0029-worker-protocol-over-websocket-and-protobuf.md) (accepted) chose `github.com/coder/websocket` (ISC) for Workers and excluded `gorilla/websocket`. The Go module proxy on 2026-11-30 lists v1.8.15 (2026-06-15) as the latest. Its documentation (Context7 `/coder/websocket`, 2026-11-30) describes `Accept`, a 32 KiB default read limit (`SetReadLimit`), `CloseRead` for a peer that should send no data, context-bounded writes and `Ping`. `services/platform` does not depend on it yet. |
| SDK | `packages/sdk/src/events.ts` resyncs on any `seq` that is not `cursor + 1` on an unfiltered stream ("gap"), and does not check when `executionId` is set. |
| Contract tension | `EventBase.seq` is described as "per-Project cursor, strictly increasing, gap-free per Project". The server leaves out kinds without a public shape, so an unfiltered stream would skip numbers and the SDK would resync on every skip. |

## Decision

**Accepted by the product owner on 2026-11-30.**

1. **Library.** The Platform serves the stream with `github.com/coder/websocket` v1.8.15, the dependency ADR-0029 already accepted. This is its first use in `services/platform`. It is pinned in `go.mod`, the services/platform README and AGENTS.md record it, and its license (ISC) is recorded.
2. **Route and admission.**
   - The adapter is `httpapi.EventStreamHandler`, registered in `ProductHandler` behind the existing `localauth` guard.
   - Before the upgrade, it authorizes the Project, and the Execution when `executionId` is given, through `ProjectAccess`, as `listExecutionEvents` does. It validates `since` (a non-negative integer, at most 18 digits).
   - Failures are answered as ordinary HTTP errors in the contract shape: 400, 401, 403 or 404.
   - `Accept` keeps the library's default same-host Origin check, in addition to `localauth`. It negotiates no subprotocol and no compression.
   - The socket lives under `WatchSocket`, so session expiry or logout closes it.
3. **Frames.**
   - `Hello` first: `protocolVersion` 1, `platformVersion`, and `lastSeq` as the journal high-water mark.
   - Then either one `ResyncRequired` frame followed by a normal close, when `ReplayResync` says the cursor cannot be served, or `Event` frames for every journal row after `since`, in cursor order. Text frames carry the contract JSON.
   - Change rows map to the ADR-0074 §2 envelope: id from `eventID(project, seq, occurredAt)`, `resource {type: project}`, the optional `correlationId`, and the stored `data`.
   - Execution rows use the existing `listExecutionEvents` mapping. Kinds with no public shape stay left out.
4. **Cursor gaps.** `seq` is the Project cursor: strictly increasing, and it may skip numbers on the wire because left-out kinds are not delivered. Clients must not treat a skip as loss. Loss inside one connection cannot happen over an ordered socket. Across connections, a client resumes with `since` and the server replays from the journal, or answers `ResyncRequired`. The contract text for `EventBase.seq` and `events` changes to say so. The SDK removes its client-side "gap" resync and relies on `ResyncRequired`, as it already does with an `executionId` filter. Publishing every journal kind, so that no number is skipped, waits for public shapes for those kinds.
5. **Live delivery.**
   - After replay, each connection polls `ReadEvents` from its cursor every 250 ms, a page of up to 1000 rows at a time, sending each page before the next read. A poll that finds the cursor no longer servable sends `ResyncRequired` and closes.
   - Every poll re-authorizes the Project, and the Execution when filtered. Lost authority closes the socket with policy-violation status 1008, and no frame after the loss is sent.
   - The journal stays the only source: there is no in-memory bus and no publish-before-commit (ADR-0059 item 4). NATS (ADR-0016) replaces polling as the wake-up signal when messaging exists, with the same frames.
6. **Resource limits.**
   - `CloseRead`: the client sends no data messages, and the read limit stays 32 KiB for control frames.
   - Each frame write has a 10 s deadline. A client that cannot keep up is closed with status 1013 ("try again later") and resumes with `since`. No unbounded queue exists, and a slow client never blocks writers or other clients.
   - Ping every 30 s, with a 10 s pong deadline.
   - At most 64 concurrent streams per Instance, and 8 per Project. Beyond that the upgrade answers 429 `rate_limited`.
   - Platform shutdown closes the streams with status 1001 within the HTTP owner's shutdown budget.
7. **Diagnostics.** Operational logs carry the fixed operation `events.stream`, an outcome and a cause (`admitted`, `resync`, `slow_client`, `authority_lost`, `limit`). They never include tokens, cookies, cursors beyond the numbers, or Event payloads.

## Consequences

- **What this enables:** clients see Agent, Workflow and Execution changes without reload. This finishes the delivery half of #219 for the producers that exist, and unblocks the SDK and browser tests "two clients observe one committed change".
- **Cost of polling:** a 250 ms poll per connection costs at most 4 indexed, read-only queries per second per stream, and adds up to 250 ms of latency. With the limits above this is acceptable for compact installs. Revisit when NATS lands or measured load requires it.
- **Contract and SDK change:** this is a contract and SDK behavior change before v1 (rule 10): the `seq` description, and the SDK gap handling with its tests.
- **New dependency:** `coder/websocket` enters `services/platform`. It has zero dependencies of its own (per its documentation), is ISC-licensed, and ADR-0029 already accepted it.
- **Follow-up:**
  - an implementation PR, with:
    - fake and real WebSocket tests;
    - a PostgreSQL `amaru serve` test with two SDK clients;
    - negative controls for authority loss, a slow client and Origin;
  - public shapes for the left-out kinds;
  - native Node clients that need an Authorization header on the upgrade use the SDK's `webSocket` factory hook. A browser uses the cookie.
- **Not decided here:** server or Cloud fan-out, Organization streams, and compression.

## Alternatives considered

- **`gorilla/websocket`, or a hand-written RFC 6455 server on the standard library.** The first is excluded by the owner (ADR-0029). The second means owning framing, masking, fragmentation and close handling for no gain over an accepted dependency.
- **Server-Sent Events.** Declined in ADR-0025, and the contract already specifies a WebSocket upgrade.
- **An in-process publish bus fed by the stores.** Every producer would have to signal after commit, a crash between commit and signal needs the journal anyway, and it duplicates what NATS will do. Polling the committed journal is simpler and cannot publish uncommitted state.
- **PostgreSQL LISTEN/NOTIFY.** It needs a dedicated connection outside the `database/sql` pool and NOTIFY calls in every producer transaction, and it is still only a wake-up. It is worth reconsidering only if polling cost shows up before NATS.
- **Keeping `seq` gap-free on the wire by sending placeholder frames for left-out kinds.** No contract type exists for them, and inventing one is the kind of undocumented event this project avoids.
- **Unbounded per-client queues.** A slow or stalled client would hold memory. Closing it with a resumable cursor is safe because replay comes from the journal.

## Approval
Proposed by: Claude Code (Opus 5.5), 2026-11-30, under #219 and #18. Approved by: Ricardo Lüders on 2026-11-30 in the #18/#219 continuation conversation ("Approved. Merge and sync."), recorded in PR #500.
