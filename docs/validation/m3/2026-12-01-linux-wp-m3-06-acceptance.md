# Linux: WP-M3-06 integration acceptance (2026-12-01)

Refs #18. This record maps the [#18](https://github.com/rluders/amaru/issues/18) acceptance criterion and verification cases to evidence on the integration branch `feat/18-wp-m3-06-public-api-events` at `c5ab382`. It adds no code.

## Acceptance criterion

> Contract tests pass against the running server, and security tests for Origin, Host and CSRF pass.

- **Contract tests against the running server:** `TestServeAnswersTheSDKWithinTheContract` runs the generated TypeScript SDK against the real `amaru serve` process on PostgreSQL, before and after a restart. It validates every captured response and stream frame against the schema OpenAPI declares ([served contract record](2026-11-30-linux-serve-sdk-contract.md)). Later records extend it:
  - [event stream](2026-11-30-linux-event-stream.md)
  - [Work API](2026-12-01-linux-work-api.md)
  - [two Projects](2026-12-01-linux-prj-002-two-projects-serve.md)
  - [operational records](2026-12-01-linux-obs-001-serve.md)

  Level: integration-tested on a real process.
- **Origin, Host and CSRF through the running server:** `TestServeRunsTheCompactPlatform` checks:
  - a hostile Host is refused;
  - a browser mutation with missing CSRF, invalid CSRF or a hostile Origin is refused and changes nothing;
  - a foreign or missing Origin on the event-stream upgrade is refused;
  - logout closes an open socket;
  - launch-code replay is refused.

  Records: [serve record](2026-11-30-linux-amaru-serve.md), [auth through serve](2026-12-01-linux-iam-001-serve.md). Level: integration-tested on a real process. Adapter-level unit tests and a Linux Firefox run are in the [IAM-001 record](2026-11-12-linux-iam-001.md).

## Verification cases

| Case | Evidence |
|---|---|
| SDK and contract fixtures against a running local server | `TestServeAnswersTheSDKWithinTheContract`; contract fixtures in `make check` (Go and TypeScript) |
| Mutations from two clients | Agents, Workflows and Work: a stale edit is 409 and keeps the other client's change ([Agent API](2026-11-30-linux-agent-api.md), [Workflow API](2026-11-30-linux-workflow-api.md), [Work API](2026-12-01-linux-work-api.md)) |
| Cursor replay and resync from two clients | Two followers see the same frames; replay after a restart, resume from a cursor, and `cursor_ahead` resync ([event stream](2026-11-30-linux-event-stream.md)); a third follower on Project B replays only its own changes ([two Projects](2026-12-01-linux-prj-002-two-projects-serve.md)) |
| No cross-Project leakage | Foreign ids are 404; a command key from another Project is a conflict with no disclosure; each Project's stream carries only its changes; Executions list per Project on PostgreSQL ([#191 evidence map](../../engineering/project-access.md#191-acceptance-evidence)) |
| Host, Origin and CSRF | See the criterion above |
| Invalid payloads | 400 `invalid_request` for malformed, unknown-field, null and out-of-range bodies and queries (HTTP adapter tests; `amaru serve` cases for attach, Work and `workflowId`) |
| Failed commands | 409 for stale versions, reused keys, refused transitions and unmet dependencies, with nothing written and no Event (coordinator, HTTP and `amaru serve`) |
| Migration gates #83 and #84 | Closed: their migration ADRs were accepted before the auth, discovery and HTTP code moved |

## Sub-issues

| Issue | Linux state | Not validated or owned elsewhere |
|---|---|---|
| #106 API-005 | closed | — |
| #120 PRJ-001 | closed | — |
| #135 EXE-004 | closed | — |
| #219 WRK-003 | criteria met; evidence comment drafted for the owner | public shapes for left-out Execution Event kinds |
| #191 PRJ-002 | [evidence map](../../engineering/project-access.md#191-acceptance-evidence) | Executions through the process (#17); secret backend (#163) |
| #92 IAM-001 | [auth through serve](2026-12-01-linux-iam-001-serve.md); [Chromium against serve](2026-12-01-linux-iam-001-chromium.md) | `xdg-open` handoff; composed expiry with a real clock; macOS and Windows ACLs |
| #170 OBS-001 | [operational records](2026-12-01-linux-obs-001-serve.md) | Provider failure and cancellation records through the process (#17); command records for API mutations |

**Not validated for #18:**
- a desktop browser opened by `amaru open` (`xdg-open`); a Playwright-driven Chromium against `amaru serve` is real-validated ([Chromium record](2026-12-01-linux-iam-001-chromium.md));
- macOS and Windows;
- Node 22;
- CI. No CI workflow runs on the integration branch.

Every result above is a local Linux run. Closing the sub-issues and #18, and merging the integration PR into `main`, are the product owner's decisions.
