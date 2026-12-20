---
title: NATS remains Platform infrastructure; Runtime owns Host delivery
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0088. NATS remains Platform infrastructure; Runtime owns Host delivery

## Context

[ADR-0016](0016-nats-jetstream-message-bus-embedded-in-compact-installs.md) selected NATS JetStream as the Platform message bus, embedded in compact installs, with outbox publication and PostgreSQL as source of truth. Its original responsibilities included Worker Assignment queues, a Worker gateway and fan-out of Execution Events to Worker gateways.

The accepted ecosystem architecture now assigns Host sessions, Assignments, Leases, Execution state and operational event facts to Runtime ([ADR-0077](0077-multi-product-ecosystem-and-authority-boundaries.md), [ADR-0082](0082-runtime-owns-execution-host-assignment-and-lease.md), [ADR-0086](0086-platform-governs-audit-runtime-owns-operational-events.md), [ADR-0087](0087-runtime-owns-durable-execution-and-restart-recovery.md)). Platform still owns the Project journal and its public client stream. The old Worker queue/gateway placement in ADR-0016 therefore no longer matches product ownership.

## Decision

NATS JetStream remains Platform-owned internal messaging infrastructure. Runtime owns Host connectivity and operational Assignment delivery; Runtime does not depend on the Platform NATS server for its authoritative Execution state, Host sessions, Assignment/Lease lifecycle or result acceptance.

### 1. Platform NATS responsibilities

Preserve ADR-0016's NATS decision and its Platform scope:

- NATS JetStream remains the Platform message bus in every deployment model. Compact installs may embed it in the Platform process; self-hosted multi-instance and Cloud deployments may use an external NATS cluster.
- Platform uses NATS for internal modular-monolith notifications, Platform outbox publication, and fan-out of authorized Project journal Events to Experience/client consumers.
- Platform-owned events are published from the Platform transactional outbox. Platform consumers deduplicate using Platform-owned durable identities; NATS acknowledgement is not a substitute for Platform transaction durability.
- Platform NATS is not the source of truth for Work, Policy, Approval, Project journal, Evidence or Usage. PostgreSQL remains authoritative for Platform-owned records.
- Platform NATS does not host Runtime Execution state, Runtime timers, Host sessions, Assignment queues, Lease state or accepted Host result disposition.

### 2. Runtime owns Host delivery and operational messaging

- Runtime is the WebSocket/Protobuf protocol peer for remote Execution Hosts and the in-process protocol peer for the embedded Host under ADR-0082.
- Runtime owns Host sessions, pull/offer handling, Assignment delivery, Lease renewal/revocation, fencing, cancellation, StepEvents and result acknowledgements.
- Runtime may use its own internal transport implementation, but the accepted architecture does not require Platform NATS for Host delivery. Runtime's PostgreSQL state and transactional outbox remain authoritative under ADR-0087/0079.
- Runtime-to-Platform reports cross the authenticated, versioned ingestion boundary and durable receipt protocol under ADR-0079. The transport binding is not selected by this ADR; Platform NATS is not implicitly that transport.
- Runtime operational events are source facts. Platform ingests selected facts, allocates Project journal cursors and publishes authorized Project Events to clients. Runtime does not publish directly to the Platform client stream or write Platform NATS subjects as a shortcut.
- Runtime remains operationally recoverable while Platform NATS is unavailable, provided its own persistence and bounded authorization context remain valid. Platform ingestion can lag; Runtime retains reports in its outbox until a durable Platform receipt.

### 3. Compact and managed deployment behavior

- The Platform NATS server may restart with the Platform application in compact installs. That restart must not reset Runtime Execution state, Host Lease state or Runtime outbox; those remain in Runtime's separate PostgreSQL database under ADR-0087.
- Runtime may be co-located with Platform under a compact supervisor, but it remains a separate logical product and must not acquire Platform's NATS subjects as its state store.
- An external NATS cluster used by Platform may be shared as infrastructure only if a future decision defines explicit Runtime service identity, subject namespace, ACLs, retention, consumer ownership, replay and failure semantics. Such sharing is not required or implied here.
- If a future implementation selects NATS as the transport for Runtime-to-Platform reports, it must preserve ADR-0079's authenticated source identity, idempotency, ordering, durable Platform receipt and retry semantics. JetStream deduplication alone is insufficient.

### 4. Partial amendment to ADR-0016

The following ADR-0016 responsibilities are partially amended:

- Remove the Platform-owned Worker gateway and per-Worker-pool Assignment work-queue subjects. Runtime owns the Host gateway and Assignment/Lease delivery.
- Remove fan-out of live Runtime Execution Events from Platform NATS to Worker gateways. Runtime owns operational event delivery to Hosts; Platform only fans out authorized Project journal Events to Experience/client consumers after ingestion.
- Preserve NATS JetStream, compact embedding, external cluster support, Platform outbox relay, Platform internal notifications, Platform client-event fan-out and PostgreSQL as the source of truth.
- Preserve the rule that bus loss cannot lose authoritative state. Runtime reconciliation and outbox publication are owned by Runtime; Platform outbox reconciliation is owned by Platform.

No prior ADR is wholly superseded. This decision changes only the product placement of Worker/Host delivery and the Runtime operational event path.

## Consequences

- Platform's NATS topology no longer contains Worker-pool Assignment queues or a Worker gateway consumer.
- Runtime must implement Host protocol delivery and durable recovery without depending on Platform NATS availability.
- Platform NATS remains useful for Platform modules and client Project event fan-out; it does not become a cross-product shared database or authority.
- Runtime-to-Platform transport remains an explicit contract/implementation decision. Regardless of transport, ADR-0079's outbox, idempotency, receipt and ordering semantics are mandatory.
- No implementation code, NATS subject configuration, deployment manifests, protocol fields or CI workflows are changed by this ADR.

## Alternatives considered

- **Keep Worker Assignment queues in Platform NATS and let Runtime consume them.** Rejected because it leaves Platform as the operational Host gateway and couples Runtime scheduling to Platform infrastructure.
- **Move all NATS ownership to Runtime.** Rejected because Platform still needs its own internal messaging and Project event fan-out; this would unnecessarily couple Platform modules to Runtime.
- **Require a shared NATS cluster for Platform and Runtime immediately.** Rejected because the cross-product transport is not yet selected and sharing requires explicit identities, ACLs, retention and failure semantics.
- **Use NATS as the authoritative execution or event store.** Rejected because PostgreSQL state/outbox and Platform durable capture remain the source of truth.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19 under the explicit instruction to continue reviewing, accepting or amending architecture decisions. Acceptance covers Platform-only NATS scope, Runtime Host delivery ownership and the partial amendment to ADR-0016. Exact Runtime-to-Platform transport remains deferred.
