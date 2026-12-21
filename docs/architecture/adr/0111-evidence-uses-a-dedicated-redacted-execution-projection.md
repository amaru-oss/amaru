---
title: Evidence uses a dedicated redacted Execution projection
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders
---

# 0111. Evidence uses a dedicated redacted Execution projection

## Status and scope

This ADR is **proposed**, not accepted. It narrows Q73 and is intended to prevent the accepted Evidence read boundary from accidentally exposing fields merely because they are present in a general-purpose Execution API schema. It authorizes no schema release or implementation.

## Context

[ADR-0071](0071-project-scoped-evidence-read-contract.md) requires a deterministic, explicit public Evidence projection and says not to serialize domain structs. It excludes raw Step inputs and requires review of inline text and context/definition representations. [ADR-0099](0099-evidence-reads-use-platform-captured-runtime-snapshots.md) accepts Platform-captured immutable Runtime snapshots as the historical Evidence source, requires a versioned allowlisted projection, and explicitly leaves field-level redaction and source-to-public Step identity mapping open under Q73.

The current schemas create a concrete ambiguity:

- `ExecutionResultReport.executionSnapshot` references the general-purpose `Execution.json`.
- `Execution.json` permits `input.prompt` and contains an array of `StepExecution`.
- `StepExecution.json` permits `input`, `answer` and `reviews`.
- `ExecutionEvidence.metadata.execution` also references `Execution.json`.

These fields may contain user-authored prompts, substituted Step inputs, generated answers or review text. Their presence in a reusable API schema does not establish that they are appropriate for a Project Evidence response. Reusing the schema wholesale risks disclosing content that ADR-0071/0099 have not approved for this read surface.

There is a second identity gap. Runtime source Events identify a Step using `stepExecutionId`, while the public Evidence Event exposes `stepId`. The current Execution snapshot's public Step representation has `stepId`, but does not carry an explicit mapping from the source Step Execution identity to that Workflow Step identity. Mapping by array position, name, resource ID or ingestion order would be ambiguous and unsafe.

## Proposed decision

### 1. Separate source snapshot from public Evidence DTO

Keep `ExecutionResultReport.executionSnapshot` as authenticated Runtime source material. Do not serialize it directly into `ExecutionEvidence.metadata.execution`.

Introduce a versioned, Evidence-specific `EvidenceExecutionSnapshot` schema and projection. It should contain only fields needed to identify and describe the captured historical Execution, initially:

- Execution ID and Project ID;
- lifecycle state and created/started/ended timestamps;
- optional Work Item ID and Workflow ID where present and authorized.

The initial projection must exclude `input.prompt`, artifact selectors that encode project-relative paths, the nested general-purpose `steps` array, and any arbitrary source fields. The separate `metadata.steps` Evidence projection remains the place for reviewed per-Step metadata.

### 2. Default-deny text-bearing Step fields

The Evidence Step projection must not expose raw Step `input`, `answer`, `reviews`, free-form `reason`, or raw error messages by default. Preserve non-content identity and provenance only where needed, such as public Workflow `stepId`, attempt identity, state/timestamps, a digest of inputs, and explicitly reviewed Agent/Skill references.

Context remains represented by the bounded reference/hash/count fields already defined by ADR-0071; the context document itself is not returned. Artifact references identify immutable versions and hashes; they do not grant byte access. Any later inclusion of prompt, answer, review, reason, error text, paths or context content requires an explicit field-level decision, schema update, redaction rules and fixtures.

### 3. Require an explicit Step identity binding

Every Runtime source Event that is intended to be associated with a public Workflow Step must carry or resolve through an explicit, validated mapping from its `stepExecutionId` to the canonical Workflow `stepId` in the same immutable Execution snapshot.

The mapping must be bound to the report/snapshot identity and validated against the captured Step set. Missing, duplicate, contradictory or out-of-scope mappings produce an Event without public `stepId` only where the Event contract explicitly permits an unassociated Event; otherwise ingestion must reject or quarantine it. Never infer the mapping from array position, display name, timestamps, resource ID or Project cursor.

Use a report-level, immutable identity map from each Runtime `stepExecutionId` to the canonical Workflow `stepId`, bound to the report ID, Execution ID and snapshot digest. Validate one-to-one membership against the captured Step set before projecting any Event. Do not infer missing entries.

### 4. Select a captured snapshot by source provenance

A successful Evidence read must use one immutable, accepted Platform capture and retain its report ID, attempt identity, Runtime report-stream identity/sequence and snapshot digest. For a response representing the latest accepted Execution state, select the highest contiguous accepted report sequence for that Execution—not the last-arriving report, Project cursor, wall-clock timestamp or an unverified Runtime query.

A later accepted report creates a new captured version; it never mutates an earlier snapshot. Gaps, conflicting fingerprints, invalid identity bindings or incomplete capture must remain pending/unavailable or fail according to ADR-0079/0098/0100. The response must not combine fields from different report snapshots to manufacture a state that Runtime never emitted.

### 5. Keep public Event projection separate

This ADR does not define the source Event type allowlist or source-to-public `kind` mapping. Q78 remains responsible for versioned Event mapping, payload redaction and unknown-type disposition. Evidence Event records remain payload-free as required by ADR-0071/0099.

## Relationship to existing ADRs

- **ADR-0071:** if accepted, this ADR partially amends item 8's reuse of the general-purpose `Execution.json` for `metadata.execution`. The bounded authorized route, response envelope, metadata digest, availability boundary, limits, errors and all other ADR-0071 requirements remain unchanged.
- **ADR-0099:** refines its accepted requirement for a versioned allowlisted historical snapshot projection. Runtime remains authoritative for live Execution state; Platform remains authoritative for captured Evidence.
- **ADR-0098/0100:** preserves Platform journal ingestion, Project cursor ownership, report-stream ordering and per-Execution Event sequence semantics. It does not define Q78's source Event allowlist or public Event-kind mapping.

## Consequences

- The general-purpose `Execution.json` schema remains valid for its existing API use; it is not the Evidence DTO.
- `ExecutionEvidence.json` must reference a dedicated Evidence projection rather than the full `Execution.json` if this proposal is accepted.
- Contract fixtures must prove that prompt/input/answer/review/reason/error content cannot leak through the Evidence projection, that allowed identity/provenance fields remain stable, and that malformed Step identity mappings cannot produce misleading public Step associations.
- Tests must prove deterministic snapshot selection under report retries, out-of-order delivery, later Execution transitions and conflicting source identities.
- This proposal does not change Runtime ownership, Platform Evidence ownership, ADR-0071's authorization/read limits, ADR-0099's immutable snapshot boundary, or the distinction between Runtime Event sequence and Project cursor.
- No implementation code, schema, migration, endpoint or release is authorized until this ADR is explicitly accepted and the Q73/Q78 contract details are resolved.

## Alternatives considered

- **Reuse `Execution.json` wholesale:** rejected as the default because it permits prompt and nested Step content not approved for Evidence disclosure.
- **Rely on clients to hide sensitive fields:** rejected because the server-side Evidence contract must define the disclosure boundary.
- **Infer `stepId` from array order or names:** rejected because retries, partial reports and reordered snapshots make that association non-authoritative.
- **Query Runtime during Evidence reads:** rejected by accepted ADR-0099; it would create a cross-product read without a shared snapshot guarantee.

## Approval

Accepted by: Ricardo Lüders on 2026-12-21 under the delegated architecture process. The Evidence disclosure boundary and Step identity mapping are settled. The exact schema and conformance fixtures are implementation work; Q78 remains responsible for source Event allowlisting and public Event-kind mapping.
