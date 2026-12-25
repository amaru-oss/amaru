---
title: OpenAPI is the canonical contract for Amaru HTTP APIs
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders
---

# 0105. OpenAPI is the canonical contract for Amaru HTTP APIs

## Context

ADR-0004 and ADR-0025 require shared, versioned, machine-readable contracts and additive-only changes within a major version. ADR-0083 assigns canonical cross-product schema, compatibility, fixture and release governance to Contracts.

The repository already contains an OpenAPI 3.1 specification under `packages/contracts/openapi`, alongside JSON Schema and Protobuf definitions. Its current inventory is a starting point, not evidence that every Platform, Runtime, Brain or Host-facing HTTP API is covered.

The backend is moving to Rust while the web/client stack remains TypeScript. HTTP contracts must remain language-neutral and independently reviewable. OpenAPI does not replace Protobuf Worker messages, WebSocket event envelopes, JSON Schema event payloads or other non-HTTP protocol definitions.

## Decision

Every HTTP API exposed across a product, process, client or integration boundary must have a maintained, versioned OpenAPI specification owned through Contracts. The initial canonical format is OpenAPI 3.1, consistent with the existing corpus.

Coverage includes, as applicable:
- Platform governance and Project APIs;
- Runtime operational APIs used by Runtime Console, CLI or external operators;
- Brain APIs consumed by Platform, Runtime, Experience or other clients;
- Environment Host HTTP control/health APIs where HTTP is selected;
- webhooks and other externally consumed HTTP endpoints.

### Contract-first ownership

- The committed OpenAPI document is the normative HTTP wire contract, not an incidental build artifact generated only from implementation code.
- API design changes update the specification and examples before or together with handler changes.
- Rust handlers/adapters conform to the published specification.
- TypeScript clients and generated SDKs consume the same canonical specification; generated artifacts are reproducible and not independently edited.
- Product owners remain authoritative for endpoint semantics and authorization. Contracts governs schema shape, compatibility and release coordination.
- Implementation-only routes may be excluded only when they are not supported integration surfaces; exclusions must be explicit.

### Versioning and compatibility

- Preserve ADR-0025's major-versioned HTTP API and additive-only within-major policy.
- Breaking changes require a new major, migration/deprecation plan and explicit compatibility window.
- Every operation has a stable `operationId`, request/response/error shapes, authentication and authorization requirements, idempotency behavior where applicable, and examples.
- Security-sensitive behavior (audience, scope, expiry, revocation and redaction) is normative semantics, not merely generated types.
- CI validates syntax, references, examples, compatibility against the released baseline and generated TypeScript client types.
- Each product maintains a route-to-operation inventory so supported handlers cannot silently exist outside the specification.

### Non-HTTP contracts

Continue using appropriate canonical formats: JSON Schema for JSON payloads/events; Protobuf for Worker/Host binary messages and compatibility checks; explicit versioned envelopes for WebSocket and asynchronous events; and the relevant specification for stdio or other protocols. AsyncAPI may be evaluated if it materially improves event/API catalog interoperability, but is not a prerequisite.

## Migration

Inventory existing HTTP routes per product and map each to an OpenAPI operation. Extend the current corpus to cover missing Runtime, Brain and Host APIs. Do not infer that the existing Platform specification covers those products.

During the Rust rewrite, run contract conformance against Rust handlers and shared fixtures. Retain legacy Go checks temporarily only as migration evidence, not as the permanent API conformance implementation.

## Consequences

- OpenAPI becomes a required, reviewable artifact for every supported HTTP integration boundary.
- Rust implementations and TypeScript clients evolve independently against the same contract.
- Missing route coverage and breaking changes become CI-visible.
- Non-HTTP protocol definitions remain independently governed.

## Alternatives considered

- **Generate the only OpenAPI document from Rust code:** rejected as the sole source because it makes consumer-first contract review harder; annotations may still verify implementation conformance.
- **Maintain prose-only API documentation:** rejected because it cannot reliably gate compatibility or generate clients.
- **Use OpenAPI for WebSocket/Protobuf/event contracts:** rejected because it does not replace their native protocol schemas.

## Approval

Accepted by: Ricardo Lüders on 2026-12-20 under the product owner's explicit delegation recorded in ADR-0095. Acceptance establishes the product boundary and security/contract invariants described above; exact schemas, implementation details and conformance evidence remain follow-up work where identified in OPEN_QUESTIONS.
