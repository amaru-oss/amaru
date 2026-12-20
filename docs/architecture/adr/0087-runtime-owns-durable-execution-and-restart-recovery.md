---
title: Runtime owns durable Execution state and restart recovery
status: accepted
date: 2026-12-19
deciders: Ricardo Lüders
---

# 0087. Runtime owns durable Execution state and restart recovery

## Context

[ADR-0042](0042-durable-execution-with-explicit-restart-semantics.md) selected Amaru's own PostgreSQL-backed durable state machine and defined the no-unsafe-replay rules. [ADR-0044](0044-restart-semantics-clarifications-from-the-m1-spike.md) clarified unstarted Steps, embedded/remote Worker recovery, timeouts, fenced results and attempt accounting.

Those ADRs were written when the Platform process owned the execution coordinator. The accepted ecosystem architecture now assigns Execution/Step Execution state, scheduling, timers, Assignment/Lease, Host coordination and execution events to Runtime ([ADR-0077](0077-multi-product-ecosystem-and-authority-boundaries.md), [ADR-0082](0082-runtime-owns-execution-host-assignment-and-lease.md)). Their safety semantics remain valid, but the process and persistence owner named in ADR-0042/0044 must follow the Runtime boundary.

## Decision

Runtime is the sole authority for durable Execution and Step Execution state, attempt disposition, execution timers, Assignment/Lease state, execution gates, per-Execution operational event ordering and restart recovery. Platform remains the authority for Work, Policy, Grants, Approval decisions, Project journal/cursors, governance audit, Usage accounting, Artifact metadata/storage and durable Evidence capture.

### 1. Durable state and persistence ownership

- Runtime persistence is engine-neutral at the semantic boundary: SQLite is the first-class default for standalone installations, and PostgreSQL is an optional operator-selected backend, as decided by ADR-0108. Runtime uses its own persistence boundary and credentials; it does not share Platform tables, schemas or transactions. If PostgreSQL is selected, a compact installation may run one supervised server for both products, but Platform and Runtime use separate databases, roles, migrations and connection credentials. Server/Cloud deployments may use separate instances or a shared managed cluster with the same logical separation.
- Runtime persists Execution and Step Execution records, monotonic state versions, per-Execution operational event sequence, timers, retry/backoff state, Approval wait gates, Assignment/Lease state, attempt counters, idempotency identities and result outbox records.
- Every Runtime state transition and the Runtime event/outbox records it causes commit atomically in one Runtime transaction. External publication is at least once and uses stable identities.
- Platform-owned Work state, Project journal, Governance Audit, Usage, Artifact metadata and Evidence records are not copied into Runtime tables. Runtime stores explicit references and immutable snapshots needed to execute and report.
- Platform and Runtime do not share a database transaction. Runtime continues only while its bounded authorization context remains valid and sufficient; Platform unavailability does not erase Runtime state or force an unsafe replay. Runtime reports remain in its outbox until Platform returns a durable receipt under ADR-0079.
- Timers and due work are claimed from Runtime persistence. Each backend uses an engine-appropriate concurrency/claiming mechanism while preserving the same lease, fencing and atomicity semantics; no Platform scheduler or execution coordinator is implied.
- In compact deployments, the installation supervisor owns the bundled PostgreSQL server lifecycle, not the Platform application process. It keeps the server available across an individual Platform restart while Runtime remains active, and stops it only after both Platform and Runtime have shut down. This preserves one bundled PostgreSQL engine without coupling Runtime persistence to Platform process lifetime.

### 2. Runtime restart reconciliation

On Runtime start, reconcile every non-terminal Step Execution from Runtime's durable database:

1. A Step waiting on a Platform Approval decision, timer or still-valid Lease remains waiting. Approval authority and decision remain Platform-owned; the persisted wait/resume gate is Runtime-owned.
2. An Assignment that was delivered but never accepted/started is re-offered or re-leased regardless of idempotency, because the Host has not reported that execution began.
3. A Step with a recorded remote job ID whose Provider declares it resumable is reattached/resumed. If interruption occurred before the remote job ID was durably recorded, treat the Step as interrupted because Runtime cannot know whether the external job started.
4. A running Step whose Capability is declared idempotent may be retried under its retry Policy with a new Lease and the stable idempotency identity required by ADR-0042.
5. Every other running Step becomes interrupted with reason runtime_restarted. It is never re-run automatically; a human or an explicit Platform Policy rule that names the Step must resume it.

A restart does not itself consume an implementation or Step attempt. The accepted Runtime result/outbox identity prevents a replayed completion from changing the same state twice.

### 3. Embedded and remote Execution Hosts

- The embedded Execution Host is part of Runtime's process lifecycle. When Runtime restarts, the embedded Host cannot resume its old process tree; its running Steps are reconciled immediately using section 2 and ADR-0042/0044.
- A remote Host is independently running. If its Lease is still valid after Runtime restarts, the Step remains waiting while the Host reconnects and resumes the same attempt/session under the protocol's acknowledgement rules. Runtime must not invalidate a valid remote Lease solely because Runtime restarted.
- When a remote Lease expires, Runtime applies the same recovery rules as a lost Host: resumable remote job reattaches; idempotent Step may be retried with a new Lease; other running Steps become interrupted with reason lease_expired.
- An assigned but never started Step may be re-leased immediately because no execution was accepted. This is distinct from recovering a running remote Step under a still-valid Lease.
- Local and remote Hosts follow the same Assignment, Lease fencing, accepted-result and attempt semantics. Their transport may differ; their authority contract does not.

