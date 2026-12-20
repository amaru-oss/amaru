---
title: Platform owns governance audit; Runtime owns operational event facts
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0086. Platform owns governance audit; Runtime owns operational event facts

## Context

The accepted architecture has several event-like records with different authority and consumers:

- [ADR-0042](0042-durable-execution-with-explicit-restart-semantics.md) makes Runtime execution lifecycle durable and restart-safe.
- [ADR-0043](0043-project-definitions-in-git-teams-and-operational-state-in-platform.md) places Project operational state, including Work, Executions, Events, delivery-loop ledgers, Approvals, Grants and trust decisions, in Platform under the original single-product architecture.
- [ADR-0069](0069-durable-evidence-capture-and-authorized-bundle-reads.md), [ADR-0071](0071-project-scoped-evidence-read-contract.md), [ADR-0074](0074-project-change-events-for-work-workflows-and-agents.md) and [ADR-0075](0075-serve-the-project-event-stream-over-websocket.md) establish Platform-owned durable Evidence capture, Project journal, cursor/replay and public event stream.
- [ADR-0077](0077-multi-product-ecosystem-and-authority-boundaries.md) moves operational Execution and Step Execution state to Runtime while preserving Platform governance and Project authority.
- [ADR-0079](0079-runtime-result-handoff-to-platform-evidence-and-project-journal.md) defines authenticated Runtime reporting, idempotent Platform ingestion, source ordering and Platform Project cursor allocation.
- [ADR-0080](0080-platform-owns-approval-decisions-runtime-owns-execution-gates.md) assigns Policy and Approval decisions to Platform and durable execution gates to Runtime.
- [ADR-0081](0081-platform-project-work-ownership-and-runtime-workflow-snapshots.md) preserves Platform Work authority and Project journal ownership.
- [ADR-0082](0082-runtime-owns-execution-host-assignment-and-lease.md) assigns Host sessions, Assignments and Leases to Runtime.
- [ADR-0085](0085-platform-governs-delivery-loop-runtime-owns-orchestration.md) assigns Delivery Loop governance ledger to Platform and operational orchestration checkpoints to Runtime.

A Project journal, a governance audit trail and a Runtime operational event stream are not interchangeable. Treating them as one log would either make Platform the execution event producer, give Runtime authority over governance records, or expose internal operational telemetry as a public Project timeline.

## Decision

Platform owns governance audit and the public Project journal. Runtime owns operational event facts for Execution, Step Execution, Assignment, Lease, Host, Provider and Delivery Loop orchestration. Contracts owns their cross-product event envelopes and compatibility. Experience and Brain are consumers, not event authorities.

These are distinct logical records even when a Platform transaction writes both a governance audit record and a Project journal Event. No product writes another product's private event store.

### 1. Platform governance audit

Platform is the sole authority for governance audit records, including:

- Human and machine principal authentication/identity lifecycle events relevant to authority.
- Organization membership, Role and Team changes.
- Policy, Grant, revocation, authorization-context issuance/revocation and consequential authorization decisions.
- Approval requests, eligibility checks, human decisions, Evidence binding and separation-of-duties outcomes.
- Project registration/trust, Runtime and Execution Host enrollment/restriction/revocation.
- Work Package/Work Item commands and state transitions, including actor, sponsor, expected/resulting version and idempotency outcome.
- Delivery Loop enablement, policy revision, sponsor, pause/resume/cancel, governance decisions and accepted action/outcome references.
- Secret authorization and access decisions, without recording secret values or reusable credentials.
- Administrative changes to quotas, budgets, retention and other governance controls.

Governance audit records identify the authenticated actor and, where applicable, the initiating human sponsor, affected Organization/Project/Work/Approval/Grant, decision/result, policy revision and correlation references. Runtime, Host and Agent identities remain distinct from human actors.

Governance audit is append-only at the logical API level. Corrections, revocations and later decisions are new records; prior decisions are not rewritten to make history appear as if they never occurred. This ADR does not select a tamper-evident storage mechanism, retention duration or legal hold policy.

