---
title: Authored binary assets remain outside the initial generated Artifact lifecycle
status: accepted
date: 2026-12-21
deciders: Ricardo Lüders
---

# 0118. Authored binary assets remain outside the initial generated Artifact lifecycle

## Context

The existing Artifact domain is designed around immutable outputs produced by Executions and Steps. Human-authored engine assets, source art, audio, textures and collaborative editing have different ownership, history and conflict semantics. Treating all binary files as generated Artifacts would fabricate Execution provenance and create an incomplete collaboration model.

## Decision

- The initial implementation does not create a general Asset Library, collaborative binary editing service, asset leases/locks or automatic promotion of generated Artifacts into authored asset history.
- Git-managed source and project definitions retain Git revision, branch, merge and review semantics. Generated Execution outputs remain in the Artifact domain under ADR-0017 with immutable version, digest and producing Execution/Step provenance.
- Human-authored assets may be referenced as pinned external or repository-managed inputs where the current workflow supports it, but their authoritative lifecycle is not inferred from file extension, storage backend or workspace path.
- Engine workspace hydration must use an explicit project manifest and bounded mounts. It must not overwrite dirty local files or write changes back automatically.
- A future Asset Library decision requires representative workflows for human check-in, two-editor conflicts, disconnected editing, reproducible engine hydration and promotion of generated output. It must define identity, revision history, access, collaboration and retention separately from generated Artifacts.

## Consequences

Q70 is deferred from the core implementation readiness gate. It must be revisited before delivering a first-class collaborative authored-asset workflow, but does not block Platform, Runtime, Brain or Contracts foundations.

## Approval

Accepted by: Ricardo Lüders on 2026-12-21 under the delegated architecture process.
