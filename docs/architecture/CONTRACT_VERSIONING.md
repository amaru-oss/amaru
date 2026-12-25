# Contract versioning rules

**Status: Maintained implementation guide.** Normative compatibility policy is accepted in [ADR-0025](adr/0025-api-and-protocol-versioning-policy.md) and [ADR-0083](adr/0083-contracts-owns-cross-product-schemas-and-governance.md). The `packages/contracts` package, `buf.yaml`, Worker Protobuf source, committed Buf baseline and shared Go/TypeScript fixture corpus exist. Still not implemented or not yet released: replay of released fixtures, a stable contract release, deprecation headers, generated TypeScript SDK and complete composed Platform/Runtime conformance. This guide records the current state and the remaining release work; it does not change the accepted ADRs.

## Scope
In: how accepted ADR-0025/0083 rules are checked through shared fixtures, `buf breaking`, deprecation headers, package/wire versions and generated consumers. Out: changing the accepted versioning policy, selecting a release automation system or claiming a release that has not occurred.

## Rule recap (from ADR-0025)
- Within a major, changes are additive only; a breaking change creates a new major. Public HTTP uses path `/v1`; other contracts use `amaru.<kind>/v<major>`; Protobuf packages use `amaru.<kind>.v<major>`.
- The previous major stays supported at least 12 months after the next ships.
- Deprecations use `Deprecation` and `Sunset` headers plus the changelog.

## Worker v1/v2 migration

ADR-0094 introduces `amaru.worker.v2` because v1 Assignment lacks canonical Project scope and attenuated authority. v1 remains unchanged. v2 has its own Envelope/Assignment and reuses unchanged v1 handshake, Lease, event, result and control message types.

- Runtime negotiates the highest common major from `Hello.protocol_versions`.
- Runtime must not downgrade a new Platform-dispatched Assignment to v1. If the Host lacks v2, Runtime selects another eligible v2 Host or fails closed.
- v1 remains a legacy compatibility path subject to ADR-0025's previous-major support window.
- Proto3 cannot mark scalar Assignment fields required. The shared Go fixture harness validates semantic presence of the v2 Project, Dispatch, snapshot digests and AssignmentAuthorization fields in addition to Protobuf parsing.
- Unknown-field/unknown-oneof receiver behavior remains a separate compatibility decision; a major bump does not silently settle it.

## 1. Fixture conventions for additive changes
Fixtures are shared by all consumers (Go and TypeScript) ([ADR-0004](adr/0004-shared-versioned-contracts.md)). Rules (as built by API-002, with the layout differences listed under the table):

| Rule | Why |
|---|---|
| One fixture directory per contract major: `fixtures/<kind>/v<major>/`. | A major is a compatibility line. |
| A fixture is never edited once released, except to fix a documented error. A new field adds a new fixture file; old files stay. | Old fixtures prove old payloads still parse. |
| `valid/` fixtures must parse in every consumer. `invalid/` fixtures must be rejected, each with the expected error code. | One corpus, same verdict everywhere. |
| Every released fixture is replayed against the current schema of the same major. | This is the additive-only check. |
| `forward/` fixtures carry unknown optional fields and unknown enum values; consumers must accept them. | ADR-0025 requires clients to tolerate new enum values and optional fields. |
| Removing or renaming a field, tightening a type, making an optional field required or removing an enum value fails the replay. It requires a new major and a new fixture directory. | Breaking changes are visible in review. |
| Fixtures contain no secrets or real tokens. | AGENTS rule 7. |

Additive change checklist for a PR: new fixture added; old fixtures untouched; replay passes in Go and TypeScript; changelog entry written.