Platform commits a governance audit record atomically with the Platform-owned governance mutation or decision it records. If the audit write fails, the corresponding governance mutation/decision does not commit. For read-only Policy evaluations, Platform records durable decision audit when required by the applicable Policy/security classification; high-volume internal evaluations that are not consequential may remain telemetry and are not automatically promoted to permanent audit.

### 2. Runtime operational event facts

Runtime is the sole authority for operational facts produced by its state machines and execution infrastructure, including:

- Execution and Step Execution lifecycle transitions, attempts, retries, timeouts, cancellation, recovery and terminal disposition.
- Assignment offers/acceptance, Lease issue/renewal/expiry/revocation, fencing and Host result acceptance/rejection.
- Host session lifecycle, registration validation outcome, capability/health changes that affect scheduling and operational availability.
- Provider invocation lifecycle, resumable remote-job observations, raw resource-usage measurements (not Platform Usage accounting records) and operational failures.
- Delivery Loop controller phases, per-item scheduling decisions, durable action intents, side-effect reconciliation, budget/attempt accounting and recovery checkpoints.
- Runtime outbox publication, report identity and delivery/receipt progress.

Runtime events are immutable facts about what Runtime observed or committed, not organizational authorization decisions. A Runtime event cannot create a Grant, approve an action, establish Project trust, accept a Work Item or change Platform-owned Work state.

Runtime may keep high-volume metrics, traces, heartbeats and diagnostic logs outside its durable domain event stream. Only lifecycle/decision facts required for recovery, audit correlation, Evidence, Project visibility or contract semantics need durable event records. A heartbeat or metric sample is not automatically a Project journal Event.

Runtime commits a durable event with the Runtime state transition or operational checkpoint it describes. Events use stable source identity and ordering metadata. Runtime owns source ordering within its defined stream/Execution; it does not claim a total causal order across independent Runtime instances or external systems.

### 3. Platform Project journal and public event stream

The Platform Project journal remains the canonical Project-facing timeline and replay surface under ADR-0074/0075:

- Platform Work, Workflow, Agent and Project-owned changes are committed with their journal Events according to the relevant Platform transaction boundary.
- Runtime operational facts enter the journal only through the authenticated, idempotent ingestion boundary in ADR-0079. Platform validates source identity, scope, ordering and idempotency, then allocates the Project cursor in its own transaction.
- Platform may select and normalize Runtime facts for Project visibility, but it must preserve source event identity, source ordering and provenance. It must not invent an operational fact or reinterpret a Runtime result as a governance approval.
- The Project cursor orders Platform journal commit/publication order. It is not a global execution timestamp, a cross-Runtime causal clock or proof that one external event happened before another.
- Duplicate delivery returns the prior ingestion outcome and does not create a second logical journal Event. Conflicting reuse of an event identity is rejected.
- The public Project event stream exposes only authorized Project-scoped events. Internal Host diagnostics, secret data, credentials, private authorization context and unrelated Organization data are never included.
- Project journal retention/replay windows and authorized Evidence reads continue to follow their dedicated decisions; this ADR does not silently change them.

The Project journal is not the complete governance audit. A client that needs authoritative Approval, Grant, trust or administrative history must use the Platform governance audit API/read model, not infer it from the public Project stream.

### 4. Correlation, identity and ordering

Every cross-product event/report contract must define, where applicable:

- Globally unique event/report identity and source product identity.
- Source stream identity and monotonic source sequence or equivalent ordering token.
- Organization and canonical Project scope, without using caller-supplied labels as authority.
- Execution, Step occurrence, Assignment/Lease, Work Item, Work Package, Delivery Loop and Artifact/Evidence references where relevant.
- Authenticated reporting Runtime identity, originating Host identity and initiating human/Agent sponsor attribution as separate fields.
- Correlation and causation references for command → decision → operation → result/report chains.
- Event type/schema major, occurred-at timestamp, committed-at timestamp and ingestion receipt/cursor as distinct concepts.
- Idempotency/fingerprint behavior, duplicate/conflicting replay handling and explicit completeness/availability state.

Timestamps are informational and do not replace source sequence, Lease fencing, idempotency identity or Platform cursor ordering. Consumers must not sort independent sources by wall-clock time and infer a causal order.

