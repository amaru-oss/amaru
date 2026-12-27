# Changelog of the contracts

The version at the top is the one that the next tag `contracts-v<version>` releases. What a version promises is in the [README](README.md#releases).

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
