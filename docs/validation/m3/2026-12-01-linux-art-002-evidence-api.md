# Linux: ART-002 Evidence read API (2026-12-01)

Refs #124, #19. This record covers slices 2 and 3 of the [ADR-0071](../../architecture/adr/0071-project-scoped-evidence-read-contract.md) implementation: the projection, the scoped read and the route. Slice 1 (#515) added the contract.

## What exists

- **`httpapi.EvidenceHandler`** serves `GET /v1/projects/{projectId}/executions/{id}/evidence` behind the compact Host/Origin/session guard. `ProductHandler` registers it, and `amaru serve` composes it with `postgres.NewEvidenceReader(db)`, which reads one repeatable-read transaction of at most 30 s.
- **`ProjectAccess.Evidence`** (existing) authorizes the administrator before and after the read. It also checks that the bundle's Execution belongs to the selected Project; the bundle assembler refuses child records of another Execution.
- **The projection:**
  - reuses the public Execution and Approval mappers;
  - lists every journal Event as `{seq, kind, at, stepId}`;
  - maps audit entries;
  - gives Step parts as hashes and counts (no raw inputs, no context document);
  - maps Usage with presence kept (unknown has no value, reported zero stays zero).
- **Completeness:**
  - context per Step;
  - Usage per Step and current attempt; a receipt from a prior attempt does not cover the current one;
  - `check`, `diff`, `log` and `workspace_snapshot` are `unavailable` with `recorder_not_implemented`.
- **Digest and availability:** `metadataDigest` is the SHA-256 of the encoded metadata. Availability is checked per Artifact hash when a blob store is composed, and stays outside the digest. A failed check fails the query.
- **Limits and errors:**
  - more than 10,000 records or 16 MiB is `409 conflict` with `details.reason: evidence_query_limit`;
  - an inconsistent bundle is the same `404` as a foreign or missing Execution;
  - other failures are `500`;
  - every response is `Cache-Control: no-store`.

## Evidence

| Behavior | Test | Level |
|---|---|---|
| Response equals the contract fixture `ExecutionEvidence/valid-platform-waiting.json`, which the Go and TypeScript contract suites validate against the schema | `TestEvidenceMatchesSharedFixture` | unit (fake stores) + contract |
| No session is 401; foreign, missing and malformed Project/Execution give identical 404 bodies; a query parameter is 400; reads change nothing | `TestEvidenceForeignMissingAndMalformedAreIdentical` | unit |
| The digest is stable across reads and changes after an Approval decision | `TestEvidenceDigestFollowsMetadataOnly` | unit |
| Availability: `available`, `missing` and `not_checked`; the digest does not depend on it; a failing blob store fails the query | `TestEvidenceAvailabilityIsOutsideTheDigest` | unit |
| Limit: exactly 10,000 records pass and 10,001 give the 409 envelope with no identifiers | `TestEvidenceSingleQueryLimit` | unit |
| Usage presence; a malformed measurement is refused | `TestEvidenceUsageKeepsPresence` | unit |
| Completeness by attempt: `not_recorded`, `pending`, `captured` | `TestEvidenceCoverageByAttempt` | unit |
| PostgreSQL reader, two Projects: each Execution only through its own Project, a stable digest, and a changed digest plus a new audit entry after a decision | `TestEvidencePostgresProjectScopedSnapshot` (tag `pg`) | integration (PostgreSQL 16.15) |

**Negative control** (failed as intended, then restored): with the ownership checks removed from `ProjectAccess.Evidence`, the cross-Project reads return 200 with the other Project's bundle. Both the fake test and the PostgreSQL test fail.

## Not validated or not implemented

- **Read-side limits.** The record limit is applied after the reader returns, not before unbounded histories are fetched. The 30 s transaction bounds the read time only.
- **Voided Approvals.** An Execution whose Approval was voided (for example, cancelled while waiting) answers 500: the public Approval shape needs the voiding Event id, which is not recorded, so `wireApproval` refuses it, as `getApproval` does.
- **Agent Steps.** A Step with an Agent snapshot is refused by the shared Execution mapper.
- **Authorization loss during the read.** Covered at the `ProjectAccess` level (`TestProjectReadAuthorityDuringIO`), not through this route.
- **Blob availability through `amaru serve`.** `amaru serve` composes no blob store, so it reports `not_checked`.
- **Through the process.** No Execution can be created through `amaru serve` before #17, so the route was not exercised through the process with a real bundle.
- **Recorders.** No check, diff, log or workspace recorder exists.
- macOS, Windows and CI.

## Commands and outcomes

These ran on local Linux amd64. They are local results, not CI.

| Command | Outcome |
|---|---|
| `go test -count=1 -run TestEvidence ./internal/adapter/httpapi/` (in `services/platform`) | PASS |
| `AMARU_TEST_PG=… go test -count=1 -tags pg -run TestEvidencePostgres -v ./internal/adapter/httpapi/` | PASS |
| Negative control above | FAIL as intended; restored |
| `make contracts-ts` | contract parity: identical outcomes in Go and TypeScript, including the generated fixture |
| `make check` | PASS (exit 0) |
| `AMARU_TEST_PG=… make platform-test-pg` | PASS (exit 0) |
