# packages/contracts

The canonical, versioned, UI-agnostic contract source for Amaru. It currently contains Platform HTTP/Project-event contracts and Runtime-owned Provider and Worker/Execution Host protocols. Platform owns its public API and Project journal contracts; Runtime is the operational peer for Provider and Worker protocols. Clients, Hosts and Providers consume the contract versions owned here.

**Status: release candidate, see [Releases](#releases).** The contract source, route-drift guard, Protobuf compatibility configuration and shared Go/TypeScript fixture corpus exist. There is not yet a complete composed Platform public API or a validated Runtime Worker/Provider endpoint. Versioning rules: [CONTRACT_VERSIONING](https://github.com/amaru-oss/amaru-docs/blob/main/04%20Contracts/CONTRACT_VERSIONING.md), [ADR-0025](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/0025-api-and-protocol-versioning-policy.md) and [ADR-0083](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/0083-contracts-owns-cross-product-schemas-and-governance.md). Origin of migrated files: [PROVENANCE](PROVENANCE.md) ([ADR-0047](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/0047-migrate-the-prototype-protocol-into-packages-contracts.md)). Logical owner: Contracts; semantic approval remains with Platform and Runtime for their respective domains. Work: WP-M2-01 ([#9](https://github.com/rluders/amaru/issues/9)), API-001 ([#68](https://github.com/rluders/amaru/issues/68)), fixtures API-002 ([#117](https://github.com/rluders/amaru/issues/117)).

License: Apache-2.0 for contract packages is decided in [ADR-0026](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/0026-fair-code-community-license-with-commercial-licensing.md). The package [`LICENSE`](LICENSE) is the unmodified Apache License 2.0 text from <https://www.apache.org/licenses/LICENSE-2.0.txt>, added at the product owner's explicit instruction on 2026-10-26.

## Layout

| Path | Content |
|---|---|
| `openapi/openapi.yaml` | OpenAPI 3.1, routes under `/v1` (29 paths, 44 operations). Shapes are `$ref`s into `schemas/`. |
| `openapi/runtime.yaml` | Draft Runtime operator API, 113 operations. Shapes in `schemas/runtime/`. Nothing serves it yet. |
| `openapi/brain.yaml` | Draft Brain advisory API: health and one advice operation. Shapes in `schemas/brain/`. Nothing serves it yet. The Environment Host has no HTTP API. |
| `schemas/*.json` | JSON Schema 2020-12, one file per type: resources, requests, Approval, Policy, Grant, Principal, usage, signed Platform trust/authorization envelopes, unified Execution Dispatch, immutable input/Workflow/configuration snapshots and revocation facts. |
| `schemas/identity/*.json` | Enrollment bundle, challenge, proof of possession, enrollment result and the standalone Runtime's Host record. Managed and standalone purposes are separate values. |
| `vectors/signatures.json` | The exact bytes an Amaru signature covers, with cases that must fail. Checked in Go and TypeScript. |
| `conformance.json` | Behavior a schema cannot prove, by stable id and implementer. Services turn these into tests. |
| `schemas/events/*.json` | Event stream frames (`Hello`, `ResyncRequired`, `Event` and each event type). |
| `schemas/provider/*.json` | External Provider protocol `amaru.provider/v1` (stdio, one JSON object per line). |
| `proto/amaru/worker/v1/worker.proto` | Worker protocol `amaru.worker.v1` (WebSocket + Protobuf, [ADR-0029](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/0029-worker-protocol-over-websocket-and-protobuf.md)); design in [WORKER_PROTOCOL](https://github.com/amaru-oss/amaru-docs/blob/main/04%20Contracts/WORKER_PROTOCOL.md). |
| `proto/amaru/worker/v2/worker.proto` | Worker protocol `amaru.worker.v2`: purpose-bound session proof, managed or standalone Assignment authority, isolation requirements and what was applied. |
| `proto/amaru/control/v1/control.proto` | Platform and managed Runtime over gRPC with mutual TLS. Runtime connects; signed documents travel as their exact JSON bytes. |
| `proto/required.json` | Fields that must be set, which proto3 cannot say. Both validators read it. |
| `schemas/artifact/*.json` | Resumable artifact transfer over HTTPS, the same operations in the Platform and Runtime APIs. |
| `schemas/report/*.json` | What a managed Runtime reports: the closed list of source Events, the text-free Execution snapshot and quarantine records. |
| `event-projection.json` | How each source Event becomes a public Project Event, or why it does not. |
| `baseline/worker-v1.binpb` | Buf image that `buf breaking` compares against (see below). |
| `Cargo.toml`, `rust/` | The crate `amaru-contracts`: the embedded schemas and Protobuf descriptors, the checks that they cannot express, signatures, and a Rust type for each schema and message, generated when it is built. It needs no `buf` and no network. |
| `CHANGELOG.md`, `release.sh` | The version and what it has; the script that builds its archive. |
| `routeguard/` | Reusable route-drift guard for the Platform's tests (M3). |
| `fixtures/` | Shared fixture corpus (`manifest.json` and `<group>/v1/<Type>/<name>.json`), see [Fixtures](#fixtures). |
| `served_test.go` | Opt-in check of responses captured from a running Platform: each body must match the schema OpenAPI declares for its operation and status, and each recorded stream frame must match `events/Frame.json`. Skips unless `AMARU_CONTRACT_CAPTURES` is set; the PostgreSQL-tagged `amaru serve` test sets it. |
| `fixtures_test.go`, `test/fixtures.test.ts`, `rust/tests/fixtures.rs` | The Go, TypeScript and Rust suites that read the corpus. `rust/tests/types.rs` sends each valid fixture through its generated type and back. `package.json`, `pnpm-lock.yaml` and `tsconfig.json` are their test tooling only (not published; the SDK is WP-M2-02). |
| `contract_test.go` | Structural checks: unique `$id`s, every `$ref` resolves, unique `operationId`s, no prototype names. |

## Releases

A tag `contracts-v<version>` releases this package as `contracts-v<version>.tar.gz` with a file for its SHA-256 digest. The archive has the schemas, OpenAPI, Protobuf, fixtures, vectors and conformance cases, and no code. A consumer keeps the digest in its repository and never points at a branch ([ADR-0137](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/0137-runtime-and-host-are-built-in-the-amaru-light-repository.md)). With both files in one folder, this needs no network:

```sh
sha256sum -c contracts-v1.0.0-rc.1.tar.gz.sha256
```

**What a candidate (`-rc.N`) promises**

- It never changes. A tag does not move and an archive is not replaced: a correction is the next candidate.
- Every check of this package passed on it.
- The changelog of the next candidate names each incompatible change. There can be some until 1.0.0. `amaru.worker.v1` is the exception: it stays compatible, and `buf breaking` checks it.

It does not promise that a service implements it, or that 1.0.0 will be the same.

**To release:** put the new version and its changes at the top of `CHANGELOG.md`, merge that, and push the tag on `main`. The workflow `contracts-release.yml` refuses a tag that is not that version or not on `main`. `make contracts-release-check` builds the archive twice and runs the suite on it.

## Decisions made in this package

- **Delivery-loop route:** `GET /v1/projects/{projectId}/work-packages/{id}/delivery-loop` returns the Platform-owned `DeliveryLoopLedger` read model. Per-item phases and Execution references are projections/captured facts from Runtime; Work Items remain Platform-owned and live Execution state remains Runtime-owned (ADR-0085). The route is declared in OpenAPI but has not been validated against a composed public Platform router.
- **Events (WRK-003):** every event has `id` (deduplication), `seq` (the per-Project cursor, also the resume point), `resource`, optional `correlationId`. A cursor that cannot be served yields a `ResyncRequired` frame, not a socket close code.
- **Usage (OBS-002, ADR-0033):** `UsageRecord` and the Protobuf `UsageReport` carry each number with a `source` (`reported`, `estimated`, `unknown`); unknown has no value, never zero. Cost is a decimal string plus currency.
- **No automated Amaru merge:** the Delivery Loop policy has no merge switch or merge phase. Runtime may create a draft PR and observe checks; a human promotes and merges it. Amaru does not invoke merge in the MVP (ADR-0048/0085).
- **`buf breaking` baseline:** a committed Buf image, `baseline/worker-v1.binpb`, built with `buf build -o baseline/worker-v1.binpb` from the proto sources. Before the first stable release it is the reviewed draft compatibility snapshot; at first release it becomes the frozen release baseline. A baseline replacement must accompany a reviewed contract-major change and must never be used to hide a breaking edit within the same wire major. See [CONTRACT_VERSIONING](https://github.com/amaru-oss/amaru-docs/blob/main/04%20Contracts/CONTRACT_VERSIONING.md#2-buf-breaking-for-protobuf-packages).

### Pieces decided by ADR-0048

[ADR-0048](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/0048-approval-reuse-uncovered-capabilities-and-policy-defaults.md) was **accepted by the product owner on 2026-10-26**; Q56–Q58 are closed. The contract carries its shapes:

- `Approval.occurrence` and `ApprovalOccurrence`, `replaces`, and the use-time digest rule (Q56);
- reason codes `policy.explicit_deny` and `policy.uncovered`, and `Principal` kind `trigger` requiring a `sponsor` (Q57). The reason `code` is an open string pattern;
- no merge Capability and the `scm.pr.create` default (Q58) are defaults in configuration, not contract shapes. The delivery-loop policy has no merge switch.

These shapes are decided and have fixtures (an Approval and its decision, a replacement after a changed digest, a Trigger with and without a sponsor, explicit-deny and uncovered decisions, `needs_grant` rejected as a Policy decision). The complete Platform API and Runtime enforcement paths remain to be implemented and validated.

### Platform/Runtime trust and Execution Dispatch envelopes (ADR-0091/0092/0093/0095)

The initial control-plane schemas are canonical JSON Schema 2020-12 contracts:

- `PlatformSignature` and `PlatformSigningKey` define detached JCS/Ed25519 signature metadata and public-key shape.
- `PlatformTrustKeySet` defines the versioned public signing-key set.
- `RuntimeTrustProjection` is a signed complete snapshot containing the Runtime registration, per-Host trust records, key identities, Project restrictions, trust-stream watermark and revocation tombstones.
- `RuntimeTrustChange` is a signed, ordered, idempotent replacement-record update. `RuntimeTrustRecord`, `HostTrustRecord`, `MachineKeyIdentity` and `TrustRevocation` define the scoped identity and revocation payloads. `MachineKeyIdentity` carries the Ed25519 algorithm, raw 32-byte public key (canonical unpadded base64url) and SHA-256 fingerprint; consumers must strictly decode/re-encode the key, verify it is exactly 32 bytes and verify that the fingerprint matches those bytes. Valid trust fixtures use matching public-key/fingerprint pairs; schema fixtures test shape, while cryptographic binding remains a semantic consumer check. The fixture public keys are public RFC 8032 test vectors whose corresponding private keys are publicly known; they are test-only and must never be used as deployment credentials.
- `AuthorizationContext` defines a short-lived, audience-bound scope with Capabilities, resources, Grant/Approval references and revocation epoch.
- `RevocationEvent` defines monotonic Platform revocation facts, including unconsumed Execution Dispatch and Artifact Read Grant revocation.
- `ProjectRevisionProvenance` preserves committed-Git versus dirty-worktree provenance.
- `WorkflowSnapshot` carries an active, immutable Workflow definition and source provenance.
- `ExecutionConfigurationSnapshot` binds effective configuration values, provenance, locked-key origin, secret references, Project, optional Work/Workflow identity and Authorization Context.
- `ExecutionInputSnapshot` carries either prompt content or an exact Artifact version/digest for direct single-Step execution.
- `ArtifactReadGrant` is a separate Platform-signed, Runtime-audience-bound grant for one immutable Artifact version.
- `ExecutionDispatch` is one Platform-signed authorization with mutually exclusive Workflow or single-Step plan variants and an optional Work association.
- `ExecutionResultReport` separates report-stream `sourceStreamId/sourceSequence` from each nested Event's per-Execution `executionSequence`; Platform Project cursors remain a third, independent ordering domain. Evidence preserves `executionSequence` as its public `seq` without renumbering.

The associated fixtures use synthetic key/signature bytes and validate shape only. JSON Schema cannot verify cryptographic signatures, audience binding, time ordering or revocation freshness; Runtime conformance must perform those checks. No trust-key endpoint, machine-identity enrollment challenge/proof envelopes, revocation transport, Artifact transfer transport, Runtime verifier or dispatch-consumption implementation is implemented by these schema additions. The proposed machine-identity proof purposes are `runtime_enrollment`, `host_enrollment`, `runtime_platform_session` and `host_runtime_session`; their wire schemas remain follow-up work. Schema shape does not prove signature verification, audience equality, contiguous sequence application, freshness or fail-closed behavior.

### Implementation readiness boundary

Passing `make contracts-test`, `make contracts-proto` and `make contracts-ts` proves schema/fixture/tooling consistency only; it does not prove that Platform or Runtime implements the authority and failure semantics. Use the Cross-Product Contract Boundary Catalog and Contract Design as the canonical inventory for deferred families; do not add a parallel schema without reconciling the existing family. The catalog also records the Platform/Runtime Delivery Loop ownership and Policy-bound restart-recovery semantics; its reconciliation section distinguishes resolved drift from open contract work. These contracts govern the Amaru ecosystem boundaries in ADR-0077; they do not merge Amaru Light's separate product charter or architecture into this scope.

Before enabling each corresponding cross-product integration, close or explicitly defer the relevant architecture gates Q72–Q82 and add semantic conformance tests for:
- machine-identity enrollment/session proof, purpose separation, key binding, rotation, revocation and trust freshness;
- mutual peer authentication and exact Runtime audience binding for Platform↔Runtime and Runtime↔Host transports;
- Platform Runtime-audience selection before signing (static Organization/Project placement proposed under ADR-0101, Q77) and signed Execution Dispatch one-time consumption;
- Worker v2 Assignment semantic binding: authenticated Host identity must equal the Assignment audience; repeated Assignment/Project/Dispatch/Execution/Step/attempt/Lease/fencing/Capability fields and snapshot digests must agree; Authorization expiry must not exceed Lease expiry; Project restrictions and attenuated Capability/resource scope must be enforced; new dispatches must not downgrade to v1;
- report-stream ordering/replay separately from per-Execution Event sequence, with per-Execution gap isolation proposed under ADR-0100 (Q75);
- Runtime outbox, Platform receipt idempotency, Project cursor assignment and source-to-public Event projection;
- scoped Artifact transfer and durable capture acknowledgement;
- immutable Platform-captured Evidence snapshots, field-level redaction, completeness and retry/attempt selection; Evidence reads must not query live Runtime state (Q73);
- per-`logic`-plugin-instance identity (distinct from the per-Organization plugin-host process and Runtime/Execution Host keys; proposed ADR-0103), desired-state activation, key lifecycle/revocation, bounded host-function calls and Project Event subscription/replay;
- Delivery Loop WorkPackage opt-in (the current WorkPackage/UpdateWorkPackage contracts still lack this field/write path), command/ack/report idempotency and governance-ledger projection, with Runtime recovery counters and effective attempt/restart ceilings bound to an auditable Platform Policy revision rather than hard-coded schema limits;
- separately authorized Governance Audit reads, retention and integrity, with an audit cursor independent from Project and Runtime source ordering;
- immutable UI plugin activation and Experience-mediated, component-scoped Platform API authority across Web/Desktop (Q82).

Engine-specific workflows additionally require Q70 to be closed or explicitly deferred; code-only workflows must pin Git source revisions and declared immutable inputs without assuming authored-asset ownership.

A passing JSON Schema validator cannot establish cryptographic validity, cross-envelope identity equality, contiguous source history, revocation freshness, transaction atomicity or correct redaction. These remain consumer-level acceptance criteria.

## Not in this package yet

| Item | Where |
|---|---|
| Replay of *released* fixtures against the current schema (the additive-only check) | The first contracts release; until then the corpus describes the draft |
| Consumer behavior with unknown fields, unknown enum values and unknown Worker `oneof` bodies | SDK (WP-M2-02), Platform (M3); a schema validator cannot show it |
| Generated TypeScript SDK | WP-M2-02 ([#10](https://github.com/rluders/amaru/issues/10)) |
| The guard wired to a complete composed Platform router | WP-M2-03 ([#11](https://github.com/rluders/amaru/issues/11)), M3; a complete public API is not yet composed |

| Plugin manifest schema | M6 |
| Identity endpoints and Platform signing-key/trust distribution endpoints | M7 and ADR-0092/0095 security implementation; the logical trust and revocation schemas now exist |
| Routes for Grants, Policy evaluation, usage roll-ups, Skills, templates, hooks, intake | later features; shapes for Grant, Policy and usage exist, routes do not |
| Receiver behavior for unknown Worker `oneof` bodies across minor versions; `bytes` vs `Struct` for `inputs_json` | open points of [WORKER_PROTOCOL §8](https://github.com/amaru-oss/amaru-docs/blob/main/04%20Contracts/WORKER_PROTOCOL.md#8-open-points-for-the-runtimehost-contract-reconciliation) |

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

One corpus, two consumers: `fixtures_test.go` (Go) and `test/fixtures.test.ts` (TypeScript) read the same `fixtures/manifest.json`. Layout: `fixtures/<group>/v1/<Type>/<name>.json`, `group` being `api`, `control`, `events`, `provider-protocol` or `worker`. Each manifest entry:

| Field | Meaning |
|---|---|
| `file` | Path under `fixtures/`. The manifest and the directory must list the same files; a file missing from either fails. |
| `schema` | File under `schemas/` (for example `Approval.json`, `events/Event.json`), or `proto:amaru.worker.v1.Envelope` / `proto:amaru.worker.v2.Envelope` for Worker fixtures. |
| `kind` / `expect` | `valid` and `forward-compat` expect `valid`; `invalid` expects `invalid`; `malformed` (not one JSON document: truncated, trailing comma, empty, two documents) expects both parsers to refuse it. |
| `error` | Required for `invalid`: the stable error id `keyword@/instance/path`. Both validators must report it. Composition failures (`allOf`, `if`/`then`, `not`, `oneOf`, `anyOf`) normalize to `condition`; Worker fixtures use `decode@/`. |
| `note` | Required for `forward-compat`; used where the reason is a decision (ADR-0033, ADR-0044, ADR-0048). |
| `source` | For imported fixtures, the prototype path (see [PROVENANCE](PROVENANCE.md)). |

Counts at this commit: 464 fixtures (209 valid, 248 invalid, 1 forward-compat, 6 malformed). The corpus covers API v1, Events v1, Provider protocol v1, Worker protocols v1/v2 and Control-plane trust/authorization, Approval and Runtime handoff envelopes. The control-plane fixtures cover PlatformSignature, PlatformSigningKey, PlatformTrustKeySet, RuntimeTrustProjection, RuntimeTrustChange, RuntimeTrustRecord, HostTrustRecord, MachineKeyIdentity, TrustRevocation, AuthorizationContext, RevocationEvent, ProjectRevisionProvenance, SecretReference, ExecutionConfigValue, WorkflowSnapshot, ExecutionInputSnapshot, ExecutionConfigurationSnapshot, ArtifactReadGrant, ExecutionDispatch, ExecutionResultReport, PlatformIngestionReceipt and ArtifactUploadGrant, ApprovalRequest and ApprovalDecisionReference. Signature/key values in signed-envelope fixtures are synthetic shape examples only; JSON Schema does not perform cryptographic verification, audience/expiry checks, cross-envelope digest binding, dispatch/report replay, Artifact transfer or revocation processing.

Checks beyond validation: every area in the list in `TestEveryAreaIsCovered` has at least one valid and one invalid fixture; no file name differs only by case (the corpus must check out on macOS and Windows); a scan rejects secret-like values (private keys, common token prefixes, `password`/`token` assignments) and the prototype names.

`make contracts-ts` runs both suites with `CONTRACTS_OUTCOMES_OUT`, each writing one `fixture<TAB>outcome` line per fixture, and fails on any difference: the parity check. It was shown to catch a broken fixture (changing a valid Approval's `state` to an invalid value fails both suites).

What the corpus does not show: cryptographic signature verification, trust bootstrap/key rotation, revocation freshness or authorization enforcement (these require security conformance tests beyond JSON Schema); the unknown-field behavior of Worker receivers (open point of [WORKER_PROTOCOL §8](https://github.com/amaru-oss/amaru-docs/blob/main/04%20Contracts/WORKER_PROTOCOL.md#8-open-points-for-the-runtimehost-contract-reconciliation), so no fixture settles it); that a Platform produces these payloads; and `format` assertions beyond `date-time` (the only format the schemas use). Ajv runs with strict mode on except `strictRequired` and `strictTypes`, which reject the `if`/`then` and `unevaluatedProperties` idioms used here (valid Draft 2020-12). Worker v1 and v2 fixtures are checked against descriptors built by `buf build` from the current sources, not the baseline image; v2 Assignment fixtures also enforce required scope/authorization field presence.

Rules for changes: a fixture file is not edited to make it pass; fix the schema or delete the fixture with a reason in the PR. A new field adds a fixture. Fixtures contain placeholder values only.

## Generated files

None. Everything here is hand-maintained; `baseline/worker-v1.binpb` is a release artifact built by the command above, not hand-edited.

Execution submission, Workflow runs, cancellation and Approval decisions require `idempotencyKey` in their v1 bodies under [ADR-0058](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/0058-command-idempotency-conflicts-and-retention.md). Matching retries return original outcomes; changed request identity conflicts, with no automatic key expiry in M3. A new cancellation of a terminal Execution conflicts. These are contract requirements; serving HTTP handlers remain unimplemented. See [normalization and implementation boundaries](https://github.com/amaru-oss/amaru-docs/blob/main/08%20Engineering/amaru/command-idempotency.md).

## Compact authentication contract

[ADR-0061](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/0061-local-browser-authentication-wire-contract.md) adds launch-code issuance, unversioned launch exchange, session metadata and logout. `LaunchCode` and `BrowserSession` have shared positive/negative fixtures validated by both languages; their public all-zero test vector is never a real credential. The fixture secret scanner exempts only that exact CSRF vector in the BrowserSession directory and still scans all other values/fields. Routeguard honors path/operation server overrides and compares the adapter's actual ServeMux registration list with the auth contract subset. Product-route completeness remains #18's composition gate. Browser mutations require cookie, allowed Origin and X-Amaru-CSRF; native bearer transport sends no Cookie/Origin. Query tokens are rejected by the auth adapter.
