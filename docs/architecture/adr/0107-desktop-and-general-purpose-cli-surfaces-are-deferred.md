---
title: Desktop and general-purpose CLI clients are deferred product surfaces
status: accepted
date: 2026-12-21
deciders: Ricardo Lüders
---

# 0107. Desktop and general-purpose CLI clients are deferred product surfaces

## Context

ADR-0003 establishes that desktop is a client and does not own authoritative execution state. ADR-0010 selects a Web UI as the first-party Local MVP client. ADR-0018 records a Tauri v2 desktop-shell direction and an M8 delivery plan.

The current product direction confirms the Web UI as the present client surface, using TypeScript/React, shadcn/ui and Tailwind CSS. A Tauri/Rust desktop client may be useful later, and a CLI may also be useful for a concrete operator/developer workflow, but neither is a current delivery requirement.

Runtime standalone, headless and Runtime Console deployment forms are not desktop or CLI products; they remain Runtime deployment/operation forms. Existing lifecycle/operator commands required to install, inspect or operate a product are not automatically removed by deferring a general-purpose CLI client.

## Decision

- Continue with the Web UI as the current first-party application experience, using TypeScript/React, shadcn/ui and Tailwind CSS.
- Do not include a Tauri desktop shell, desktop sidecar packaging, updater, code-signing pipeline or native desktop feature work in current delivery scope.
- Retain ADR-0018's Tauri v2 evaluation as a candidate for a future desktop decision; its previous M8 schedule is not a current commitment.
- Do not create a general-purpose CLI client as a current product requirement. Add CLI capabilities only when a specific operator/developer use case justifies them.
- Preserve necessary lifecycle and administrative commands that are part of existing deployment/operational contracts; this defers a CLI product surface, not every command-line executable.
- If desktop or a broader CLI client is approved later, create a focused decision covering supported workflows, distribution, authentication, updates, platform support and Web compatibility.

## Consequences

- Current work remains focused on Web UI and product APIs.
- Tauri remains a viable future option without immediate desktop build/release complexity.
- CLI design is driven by concrete workflows rather than speculative product parity.

## Alternatives considered

- **Implement Tauri now because ADR-0018 previously scheduled it for M8:** rejected; current product direction does not require desktop delivery now.
- **Create a general-purpose CLI alongside the Web UI:** deferred until a concrete workflow justifies it.
- **Remove all CLI/command-line support:** rejected; existing lifecycle and operational commands may remain necessary.

## Status and approval

Accepted by: Ricardo Lüders on 2026-12-21 under the delegated architecture process. This decision supersedes ADR-0018's previous desktop delivery timing; Tauri remains a future candidate, not a current milestone.
