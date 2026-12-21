---
title: Keep WorkOwner display-only; defer principal-linked assignment
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders (standing delegation)
---

# 0119. Keep WorkOwner display-only; defer principal-linked assignment

## Context

Accepted ADR-0070 defines WorkOwner as `kind: human` with an optional display label. It explicitly forbids inferring identity from a bearer credential and leaves principal-linked responsibility as Q68. Accepted ADR-0076 resolves the other Q68 mappings (`workflowId`, `deliveryLoop`, `external` and dependency-regression Event shape) and confirms that a principal-linked owner is not required by the first Work API slice.

The remaining question is whether WorkOwner should gain a Principal reference now, or whether the initial Work API should proceed with its already accepted display-only semantics. The current Work contract has no complete principal lifecycle for ownership: membership validation, reassignment, notifications, historical accountability and identity deletion/revocation behavior are not specified.

The product owner delegated resolution of remaining architecture decisions to the reviewer in the 2026-12-20 project conversation, explicitly stating that decisions should be analyzed and made without waiting for further approval.

## Decision

1. **Keep WorkOwner display-only for the initial Work API.** Its accepted shape remains `{ kind: "human", label?: string }`. The label is presentation text only.
2. **Do not add a Principal ID or infer one.** The authenticated actor is not implicitly the owner. The label is not an authorization claim, stable identity, assignee, Team, or notification destination.
3. **Do not claim assignment/reassignment semantics.** WorkOwner does not grant access, determine who may mutate Work, satisfy Approval, receive notifications, or establish accountable human ownership. Those remain governed by the authenticated actor, Project authorization and explicit Approval rules.
4. **Defer principal-linked assignment to a separate feature and ADR.** If product requirements later need accountable ownership, introduce a separately named typed field (for example, `assignee`) with a Principal reference, Project-membership validation, explicit reassignment command, actor/reason audit history, notification policy and deletion/revocation semantics. Do not silently change WorkOwner's meaning.
5. **Q68 is closed.** The principal-linked responsibility question is a deliberate scope deferral, not an unresolved contract gap. The initial Work API can proceed under ADR-0070/0076 without a Principal field.

## Consequences

- The first Work API does not require a new Principal lookup, join, permission rule or identity migration.
- Existing WorkOwner labels remain display-only and may be absent; clients must not present them as verified account identities.
- Project authorization and mutation authority remain independent of WorkOwner.
- A future assignment feature must be additive and explicitly designed; it cannot reinterpret existing labels as account identifiers.
- No change is made to Work key allocation, Project ownership, idempotency, versioning, dependency validation, reopen history or atomic Work/outcome/Event semantics.

## Alternatives considered

- **Bind WorkOwner to the authenticated actor on create.** Rejected because it silently invents ownership, changes replay fingerprints and makes API behavior depend on the caller's current identity.
- **Add an optional Principal ID now.** Rejected because it creates a partially specified assignment feature without membership, reassignment, audit, notification and deletion semantics.
- **Make a principal mandatory for every Work item.** Rejected because it breaks the accepted optional-owner contract and excludes unassigned/planned work without product evidence.
- **Reuse the display label as a principal lookup key.** Rejected because labels are mutable, non-unique and explicitly not identity.

## Approval

Accepted under the product owner's standing delegation recorded in the 2026-12-20 project conversation: the reviewer was instructed to analyze and resolve open decisions without waiting for additional approval. This decision closes Q68 and does not authorize closing #191/#18 or claiming the Work API implementation is complete.
