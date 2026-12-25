---
title: Runtime persistence keeps SQLite first-class and supports PostgreSQL as an option
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders
---

# 0108. Runtime persistence keeps SQLite first-class and supports PostgreSQL as an option

## Context

ADR-0042 and ADR-0044 define durable Execution state, transactional state/event/outbox behavior, timers, idempotency, fencing and safe restart/recovery semantics using PostgreSQL in the historical Platform-oriented architecture. ADR-0087 correctly moves ownership of that execution state machine and recovery behavior to Runtime, but it carries forward PostgreSQL as the only Runtime persistence engine.

That engine choice must be reconciled with the Amaru Light standalone product. Runtime continues the existing Light product and must preserve its low-friction standalone operation and current SQLite persistence path. Runtime must not require Platform, a separately operated database server or an Environment Worker to execute work.

PostgreSQL remains a valid operator-selected option for deployments that need or prefer it. However, a database choice made for the historical Platform monolith does not automatically make PostgreSQL mandatory for every Runtime installation.

## Decision

The decision is:

- Keep SQLite as a first-class Runtime persistence backend and preserve a low-friction standalone experience.
- Support PostgreSQL as an optional Runtime persistence backend selected explicitly through configuration.
- Do not make an engine migration mandatory as a deployment prerequisite. Under accepted ADR-0112, compatibility with the legacy Amaru Lite SQLite schema/data and in-place upgrade path is not guaranteed; any import/conversion utility is a separately scoped product capability.
- Define one language- and engine-neutral Runtime persistence semantic contract. SQLite and PostgreSQL adapters must preserve the same externally observable execution semantics, including:
  - atomic Execution/Step state transitions and corresponding operational events;
  - transactional outbox creation and durable delivery/replay;
  - command idempotency and deduplication;
  - Assignment/Lease ownership, expiry, fencing and stale-result rejection;
  - timer claiming, retry scheduling and timeout behavior;
  - crash recovery and the no-unsafe-replay rules from ADR-0042/0044;
  - concurrent local and remote Host activity within the supported deployment envelope.
- Validate both engines against the same conformance fixtures, failure-injection tests and semantic acceptance suite. Engine-specific SQL and concurrency mechanisms may differ internally, but must not create product-level behavioral divergence.
- Keep Runtime persistence private to Runtime. Platform and Runtime may use the same physical PostgreSQL server in a compact deployment only when explicitly configured, but must retain separate logical databases, roles, credentials, migrations and transaction boundaries. No shared tables or cross-product transactions.
- Keep standalone Runtime independent of Platform, Brain, Environment Workers and external message brokers regardless of the selected persistence engine.

## Consequences

- Runtime retains SQLite as a first-class standalone backend. Legacy Amaru Lite table layouts, migrations and on-disk compatibility are not guaranteed under ADR-0112.
- Operators can select PostgreSQL where their deployment and operational requirements justify it.
- Runtime implementation must test durable semantics against both adapters rather than assuming that PostgreSQL-specific locking or transaction behavior is the only valid implementation.
- Backup, restore, schema migration, concurrent access, WAL/checkpoint behavior, lease claiming and crash recovery require engine-specific validation.
- PostgreSQL-specific compact-install supervision remains relevant only when PostgreSQL is selected; it must not be imposed on SQLite deployments.

## Alternatives considered

- **PostgreSQL-only Runtime:** rejected because it would force a database service and migration onto the existing standalone Runtime product without a demonstrated requirement.
- **SQLite-only Runtime:** rejected because PostgreSQL remains a useful operator-selected option for deployments with different concurrency, operations or scale requirements.
- **Different semantics by engine or deployment mode:** rejected because it would make Runtime behavior depend on storage selection and undermine conformance, recovery and operational predictability.
- **Automatic migration from SQLite to PostgreSQL:** rejected; changing persistence engines is an explicit operator decision and must never happen implicitly during upgrade.

## Relationship to prior decisions

- **ADR-0087:** partially supersedes its PostgreSQL-only persistence-engine choice. Preserve Runtime ownership, durable state machine, transactional outbox, idempotency, timers, fencing, recovery and no-unsafe-replay semantics; use configurable SQLite/PostgreSQL persistence.
- **ADR-0042 and ADR-0044:** preserve their durability and restart invariants; adapt implementation-specific PostgreSQL language where it is interpreted as a universal Runtime requirement.
- **ADR-0015:** remains a Platform/compact-install PostgreSQL packaging decision where applicable. It does not make PostgreSQL mandatory for standalone Runtime.
- **ADR-0084:** unchanged; Platform remains a Rust modular monolith and does not absorb Runtime persistence or execution coordination.

## Required validation before implementation is considered ready

- Inventory and classify existing Amaru Light SQLite tables and migrations.
- Map ADR-0042/0044/0087 invariants to the current Runtime persistence implementation.
- Prove SQLite behavior under concurrent local/remote Host assignments, Lease fencing, timers, outbox replay and forced restart/crash scenarios.
- Implement and validate the PostgreSQL adapter against the same semantic suite.
- Document configuration, backup/restore, upgrade and any explicitly supported cross-engine migration.
- Verify that Runtime starts and executes standalone with SQLite and no Platform, Worker or external broker.

## Status and approval

Accepted by: Ricardo Lüders on 2026-12-20. SQLite is the first-class Runtime persistence backend; PostgreSQL is an optional operator-selected substitute. This ADR partially amends ADR-0087's PostgreSQL-only persistence-engine choice while preserving all accepted durability, transaction, outbox, idempotency, Lease/fencing, timer, recovery and no-unsafe-replay requirements. Acceptance records the architecture decision; implementation and cross-engine conformance validation remain outstanding.
