---
title: Greenfield rewrites do not inherit legacy compatibility obligations
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders
---

# 0112. Greenfield rewrites do not inherit legacy compatibility obligations

## Context

Amaru Platform and Amaru Brain have not had a public release. Amaru Lite is pre-1.0 and is targeting 0.2.0. The current repositories and Go implementations contain useful product discovery, operational evidence, historical decisions and migration references, but they are not immutable compatibility contracts for the target products.

The architecture has sometimes described the work as a migration or port and used terms such as "preserve", "compatibility inventory" and "reuse" too broadly. That language can accidentally turn incidental implementation details, unreleased APIs, storage layouts or repository structure into requirements. This is not the product decision.

Amaru Platform and Amaru Brain are intended to be rewritten. The existing implementation and repository may be retained as historical reference, selectively mined for behavior and lessons, or eventually replaced by new repositories. No repository continuity or backward compatibility with their unreleased implementations is required.

Amaru Lite is different: it is an existing pre-1.0 product whose useful behavior and user workflows should inform the Runtime direction. Minimizing unnecessary breakage is desirable, but it is a product preference rather than a compatibility guarantee. Breaking changes to Lite APIs, persisted data, configuration, CLI behavior or internal contracts are acceptable when they support a better target architecture. The product must communicate and test any migration path it chooses to offer; it is not required to provide a universal in-place upgrade.

## Decision

1. **Platform is a greenfield rewrite.**
   - Rebuild the target Platform around the accepted product boundaries, ADRs and target contracts.
   - Do not preserve legacy Go implementation structure, internal APIs, database schema, repository layout or unreleased external contracts merely for compatibility.
   - The existing repository is an architectural/product reference and may host documentation and contract assets during the transition; it is not a permanent implementation or repository constraint.
   - A new repository or repository restructuring is allowed when it improves ownership and delivery. Repository continuity is not a release requirement.

2. **Brain is a greenfield rewrite.**
   - Apply the same no-legacy-compatibility rule to Brain implementation, APIs, persistence and repository structure.
   - Brain's target authority remains advisory; it cannot authorize or execute work.

3. **Amaru Lite / Runtime uses selective, best-effort continuity.**
   - Use the current Lite product, workflows, user feedback and operational behavior as evidence for product requirements.
   - Prefer preserving valuable user-facing workflows and low-friction standalone operation when this does not compromise the target architecture.
   - Do not promise backward compatibility for APIs, configuration, CLI, database schema/data, plugins or internal contracts. Breaking changes are allowed before 1.0.
   - For each materially affected Lite capability, explicitly choose: preserve, adapt, replace, defer or remove. Provide a migration/conversion path only where its user value justifies the cost.
   - The compatibility inventory is a discovery and product-decision tool, not a requirement to preserve every inventoried behavior or data shape.

4. **Target architecture and accepted ADRs are the forward contract.**
   - New implementations conform to accepted target ADRs and versioned target contracts, not incidental behavior of the legacy Go code.
   - Historical implementations, repositories, APIs and schemas may be consulted for evidence, but must not silently override target decisions.
   - Compatibility between the new Platform, Runtime, Brain and other target products is governed by their explicit versioned contracts; this ADR does not weaken those target-to-target contracts.

5. **Do not confuse implementation freedom with architectural freedom.**
   - This decision does not change product ownership boundaries, Platform/Runtime authority separation, Podman-first container execution, SQLite as a first-class Runtime persistence option, or the accepted security, durability, Assignment, Lease, fencing and recovery semantics.
   - A rewrite may change code, repository, API or storage representation while preserving required externally observable target semantics.
   - Platform's accepted Rust decision remains as defined by ADR-0084. Runtime/Brain/Environment Host language choices remain subject to ADR-0104; this ADR does not decide their languages.

## Consequences

- Platform and Brain implementation plans must be written as greenfield implementation plans, not Go-to-Rust compatibility ports.
- The current Amaru repository can continue as the architecture/ADR/contracts coordination location during this transition, but the target implementation may live elsewhere.
- Amaru Lite's inventory must capture actual workflows, data and contracts so the team can make deliberate keep/adapt/replace/defer/remove decisions. It must not use "preserve" as the default.
- Runtime persistence must keep SQLite as a first-class backend under ADR-0108, but need not preserve the legacy Lite schema or guarantee in-place database compatibility. Any import/conversion utility is an explicit, scoped product decision.
- Tests should prioritize target behavior, security, durability and cross-product contract conformance. Legacy parity tests are required only for behaviors explicitly selected for continuity.
- Release/versioning policy must describe breaking changes honestly; Platform and Brain have no existing public release compatibility promises, and Lite remains pre-1.0.

## Relationship to existing ADRs

- **ADR-0084:** unchanged; Platform's Rust implementation decision remains accepted.
- **ADR-0104:** unchanged; this ADR does not choose Runtime/Brain/Host implementation languages.
- **ADR-0108:** partially amended. SQLite remains first-class and PostgreSQL optional, but preserving the legacy Lite SQLite schema/path or guaranteeing in-place data compatibility is not required.
- **ADR-0109:** partially amended. Runtime remains standalone and Podman-first, but current repository placement and preservation of every Lite API/configuration/data behavior are not permanent constraints.
- **ADR-0077–0106:** target product boundaries, security, authority, durability and inter-product contracts remain in force. This ADR removes legacy implementation compatibility obligations; it does not waive target architecture conformance.

## Out of scope

- Choosing the final repository topology or when repositories are split.
- Choosing Runtime/Brain/Environment Host implementation languages.
- Defining the exact Lite migration/import utility or deprecation policy.
- Changing the target Platform↔Runtime, Runtime↔Worker or Brain advisory contracts.
