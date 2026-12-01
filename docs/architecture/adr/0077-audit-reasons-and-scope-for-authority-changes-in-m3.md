---
title: Audit reasons and scope for authority changes in M3
status: accepted
date: 2026-12-01
deciders: Claude Code under the product owner's standing delegation
---

# 0077. Audit reasons and scope for authority changes in M3

## Context

[#188](https://github.com/rluders/amaru/issues/188) (FEAT-POL-003) asks that "every Approval, Grant and Policy change is an Event with actor and reason". The change and its Event must commit together: a persistence failure must not leave a change without its Event, or an Event for a change that did not happen. Its verification lists Grant create, update and revoke; Approval request, decide, expire and void; Policy changes; forced transaction failure; and ordered cursor replay "without exposing another Organization's authority history".

Verified on `feat/16-wp-m3-04-policy-grants-and` at `88bf605` (2026-12-01), after `main` was merged into it in #512:

| Change | Today | Gap |
|---|---|---|
| Grant created | `GrantAuditEvent` records the human grantor in the Grant write ([domain/audit.go](../../../services/platform/internal/domain/audit.go)). | No reason. `CreateGrant` takes none and `domain.Grant` has no field for it. |
| Grant revoked, lapsed, expired | Revoke requires a human reason (`ErrReasonRequired`); lapse and expiry carry Platform reason codes. | None. |
| Approval requested | Actor `policy`; the reason names the Capability and the requester. | None. |
| Approval approved | Actor is the approver; the reason is the rationale. | The rationale is optional for approval, so the reason can be empty. |
| Approval rejected, voided | A rejection requires a rationale; a void carries the Platform's reason. | None. |
| Approval expired | `ApprovalExpired` is declared. Nothing sets a deadline or fires a timer ([coordinator/approval.go](../../../services/platform/internal/coordinator/approval.go)). | No producer. [Q49](../OPEN_QUESTIONS.md#q49-engine-features-versus-p2-features) keeps Policy-configured expiry (FEAT-REV-008) at P2. |
| Project trust granted, revoked | Recorded with the human actor; a revoke requires a reason. | A Project trust has no hash, so its reason is empty. |
| Policy rules | Rules come only from `DefaultRules` and `WithRules` at construction ([coordinator/policy.go](../../../services/platform/internal/coordinator/policy.go)). Configuration scopes (#178) are resolved, but they do not feed Policy yet. | No Policy mutation exists, so there is nothing to audit. |
| Replay | `ports.AuditLog` reads by cursor in `Seq` order, with no gaps. | The log is installation-wide. The local Platform has one Organization; tenancy ([ADR-0022](0022-cloud-tenancy-row-level-isolation-by-organization.md), FEAT-POL-009) is M9. |
| Atomicity | PostgreSQL `appendAudit` runs inside the caller's transaction. | Only refused writes are tested. No test forces a persistence failure. |

## Decision

**Accepted by Claude Code on 2026-12-01 under the product owner's standing delegation** (see Approval).

1. **Every Audit Event has a non-empty actor and reason.** The domain mappers (`GrantAuditEvent`, `ApprovalAuditEvent`, `TrustAuditEvent`) refuse to return an Event without them. A store therefore cannot write such an Event, and the change it records fails with it.
2. **A Grant carries the human's reason for making it.**
   - `domain.Grant` gains `Reason`, set at creation and never changed. `NewGrant` requires it: blank is `ErrReasonRequired`, and it has the same 1000-byte bound as a revoke reason.
   - `CreateGrant` includes it in the command fingerprint. The `grant.created` Audit Event uses it as its reason.
   - The `grants` table gains a `reason` column, added in a new migration with no default. Before v1.0 nothing is backfilled (rule 10); a database that already holds Grants must be recreated.
   - The `Grant` contract schema gains a required `reason`.
3. **An approval without a rationale is audited by what was approved.** The rationale stays optional for approval, as ADR-0036 has it, and required for rejection. When it is empty, the `approval.approved` reason is `approved evidence <digest>`, the Evidence digest the approver saw. A non-empty rationale is used as given.
4. **A Project trust without a hash is audited by what was trusted.** The `trust.granted` reason is `trusted <hash>` when there is a hash, and otherwise `trusted <target>`, where the target is the trust target id (for example `project`).
5. **No Approval expires in M3.** Nothing sets an Approval deadline, so there is no expiry to audit. `approval.expired` is not added. The expiry producer, its Audit kind and its tests come with the feature that sets a deadline: Policy-configured expiry, FEAT-REV-008 ([Q49](../OPEN_QUESTIONS.md#q49-engine-features-versus-p2-features)). Until then, an Approval waits until a human decides or the Platform voids it.
6. **Policy rules are fixed at construction in M3, so there is no Policy change to audit.** The persisted inputs that change what Policy decides are Grants and Project trust, and both are audited (items 1–4). When Policy rules start to come from configuration scopes ([ADR-0039](0039-configuration-scopes-and-resolution-order.md)), the change that adopts a new effective rule set must append a `policy.changed` Audit Event in the same transaction. The Event names the actor (the human for a Platform-held scope, or `platform` for a file-based scope), the scope, and the hash of the new rule set.
7. **The audit log belongs to one Organization.** A local installation has exactly one Organization, so the installation-wide log exposes no other Organization's history. Cursor replay stays as it is. When tenancy (ADR-0022, FEAT-POL-009) adds a second Organization, the log must be partitioned or filtered by Organization in the same change.
8. **Atomicity is shown with forced failures on PostgreSQL.** For each audited write path, tests force a failure in two places:
   - when the Audit row is inserted, which is after the authority row is written;
   - at commit, through a deferred constraint trigger, which is after both rows are written.

   Each test then shows that the authority row is unchanged, the audit log has no new Event, and the next successful change takes the next `Seq` without a gap. The fake store keeps its own all-or-nothing behavior. It cannot fail persistence, so it is not evidence for this item.

## Consequences

- **Easier:** an auditor reads why every authority change happened from the log alone. Each verification case in #188 maps to a test, or to a recorded reason why the case has no producer.
- **Harder:**
  - Grant creation needs one more input from the human.
  - Any client that creates Grants must ask for a reason. No public Grant route exists yet, so no client is affected.
- **Contract change before v1:** `Grant.reason` is required, and the `Grant` fixtures are updated.
- **Follow-up:**
  - FEAT-REV-008 adds Approval deadlines, the expiry timer and `approval.expired`.
  - The change that feeds configuration scopes into Policy adds `policy.changed` (item 6).
  - Tenancy partitions the log (item 7).
  - [Q56](../OPEN_QUESTIONS.md#q56-what-happens-to-a-decided-approval-and-to-a-retried-step-when-evidence-changes) replacement relationships stay as ADR-0048 decided. This ADR changes no void or replacement rule.
- **Revisit** if approvers find the derived reason in item 3 too thin. That would make a rationale required for approval as well, which is a product decision about approval friction.

## Alternatives considered

- **Derive the Grant reason from what was granted** (subject, Capabilities and scope). The Grant row already holds those, so the "reason" would repeat the record and say nothing about why. A Grant is standing authority, and its creation is the change an auditor most needs explained.
- **Require a rationale for every approval.** This adds friction to the most frequent human action. ADR-0036 makes the Evidence digest the binding fact of an approval, and the derived reason records exactly that.
- **Add `approval.expired` and an expiry sweep now.** No Policy sets a deadline, so the sweep would never fire. Q49 keeps configured expiry at P2. This would be speculative scaffolding (rule 5).
- **Audit every Policy evaluation as a "Policy change".** An evaluation changes no authority. Logging each one would bury the changes the trail exists for.
- **Add an Organization column to the audit log now.** There is one Organization and no tenancy model in code. The column would always hold the same value.
- **Show atomicity with the fake store.** The fake validates before writing and cannot fail persistence, so it would show nothing about rollback.

## Approval

Proposed by: Claude Code (Opus 5.5), 2026-12-01, under #188 and #16.

Accepted by: Claude Code on 2026-12-01, under the product owner's standing delegation given in the #18/#16 continuation conversation of 2026-12-01: "When architecture decision, or something, ADR came up, rationale, decide, approve yourself and continue. Never stop." The product owner has not reviewed this ADR; they may revise or supersede it.
