---
title: Runtime source Events use an allowlisted Platform projection
status: accepted
date: 2026-12-21
deciders: Ricardo Lüders
---

# 0114. Runtime source Events use an allowlisted Platform projection

## Context

ADR-0098 makes Platform the owner of Project journal ingestion and cursor assignment. ADR-0100 defines the durable Runtime result/report stream. Runtime source Events are operational facts, not automatically public Project Events. The current generic source Event payload shape and the public Event union are not sufficient disclosure policies: public text fields can still contain prompts, answers, secrets or arbitrary runtime data.

## Decision

1. Runtime reports only typed, versioned source Event variants from a closed allowlist owned by Contracts. A generic type plus arbitrary data payload is not a supported public integration contract.
2. Platform maps each accepted source variant through an explicit versioned projection into one public Project Event variant. The mapping defines required/optional fields, source-to-public kind, maximum encoded size, string length, nesting, enum values, classification and redaction behavior.
3. Default-deny all user-authored or model-generated free text. Raw prompts, Step inputs, answers, review text, tool arguments/results, arbitrary error bodies, filesystem paths, environment values and secrets are excluded unless a specific field has an approved product need, explicit classification, redaction rule and schema-level test. A public Event field's existence does not imply permission to populate it with arbitrary source text.
4. Operational state changes and provenance use typed enums, stable IDs, timestamps, counts, digests and bounded references where possible. Human-readable messages are derived summaries, not raw source payloads.
5. Unknown source types, unsupported schema versions, missing required mappings and invalid payloads are quarantined with a bounded diagnostic and are not projected to the public journal. They must never be passed through or silently coerced to a generic Event. Poison records are observable and can be replayed after a mapping is released.
6. Evidence Event kind uses the same explicit source-type mapping but its payload remains payload-free under ADR-0071/0099/0111. The Project journal and Evidence are separate projections with separate authorization and cursor semantics.
7. Platform assigns the Project cursor only after validation, redaction and durable journal commit. Runtime source sequence and report-stream identity remain preserved as provenance and are never substituted by the Project cursor.
8. The source Event schema enforces per-type field allowlists, size and depth bounds at the producer and consumer. Redaction is defense in depth; it does not replace schema rejection.
9. The mapping registry is versioned. A mapping change that alters public meaning or disclosure requires an explicit contract version and compatibility review.

## Consequences

- Contracts must publish the source Event union, per-type payload schemas, mapping table, quarantine reason codes and positive/negative fixtures.
- Runtime emits only source facts it owns and must not depend on Platform's private Project Event model.
- Platform owns public projection and cursor assignment; Runtime owns source Event truth and durable report delivery.
- Public Event schemas may need tightening where existing free-text fields have no approved source mapping.
- Evidence remains an immutable Platform-captured projection and does not gain raw payloads.

## Alternatives considered

- Blind pass-through of Runtime Events: rejected because it leaks internal details and lets Runtime define the public journal implicitly.
- Generic free-form Event payloads: rejected because a property-count bound does not provide field-level disclosure or size safety.
- Client-side redaction: rejected because disclosure must be enforced server-side before durable public storage.
- Reject all Runtime Events: rejected because typed, minimized facts are necessary for the Project journal and Evidence provenance.

## Relationship to existing ADRs

- ADR-0098 remains authoritative for Platform ingestion ownership, idempotency and Project cursor assignment.
- ADR-0100 remains authoritative for Runtime report stream durability and ordering.
- ADR-0099/0111 remain authoritative for Evidence capture and redacted projection.
- ADR-0106 remains authoritative for transport-neutral event semantics.

## Approval

Accepted by: Ricardo Lüders on 2026-12-21 under the delegated architecture process.
