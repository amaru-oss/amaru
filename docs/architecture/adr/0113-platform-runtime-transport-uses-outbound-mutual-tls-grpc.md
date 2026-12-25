---
title: Platform Runtime integration uses outbound mutual TLS gRPC
status: accepted
date: 2026-12-21
deciders: Ricardo Lüders
---

# 0113. Platform Runtime integration uses outbound mutual TLS gRPC

## Context

Platform and Runtime are independently deployable products with private persistence and distinct authority. Their integration carries trust projections, authorization context, dispatch, commands, durable result reports, ingestion receipts and scoped artifact references. ADR-0106 requires broker-neutral delivery and durable producer state; Runtime must remain independently operable without Platform or an external broker. ADR-0029 already selects WebSocket + Protobuf for Runtime-to-Host/Worker and is not reopened here.

The Platform-managed Runtime may be remote, behind NAT, or co-located. A Platform-initiated inbound connection to every Runtime would complicate firewalling and expose an unnecessary control surface. A broker dependency would contradict Runtime standalone operation.

## Decision

1. Use gRPC over HTTP/2 with Protobuf for the Platform↔Runtime managed integration boundary. The transport is an adapter; versioned envelope semantics, authority, idempotency, ordering and durability remain defined by Contracts and ADR-0106.
2. Runtime initiates and maintains the authenticated connection to Platform. Platform-to-Runtime commands are delivered over this Runtime-established bidirectional session. Runtime does not need a publicly reachable inbound control port for managed dispatch. Reconnect resumes from durable cursors and command identities; it never infers successful delivery from transport reconnection.
3. Use unary RPCs for bounded request/response operations and bidirectional streaming for command/report exchange where continuous delivery improves latency. Both use durable command IDs, report stream IDs, source sequences, acknowledgements and replay rules.
4. Authenticate both peers with mutual TLS. The client certificate identifies the Runtime installation; the server certificate is validated against configured Platform trust roots and the expected Platform service identity/audience. A valid certificate alone does not authorize a command. Signed, audience-bound, mode-specific envelopes remain mandatory under ADR-0092/0096.
5. Bootstrap credentials through the accepted mode-specific enrollment/proof-of-possession flow in ADR-0096. Runtime-local standalone Worker enrollment remains independent and is governed by ADR-0110. Define short-lived operational certificates, rotation overlap, revocation freshness and fail-closed behavior in the credential lifecycle contract; no static shared secret or network-location trust.
6. Keep the Runtime↔Host/Worker protocol on its accepted WebSocket + Protobuf family under ADR-0029. This ADR does not replace or silently migrate that link.
7. Transfer artifact bytes separately over authenticated HTTPS, using short-lived, audience- and object-scoped capabilities with digest/size validation and resumable bounded chunks. Do not tunnel large artifact bodies through the control stream or expose object-store credentials.
8. Persist outbound commands/reports in durable outbox state before delivery; consumers persist deduplication/receipt state with effects. Delivery is at-least-once. Define bounded queues, backpressure, retry/backoff, poison-message handling, replay windows and observability in the protocol contract.
9. Co-located deployments may use loopback/local networking through the same contract and authentication model. They must not bypass envelope validation or authority checks.

## Consequences

- Contracts must define Protobuf service methods, version negotiation, envelope bindings, command acknowledgements, report cursors, replay and structured errors.
- Runtime needs outbound connectivity to Platform for managed mode; standalone Runtime has no Platform connectivity requirement.
- Platform must not assume a continuously connected Runtime; durable commands remain pending until acknowledged or explicitly expired/revoked.
- Network policy can deny unsolicited inbound connections to Runtime while permitting the configured outbound Platform session.
- Artifact transfer requires separately scoped credentials and digest validation.
- Conformance must cover reconnect, duplicate delivery, lost acknowledgements, stale certificates, wrong server audience, revoked credentials, backpressure, out-of-order reports and partial artifact transfer.

## Alternatives considered

- Platform-initiated inbound gRPC to Runtime: rejected as the default because it requires inbound reachability and complicates remote/NAT deployments.
- NATS as mandatory Platform↔Runtime transport: rejected because Runtime must remain broker-independent and standalone.
- HTTP polling only: rejected as the primary transport because it adds latency and inefficient polling for bidirectional commands/reports; it remains a possible degraded fallback only if separately specified.
- WebSocket + Protobuf for Platform↔Runtime: rejected in favor of gRPC typed service contracts; WebSocket + Protobuf remains the accepted Runtime↔Host protocol.
- One transport for control and large artifacts: rejected because bulk transfer needs independent limits, resumability and storage authorization.

## Relationship to existing ADRs

- ADR-0106 remains authoritative for broker-neutral event semantics and durable outbox/inbox.
- ADR-0092/0096 remain authoritative for signed authority envelopes, machine identity, enrollment and proof-of-possession.
- ADR-0029 remains authoritative for Runtime↔Host/Worker WebSocket + Protobuf.
- ADR-0110 remains authoritative for standalone Runtime-issued Worker Assignment authority.
- ADR-0105 applies to supported HTTP APIs; internal gRPC service contracts remain Protobuf.

## Approval

Accepted by: Ricardo Lüders on 2026-12-21 under the delegated architecture process.
