---
title: Use SQLx migrations with service-private histories for Platform and Runtime
status: accepted
date: 2026-12-21
deciders: Ricardo Lüders (standing delegation)
---

# 0120. Use SQLx migrations with service-private histories for Platform and Runtime

## Context

Accepted ADR-0104 selects Rust for Amaru backend services. Platform owns PostgreSQL persistence under ADR-0084; Runtime uses SQLite first-class and PostgreSQL as an optional backend under ADR-0108. Historical ADR-0051 selects the Go Goose library and an embedded migration directory with a SHA-256 manifest. The Go-specific runner must not become a runtime dependency of the Rust services.

Platform and Runtime are independent services with separate persistence ownership. They need the same migration integrity properties, but not a shared schema, database, migration history or execution lifecycle.

## Decision

1. **Use SQLx's migration subsystem (`sqlx::migrate`) for Platform and Runtime.** Use embedded migrations in the service binary (`migrate!`/static Migrator) for production deployments. SQLx is selected because it supports PostgreSQL and SQLite directly, integrates with the SQLx connection/pool stack, validates previously applied migration sources, and provides migration locking by default.
2. **Keep migration assets and history service-private.** Platform owns its PostgreSQL migration directory and history table. Runtime owns its own migration directory/history for SQLite and, if enabled, PostgreSQL. No shared migration runner, migration table, database, credential or schema is introduced.
3. **Runtime may maintain backend-specific migration sets.** SQLite and PostgreSQL need not use identical SQL. They must produce the same documented semantic persistence model and pass the same adapter/conformance suite. Do not hide dialect differences behind a lowest-common-denominator schema.
4. **Preserve migration integrity.** Applied migration files are immutable; SQLx checksum/source validation must fail closed on changed or missing applied migrations. Keep migration locking enabled. Add CI for ordering, duplicate versions, checksum drift and backend-specific migration coverage.
5. **Apply migrations before readiness.** A service must not accept work until its own schema is at a supported version. Fail clearly on newer/incompatible schemas; serialize concurrent migration attempts; emit actionable diagnostics without logging secrets.
6. **Do not run automatic destructive downgrades in production.** Recovery uses backups and forward corrective migrations. Any rollback requires an explicit operator procedure and service-specific evidence.
7. **Do not require Go Goose in Rust service binaries.** Existing Goose migration history remains historical evidence; no mechanical migration or schema compatibility is implied by ADR-0112.

This ADR applies to Platform and Runtime only. Brain and Environment Host may choose their own persistence/migration strategy when their storage requirements are defined; they do not inherit a shared migration dependency.

## Consequences

- Platform and Runtime may use the same Rust migration library without sharing data ownership or deployment lifecycle.
- Platform compact installs continue to manage PostgreSQL as a Platform concern.
- Standalone Runtime initializes and upgrades its own SQLite database without Platform, a broker or a separate migration service.
- Runtime's optional PostgreSQL adapter uses a separate Runtime-owned database/history and passes the same semantic persistence/recovery tests.
- Migration histories are independently versioned and released with their owning service.
- ADR-0051's integrity goals (ordered, embedded, immutable, checksummed migrations) are preserved; its Go Goose runner is superseded for Rust Platform/Runtime.

## Alternatives considered

- **Go Goose library/CLI:** rejected for Rust services because it introduces a Go runtime/tooling dependency and does not integrate with the Rust database pools.
- **Refinery:** viable and supports embedded migrations for PostgreSQL and rusqlite, but would add a separate migration abstraction/driver integration where SQLx is already the selected database stack. Reconsider only if a concrete SQLx migration limitation is demonstrated.
- **A shared cross-product migration service or database:** rejected because it couples independent service releases and violates private persistence ownership.
- **Manual startup SQL:** rejected because it weakens ordering, applied-history integrity, locking and reproducible deployment behavior.

## References

- SQLx supports PostgreSQL and SQLite and provides the migration subsystem: https://github.com/transact-rs/sqlx
- SQLx Migrator embeds/resolves migrations, validates previously applied sources and locks by default: https://docs.rs/sqlx/latest/sqlx/migrate/struct.Migrator.html
- Refinery's supported drivers and embedded migration approach: https://docs.rs/refinery/latest/refinery/

## Approval

Accepted under the product owner's standing delegation recorded in the 2026-12-20 project conversation: the reviewer was instructed to analyze and resolve open decisions without waiting for additional approval.
