---
title: Ecosystem event integration is broker-neutral and backed by durable producer state
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders
---

# 0106. Ecosystem event integration is broker-neutral and backed by durable producer state

## Context

The ecosystem requires asynchronous integration across independently owned Platform, Runtime, Brain and Host components. Event-driven communication matters for operational facts, governance projections, result handoff, audit-related integration and future cross-product workflows.

ADR-0016 selects NATS JetStream as Platform message-bus infrastructure. ADR-0088 narrows its role: Platform may use NATS for Platform-owned internal messaging and client Event fan-out, while Runtime owns Host delivery and operational execution. Runtime must not inherit a dependency on Platform NATS.

ADR-0079 requires Runtime to persist result/outbox state before delivery, and Platform to ingest idempotently and issue durable receipts. These semantics must hold whether products are co-located or independently deployed.

## Decision

Event contracts and delivery semantics are defined independently of the broker or transport used to deliver them. A broker is a delivery mechanism, not the source of truth for product state or event meaning.

### Event contract requirements

Each integration event family defines, as applicable:
- stable event type and schema version;
- event ID, producer identity and product ownership;
- Organization/resource scope and data classification;
- aggregate/resource key and partitioning scope;
- occurrence time and producer sequence where ordering is required;
- correlation, causation and idempotency identifiers;
- payload schema and redaction rules;
- delivery, acknowledgement, retry and replay semantics;
- retention, expiry and unknown-version handling.

Domain events, operational facts and public integration events must be distinguished. A product may map internal events into an explicitly allowlisted public event contract; it must not publish internal database records or raw operational telemetry by default.

### Durability and delivery

- A producer durably records an integration event/outbox entry in the same transaction as the authoritative state change that requires the event.
- Consumers are idempotent and persist deduplication/receipt state with consumer-side effects.
- Delivery is at-least-once unless a specific contract proves otherwise. Exactly-once side effects come from transactional state and idempotency, not broker configuration.
- Ordering guarantees are scoped and explicit (for example, per Execution or aggregate); global ordering is not assumed.
- Retry, backoff, replay, poison-message/dead-letter handling, retention and gap recovery are specified per event family.
- Events do not replace command/response APIs where synchronous authorization or a definitive result is required.

### Broker and deployment boundaries

- Platform may continue using NATS JetStream for Platform-owned internal messaging under ADR-0016/0088. This does not automatically make NATS the Platform↔Runtime transport.
- Runtime must start, execute and operate standalone without an externally installed RabbitMQ, NATS or other broker.
- Runtime may use in-process dispatch, a durable local outbox, SQLite/PostgreSQL-backed persistence or a configured transport adapter to satisfy its event contracts.
- Cross-product integration may use NATS, HTTP/webhooks, WebSocket streams or another transport selected for the boundary's requirements: topology, authentication, backpressure, replay, payload size, operations and failure isolation.
- Co-located products may use a local adapter; independent deployments may use a broker or network transport. Both preserve the same event semantics.
- No product reads or writes another product's private database as an integration shortcut.

## Consequences

- Event integration remains first-class without forcing a broker into every Runtime installation.
- Broker changes do not alter event identity, payload semantics, idempotency or ordering contracts.
- Durable cross-product flows require outbox/inbox, replay and conformance tests.
- NATS remains a Platform infrastructure decision, not a universal Runtime dependency.
- Contracts maintains language-neutral event schemas and fixtures consumable by Rust and TypeScript.

## Alternatives considered

- **Require NATS or RabbitMQ in every Runtime deployment:** rejected; it breaks standalone independence.
- **Use only synchronous HTTP between all products:** rejected; it is insufficient for durable facts, replay and decoupled projections.
- **Treat broker acknowledgement as exactly-once business processing:** rejected; consumer effects and deduplication still require transactional state.
- **Share a database/event table across products:** rejected; it violates private persistence and authority boundaries.

## Approval

Accepted by: Ricardo Lüders on 2026-12-20 under the product owner's explicit delegation recorded in ADR-0095. Acceptance establishes the product boundary and security/contract invariants described above; exact schemas, implementation details and conformance evidence remain follow-up work where identified in OPEN_QUESTIONS.
