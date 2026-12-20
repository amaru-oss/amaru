---
title: Runtime result-report streams are partitioned per Execution
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders
deciders: Ricardo Lüders
---

# 0100. Runtime result-report streams are partitioned per Execution

## Context

ADR-0079 requires durable, ordered, idempotent Runtime result reporting through a Runtime outbox and Platform ingestion receipt. The current `ExecutionResultReport` contract separates report-level `sourceStreamId/sourceSequence` from per-Execution Event `executionSequence`, while ADR-0098/0099 preserve Project cursor and Evidence Event sequence as independent ordering domains.

The report stream partition was left open under Q75. A Runtime-wide stream would make a missing report for one Execution block unrelated Executions. Per-Execution Event sequence alone cannot replace report-level sequence because one report may carry a batch, no Events, or other Execution facts.

## Decision

Propose one durable Runtime result-report stream per Execution.

- Runtime allocates and persists a stable, opaque `sourceStreamId` for each Execution report stream. It survives Runtime process restart and is not derived from a transient connection, Host session, process ID or Project cursor.
- `sourceSequence` is a positive, contiguous, monotonically increasing sequence within that Execution's report stream, starting at 1. Runtime commits the report/outbox record and sequence allocation atomically with the corresponding Runtime state/checkpoint.
- Report-level `sourceSequence` orders report envelopes for one Execution. Event-level `executionSequence` independently orders source Events within that Execution. One report may carry zero or more Events; neither sequence is inferred from the other.
- Runtime serializes report-sequence allocation and Event-sequence allocation within the same Execution commit boundary. For each report, non-empty `sourceEvents` form the next contiguous suffix of that Execution's Event history in ascending `executionSequence`; a later `sourceSequence` must never carry an Event that precedes an Event carried by an earlier report. A report with no Events does not advance the Event sequence. Runtime must not defer an already committed predecessor Event into a later report or allow later reports to pass an uncommitted predecessor.
- Platform tracks the expected next report sequence independently for each `sourceStreamId`. A missing predecessor makes later reports for that Execution pending/retryable; it does not block ingestion for other Executions.
- An exact duplicate `sourceStreamId + sourceSequence` with the same canonical report fingerprint returns the original ingestion receipt. Reuse with a different fingerprint is a permanent conflict and must not overwrite captured facts or allocate a new Project cursor.
- Runtime retains and retries unacknowledged outbox reports until it receives the stable Platform receipt. Receipt loss/replay must not create duplicate Evidence, Usage, Artifact capture or Project journal Events.
- No total order is promised across Executions, Runtime instances, Hosts or independent report streams. Platform Project cursors remain Platform commit order; Host-local ordinals remain diagnostic/session-local; Event `executionSequence` remains the Evidence source sequence.
- Runtime migration/recovery must preserve the original stream identity and next sequence for an Execution. Moving an Execution to another Runtime is not an implicit stream continuation; it requires an explicit migration/recovery decision and cannot silently reset or fork source history.

## Consequences

- A gap or poison report is isolated to one Execution stream instead of causing Runtime-wide head-of-line blocking.
- Runtime persistence needs a durable per-Execution report stream identity and sequence allocator coupled to outbox commit.
- Platform ingestion needs per-stream cursors, pending-gap state and stable receipt/fingerprint mapping.
- Operational monitoring must expose persistent gaps per Execution and distinguish retryable missing predecessors from permanent conflicts.
- This decision does not select transport, retention duration, maximum report batch size or numeric retry/backoff policy; Q76 and operational policy remain separate.

## Alternatives considered

- **One Runtime-wide ordered report stream.** Rejected for the initial design because one Execution's missing report would block unrelated Executions and create avoidable cross-Project coupling.
- **Use only per-Execution Event sequence.** Rejected because reports can carry non-Event facts or multiple Events, and receipt/idempotency applies to the report envelope itself.
- **Use Project cursor as report sequence.** Rejected because Platform assigns that cursor only after successful ingestion; it cannot order Runtime outbox delivery or prove source completeness.
- **Allow gaps and ingest later reports immediately.** Rejected because it would make accepted Evidence and journal projections appear complete while a predecessor is missing.

## Acceptance criteria

- A missing report blocks only later reports in the same Execution stream; another Execution can be ingested.
- Duplicate same-fingerprint reports return the original receipt/cursor mapping; conflicting fingerprints fail permanently.
- Runtime restart preserves stream ID and next sequence.
- Report-level and Event-level sequences are independently validated and cannot be substituted for each other.
- Project cursor assignment occurs only after the report's required predecessors and transactional capture are accepted.

## Approval

Accepted by: Ricardo Lüders on 2026-12-20 under the product owner's explicit delegation recorded in ADR-0095. Acceptance establishes the stated architecture boundary and invariants; the implementation, conformance and separately identified open contract details remain required work.
