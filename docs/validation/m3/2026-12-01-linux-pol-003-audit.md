# Linux: POL-003 audit trail atomicity and reasons (2026-12-01)

Refs #188, #16. This record follows the [POL-003 continuation assessment](2026-11-14-linux-pol-003-assessment.md). That assessment was blocked because the #135 event stream was missing from #16. #512 merged `main` into #16, which brought in #135, and [ADR-0077](../../architecture/adr/0077-audit-reasons-and-scope-for-authority-changes-in-m3.md) decides the cases the assessment left open.

## What changed

- **Reasons (ADR-0077 items 1–4):**
  - `domain.Grant` gains a required `Reason`, which is set at creation and never changed:
    - migration `20261201130000_grant_reason.sql` adds the column and extends the append-only trigger to it;
    - the `CreateGrant` fingerprint includes it;
    - the `Grant` contract schema requires it.
  - Every audit mapper refuses an event without an actor and a reason.
  - An approval without a rationale is recorded as `approved evidence <digest>`.
  - A Project trust without a hash is recorded as `trusted <target>`.
- **Atomicity evidence (item 8):** `TestAuthorityChangesAndAuditEventsCommitTogether` in `services/platform/internal/store/postgres/audit_atomic_pg_test.go`, build tag `pg`.

## Verification cases from #188

| Case | Evidence | Level |
|---|---|---|
| Grant create, revoke | Forced-failure test; `porttest.AuditTrail` on the fake and PostgreSQL | integration-tested (PostgreSQL) |
| Grant update | A Grant is never edited: only status and revocation change, and a trigger refuses the rest, now including `reason`. Lapse and expiry are the updates (`porttest.AuditTrail`); expiry is in the forced-failure test. | integration-tested |
| Approval request, decide, void | Forced-failure test (request, approval without rationale, void); `porttest.ApprovalStore`, `coordtest.ApprovalSuite` | integration-tested (PostgreSQL) |
| Approval expire | No producer: nothing sets an Approval deadline before FEAT-REV-008 (ADR-0077 item 5) | not applicable in M3 |
| Policy changes | No Policy mutation: rules are fixed at construction. Grants and Project trust, the persisted Policy inputs, are covered above (ADR-0077 item 6). | not applicable in M3 |
| Forced transaction failure | For each of the 8 writes, failure at the audit insert and at commit (a deferred constraint trigger). Afterwards the authority rows, the audit log, `audit_counter` and the command outcome are unchanged. The same write then succeeds with the next `seq` and the expected kind, actor and reason. | integration-tested (PostgreSQL) |
| Ordered cursor replay | `porttest.AuditTrail` (cursor and limit, gapless `seq` under concurrent writers on PostgreSQL) | integration-tested |
| No other Organization's history | A local installation has one Organization (ADR-0077 item 7) | not applicable until tenancy (FEAT-POL-009) |
| Every change has an actor and a reason | `TestAuditEventsCarryAReason` and `TestGrantAuditEvent` (domain); the forced-failure test checks the actor and reason of each event | unit-tested and integration-tested |

**Negative control** (failed as intended, then restored): `GrantStore.create` was changed to insert the Grant outside the transaction (`s.db.ExecContext`). Both `grant created` subtests then fail with "a failed audit write left the change".

## Commands and outcomes

These ran on local Linux amd64, with Go selected by the module toolchain (host `go1.26.0`). They are local results, not CI. PostgreSQL 16.15 ran in a disposable Podman container on `127.0.0.1:55492`.

| Command | Outcome |
|---|---|
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run TestAuthorityChangesAndAuditEventsCommitTogether -v ./internal/store/postgres/` (in `services/platform`) | PASS, 16 subtests |
| Negative control above | FAIL as intended; restored |
| `go test ./internal/domain/` (in `services/platform`) | PASS |
| `make contracts-ts` | PASS; contract parity 374 fixtures, identical outcomes in Go and TypeScript |
| `AMARU_TEST_PG=… make platform-test-pg` | PASS (exit 0) |
| `make check` | PASS (exit 0) |

## Not validated

- A Grant API or client that sends the reason. No public Grant route exists.
- Approval expiry and Policy-change auditing, which have no producer (above).
- Crash injection between the authority write and the audit write. The forced failures roll back a live transaction; they do not kill the process.
- Reading the audit log through an API. None exists.
- macOS, Windows and CI.
