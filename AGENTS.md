# AGENTS.md — shared policy for coding agents

This file is the **authoritative** policy for every agent and automated tool working in this repository. Tool-specific files (e.g. [CLAUDE.md](CLAUDE.md)) add operational detail and must not contradict it. Loading model: [agent-instructions](https://github.com/amaru-oss/amaru-docs/blob/main/08%20Engineering/amaru/agent-instructions.md).

## What this repository is
Amaru is an engineering execution platform that coordinates humans, AI agents, tools, workflows and execution environments; the engineer stays in control. **This repository currently holds the product foundation only**: documentation, decisions, governance, Skills and a documentation checker (`tools/doccheck`). Earlier internal prototypes exist outside this repository and are **not** part of it.

Start here: [README](README.md) · [PRD](https://github.com/amaru-oss/amaru-docs/blob/main/90%20Reference/Go%20Platform/Product/PRD.md) · [Architecture](https://github.com/amaru-oss/amaru-docs/blob/main/90%20Reference/Go%20Platform/ARCHITECTURE.md) · [Decisions](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/DECISIONS.md) · [Open questions](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/OPEN_QUESTIONS.md) · [Glossary](https://github.com/amaru-oss/amaru-docs/blob/main/00%20Home/GLOSSARY.md).

## Hard rules
1. **Do not claim what does not exist.** Label behavior as implemented-and-verified, proposed, prototype-only, open, or requires-decision ([status vocabulary](https://github.com/amaru-oss/amaru-docs/blob/main/08%20Engineering/amaru/CONVENTIONS.md#status-vocabulary)). Never present planned, simulated or prototype behavior as available in Amaru.
2. **Never invent APIs**, CLI flags, library behavior or platform facts. Verify in official docs or source; if you cannot, say "unverified" and record it.
3. **Decisions belong to humans.** Draft ADRs as `proposed`; never mark an ADR `accepted` yourself ([DECISIONS](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/DECISIONS.md#convention)). Significant architecture choices need explicit approval — stop and ask.
4. **Do not migrate prototype code** into this repository, and do not change the prototype for Amaru's sake, without an approved migration ADR ([ADR-0007](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/0007-reuse-of-earlier-internal-code-is-a-separate-activity.md)).
5. **No speculative scaffolding.** Create a directory or package only with real content, a stated purpose and a validation target ([repository layout](https://github.com/amaru-oss/amaru-docs/blob/main/08%20Engineering/amaru/repository-layout.md)). No fake implementations, empty packages or placeholder services.
6. **No infrastructure without an ADR**: workflow engines, brokers, databases, object storage, containers.
7. **Never commit secrets.** Never log or print them. Never weaken the security baseline ([security model](https://github.com/amaru-oss/amaru-docs/blob/main/90%20Reference/Go%20Platform/Security/SECURITY_MODEL.md)); never auto-approve agent permissions.
8. **Preserve existing work.** Look before deleting or overwriting; never discard uncommitted changes; no destructive git operations on shared branches.
9. **License**: decided in [ADR-0026](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/0026-fair-code-community-license-with-commercial-licensing.md) (fair-code community license + commercial licensing; Apache-2.0 for contracts and SDKs), and the root [LICENSE](LICENSE) (Amaru Community License 1.0) was added by the product owner's instruction on 2026-10-26 ([#66](https://github.com/rluders/amaru/issues/66)); [`packages/contracts/LICENSE`](packages/contracts/LICENSE) (Apache-2.0) was added at the owner's instruction on 2026-10-26; [`packages/sdk/LICENSE`](packages/sdk/LICENSE) (Apache-2.0) was added at the owner's instruction on 2026-10-26; other SDK license files do not exist yet. Do not change license files or license text without an explicit owner instruction; describe licensing by linking ADR-0026 and the LICENSE; do not call Amaru "open source".

10. **No legacy compatibility before v1.0.** Until Amaru v1.0 is released, do not add compatibility shims, deprecated aliases, old-format readers, backfills or upgrade/downgrade paths for unreleased versions. Update current code, schemas, contracts and fixtures directly; validate fresh installations. This does not waive normal runtime correctness, recovery, security or preservation of existing work/data. See [pre-v1.0 versioning](https://github.com/amaru-oss/amaru-docs/blob/main/08%20Engineering/amaru/CONVENTIONS.md#versioning).

## Architecture boundaries (accepted, not implemented; see ARCHITECTURE)
- The **Platform** owns domain state, Events, Policy and Approvals. **Clients** (Web, Desktop, CLI) only use the public API. **Workers** run Steps through **Providers**; they hold no authoritative state.
- Workflows reference **Capabilities**, never vendors. A new Provider must not change core code, contract shapes or UI architecture.
- Contracts are versioned and UI-agnostic; fixtures are shared by all consumers.
- Domain code is pure: no OS, process, network or vendor imports.

## Quality and testing
- Before claiming done, run `make check` and report the exact result. Validation guide: [validation](https://github.com/amaru-oss/amaru-docs/blob/main/08%20Engineering/amaru/validation.md).
- Tests must not require real agents, paid APIs or specialized tools; use fakes. Real-tool validation is recorded separately with date and versions.
- Distinguish unit-tested, integration-tested, real-validated and not validated. A test you did not run is not evidence; local results are not CI.
- Keep changes minimal and in scope; one logical change per commit.
- Work is tracked as GitHub issues with planning IDs; branches, PR bases and closing rules follow the [delivery workflow](https://github.com/amaru-oss/amaru-docs/blob/main/08%20Engineering/amaru/delivery.md).

## Documentation
- English for code, comments, commits and docs.
- Decisions, architecture, product definitions, contract semantics and development documents live in the knowledge base [amaru-oss/amaru-docs](https://github.com/amaru-oss/amaru-docs), never in this repository. Use the [amaru-kb](.agents/skills/amaru-kb/SKILL.md) skill to get, search and change it. A path that starts with `amaru-docs/` is a path in it.
- Here stay only the READMEs, the policy and legal files, and what code or CI reads: schemas, OpenAPI, Protobuf and fixtures in `packages/contracts`.
- When code makes a note wrong, open the pull request in `amaru-docs` first, link the two both ways, and merge that one first. `make docs-check` must pass here.

## Dependencies
Standard library first. Every new dependency needs a stated reason, verified docs, a pinned version and an acceptable license. Current third-party dependencies: none in `tools/doccheck`; `packages/contracts` pins `gopkg.in/yaml.v3` v3.0.1 (OpenAPI YAML), `santhosh-tekuri/jsonschema/v6` v6.0.3 and `google.golang.org/protobuf` v1.36.12 (Go fixture validation), and, for the TypeScript fixture suite from a committed pnpm lockfile, `ajv` 8.17.1, `ajv-formats` 3.0.1, `@bufbuild/protobuf` 2.16.0, `typescript` 5.9.3 and `@types/node` 22.20.5 (reasons, licenses and versions in its [README](packages/contracts/README.md#dependencies); test tooling only, none ships to users); `packages/sdk` pins `openapi-fetch` 0.17.0 (runtime, the typed client) and `openapi-typescript` 7.13.0 (generator, dev only), both MIT, plus `typescript` 5.9.3 and `@types/node` 22.20.5, from its own committed pnpm lockfile ([README](packages/sdk/README.md#dependencies)); the throwaway [`spikes/wp-m1-02`](spikes/wp-m1-02/README.md) module pins `embedded-postgres` v2, `nats-server`, `nats.go` and `pgx` for WP-M1-02 only (reasons and versions in its README); the spike module itself is not a Platform dependency. `services/platform` pins `github.com/pressly/goose/v3` v3.29.0 (MIT; runs the embedded migration files as a library, [ADR-0051](https://github.com/amaru-oss/amaru-docs/blob/main/03%20Decisions/0051-migrations-run-with-goose-over-an-embedded-directory-with-a-sha256-manifest.md)) and `github.com/jackc/pgx/v5` v5.11.0 (MIT; PostgreSQL driver; `amaru serve` opens its connection, ADR-0073), `go.yaml.in/yaml/v3` v3.0.5 (MIT and Apache-2.0; reads Workflow definitions), and `github.com/coder/websocket` v1.8.15 (ISC; serves the `events` WebSocket, ADR-0075), with the transitive modules in its `go.mod`, all permissive (details: [services/platform README](services/platform/README.md#dependencies)).

`services/platform` also pins `github.com/rluders/lane/v2` v2.1.0 (MIT; accepted ADR-0068 process lifecycle dependency, currently used only by operational diagnostic tests).

## Skills
Reusable procedures live in `.agents/skills/<name>/SKILL.md` (canonical; `.claude/skills/` holds symlinks):
- `architecture-review` — boundaries, dependencies, trade-offs, failure modes of a change or proposal.
- `adr-authoring` — write or evaluate an ADR.
- `testing-and-validation` — choose and run the right checks, report evidence honestly.
- `repository-bootstrap` — add or restructure top-level areas and tooling safely.
- `amaru-kb` — get, search and change the knowledge base.
- `documentation-maintenance` — keep docs consistent with implementation and decisions.

## Agent coordination
- At session start, check whether you are running inside tmux. If so, look for an available agent in another pane of the same session. Use a lightweight agent such as Luna for small, clearly scoped tasks when available. The primary agent owns architecture, implementation, integration and final verification.
- Confirm the delegate is idle. Before each new task, send `/clear` followed by `Enter` and wait for a fresh prompt. Send the task text, then send the `Enter` key as a separate tmux action. Inspect the pane to confirm the task was submitted and the delegate started. If the task text is still in the input box, send `Enter` again. Keep two-way communication in tmux for progress, questions and findings. Coordinate file ownership before delegating edits. Use a shared `.orchestration/` directory or a watcher only if direct coordination proves insufficient.

## Reporting
Reports state: what changed (files), what was run (commands + outcomes), what was not validated and why, and what needs a human decision. Separate facts from recommendations.
