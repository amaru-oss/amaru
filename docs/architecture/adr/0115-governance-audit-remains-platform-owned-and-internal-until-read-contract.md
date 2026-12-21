---
title: Governance Audit remains Platform-owned and internal until its read contract is approved
status: accepted
date: 2026-12-21
deciders: Ricardo Lüders
---

# 0115. Governance Audit remains Platform-owned and internal until its read contract is approved

## Decision

- Platform remains the sole authority and writer for governance audit, separate from Project journal Events and Runtime operational Events.
- The initial implementation provides durable append-only audit capture and narrowly authorized internal inspection for operational support. It does not expose a general customer-facing search, export or cross-Organization audit API in the first implementation milestone.
- Audit records carry stable actor/sponsor, action, target, Policy/Approval references, timestamp, correlation/causation and outcome where applicable. Do not duplicate raw prompts, Step inputs, secrets or unrestricted request bodies into the audit stream.
- Corrections are represented by subsequent compensating records; existing records are not edited in place. Access to audit records is itself audited.
- Retention and export are Organization-policy-controlled capabilities, but no public retention guarantee or export interface is promised until legal/product retention requirements and storage-cost bounds are approved. The initial implementation must support configurable retention metadata and prevent silent deletion of records still inside the configured retention window.
- A separate versioned read/export contract, retention schedule and tamper-evidence mechanism are prerequisites for exposing Governance Audit outside Platform.

## Consequences

Governance Audit write ownership and minimal capture can be implemented with Platform foundations. External read/export remains explicitly gated and is not a blocker for core Platform/Runtime implementation.

## Approval

Accepted by: Ricardo Lüders on 2026-12-21 under the delegated architecture process.
