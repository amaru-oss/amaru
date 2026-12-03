---
title: Agent Steps run through the agent.run Capability, bound at Submit and executed by a Worker Runner that calls the agent Providers
status: accepted
date: 2026-12-03
deciders: Ricardo Lüders
---

# 0082. Agent Steps run through the agent.run Capability, bound at Submit and executed by a Worker Runner that calls the agent Providers

## Context
Issue #127 (CAP-002) asks for agent Steps to run through the agent Providers. Facts below were read on `feat/17-wp-m3-05-providers-and-context` at `64dcee9` (2026-12-03); paths are relative to `services/platform/internal/`.

- **The Providers exist; nothing calls them.** [ADR-0078](0078-adapt-the-prototype-claude-agent-provider-into-the-worker-providers.md), [ADR-0079](0079-adapt-the-prototype-codex-agent-provider-into-the-worker-providers.md), [ADR-0080](0080-adapt-the-prototype-opencode-agent-provider-into-the-worker-providers.md) and [ADR-0081](0081-agent-cli-state-and-nested-sandboxes-under-worker-confinement.md) adapted Claude, Codex and OpenCode behind `ports.AgentProvider` (`ports/agent_provider.go`): `Start(ctx, AgentRequest, AgentSink) (AgentRun, error)`. `AgentRequest` carries `Instructions`, `Prompt`, `Model`, `Worktree`, `ScratchDir`, `WorktreeWrite`, `WorktreeCommands` and `MCPServers`. `AgentResult` carries outcome, error code, redacted detail, `Usage` and the `Confinement` the OS layer applied. `Start` returns `*AgentRefusal{Provider, Reason, Detail}` (reasons `confinement.*`) for a request it cannot enforce. ADR-0078 defers the agent Capability id to #127.
- **Context assembly exists; nothing calls it.** `domain.AssembleContext` (`domain/context.go`) is pure and produces an `amaru-context/1` document and hash. `Coordinator.AssembleContext` (`coordinator/context.go`) stores one `StepContext` per Step while it is `queued` or `awaiting_approval`.
- **Agent snapshots exist; only tests bind them.** `domain.ResolvedAgent` (`domain/agent_snapshot.go`) holds the Provider id, the `Resolution` (preference, fallback, default; #112), `ToolIsolation`, `WorktreeWrite`, `WorktreeCommands`, model, instructions and Skills. `StepExecution.BindAgent` is called by tests only.
- **Worktrees exist, keyed by Work Item.** `provider/worktree` offers `Prepare(ctx, key, branch)`, `Dir(ws)` and `Confinement(ctx, ws)`. `domain.Execution` has `ProjectID` and `EnvironmentID` but **no Work Item reference**, so a Step cannot find its Worktree today.
- **The Worker has no production Runner.** `worker/embedded.Worker` takes one `Runner` (`Run(ctx, ports.Assignment) Outcome`) and does not dispatch on `Assignment.Capability`. The compact composition root ([ADR-0073](0073-serve-the-compact-platform-from-one-composition-root.md), `platform/compact.go`) builds no Worker.
- **The Assignment carries no agent data.** `ports.Assignment` and the Worker protocol message (`packages/contracts/proto/amaru/worker/v1/worker.proto`, [ADR-0029](0029-worker-protocol-over-websocket-and-protobuf.md)) carry ids, Capability, `InputsJSON`, deadline, Lease and idempotency fields; `ResultOutcome` is succeeded, failed or cancelled.
- **Agent steps are refused at Submit.** `domain.WorkflowStep.Capability` is allowed only on `tool` and `system` steps; `coordinator/command.go` rejects any step without a Capability ("names no capability and cannot run yet"). The catalog (`domain/catalog.json`) has no agent Capability.
- **Refusal has a state but not a path from the Worker.** `StepRefused` exists and contracts already carry it with a reason (`packages/contracts/schemas/StepState.json`), but the transition table allows it only from `pending` (`domain/step.go`). There is no `step.refused` Event kind (`domain/execution_event.go`).
- **The HTTP Execution mapper rejects agent snapshots** (`adapter/httpapi/executions.go`, `wireStepExecution`); recorded as a #124 gap in the [ART-002 record](../../validation/m3/2026-12-01-linux-art-002-evidence-api.md).
- **Overlapping issues.** #112 (AGT-002, Provider preference and resolution), #113 (AGT-003, tool scope, hermetic runs: `ambient` to `strict`), #190 (POL-006, refusal recorded with an Event; blocked by #127 and #113), #163 (POL-007 secrets), #189 (POL-005 worktree command sandbox). Owner decision of 2026-12-01 recorded in ADR-0079 and ADR-0080: an `ambient` Provider may run Steps without MCP or worktree commands, with `ambient` shown.
- **Accepted boundaries** ([AGENTS.md](../../../AGENTS.md), [ARCHITECTURE](../ARCHITECTURE.md)): Workflows reference Capabilities, never vendors; Workers hold no authoritative state; [ADR-0035](0035-agents-run-beside-environment-hosted-tools.md) runs agents on the Worker.

Assumption, not verified: one Worktree per Work Item is the right sharing unit for consecutive agent Steps of one Execution. ADR-0076 links Work Items and Workflows; whether every agent Execution has a Work Item is open (decision 4).

## Decision
1. **Capability.** The catalog gains `agent.run` (inputs: none beyond the Step's prompt; outputs: the Worktree change set and the agent's final text). A Workflow `agent` step never names it: when the Coordinator builds a Step from an `agent` Workflow step, it sets `Capability = agent.run`. No vendor name appears in Workflows or in the Capability.
2. **Binding at Submit (Platform side).** For each `agent` step the Coordinator, inside the Submit transaction:
   1. resolves the Agent (by `AgentID`, or `TeamID` plus `Role`) to an `AgentVersion`;
   2. chooses the Provider through a `ProviderResolver` port and records `Resolution`. This ADR fixes the seam only; the rules (preference order, fallback, default, availability) are #112. Until #112 lands the resolver takes the first available entry of `ProviderPreference` and records `preference`;
   3. calls `BindAgent` with the snapshot, including the Provider's `ToolIsolation` (`ambient` for all three today);
   4. checks the request against the chosen Provider's declared limits (decision 6) and refuses before queueing when they cannot be met;
   5. assembles and stores the `StepContext` (Agent instructions, Skills, knowledge, and the Work Item's intent when the Execution has one) through `Coordinator.AssembleContext`. That call today accepts only `queued` or `awaiting_approval` Steps; it is widened to `pending`, so the context is fixed before the Step is queued, and a Skill that may not be used (`*domain.SkillError`) refuses the Step through `pending → refused` instead of failing the Submit.
   The snapshot and the context are written once and never change for the Step; every attempt uses them.
   `agent.run` is declared **not idempotent**: a lost Lease or a restart moves the Step to `interrupted` ([ADR-0042](0042-durable-execution-with-explicit-restart-semantics.md)), and a human or Policy rule resumes or cancels it; the Worktree is not reset automatically.
3. **Assignment payload.** The Worker protocol `Assignment` gains one optional message, `AgentTask`, set only for `agent.run`:
   `provider_id`, `model`, `prompt`, `context_document`, `context_hash`, `worktree_write`, `worktree_commands`, `mcp_servers`, `worktree_key`, `worktree_branch`.
   It is copied from the Step's snapshot and stored context when the Lease is granted; the Worker treats it as input only and stores nothing beyond the attempt. The change is additive in `amaru.worker.v1`, with fixtures, and needs no compatibility path (rule 10, pre-v1.0). `InputsJSON` is not used for it, because these fields are typed and policy-relevant.
4. **Worktree key.** `domain.Execution` gains an optional, immutable `WorkItemID` (the Work Item's ULID, as the contract's `Execution.workItemId`), set when the Execution is started for a Work Item. The agent Worktree key is the `WorkItemID`; when it is empty, the key is the Execution id, and the branch is `amaru/<key>`. Both must pass `domain.Workspace.Validate` (key up to 64 letters, digits, `_` or `-`); an Execution id that does not is a Submit error. Consecutive agent Steps of one Execution share the Worktree; the Worktree is not removed when the Step ends. The Coordinator checks at Lease grant that no `agent.run` Step with `worktree_write` is leased or running on the same Worktree key as another Step; read-only Steps may overlap. The Worktree on the Worker host is work in progress, not authoritative state: the branch and the recorded result are the record.
5. **Worker Runner.** A new package `worker/agentrun` implements `embedded.Runner` for `agent.run`, and `embedded.Worker` gains a Capability-to-Runner map (an unknown Capability fails the attempt with `capability_unsupported`). Per attempt the Runner:
   1. prepares the Worktree (`worktree.Prepare`, then `Dir`);
   2. creates the per-attempt scratch directory and removes it when the attempt ends (ADR-0081);
   3. builds `ports.AgentRequest` from `AgentTask`: `Instructions` is the context document, which already contains the Agent instructions (`domain.AssembleContext`); `Prompt` is the step prompt. Instructions are not sent twice;
   4. picks the Provider by `provider_id` from the Providers registered in the Worker; a missing Provider fails the attempt with `provider_unavailable`;
   5. calls `Start`, forwards `AgentSink` output as attempt output, honours cancel and deadline through the existing Worker handling, and calls `Wait`;
   6. maps `AgentResult` to `embedded.Outcome`: outcome, error code and redacted detail as returned; `Usage` unchanged; the applied `Confinement` is recorded with the result as evidence.
6. **Refusals (POL-006).** A refusal is found as early as possible and always recorded as `refused` with a reason, never as `failed`.
   - Each Provider declares what it cannot enforce (today: MCP and worktree commands for all three; worktree writes and every command for Codex, ADR-0079 and ADR-0081). The Coordinator checks the snapshot against this at Submit (decision 2.4) and uses the existing `pending → refused` transition.
   - A `*AgentRefusal` returned on the Worker (for example, Landlock unavailable on that host: `confinement.unavailable`) is reported with a new `ResultOutcome` value `REFUSED` and the reason as error code. The Step state machine gains `running → refused`, and a `step.refused` Execution Event is added. These changes are specified here; they are implemented under #190, and until then a Worker-side refusal is reported as `failed` with the refusal reason as error code.
7. **Isolation stays `ambient`.** This ADR does not change tool scope: no MCP servers and no worktree commands are passed to agent Steps; every run is recorded `ambient`. Per-Step configuration isolation and `strict` are #113.
8. **Composition.** `platform/compact.go` builds the embedded Worker with the `agentrun` Runner and the three Providers (ADR-0073). The Platform still holds all state; the Runner reaches the Platform only through the Worker session.
9. **Out of scope.** Secrets and credentialed models (#163), the worktree command sandbox (#189), Provider health and discovery (#131), external Provider protocol (#128). Lifting the HTTP mapper's agent-snapshot rejection stays with the #124 gap on #19; agent Executions are not visible through `GET /executions` until then.
10. **Delivery.** After acceptance, #127 lands in this order, each slice with fake-Provider tests and `make check`:
    1. catalog entry, resolver seam, binding and context at Submit;
    2. `AgentTask` contract and fixtures, `Execution.WorkItemID`, Runner, Capability dispatch;
    3. compact wiring and a rerun of the real-CLI record through `amaru serve`.
    The refusal outcome, transition and Event (decision 6, second bullet) land with #190.

## Consequences
- An agent Workflow step can run end to end on one host; #154 and #125 can proceed.
- The Worker protocol grows an agent-specific message. A remote Worker (ADR-0024) receives instructions and context in the Assignment; they are already Platform data, but the Assignment becomes larger (context up to 4 MiB).
- The context document travels in the Assignment. It is built from Agent instructions, Skills and knowledge, which are not secrets; anything secret stays out of it until #163 defines a secrets path.
- Only the embedded Worker can prepare a Worktree today. A remote Worker (ADR-0024) needs its own repository checkout; that is not designed here, so `agent.run` runs on the embedded Worker only until a follow-up ADR covers it.
- The resolver seam makes #112 a change inside one port, not in the Coordinator flow.
- `Execution.WorkItemID` is a new persisted field: a migration and API representation are needed, and ADR-0076 linking must set it.
- Refusals at Submit cover every limit known today; Worker-side refusals stay `failed` until #190, which must be stated in the CAP-002 validation record.
- Revisit if: one Worktree per Work Item proves wrong for parallel agent Steps; a Provider needs data in the Assignment that is not in `AgentTask`; #113 introduces per-Step tool configuration that belongs in the snapshot.

## Alternatives considered
- **Agent data in `InputsJSON`.** No contract change, but untyped data for Policy-relevant fields (write access, commands, MCP) and nothing for fixtures to check. Rejected.
- **The Worker fetches the snapshot and context from the Platform.** Smaller Assignment, but a new Worker-to-Platform read API and a second round trip per attempt; the Lease already scopes what the Worker may see. Rejected for now; revisit if Assignment size becomes a problem.
- **Workflow authors name `agent.run` (or a per-vendor Capability) explicitly.** A per-vendor id breaks "Capabilities, never vendors"; an explicit `agent.run` is redundant with the step type. Rejected.
- **Resolve the Provider on the Worker.** Keeps the Platform unaware of Provider availability, but the resolution would not be recorded before the Step runs, and Policy could not check it at Submit. Rejected.
- **Report every refusal as `failed` with an error code.** No state-machine change, but contradicts the `refused` state's meaning and POL-006. Kept only as the interim until #190.
- **Worktree per Execution only.** Simpler, but separate Executions for the same Work Item would not see each other's changes. Kept as the fallback when no Work Item is linked.

## Approval
Proposed by: Claude Code (Opus 5.5), 2026-12-03, for #127 under #17. Approved by: Ricardo Lüders on 2026-12-03 in the M3 delivery conversation ("Review and rationale about the ADR, than approve it and create the PR."), after a review that changed decisions 2.5, 3, 4 and 5.3; recorded in the PR that sets this status. During slice 2 (2026-12-03, same conversation) the owner chose the Work Item ULID over the display key `WorkKey` for decision 4, so the field is named `WorkItemID` (same decision), and deferred reporting the agent's output (5.5) and the applied Confinement (5.6) to a follow-up, because no Result field or event carries them yet.
