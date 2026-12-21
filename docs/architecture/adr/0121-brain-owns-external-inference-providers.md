---
title: Brain owns external inference providers; Runtime consumes advisory decisions
status: accepted
date: 2026-12-20
deciders: Ricardo Lüders (standing delegation)
---

# 0121. Brain owns external inference providers; Runtime consumes advisory decisions

## Context

Amaru Light's Semantic Decision Layer (#249) originally proposed integrating JEV directly as a Runtime provider. The Amaru ecosystem now defines Brain as an independently deployable advisory service (#590), while Runtime remains the authoritative owner of workflow, scheduling, Execution/Step lifecycle, Assignment/Lease, authorization enforcement and side effects.

Keeping JEV as a direct Runtime integration would duplicate provider management, credential handling, inference caching, privacy controls and evaluation across two services. It would also blur the boundary between advisory intelligence and authoritative execution.

The product owner delegated resolution of remaining architecture decisions to the reviewer in the 2026-12-20 project conversation, explicitly stating that decisions should be analyzed and made without waiting for further approval.

## Decision

1. **Brain owns external inference providers.** JEV and any future hosted/model provider are integrated inside Brain behind Brain's provider abstraction. JEV adoption remains optional and must pass the evaluation, privacy, cost, reliability and security gates in Amaru Light #336 and Amaru #594.
2. **Runtime consumes Brain's versioned advisory API, never JEV directly.** Runtime owns bounded request construction, response validation, policy/threshold enforcement, deterministic fallback and recording the accepted/rejected recommendation and applied effect. Runtime does not store JEV credentials or call JEV endpoints.
3. **Brain is advisory and has no operational authority.** Brain/JEV cannot authorize, schedule, dispatch, execute, approve, transition workflow state, skip checks, widen capabilities, mutate Platform/Runtime stores or perform product side effects.
4. **Recommendations are untrusted input.** Every response must be typed, bounded and carry confidence/provenance. Runtime and Platform independently enforce their own authorization, validation, hard limits and policy. Unknown, malformed, stale, low-confidence or unauthorized recommendations are rejected.
5. **Fallback is deterministic and local.** If Brain is disabled, unavailable, slow, rate-limited, malformed or below threshold, Runtime uses its existing deterministic behavior. Do not silently fall back to an external provider or invoke the local Triage agent. Triage remains a separate, explicitly configured local assessor.
6. **Provider provenance is not provider ownership.** Runtime may record Brain's provider/model/version as provenance metadata, but its decision source is Brain. JEV is not a Runtime EffortSource or direct integration. The local Triage assessor remains a separate source.
7. **Persistence remains private.** Runtime records the advisory response/reference and the decision/effect it applied. Brain owns provider execution and any provider-level cache. No shared database, cache, credential store or cross-service transaction is introduced.
8. **Brain remains optional.** Runtime and Platform must continue core operation without Brain/JEV. No release of standalone Runtime depends on Brain availability.

## Consequences

- Amaru Light #249/#337 define the Runtime-side advisory consumer and deterministic application boundary.
- Contracts M0 (#588) owns the versioned Brain advisory request/response schema; Brain #590 implements the service/provider side, and Runtime #249/#337 consumes that contract.
- Amaru Light #336 evaluates use cases and providers; Amaru #594 owns optional JEV integration inside Brain.
- Amaru Light #338 (direct Runtime JEV provider) is superseded and must not be reopened.
- Brain B1–B3 own provider abstraction, JEV evaluation/integration, privacy, provenance, cost/latency and provider health.
- Runtime R1–R4 own the consumer contract, per-turn snapshot, fallback and persistence of applied decisions.
- Integration I4 validates Brain advice without granting Brain execution authority.

## Alternatives considered

- **Direct JEV integration in Runtime:** rejected because it duplicates provider credentials, caching, privacy and reliability handling and couples Runtime to a vendor.
- **Brain as mandatory for Runtime:** rejected because standalone Runtime must execute without Brain or an external provider.
- **Brain may mutate Runtime/Platform state:** rejected because it collapses advisory intelligence into an authority-bearing control plane.
- **Automatically fall back from Brain to Triage:** rejected because it silently changes cost, latency and semantics. Triage is available only when explicitly configured; deterministic behavior is the default fallback.

## Approval

Accepted under the product owner's standing delegation recorded in the 2026-12-20 project conversation: the reviewer was instructed to analyze and resolve open decisions without waiting for additional approval.
