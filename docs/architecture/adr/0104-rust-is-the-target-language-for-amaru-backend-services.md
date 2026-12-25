---
title: Rust is the target implementation language for Amaru backend services
status: accepted
date: 2026-12-21
deciders: Ricardo Lüders
---

# 0104. Rust is the target implementation language for Amaru backend services

## Context

The ecosystem separates Platform, Runtime and Brain into independently owned products/services. Runtime continues the Amaru Light product in its own repository and preserves its standalone deployment forms. Platform and Brain have their own service and repository boundaries. These boundaries must not be confused with implementation language or repository topology.

The historical Amaru implementation contains substantial Go code. It remains valuable evidence for domain behavior, invariants, operational semantics, migration provenance and compatibility, but it is not the target backend implementation. Accepted ADR-0084 defines Rust modular-monolith architecture specifically for Platform; it does not define the internal architecture of Runtime or Brain.

The web experience already uses TypeScript/React, shadcn/ui and Tailwind CSS. Rewriting backend services does not justify replacing that client stack.

## Decision

The target implementation language for Amaru-owned backend services and daemon/agent components is **Rust**. This applies to Platform, Runtime, Brain and Amaru-owned Environment Host backend components.

This is a language baseline, not a topology decision:
- Platform, Runtime and Brain retain independent product ownership, authority, persistence and lifecycle boundaries.
- ADR-0084's modular-monolith constraints apply to Platform only. Runtime and Brain define their own internal architectures.
- Runtime remains independently runnable and does not require Platform or Brain to start or execute work.
- Co-location or common supervision does not merge processes, domain models, private databases or authority.
- Third-party Agent implementations, plugins and user-provided tools are not required to use Rust.

The web/client stack remains TypeScript/React with shadcn/ui and Tailwind CSS. Contract definitions remain language-neutral, not Rust-specific.

## Migration and compatibility

The Go implementation is a behavioral/domain reference, not a package tree to port mechanically. For each capability:
1. identify its owning product and authoritative state;
2. extract externally observable behavior, invariants, failure/recovery semantics and security properties;
3. identify canonical API, event, persistence and protocol contracts;
4. implement in Rust behind those contracts;
5. prove compatibility through shared fixtures, semantic conformance and migration tests before replacing the legacy implementation.

Preserve the target requirements of standalone Runtime operation, SQLite as a first-class persistence backend, Podman-first container execution and the accepted durability/security semantics. Under ADR-0112, legacy Lite APIs, event formats, configuration, persisted data and CLI behavior are not compatibility obligations; select continuity capability by capability. Platform and Runtime private persistence remain separate even if they share a physical database server.

Go-only implementation tests may remain temporarily as legacy behavioral references. They are not the permanent backend conformance target. Shared fixtures and language-neutral schemas remain canonical; Rust and TypeScript consumers validate against them.

## Consequences

- Rust is the default for new Amaru-owned backend implementation.
- Framework, async runtime, HTTP framework, database drivers, ORM/query strategy, migration tooling and workspace layout remain separate evidence-based decisions.
- The rewrite proceeds incrementally by product and capability, with contract and behavior gates.
- Go implementation/tooling must be explicitly replaced or retired rather than accidentally becoming permanent mixed-language ownership.

## Alternatives considered

- **Keep Go as the long-term Platform implementation and use Rust only for new services:** rejected; the target is a backend rewrite.
- **Use one shared Rust monolith for Platform, Runtime and Brain:** rejected; language does not change product/service boundaries.
- **Translate Go packages one-for-one into Rust crates:** rejected; legacy package boundaries may encode obsolete ownership.
- **Make contracts Rust-specific:** rejected; TypeScript clients and heterogeneous peers need language-neutral contracts.

## Status and approval

Accepted by: Ricardo Lüders on 2026-12-21 under the delegated architecture process. This decision selects Rust for Amaru-owned backend services; it does not merge product boundaries or make legacy compatibility a prerequisite. Target contracts and semantic conformance remain mandatory.
