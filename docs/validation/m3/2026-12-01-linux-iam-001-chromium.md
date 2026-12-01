# Linux: Chromium against `amaru serve` (2026-12-01)

Refs #92, #18. Closes the gap "a real browser against `amaru serve`" left by the [auth through serve record](2026-12-01-linux-iam-001-serve.md). Earlier browser evidence ran Firefox against the auth adapter's test server ([IAM-001 record](2026-11-12-linux-iam-001.md)). No code changed.

## Setup

- `amaru serve` was built from the integration branch at `6823dc8`. It ran on a fresh PostgreSQL 16.15 database, with a temporary `XDG_STATE_HOME` and default settings.
- A temporary Git repository was attached with the native bearer.
- Launch codes were requested with the native bearer, as `amaru open` does. The desktop handoff (`xdg-open`) was not used.
- The browser was Chromium driven by Playwright (`navigator.userAgent`: `Chrome/158.0.0.0`, Linux x86_64). All checks ran inside the page, in its own origin.

## Results

| Step | Result |
|---|---|
| Navigate to `http://localhost:<port>/auth/launch?code=…` | redirected to the code-free `http://localhost:<port>/` (404: no web client is served yet) |
| `document.cookie` | empty: the session cookie is not readable by script (HttpOnly) |
| `GET /v1/auth/session` | 200 with a CSRF token |
| `GET /v1/projects` | 200, one Project |
| `PATCH …/settings` without `X-Amaru-CSRF` | 403 |
| `PATCH …/settings` with the CSRF token | 200 |
| `new WebSocket('ws://localhost:<port>/v1/projects/{id}/events')` with the cookie | first frame `hello` |
| `DELETE /v1/auth/session` with CSRF | 204; the open socket closed with code 1008 |
| `GET /v1/auth/session` and `GET /v1/projects` after logout | 401 and 401 |
| Navigate to the same launch URL again | 401: the code is single use |
| A new launch code on `http://[::1]:<port>/auth/launch?code=…` | redirected to `http://[::1]:<port>/`; session 200, Projects 200, cookie WebSocket `hello` |
| `SIGTERM` | exit 0; the discovery file was removed |
| Server stderr | 27 lines, each one JSON record; neither launch code nor the administrator secret appears |

**Level:** real-validated, on Linux, with Playwright-driven Chromium 158.

## Not validated

- The `amaru open` desktop handoff through `xdg-open`.
- A hostile cross-site page in the browser: Host, Origin and CSRF refusal is shown with synthetic requests in the process tests.
- Composed launch-code expiry with a real 60 s clock.
- Firefox and Safari against `amaru serve`.
- macOS and Windows.
- CI.
