# Changelog of the contracts

The version at the top is the one that the next tag `contracts-v<version>` releases. What a version promises is in the [README](README.md#releases).

## 1.0.0-rc.7

- The Runtime operator API has an Execution of its own, `runtime/Execution.json`: with the ticket, the workflow version, the digests of what it started with, and every kind of Step that a graph can have. **Breaking:** it was the Execution of the Platform, which could not name a workflow of Runtime. Nothing served it yet, and the Platform's does not change.
- **Breaking:** `listExecutions` answers `runtime/ExecutionList.json`, with `items` and `nextCursor` as every other list. It took a `cursor` but never gave one.

## 1.0.0-rc.6

- A Role of the Runtime operator API has a place for every field of Amaru Light: `guidelines`, `principles`, and `abilities`, which is text for the prompt and not a `capabilities` grant. **Breaking:** `evaluation` is an object with `quality`, `deliverables`, `review` and `success`, no longer one list. Nothing served it yet.
- `UpdateResource.json` and `ResourceVersion.json` have a `source`.
- The long texts of a Role and the content of a Resource can have 262144 characters, as in Amaru Light.

## 1.0.0-rc.5

- `WorkflowGraph.json` takes every workflow of Amaru Light: the actions `review`, `post_review`, `cherry_pick`, `retry_build` and `report_build`, a `profileId` for `review` and `labels` for `report_build`. Ids and output names can have capitals and start with a digit, texts can have 65536 characters, and a step 1000 visits.
- `runtime/WorkflowMappings.json` and `SetWorkflowMappings.json` have an `item`: what comes in. Without one it is an issue, as before. The rows are tried in their order.
- A document that was valid still is.

## 1.0.0-rc.4

- Runtime operator API: only a browser session can call `createOperatorToken`. A token gets `forbidden`, so that a leaked one cannot make another that outlives it.
- `runtime/ProjectSettings.json` has a place for what Amaru Light can set and this could not: `pullRequestReview`, `attribution`, `backport`, `intake.brokenBuilds`, `effort.escalate`, the self review `on`, and `forever` for `keepBlockedWorkspace`.
- The settings of a Project and the policy of a Runtime have a `default` for each field that has one. In Rust, `Schemas::complete` fills them in. A document that was valid still is.

## 1.0.0-rc.3

- The Runtime operator API can sign in: `signIn`, `getSession` and `signOut` for a browser, and `listOperatorTokens`, `createOperatorToken` and `revokeOperatorToken` for scripts ([ADR-0138](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/0138-runtime-signs-in-one-local-operator-with-a-one-time-code.md)). Nothing that was there changes.

## 1.0.0-rc.2

No schema, protocol or API changes. This version is the first whose tag has the crate `amaru-contracts` for services in Rust: the checks, the signatures, a type for each schema and message, and the texts of the HTTP APIs. A service names the tag as its Git dependency. The archive has no code, as before.

## 1.0.0-rc.1

The first tagged version, so that Runtime can pin a digest instead of a branch.

**Has**

- The Platform HTTP API with its Project events (`openapi/openapi.yaml`, `schemas/`, `schemas/events/`).
- The Runtime operator API (`openapi/runtime.yaml`, `schemas/runtime/`).
- The Brain advisory API (`openapi/brain.yaml`, `schemas/brain/`).
- The Worker protocols `amaru.worker.v1` and `amaru.worker.v2`, and Platform to Runtime, `amaru.control.v1` (`proto/`). `proto/required.json` names the fields that must be set.
- The Provider protocol (`schemas/provider/`), enrollment and identity (`schemas/identity/`), artifact transfer (`schemas/artifact/`) and Runtime's reports (`schemas/report/`, `event-projection.json`).
- The bytes that a signature covers (`vectors/`), the shared fixtures (`fixtures/`), and the behavior that a schema cannot prove (`conformance.json`).

**Does not have**

- Proof that a service implements any of it. Nothing serves the Runtime and Brain APIs or `amaru.control.v1` yet.
- Published packages of an SDK.
