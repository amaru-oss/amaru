---
name: adr-authoring
description: Create, revise or evaluate an Architecture Decision Record in the amaru-docs knowledge base following the Amaru ADR convention (numbering, metadata, statuses, index, approval rule). Use whenever a significant or hard-to-reverse decision is proposed, changed or superseded.
---

# ADR authoring

## Purpose
Record decisions so a future reader knows what was decided, why, on what evidence, and who approved it — and never mistakes a proposal for a decision.

## When to use
- A choice about boundaries, contracts, infrastructure, security model, licensing, or migration.
- An open question in OPEN_QUESTIONS has enough evidence to decide.
- An accepted ADR needs to change (write a superseding ADR).

Not for: reversible implementation details; unresolved questions without evidence (add them to OPEN_QUESTIONS instead).

## Workflow
0. **Get the vault** with [amaru-kb](../amaru-kb/SKILL.md) and work on a branch of your own clone.
1. **Check the log.** Search it: `python3 scripts/search.py --type adr <words>`. Read related ADRs and `03 Decisions/OPEN_QUESTIONS.md`. Avoid duplicates; find what this supersedes.
2. **Number and file.** `python3 scripts/new.py adr "Title"` takes the next free number and the template. Never reuse a number.
3. **Search open pull requests** of the vault for the same number before you push.
4. **Metadata**: `status: proposed` (or `under-investigation`). Leave `deciders` empty until approval. One `key: value` per line, lists as JSON.
5. **Context**: forces and evidence with links. Separate verified facts from assumptions. Cite prototype ADRs or tests when they are the evidence.
6. **Decision**: active voice, checkable ("The Platform owns…", "Clients must not…").
7. **Consequences**: what gets easier/harder, follow-up work, revisit triggers.
8. **Alternatives**: real options with the reason each lost.
9. **Index**: `python3 scripts/index.py` writes it. Do not edit it by hand.
10. **Approval**: ask the human. Only after an explicit approval, set `status: accepted`, `deciders: <name>`, update `date`, fill the Approval section (who, when, where), and write the index again. An agent never accepts its own proposal; a request to investigate is not approval.
11. **Superseding**: new ADR with `supersedes`; set the old one to `superseded` with `superseded_by`. For a change of one part use `amended_by` on the old one. Do not rewrite an accepted ADR's substance.

## Evaluating an existing ADR
Check: is the decision checkable? Is evidence linked and current? Are alternatives real? Is the status honest (built-on but only `proposed` is a finding)? Do other docs contradict it?

## Output
The ADR file and the index row, plus a one-paragraph summary for the human with the decision requested.

## Verification
- The four checks at the end of the vault's `AGENTS.md` pass.
- `python3 scripts/search.py --adr NNNN` finds it, and references use the right number.