### 4. Timeout, fencing and attempt semantics

Preserve ADR-0044's clarifications with Runtime as the execution authority:

- **Timeout:** Runtime enforces the declared Step timeout and moves the Step to timed_out. It is never retried automatically, regardless of Capability idempotency. A human or a Platform Policy rule that names the Step may resume it, as for interrupted. Timeout does not consume an attempt.
- **Fenced result:** Runtime rejects a result from a Host that no longer holds the current Lease/fencing token. It never changes the current Step state. Runtime records the stale-result operational fact and outbox report; Platform ingests it and allocates the Project journal cursor. The human-facing detail may state that an external side effect could already exist.
- **Attempts:** only a failure reported by the Capability, and its retry backoff, consume an attempt. Interruption, Runtime restart, lease-expiry retry of an idempotent Step, resumption and timeout do not.
- **No unsafe replay:** non-idempotent running work is never silently re-run after Runtime restart or Lease loss. A retry requires an idempotency guarantee or an explicit human/Policy resume.
- **Result acknowledgement:** Runtime acknowledges a Host result only after it has durably committed the accepted/rejected disposition and required outbox entry. Platform acknowledgement is a separate durable-capture receipt under ADR-0079.

### 5. Relationship to prior ADRs

- **ADR-0042:** partially amended. The durable state machine, transactional state/event/outbox, timers, idempotency and no-unsafe-replay semantics are preserved. Persistence-engine selection is superseded by ADR-0108: SQLite is first-class and PostgreSQL is optional. "The Platform runs Workflows" and "On start, the Platform reconciles" now mean Runtime owns and reconciles Execution state. Platform remains the Work/Policy/Approval authority, not the execution process.
- **ADR-0015:** partially amended and scoped to Platform compact installs. Its bundled PostgreSQL server and installation-supervisor lifecycle apply where Platform selects PostgreSQL; they do not impose PostgreSQL on Runtime. If Runtime is configured to use the same physical server, Platform and Runtime still use separate logical databases and credentials.
- **ADR-0044:** partially amended. Its restart, embedded/remote Host, timeout, fencing and attempt rules remain normative. References to Platform process restart, Platform Lease/result authority and Platform execution Events are replaced by Runtime. Platform records the ingested Project journal fact after Runtime reports it.
- **ADR-0077/0078/0079/0080/0082:** preserved. Runtime owns execution and local enforcement; Platform owns authorization and governance; Runtime reports facts through the outbox/receipt boundary; Approval decisions remain Platform-owned.
- **ADR-0084:** preserved. The Rust Platform modular monolith does not include this state machine, scheduler or Host lifecycle.

No prior ADR is wholly superseded; this ADR changes the owner/process placement and preserves the established safety guarantees.

## Consequences

- Runtime requires an independent persistence boundary for Execution, Step Execution, timers, Leases, operational events and outbox state. SQLite is first-class; PostgreSQL is optional. When PostgreSQL is selected, compact installs may share one server process with Platform but never a logical database or transaction.
- Platform restart and Runtime restart are no longer interchangeable. Platform restart must not reset Runtime execution; Runtime restart triggers the reconciliation rules above.
- Embedded Host recovery is immediate on Runtime restart; remote Host recovery respects a still-valid Lease.
- Runtime owns per-Execution source ordering. Platform owns Project journal cursor allocation and public replay.
- Existing validation of the legacy Go implementation is evidence for behavior, not proof that the new Runtime implementation passes. Runtime-owned crash-injection, Lease and Host conformance tests are required.
- No implementation code, database migration, table schema, protocol field or test is changed by this ADR. The compact-install supervisor ownership is an architecture requirement; the supervisor implementation and packaging topology remain unspecified.

## Alternatives considered

- **Keep execution state and restart recovery in Platform while Runtime owns only Host sessions.** Rejected because it leaves two execution authorities and makes Runtime a remote facade over Platform's coordinator.
- **Make Platform restart invalidate every remote Lease.** Rejected because a valid remote Host may still be running and can reconnect; invalidating it would create unnecessary duplicate side-effect risk.
- **Recover every running Step automatically after Runtime restart.** Rejected because non-idempotent side effects may already have happened.
- **Move Work, Approval and Project journal state into Runtime with Execution state.** Rejected because those remain Platform-owned authority and audit domains.
- **Use a shared Platform/Runtime PostgreSQL schema.** Rejected because it breaks product data ownership and would create cross-product transaction coupling.

## Approval

Proposed by: ChatGPT. Accepted by: Ricardo Lüders on 2026-12-19 under the explicit instruction to continue reviewing, accepting or amending architecture decisions. Acceptance covers Runtime ownership, PostgreSQL persistence boundary and the placement of ADR-0042/0044 restart guarantees. Runtime implementation and target crash-validation remain outstanding.
