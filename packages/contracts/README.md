# packages/contracts

The canonical, versioned, UI-agnostic contract source for Amaru. It currently contains Platform HTTP/Project-event contracts and Runtime-owned Provider and Worker/Execution Host protocols. Platform owns its public API and Project journal contracts; Runtime is the operational peer for Provider and Worker protocols. Clients, Hosts and Providers consume the contract versions owned here.

**Status: 0.x contract package.** The contract source, route-drift guard, Protobuf compatibility configuration and shared Go/TypeScript fixture corpus exist. There is not yet a complete composed Platform public API or a validated Runtime Worker/Provider endpoint. Versioning rules: [CONTRACT_VERSIONING](../../docs/architecture/CONTRACT_VERSIONING.md), [ADR-0025](../../docs/architecture/adr/0025-api-and-protocol-versioning-policy.md) and [ADR-0083](../../docs/architecture/adr/0083-contracts-owns-cross-product-schemas-and-governance.md). Origin of migrated files: [PROVENANCE](PROVENANCE.md) ([ADR-0047](../../docs/architecture/adr/0047-migrate-the-prototype-protocol-into-packages-contracts.md)). Logical owner: Contracts; semantic approval remains with Platform and Runtime for their respective domains. Work: WP-M2-01 ([#9](https://github.com/rluders/amaru/issues/9)), API-001 ([#68](https://github.com/rluders/amaru/issues/68)), fixtures API-002 ([#117](https://github.com/rluders/amaru/issues/117)).

License: Apache-2.0 for contract packages is decided in [ADR-0026](../../docs/architecture/adr/0026-fair-code-community-license-with-commercial-licensing.md). The package [`LICENSE`](LICENSE) is the unmodified Apache License 2.0 text from <https://www.apache.org/licenses/LICENSE-2.0.txt>, added at the product owner's explicit instruction on 2026-10-26.

## Layout

| Path | Content |
|---|---|
| `openapi/openapi.yaml` | OpenAPI 3.1, routes under `/v1` (29 paths, 44 operations). Shapes are `$ref`s into `schemas/`. |
| `schemas/*.json` | JSON Schema 2020-12, one file per type: resources, requests, Approval, Policy, Grant, Principal, usage, Runtime/Host trust and authorization. |
| `schemas/events/*.json` | Event stream frames (`Hello`, `ResyncRequired`, `Event` and each event type). |
| `schemas/provider/*.json` | External Provider protocol `amaru.provider/v1` (stdio, one JSON object per line). |
| `proto/amaru/worker/v1/worker.proto` | Worker protocol `amaru.worker.v1` (WebSocket + Protobuf, including AssignmentAuthorization; [ADR-0029](../../docs/architecture/adr/0029-worker-protocol-over-websocket-and-protobuf.md)); design in [WORKER_PROTOCOL](../../docs/architecture/WORKER_PROTOCOL.md). |
| `baseline/worker-v1.binpb` | Buf image that `buf breaking` compares against (see below). |
| `routeguard/` | Reusable route-drift guard for the Platform's tests (M3). |
| `fixtures/` | Shared fixture corpus (`manifest.json` and `<group>/v1/<Type>/<name>.json`), see [Fixtures](#fixtures). |
| `served_test.go` | Opt-in check of responses captured from a running Platform: each body must match the schema OpenAPI declares for its operation and status, and each recorded stream frame must match `events/Frame.json`. Skips unless `AMARU_CONTRACT_CAPTURES` is set; the PostgreSQL-tagged `amaru serve` test sets it. |
| `fixtures_test.go`, `test/fixtures.test.ts` | The Go and TypeScript suites that read the corpus. `package.json`, `pnpm-lock.yaml` and `tsconfig.json` are their test tooling only (not published; the SDK is WP-M2-02). |
| `contract_test.go` | Structural checks: unique `$id`s, every `$ref` resolves, unique `operationId`s, no prototype names. |

## Decisions made in this package

- **Runtime report and Platform receipt (ADR-0079/0090):** RuntimeExecutionReport is one committed Runtime transaction for one Execution, with per-Execution reportSequence, stable Event source identity/sequence, accepted-result attestation, UsageReport captures and Artifact/Evidence references. PlatformIngestionReceipt confirms captured/rejected outcome and identifies the Project cursor plus captured record references. ExecutionEvidence exposes Runtime report provenance and a separate Platform Project journal cursor.

- **Work dispatch and Workflow snapshots (ADR-0081/0089):** WorkDispatch carries immutable Work Package/Item snapshots with versions, the full WorkflowSnapshot and a dispatch-bound AuthorizationContext. WorkflowSnapshot records the exact definition hash, source content digest and local-commit/dirty-worktree/remote-commit provenance. WorkDispatchReceipt acknowledges durable Execution creation or rejection; it never means Work acceptance. Platform alone reconciles Work state and only changes it when current versions still match.

- **Authorization and Assignment authority (ADR-0078/0088):** AuthorizationContext is a Platform-issued, Runtime-audience payload referencing the final Policy decision, standing Grants and exact Evidence-bound Approvals. AuthorizationRevocation is a separate ordered Runtime-audience stream. AssignmentAuthorization is a Runtime-issued attenuation for one Host/Assignment/Lease and one Capability/resource; it does not expose the source context or Grant/Approval records to the Host. These schemas describe logical payloads, not token or signature formats. AssignmentAuthorization is mapped into the Worker Protobuf Assignment; the Host still must reject missing or mismatched authority because proto3 does not enforce message presence. Consumers must verify that a context's authorization stream watermark has been applied, that later revocations do not match its scope/references, and that an AssignmentAuthorization is a strict permission subset whose expiry does not exceed the source context or Lease.

- **Runtime/Host trust (ADR-0087):** `RuntimeTrustProjection` is a complete Platform-to-Runtime snapshot for one Runtime audience; `RuntimeTrustChange` is an ordered full-record replacement. `RuntimeTrustRecord`, `HostTrustRecord`, `MachineKeyIdentity` and `TrustRevocation` represent administrative trust only. They do not authorize Capabilities and contain no private keys, secret values or reusable credentials. Consumers must enforce cross-record and temporal invariants in addition to JSON Schema validation: Runtime audience equals `runtime.runtimeId`; Platform issuer and instance IDs match; every Host belongs to an Organization in the Runtime scope; every Host allowlisted Project belongs to that Organization; Runtime/Host/key IDs are unique; `expiresAt` is later than `issuedAt`; revocation tombstones cannot contradict active records; trust-change sequences are contiguous; and a subject's registration revision advances. Replayed `changeId` values are idempotent only for the same content. The canonical public-key encoding used to calculate fingerprints, signature algorithms and key-rotation overlap remain security-profile decisions.

- **Delivery-loop route:** `GET /v1/projects/{projectId}/work-packages/{id}/delivery-loop` returns the Platform-owned `DeliveryLoopLedger` read model. Per-item phases and Execution references are projections/captured facts from Runtime; Work Items remain Platform-owned and live Execution state remains Runtime-owned (ADR-0085). The route is declared in OpenAPI but has not been validated against a composed public Platform router.
- **Events (WRK-003):** every event has `id` (deduplication), `seq` (the per-Project cursor, also the resume point), `resource`, optional `correlationId`. A cursor that cannot be served yields a `ResyncRequired` frame, not a socket close code.
- **Usage (OBS-002, ADR-0033):** `UsageRecord` and the Protobuf `UsageReport` carry each number with a `source` (`reported`, `estimated`, `unknown`); unknown has no value, never zero. Cost is a decimal string plus currency.
- **No automated Amaru merge:** the Delivery Loop policy has no merge switch or merge phase. Runtime may create a draft PR and observe checks; a human promotes and merges it. Amaru does not invoke merge in the MVP (ADR-0048/0085).
- **`buf breaking` baseline:** a committed Buf image, `baseline/worker-v1.binpb`, built with `buf build -o baseline/worker-v1.binpb` from the proto sources. Before the first stable release it is the reviewed draft compatibility snapshot; at first release it becomes the frozen release baseline. A baseline replacement must accompany a reviewed contract-major change and must never be used to hide a breaking edit within the same wire major. See [CONTRACT_VERSIONING](../../docs/architecture/CONTRACT_VERSIONING.md#2-buf-breaking-for-protobuf-packages).

### Pieces decided by ADR-0048

[ADR-0048](../../docs/architecture/adr/0048-approval-reuse-uncovered-capabilities-and-policy-defaults.md) was **accepted by the product owner on 2026-10-26**; Q56–Q58 are closed. The contract carries its shapes:

- `Approval.occurrence` and `ApprovalOccurrence`, `replaces`, and the use-time digest rule (Q56);
- reason codes `policy.explicit_deny` and `policy.uncovered`, and `Principal` kind `trigger` requiring a `sponsor` (Q57). The reason `code` is an open string pattern;
- no merge Capability and the `scm.pr.create` default (Q58) are defaults in configuration, not contract shapes. The delivery-loop policy has no merge switch.

These shapes are decided and have fixtures (an Approval and its decision, a replacement after a changed digest, a Trigger with and without a sponsor, explicit-deny and uncovered decisions, `needs_grant` rejected as a Policy decision). The complete Platform API and Runtime enforcement paths remain to be implemented and validated.

## Not in this package yet

| Item | Where |
|---|---|
| Replay of *released* fixtures against the current schema (the additive-only check) | The first contracts release; until then the corpus describes the draft |
| Consumer behavior with unknown fields, unknown enum values and unknown Worker `oneof` bodies | SDK (WP-M2-02), Platform (M3); a schema validator cannot show it |
| Generated TypeScript SDK | WP-M2-02 ([#10](https://github.com/rluders/amaru/issues/10)) |
| The guard wired to a complete composed Platform router | WP-M2-03 ([#11](https://github.com/rluders/amaru/issues/11)), M3; a complete public API is not yet composed |
| Plugin manifest schema | M6 |
| Runtime enrollment/proof-of-possession and Host challenge endpoints | Runtime/Platform integration work; trust schemas exist, but transport and credential mechanics remain deferred |
| Authorization Context issuance and revocation stream producer/consumer | Platform/Runtime integration; logical schemas exist, but authenticated delivery, recovery and enforcement are not implemented |
| Runtime/Host enforcement of AssignmentAuthorization | Runtime/Host integration; enforce required presence, exact binding equality, audience, revocation, expiry and Lease fencing |
| WorkDispatch producer/consumer and receipt reconciliation | Platform/Runtime integration; logical schemas and fixtures exist, but endpoints, durable dispatch outbox and receipt ingestion are not implemented |
| RuntimeExecutionReport/PlatformIngestionReceipt producer/consumer | Runtime/Platform integration; schemas and fixtures exist, but transactional outbox, authenticated ingestion, Artifact verification and durable receipt handling are not implemented |
| Identity endpoints | M7 |
| Routes for Grants, Policy evaluation, usage roll-ups, Skills, templates, hooks, intake | later features; shapes for Grant, Policy and usage exist, routes do not |
| Receiver behavior for unknown Worker `oneof` bodies across minor versions; `bytes` vs `Struct` for `inputs_json` | open points of [WORKER_PROTOCOL §8](../../docs/architecture/WORKER_PROTOCOL.md#8-open-points-for-the-runtimehost-contract-reconciliation) |

## Commands

From the repository root: `make check` runs everything below among other checks.

```
make contracts-test    # go vet + go test in packages/contracts (structural checks, routeguard)
make contracts-proto   # buf lint, buf format -d --exit-code, buf breaking against the baseline image
make contracts-ts      # pnpm install --frozen-lockfile, tsc --noEmit, the fixtures with Ajv, and Go/TypeScript parity
```

Requirements: Go (the version in `go.mod`), Node >= 22.18 and pnpm for `contracts-ts` (verified with Node 25.7 and pnpm 11.5.0), and the `buf` CLI (verified with 1.69.0 on 2026-10-26; configuration key names checked against the [buf documentation](https://buf.build/docs/breaking/quickstart), read 2026-10-26).

Breaking-change gate shown to work (not part of `make check`): changing `uint64 fencing_token = 2` to `uint32` in a copy of the sources makes `buf breaking --against baseline/worker-v1.binpb` report `Field "2" with name "fencing_token" on message "Lease" changed type from "uint64" to "uint32"` and exit non-zero.

## Using the route guard (M3)

```go
func TestRoutesMatchContract(t *testing.T) {
	f, _ := os.Open("…/packages/contracts/openapi/openapi.yaml")
	defer f.Close()
	routeguard.AssertMatch(t, f, registeredPatterns) // "METHOD /v1/path/{param}", e.g. from the mux setup
}
```

It fails in both directions: a registered route missing from the contract (as `/autoloop` was) and a contract route nobody serves. Path parameter names are ignored; methods are not. Routes deliberately not yet served are passed to `AssertMatch` as `allowUnserved`, and each must still exist in the contract. The guard has not been run against a real router (none exists); its tests use the contract itself and mutations of it.

## Dependencies

| Dependency | Why | Version | License |
|---|---|---|---|
| `gopkg.in/yaml.v3` | The Go standard library cannot read YAML, and OpenAPI is authored in YAML. Used by `routeguard` and `contract_test.go` only. | v3.0.1 (pinned in `go.mod`, hashes in `go.sum`) | MIT and Apache-2.0 |
| `buf` CLI (tool, not a Go dependency) | Lint, format and breaking-change detection for Protobuf. | verified with 1.69.0 | Apache-2.0 |

| `github.com/santhosh-tekuri/jsonschema/v6` | Go validator for Draft 2020-12, with format assertion. Already used by the prototype's Go consumer. Used by `fixtures_test.go` and `served_test.go` only. | v6.0.3 (`go.mod`, hashes in `go.sum`) | Apache-2.0 |
| `google.golang.org/protobuf` | Reads the descriptors made by `buf build` and decodes Worker fixtures as protobuf JSON (`dynamicpb`, `protojson`) without generated code. Test only. | v1.36.12 | BSD-3-Clause |
| `golang.org/x/text` (indirect) | Required by the JSON Schema library. | v0.14.0 | BSD-3-Clause |
| `ajv` and `ajv-formats` | The TypeScript Draft 2020-12 validator (`ajv/dist/2020`) and the `date-time` format. Test tooling only. | 8.17.1 and 3.0.1 (exact in `package.json`, resolved in `pnpm-lock.yaml`) | MIT |
| `@bufbuild/protobuf` | Reads the `buf build` descriptor set and decodes Worker fixtures (`createFileRegistry`, `fromJson`) without generated code. Test tooling only. | 2.16.0 | Apache-2.0 and BSD-3-Clause |
| `typescript`, `@types/node` | `tsc --noEmit` on the test; Node runs the `.ts` test by type stripping. | 5.9.3 and 22.20.5 | Apache-2.0 and MIT |

Docs read for the APIs used: [Ajv](https://ajv.js.org/) (`Ajv2020`, `addSchema`, `getSchema`, error objects), [santhosh-tekuri/jsonschema](https://github.com/santhosh-tekuri/jsonschema) (`AddResource`, `Compile`, `ValidationError`), [protobuf-es](https://github.com/bufbuild/protobuf-es) (`createFileRegistry`, `fromJson`), [protobuf-go](https://github.com/protocolbuffers/protobuf-go) (`protodesc.NewFiles`, `dynamicpb`, `protojson`), read 2026-10-26 through the documentation index; the behavior listed under Fixtures was then confirmed by running the suites.

## Fixtures

One corpus, two consumers: `fixtures_test.go` (Go) and `test/fixtures.test.ts` (TypeScript) read the same `fixtures/manifest.json`. Layout: `fixtures/<group>/v1/<Type>/<name>.json`, `group` being `api`, `events`, `provider-protocol` or `worker`. Each manifest entry:

| Field | Meaning |
|---|---|
| `file` | Path under `fixtures/`. The manifest and the directory must list the same files; a file missing from either fails. |
| `schema` | File under `schemas/` (for example `Approval.json`, `events/Event.json`), or `proto:amaru.worker.v1.Envelope` for Worker fixtures. |
| `kind` / `expect` | `valid` and `forward-compat` expect `valid`; `invalid` expects `invalid`; `malformed` (not one JSON document: truncated, trailing comma, empty, two documents) expects both parsers to refuse it. |
| `error` | Required for `invalid`: the stable error id `keyword@/instance/path`. Both validators must report it. Composition failures (`allOf`, `if`/`then`, `not`, `oneOf`, `anyOf`) normalize to `condition`; Worker fixtures use `decode@/`. |
| `note` | Required for `forward-compat`; used where the reason is a decision (ADR-0033, ADR-0044, ADR-0048). |
| `source` | For imported fixtures, the prototype path (see [PROVENANCE](PROVENANCE.md)). |

Counts at this commit: 425 fixtures (195 valid, 223 invalid, 1 forward-compat, 6 malformed); 208 re-validated from the prototype, 217 new. The new ones cover WorkDispatch, WorkflowSnapshot with local/dirty/remote Git provenance, accepted/rejected WorkDispatchReceipt outcomes, RuntimeExecutionReport, captured/rejected PlatformIngestionReceipt, ExecutionEvidence Runtime provenance and Project cursor, StepExecution identity, author-chosen WorkflowEdge IDs, active WorkflowSnapshot validation, Authorization Context, authorization revocation, Assignment attenuation, minimal PrincipalReference attribution, Runtime/Host trust records, key identities, revocation tombstones and snapshot/change envelopes; Approval (states, decision, voiding and replacement, mismatched outcome, bad digest, agent requester without sponsor), `DecideApproval`, Principal (Trigger with and without sponsor), `PolicyRequest`, `PolicyDecision` (allow, `require_approval`, `policy.explicit_deny`, `policy.uncovered`, `needs_grant` rejected as a decision), `Grant`, usage (each number with its source, unknown never zero, cost as a decimal string with currency), Step Execution `timed_out`, `interrupted` and `refused`, the events added in WRK-003 and ADR-0033/0036/0044/0048, `ResyncRequired` and the `Frame`, and the Worker envelope (assignment with Lease and fencing token, renew, revoke, reject, result with usage, result failed on timeout, two bodies set, bad enum, bad number, bad timestamp, truncated JSON).

Checks beyond validation: every area in the list in `TestEveryAreaIsCovered` has at least one valid and one invalid fixture; no file name differs only by case (the corpus must check out on macOS and Windows); a scan rejects secret-like values (private keys, common token prefixes, `password`/`token` assignments) and the prototype names.

`make contracts-ts` runs both suites with `CONTRACTS_OUTCOMES_OUT`, each writing one `fixture<TAB>outcome` line per fixture, and fails on any difference: the parity check. It was shown to catch a broken fixture (changing a valid Approval's `state` to an invalid value fails both suites).

What the corpus does not show: the unknown-field behavior of Worker receivers (open point of [WORKER_PROTOCOL §8](../../docs/architecture/WORKER_PROTOCOL.md#8-open-points-for-the-runtimehost-contract-reconciliation), so no fixture settles it); that a Platform produces these payloads; and `format` assertions beyond `date-time` (the only format the schemas use). Ajv runs with strict mode on except `strictRequired` and `strictTypes`, which reject the `if`/`then` and `unevaluatedProperties` idioms used here (valid Draft 2020-12). Worker fixtures are checked against descriptors built by `buf build` from the current sources, not the baseline image.

Rules for changes: a fixture file is not edited to make it pass; fix the schema or delete the fixture with a reason in the PR. A new field adds a fixture. Fixtures contain placeholder values only.

## Generated files

None. Everything here is hand-maintained; `baseline/worker-v1.binpb` is a release artifact built by the command above, not hand-edited.

Execution submission, Workflow runs, cancellation and Approval decisions require `idempotencyKey` in their v1 bodies under [ADR-0058](../../docs/architecture/adr/0058-command-idempotency-conflicts-and-retention.md). Matching retries return original outcomes; changed request identity conflicts, with no automatic key expiry in M3. A new cancellation of a terminal Execution conflicts. These are contract requirements; serving HTTP handlers remain unimplemented. See [normalization and implementation boundaries](../../docs/engineering/command-idempotency.md).

## Compact authentication contract

[ADR-0061](../../docs/architecture/adr/0061-local-browser-authentication-wire-contract.md) adds launch-code issuance, unversioned launch exchange, session metadata and logout. `LaunchCode` and `BrowserSession` have shared positive/negative fixtures validated by both languages; their public all-zero test vector is never a real credential. The fixture secret scanner exempts only that exact CSRF vector in the BrowserSession directory and still scans all other values/fields. Routeguard honors path/operation server overrides and compares the adapter's actual ServeMux registration list with the auth contract subset. Product-route completeness remains #18's composition gate. Browser mutations require cookie, allowed Origin and X-Amaru-CSRF; native bearer transport sends no Cookie/Origin. Query tokens are rejected by the auth adapter.
