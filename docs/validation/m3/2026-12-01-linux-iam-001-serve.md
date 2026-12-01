# Linux: local authentication through `amaru serve` (2026-12-01)

Refs #92, #18. This record updates the [IAM-001 evidence matrix](2026-11-12-linux-iam-001.md#evidence-matrix-and-remaining-gaps-2026-11-20) now that `amaru serve` and the `events` WebSocket exist. It closes gaps that the matrix assigned to #18.

## Change

- **Both loopbacks.** The HTTP owner (`platform.HTTP`) now binds `127.0.0.1` and, when the host has an IPv6 loopback, `[::1]` on the same port. ADR-0034 says the Platform binds both, and a browser may resolve `localhost` to `::1` first.
  - A port that another process holds on `::1` is never shared: the pair is retried on a new port, up to 16 times.
  - A host without IPv6 loopback serves IPv4 only.
  - Discovery still publishes the IPv4 endpoint.
  - Auth's Host and Origin allowlists already admitted `[::1]:<port>` and `localhost:<port>`.
  - Both listeners close on shutdown.
- **Tests:** `TestServeRunsTheCompactPlatform` now also checks, on the real process:
  - launch-code replay;
  - the cookie event stream;
  - Origin refusal on the upgrade;
  - logout closing an open socket;
  - the `::1` listener.

## Evidence

**Integration on the HTTP owner (Linux, real loopback):** `TestHTTPListensOnBothLoopbacks`.
- Health answers on `[::1]` with Host `[::1]:<port>` and `localhost:<port>`, and on `127.0.0.1` with Host `localhost:<port>`.
- A foreign Host on `::1` is refused.
- After shutdown neither address accepts, and shutdown takes under 2 s.
- It passes ×40 under the race detector.
- It uses a client without keep-alive. A pooled client can leave a speculatively dialed, unused connection, and `http.Server.Shutdown` waits for such a connection until its five-second drain cap. This is net/http behavior already bounded by the drain cap, not a new failure.

**Integration on a real process (PostgreSQL 16.15, Linux):** `TestServeRunsTheCompactPlatform`, after the browser attach.
- Replaying the exchanged launch code gets no redirect and no cookie.
- The cookie WebSocket to `/v1/projects/{id}/events` is refused (403) with a foreign Origin and with no Origin. With the endpoint's Origin it opens and receives Hello.
- Logout (`DELETE /v1/auth/session` with Origin and CSRF) answers 204, and the open socket then ends with close status 1008.
- `GET /v1/projects` on `[::1]` at the published port answers 200 with the native bearer.

**Negative control (failed as intended, then restored):** forcing the IPv6 probe to fail, so the owner serves IPv4 only, makes `TestHTTPListensOnBothLoopbacks` fail with `connect: connection refused` on `[::1]`.

## Updated per-criterion state

| Criterion | State now |
|---|---|
| Loopback only | Composed Platform binds `127.0.0.1` and `[::1]` (integration-tested). The previous gap "composed `::1` and dual-stack not delivered" is closed. |
| Token required | Launch-code replay is refused through `amaru serve` (integration-tested, real process). Composed expiry with a real 60 s clock is still not run: the boundary is unit-tested with an injected clock. |
| Browser protection | Hostile Host and Origin, and missing or invalid CSRF, are refused through `amaru serve` ([serve record](2026-11-30-linux-amaru-serve.md)). The cookie WebSocket refuses a foreign or missing Origin and closes on logout through `amaru serve` (integration-tested). The previous gaps "composed cookie and foreign-Origin WebSocket" and "Project Event WebSocket" are closed. |
| `amaru open` | Exists. Its launch URL path is exercised by `TestServeRunsTheCompactPlatform`. The desktop browser handoff (`xdg-open`) is not validated. |

**Still not validated:**
- a real browser against `amaru serve` (earlier Firefox evidence used the adapter's test server);
- composed launch-code expiry with a real clock;
- native macOS and Windows discovery permissions and the Windows user-SID ACL (discovery fails closed outside Linux);
- Node 22;
- CI.

These need native machines or an owner decision on hosted runners ([validation](../../engineering/validation.md#cross-platform-validation-m3-and-m4)).

## Commands and outcomes

Local Linux amd64, Go 1.27.0. These are local results, not CI. PostgreSQL ran in a disposable Podman container (`docker.io/library/postgres:16-alpine`, 16.15) on `127.0.0.1:55492`.

| Command (from `services/platform` unless noted) | Outcome |
|---|---|
| `go test -count=40 -race -run TestHTTPListensOnBothLoopbacks ./internal/platform/` | PASS |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run TestServe -v ./cmd/amaru/` | PASS |
| Negative control above | FAIL as intended; restored |
| `AMARU_TEST_PG=… make platform-test-pg` (repository root) | PASS (exit 0) |
| `make check` (repository root) | PASS (exit 0) |
