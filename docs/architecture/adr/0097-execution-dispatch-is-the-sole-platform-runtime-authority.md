---
title: Execution Dispatch is the sole Platform-to-Runtime execution authority envelope
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders
deciders:
---

# 0097. Execution Dispatch is the sole Platform-to-Runtime execution authority envelope

## Context

[ADR-0091](0091-cross-product-contracts-use-explicit-versioned-envelopes.md) established the cross-product envelope families and originally described a Platform Work Dispatch that bound Work identity, eligibility and execution inputs. Subsequent review found that Amaru supports both Workflow execution without a Work Item and direct single-Step Execution optionally associated with Work.

[ADR-0093](0093-platform-work-dispatch-binds-immutable-execution-inputs.md) resolved that design by defining one signed Execution Dispatch with mutually exclusive Workflow Snapshot or direct single-Step plan variants and an optional Work association. The canonical contract inventory and [Cross-Product Contract Envelope Design](../ecosystem/CROSS_PRODUCT_CONTRACT_DESIGN.md) already describe that unified model.

However, ADR-0091 still lists a separate Work Dispatch envelope and its implementation sequence still names Work Dispatch. Read literally, that leaves two competing architecture descriptions and risks reintroducing a second dispatch schema or separate authorization/replay behavior.

## Decision

There is exactly one Platform-to-Runtime execution authority envelope: **Execution Dispatch**, as defined by ADR-0093.

- A dispatch always binds one immutable execution plan: either a Workflow Snapshot or a direct single-Step Capability/resource and Execution Input Snapshot.
- Work Package/Work Item association is optional and independent of the plan. When present, it binds the exact Work identity/version and dependency/eligibility snapshot authorized by Platform.
- There is no separate Work Dispatch, Workflow Dispatch or direct Execution Dispatch protocol/schema. No consumer may infer an execution plan from the presence of a Work reference.
- Runtime consumes the signed dispatch once, pins the exact inputs and creates the corresponding Execution. Idempotency, replay, expiry and revocation semantics are those in ADR-0093.
- Approval Decision Reference, Authorization Context, Runtime Assignment/Lease, Runtime Result Report, Platform Ingestion Receipt, Artifact grants, Project Event and other envelope families in ADR-0091 remain distinct contracts; this decision changes only the execution-dispatch family.
- ADR-0091 remains the accepted umbrella for cross-product envelope governance. This ADR supersedes only its earlier Work-Dispatch-specific wording and implementation-sequence entry; it does not supersede the other envelope families or their authority boundaries.

## Consequences

- Contracts maintains one canonical ExecutionDispatch schema and fixture family.
- Platform owns eligibility and dispatch issuance; Runtime owns consumption and Execution creation.
- Work remains an optional business association, not a prerequisite for every Execution.
- Reviewers can reject any proposal that introduces parallel Work/Workflow/direct-Step dispatch envelopes without a new ADR explicitly superseding this decision.

## Alternatives considered

- **Keep Work Dispatch alongside Execution Dispatch:** rejected because it duplicates signature, audience, immutable input, idempotency, replay and revocation semantics.
- **Make Work mandatory for every Execution:** rejected because Workflow execution may be standalone and direct single-Step execution may be unassociated with Work.
- **Treat ADR-0091 as entirely superseded by ADR-0093:** rejected because ADR-0091 still governs the other cross-product envelope families and their shared interoperability principles.

## Approval

Accepted by: Ricardo Lüders on 2026-12-20 under the product owner's explicit delegation recorded in ADR-0095. Acceptance establishes the stated architecture boundary and invariants; the implementation, conformance and separately identified open contract details remain required work.