**As built ([`packages/contracts/fixtures`](../../packages/contracts/README.md#fixtures)).** Directories are `fixtures/<group>/v1/<Type>/<name>.json` with `group` one of `api`, `events`, `provider-protocol`, `worker`, plus `fixtures/worker/v2/` for the new Worker major and `fixtures/manifest.json`. Differences from the proposal above, and why:
- `valid/`, `invalid/` and `forward/` are not directories. Each manifest entry has a `kind` (`valid`, `invalid`, `forward-compat`, `malformed`) and an `expect`; one directory per type keeps a type's valid and invalid cases together, and the manifest can carry what a directory cannot (the schema to validate against, the stable error id, a note).
- The "expected error code" is a stable error id `keyword@/instance/path`; composition failures (`allOf`, `if`/`then`, `not`, `oneOf`, `anyOf`) normalize to the keyword `condition`. Both validators must report the declared id. Worker (Protobuf JSON) fixtures use `decode@/`.
- Nothing is released yet, so "never edited once released" and "every released fixture is replayed against the current schema" have nothing to act on. They start applying at the first contracts release, when the corpus is frozen as the baseline; until then the corpus describes the current draft of `v1`.
- Forward-compat is covered only where the schema is open (the event envelope). Consumers ignoring unknown enum values and fields in closed objects, and Worker receivers ignoring unknown `oneof` bodies ([WORKER_PROTOCOL §8](WORKER_PROTOCOL.md#8-open-points-for-the-runtimehost-contract-reconciliation)), are runtime behaviors that a schema validator cannot show; they need consumer tests (SDK, Platform) and are not claimed.

## 2. `buf breaking` for Protobuf packages
Applies only to contracts that are Protobuf ([ADR-0025](adr/0025-api-and-protocol-versioning-policy.md): packages `amaru.<kind>.v<major>`). Per the buf documentation, `buf breaking` compares the current schema with a past version and reports breaking changes; its rule categories, strictest to most lenient, are `FILE`, `PACKAGE`, `WIRE_JSON` and `WIRE`, with `FILE` the default ([buf docs](https://buf.build/docs/breaking/), [rules](https://buf.build/docs/breaking/rules/), read 2026-10-26).

Applied: `packages/contracts/buf.yaml` uses `STANDARD` lint and `FILE` breaking rules. The canonical Worker sources are under `packages/contracts/proto/`; `worker/v1/worker.proto` and `worker/v2/worker.proto` are separate negotiated majors. `packages/contracts/baseline/worker-v1.binpb` is committed. The baseline is a draft snapshot until the first stable release; the package README documents how it is frozen at release. Any baseline replacement must be reviewed with the contract change and must not be used to hide a breaking change within the same wire major.

The repository configuration is the source of truth: `packages/contracts/buf.yaml` selects Buf v2, STANDARD lint and FILE breaking checks; `make contracts-proto` runs the configured checks. The committed `baseline/worker-v1.binpb` is the current draft v1 compatibility snapshot because no stable contract release has occurred. Worker v2 is a new major and must receive its own generated/frozen baseline before its first stable release; never replace the v1 baseline with a v2 descriptor set. At first stable release each major's baseline becomes its frozen release baseline. Any later baseline change must be tied to a reviewed contract-major release; it cannot be updated simply to make a breaking edit pass.

## 3. Deprecation headers
Proposal, aligned with ADR-0025:
- A deprecated endpoint or field keeps working within its major. Responses from a deprecated endpoint carry `Deprecation` and, once a removal date is set, `Sunset`, and the changelog and OpenAPI description name the replacement.
- The `Sunset` date is at least 12 months after the next major ships.
- Header value formats (RFC 9745 for `Deprecation`, RFC 8594 for `Sunset`) are cited from memory and are **unverified**; confirm against the RFCs when WP-M2-01 specifies the exact values.
- SDKs announce deprecations one minor ahead (ADR-0025).
- A fixture for a deprecated response must include the headers.

## 4. Version numbers
| Item | Rule | When |
|---|---|---|
| Contract package | Version `0.x` while the package is pre-release; move to `1.0.0` at the first stable Contracts release when its release gates pass. Package semver is a maturity signal, not a wire version. Even while the package is `0.x`, wire contracts under `/v1` and `amaru.*.v1` follow ADR-0025: additive-only within the major. A breaking wire change requires a new major; `0.x` is not an exception. | Package created at M2 ([ROADMAP](ROADMAP.md)); package currently exists. |
| URL major | `/v1` from M2. | M2 |
| SDK | semver; one SDK major targets one API major (ADR-0025). | M2 |

Decision: the pre-release `0.x` package version does not weaken the accepted wire compatibility rule. The `/v1` and `amaru.*.v1` contract families remain additive-only under ADR-0025. If a breaking change is required, introduce a new wire major and document the migration even before the package reaches `1.0.0`.

## 5. TypeScript generation
Proposed toolchain, pinned at M2 (WP-M2-02): `openapi-typescript` generates types from the OpenAPI schema and `openapi-fetch` is the typed client.

Verified from the official docs (read 2026-10-26, [openapi-typescript](https://openapi-ts.dev/introduction), [openapi-fetch](https://openapi-ts.dev/openapi-fetch/)):
- Package names are `openapi-typescript` (dev dependency, run with `npx openapi-typescript <schema>`) and `openapi-fetch` (runtime, uses `createClient`).
- The documented install is `npm i openapi-fetch` and `npm i -D openapi-typescript typescript`.
- npm registry latest versions on 2026-10-26: `openapi-typescript` 7.13.0, `openapi-fetch` 0.17.0. Both are pre-1.0 for `openapi-fetch`, so pin exact versions.

Unverified: CLI flags needed for reproducible output, compatibility between the two packages' versions, and OpenAPI 3.1 feature coverage for Amaru's schemas. WP-M2-02 verifies these and records the pinned versions and the staleness check ([WP-M2-02](WORK_PACKAGES.md#wp-m2-02-generated-typescript-sdk)).

## 6. Current ownership and release boundaries
`packages/contracts` already exists and remains the canonical source in the Amaru monorepo under ADR-0083. The package README documents its layout, fixtures, tests and dependencies. Platform owns the semantics of Platform API/Project events/Work/Approval/Evidence; Runtime owns Worker/Provider/Execution/Assignment/Lease semantics; Contracts owns schema shape and compatibility. The route guard checks Platform HTTP route drift, while Worker/Provider conformance requires Runtime producer/consumer tests. Independent repository extraction and independent release automation remain deferred.

## Evidence per acceptance criterion
Evidence levels per [validation](../engineering/validation.md#evidence-levels).

| Acceptance criterion (#4) | Level | Evidence |
|---|---|---|
| Canonical package and fixtures exist | **Present** | `packages/contracts/README.md`, `schemas/`, `openapi/`, `proto/`, `fixtures/`, Go and TypeScript fixture consumers. |
| Protobuf lint/breaking configuration exists | **Present** | `packages/contracts/buf.yaml` and `baseline/worker-v1.binpb`; `make contracts-proto` is documented. Execution was not repeated in this architecture review. |
| Generated TypeScript SDK pipeline | **Not complete** | Contract package fixture validation exists; generated SDK and staleness gate remain tracked separately. |
| Stable release and released-fixture replay | **Not complete** | Package remains `0.x`; no stable Contracts release is claimed. |
| Docs build and links | **Not run in this review** | `make docs-check` and `make check` were not executed for this documentation change. |

## Open decisions
- Exact deprecation/Sunset header values and the changelog/release automation.
- When the first stable Contracts release is ready and how released fixture replay is enforced.
- Independent package/repository release only when consumer and operational needs justify it.
