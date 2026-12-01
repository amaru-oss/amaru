---
title: Serve the compact Platform with amaru serve from one composition root
status: accepted
date: 2026-11-30
deciders: Ricardo Lüders
---

# 0073. Serve the compact Platform with `amaru serve` from one composition root

## Context

[#18](https://github.com/rluders/amaru/issues/18) (WP-M3-06) requires contract and Host/Origin/CSRF security tests **against the running server**. At integration commit `eb77e9c` (2026-11-30) no running server exists:

- Verified: `httpapi.ProductHandler` assembles every served route ([#488](https://github.com/rluders/amaru/pull/488)), and `Recovery` now wires the PostgreSQL Policy stores ([#490](https://github.com/rluders/amaru/pull/490)). Both are composed only by PostgreSQL-tagged tests (`product_pg_linux_test.go`, `recovery_policy_pg_test.go`).
- Verified: the only `main` package is `services/platform/cmd/amaru`, which implements the client command `amaru open` ([ADR-0061](0061-local-browser-authentication-wire-contract.md)). It requires an Instance that is already running and owns `SIGINT` through `signal.NotifyContext`.
- Verified: `platform.Lifecycle.Run` wraps Lane, which owns process signals ([ADR-0068](0068-platform-process-readiness-and-bounded-shutdown.md)). The owners exist: `Storage`, `Schema`, `Recovery`, `Session`, `EmbeddedWorker`, `HTTP`. Messaging (NATS/outbox), background consumers and the bundled PostgreSQL child owner do not.
- Verified: `attach.Attacher` is the production `ports.ProjectInspector` (hardened read-only Git). The PostgreSQL product test uses a fake clone map instead.
- Verified: no production Provider or Step runner exists for the embedded Worker yet. Provider selection is WP-M3-05 ([#17](https://github.com/rluders/amaru/issues/17)).

Accepted decisions that already bind the entrypoint:

- One Platform binary; the Worker is a subcommand of it ([DEPLOYMENT](../DEPLOYMENT.md)); compact installs are one binary with bundled PostgreSQL ([ADR-0015](0015-postgresql-is-the-only-database-bundled-in-compact-installs.md), [ADR-0023](0023-self-hosted-oci-image-atlas-migrations-operator-owned-backup.md)).
- Bundled and slim flavors share one binary. An explicitly configured connection string always wins. Without the bundle, the Platform refuses to start with an error that names the missing setting ([ADR-0045](0045-compact-installs-have-a-bundled-and-a-slim-flavor-on-one-engine.md)).
- Stage order, readiness barriers, 60 s startup and 30 s shutdown defaults, Lane as sole signal owner, and "the table specifies the required end state, not existing composition" ([ADR-0068](0068-platform-process-readiness-and-bounded-shutdown.md)).
- The discovery location is fixed per user, with no Amaru path override in M3 ([ADR-0072](0072-compact-linux-discovery-uses-one-per-user-state-directory.md)).

Not decided anywhere: the command that starts the Platform, how the connection string is supplied, and whether a composition that lacks some ADR-0068 stages may run before they exist.

## Decision

**Accepted by the product owner on 2026-11-30.**

1. **Command.** The Platform runs in the foreground as `amaru serve`, a subcommand of the existing `services/platform/cmd/amaru` binary. It takes no flags or arguments in M3; anything extra is a usage error (exit 2). It does not daemonize or detach. `amaru open` is unchanged and stays a client.
2. **One composition root.** `services/platform/internal/platform` exposes one function that builds the compact process. It wires concrete owners directly, in ADR-0068 stage order, and returns them for `Lifecycle.Run`. The entrypoint and the PostgreSQL-tagged integration tests call this same function. No dependency injection framework is added.
3. **Signals and exit.** For `serve`, Lane owns `SIGINT`/`SIGTERM` through `Lifecycle.Run`, and the command adds no second signal handler. Exit 0 follows only a clean signal shutdown. Any startup, essential-loop, cleanup or timeout failure exits 1. The entrypoint prints a safe, static diagnostic and never prints Lane's error, a panic value or a stack.
4. **Storage source.** The connection string comes from one environment variable, `AMARU_DATABASE_URL`, read once at startup.
   - It is never logged, echoed, written to discovery or returned by an API.
   - When it is set, Storage uses it and never stops that server.
   - When it is unset and a bundled PostgreSQL is present, Storage starts the bundled child. That owner is follow-up work under #18 (ADR-0068 stage 1).
   - When it is unset and no bundle is present (today's case), `serve` refuses to start, names `AMARU_DATABASE_URL`, and exits 1.
   - PostgreSQL below 16 is refused, as today.
5. **Incremental composition.** `serve` may run before every ADR-0068 owner exists.
   - It composes only owners that are implemented: Storage (external connection), Schema, Recovery and HTTP with discovery.
   - It never registers a placeholder or fake owner.
   - Each missing owner (bundled PostgreSQL child, Messaging, background consumers, Execution once a production runner exists) joins in its ADR-0068 stage, without changing the command or its exit contract.
   - Until the ADR-0068 table is complete, docs and records describe `serve` as **not production-ready**. `/v1/health` keeps its contract and does not report this.
   - Without an Execution stage, Steps accepted over the API stay queued. That is recorded, not hidden.
6. **Wiring.**
   - The product handler gets the real `attach.Attacher` as its Project inspector.
   - Operational logs are written as JSON lines to stderr through the existing `operational` logger. The lifecycle diagnostics channel drains into it.
   - `Version` is the main module version from Go build info, or `devel` when it has none.
   - `InstanceID` is a random identifier created at each process start. It is used only for log correlation and is not persisted.
   - Startup and shutdown budgets are the ADR-0068 defaults, as constants, not settings.
7. **Platforms.** `amaru serve` is supported on Linux in M3. On other operating systems the command exists, exits 1 with a static "not supported on this platform" message, and still compiles under `make platform-test` vet.

## Consequences

- #18 gets a real process for its running-server acceptance, and the same root is exercised by tests, so the test composition cannot drift from the product.
- `AMARU_DATABASE_URL` becomes a documented operator setting (README, DEPLOYMENT). Renaming it later is a breaking change once released, which is allowed before v1.0 under rule 10 of AGENTS.md.
- A secret in the environment is visible to same-user processes through `/proc/<pid>/environ`. That matches the compact trust boundary (one OS user), but Server and Cloud must document it. A file-based secret can be added later without changing the precedence rules.
- Follow-up work, all under #18 before any production-ready claim:
  - the bundled PostgreSQL child owner, with startup lock, pinned binaries and owner-death protection;
  - the NATS/outbox Messaging and background stages;
  - the Execution stage once #17 provides a runner;
  - Linux tests for signal exit codes, a missing connection string, and an unreachable database.
- Revisit if a second required setting appears, which would argue for a configuration file; if Server/Cloud need the same command with different defaults; or if the Worker subcommand needs shared flags.

## Alternatives considered

- **A separate `amaru-platform` binary:** contradicts the one-binary compact install in ADR-0023 and DEPLOYMENT.
- **Making `serve` the default command:** an accidental bare `amaru` would start a server and bind a port. An explicit verb is clearer next to `open` and the planned `worker`.
- **A `--database-url` flag:** puts the secret in `ps` output and shell history, and ADR-0068 keeps composition settings out of public flags.
- **A configuration file under `$XDG_CONFIG_HOME/amaru`:** needs a format, permission checks and a location decision for one value. It is deferred until a second setting exists.
- **Waiting for every ADR-0068 owner before any entrypoint:** blocks #18 acceptance on infrastructure (#17, NATS, bundled PostgreSQL), while the stage table already allows owners to be added in order. ADR-0068 is still honored, because nothing is called production-ready early.
- **Registering stub Messaging or Execution owners:** violates hard rule 5 (no fake implementations).

## Approval

Proposed by: Claude Code (Opus 5.5). Approved by: Ricardo Lüders on 2026-11-30 in the #18 continuation conversation ("accept ADR-0073"), recorded in PR #491.