The event producer owns the meaning and source order of its facts. Platform owns the Project cursor and governance audit records. Contracts defines the wire shape and compatibility. A correlation ID links records; it does not create a shared transaction or make one product authoritative for another's state.

### 5. Evidence, audit and sensitive data

- Governance audit and operational events may reference Evidence/Artifacts but do not replace the durable Evidence records owned by Platform under ADR-0069/0079.
- Evidence records the captured inputs/results needed for review; an event states that a lifecycle or decision fact occurred. Neither alone grants authority.
- Runtime reports are authenticated and validated under ADR-0079 before Platform captures Evidence or appends Project journal facts.
- Never place secret values, private keys, access tokens, raw bounded authorization contexts, credential-bearing environment variables or sensitive prompt/context payloads in Events, audit records, correlation metadata or logs.
- Store references/digests and redacted classifications where necessary. The relevant product owner defines access controls and redaction for its own private event store; Platform governs access to its audit and Project journal.
- An audit or event correction is a new compensating fact with a link to the original identity. Existing immutable Evidence and Approval bindings are not rewritten.

### 6. Relationship to prior ADRs

- **ADR-0043:** partially amended only insofar as Runtime now owns operational Execution/Step/Host/Assignment/Lease/Provider/Delivery Loop event facts. Platform retains the Delivery Loop governance ledger, Work and Project journal, governance audit, Approvals, Grants, trust decisions, Usage, Artifact metadata and durable Evidence records.
- **ADR-0074/0075:** preserved. Platform remains the Project journal, cursor, authorized replay and public event-stream owner; Runtime facts are ingested rather than written directly.
- **ADR-0079:** preserved and clarified as the cross-product transport/capture mechanism for Runtime facts and reports. Runtime source ordering and Platform ingestion receipts/cursors remain distinct.
- **ADR-0085:** Runtime owns Delivery Loop phase/action events; Platform owns policy, sponsor, Approval, Work transitions and the governance ledger.
- **ADR-0080/0081/0082:** preserved. Approval decisions, Work authority and Host/Lease operational facts remain with their respective owners.

No prior ADR is wholly superseded. The amendments above change only event-source ownership and clarify the distinct audit/journal/event responsibilities.

## Consequences

- Platform needs separate governance-audit and Project-journal concepts, access controls and read APIs, even if they share infrastructure or transaction boundaries.
- Runtime needs a durable event model for lifecycle facts and source ordering tied to its state transitions; high-volume telemetry remains a separate operational concern.
- Contracts needs event envelopes and fixtures for Platform governance audit references, Runtime operational reports and Project journal Events, including correlation, ordering, idempotency and redaction rules.
- Consumers must identify whether a record is a governance decision, an operational fact, a Project journal projection, Evidence or telemetry. They cannot treat these as synonyms.
- Cross-product reporting remains at-least-once with durable receipts; no shared database or distributed transaction is introduced.
- Retention durations, tamper-evident audit storage, event compaction, telemetry vendor and exact envelope field names remain separate decisions or implementation choices.
- No implementation code, schema, fixture, migration, CI workflow or runtime behavior is authorized by this ADR.

## Alternatives considered

- **One shared event store owned by Platform.** Rejected because Runtime must commit operational facts with its own state transitions and must not depend on Platform for every durable execution event.
- **Let Runtime own the Project journal and governance audit.** Rejected because Runtime has no authority over Work, Approval, Grant, Project cursor or public Project history.
- **Treat the Project journal as the complete audit log.** Rejected because Project-facing replay is not a complete record of Organization governance and sensitive authority decisions.
- **Let each product invent event envelopes and correlation fields.** Rejected because cross-product consumers would lose stable identity, ordering and replay semantics; Contracts owns the canonical wire shapes.
- **Publish every heartbeat and metric sample to the Project journal.** Rejected because operational telemetry is high-volume and is not a meaningful durable Project change.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19, under the product owner's explicit instruction: "Siga no mesmo processo que a gente veio fazendo até agora. Abre, revisa, aprova/altera, continua." Acceptance covers event-source ownership, Platform governance audit and Project journal boundaries, Runtime operational facts and partial amendments to ADR-0043/0074/0075/0079. Retention, tamper-evident storage and concrete wire schemas remain deferred.
