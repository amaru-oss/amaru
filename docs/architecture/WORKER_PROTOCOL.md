# Worker / Execution Host Protocol `amaru.worker.v1`

Status: **Draft contract; canonical Protobuf source and Worker fixtures exist** in `packages/contracts`. No running Runtime endpoint or cross-product conformance is claimed by this document. The canonical source is `packages/contracts/proto/amaru/worker/v1/worker.proto`; update that file, not a parallel schema copy. In the tables below, W means Execution Host (the existing wire term is Worker) and R means Runtime.

Applies [ADR-0029](adr/0029-worker-protocol-over-websocket-and-protobuf.md) (WebSocket + Protobuf, package `amaru.worker.v1`), [ADR-0024](adr/0024-remote-worker-registration-identity-and-delivery.md) (Host enrollment, Ed25519 identity, revision and secrets), [ADR-0042](adr/0042-durable-execution-with-explicit-restart-semantics.md), [ADR-0044](adr/0044-restart-semantics-clarifications-from-the-m1-spike.md), [ADR-0082](adr/0082-runtime-owns-execution-host-assignment-and-lease.md) and [ADR-0087](adr/0087-platform-owns-runtime-registration-and-versioned-trust-projections.md), [ADR-0088](adr/0088-platform-issues-bounded-authorization-context-and-runtime-attenuates-assignment-authority.md). Platform remains authoritative for Host enrollment/trust; Runtime is the operational protocol peer and owns Host sessions, Assignments, Leases, fencing and result disposition. Contracts owns the wire definition. Lifecycle: [EXECUTION_ENVIRONMENTS §3](EXECUTION_ENVIRONMENTS.md#3-worker-lifecycle-and-protocol-draft).

## 1. Message map

| Family | Messages | Direction | Source rule |
|---|---|---|---|
| Handshake and enrollment | `Hello`, `Welcome`, `ChallengeResponse`, `Authenticated` | W→R, R→W, W→R, R→W | Host proves its enrolled identity to Runtime. Platform remains authoritative for Host registration/public key/revocation and supplies a versioned trust projection; Runtime computes the fingerprint of `Hello.public_key` using the agreed canonical key encoding, compares it with an active `MachineKeyIdentity` in that projection, verifies the challenge proof and negotiates the protocol major. Canonical key encoding remains an open cryptographic profile decision. |
| Offer | `Offer` | W→R | Pull-based dispatch: the Host announces free slots to Runtime. |
| Assignment | `Assignment`, `AcceptAttempt`, `RejectAttempt` | R→W, W→R | Runtime offers the Assignment and owns accept/reject disposition. Runtime offers Assignment with explicit `project_id`, `assignment_id` and required `authorization` (the Protobuf field is optional syntactically but mandatory semantically). The nested AssignmentAuthorization binds the Runtime/Host audience, Organization/Project, Execution/Step, attempt, Assignment/Lease, fencing token and one Capability/resource. Legacy `grant_ids` is deprecated and new senders omit it. |
| Lease | `LeaseRenew`, `LeaseRelease`, `LeaseRevoked` | W→R, W→R, R→W | Runtime owns Lease issue/renewal/expiry/revocation and fencing. Heartbeat/Lease periods remain negotiated values; exact operational defaults must be reconciled with Runtime configuration. |
| Events and result | `StepEvents`, `Result`, `ResultAck` | W→R, W→R, R→W | Runtime validates/fences results and assigns source ordering per Execution. Platform assigns the Project journal cursor only after authenticated ingestion. Host ordinals deduplicate messages only. |
| Cancel and drain | `Cancel`, `Drain` | R→W, W→R | Runtime asks the Host to end the attempt's process tree within a grace period; the attempt and Lease end through Runtime's accepted result disposition. |
| Secrets | `SecretDelivery` | R→W | Platform authorizes the secret reference; Runtime delivers only the scoped value for the assigned Step/Lease. Memory-only, wiped at Lease end, redacted from Events. |
| Errors | `ProtocolError` | both | Unsupported version, authentication failure, revocation, malformed frame. |

Large payloads (Artifacts, logs over a threshold) do not use this socket. Upload is mediated by Runtime; Hosts do not write directly to Platform Artifact/Evidence endpoints. Platform verifies content and commits Artifact metadata under ADR-0017/0079. `OutputRef.upload_ref` identifies the mediated upload.

## 2. Reliability and idempotency fields

- **Application acks.** `Envelope.message_id` is strictly increasing per sender and session; `ack_id` is the highest received. On reconnect the Host sends `Hello.session_id` and `last_ack_id`; Runtime resends unacknowledged messages (ADR-0029).
- **Attempt identity.** `attempt_id` scopes results and events. A second `Result` for the same `attempt_id` gets `RESULT_DISPOSITION_DUPLICATE` and changes nothing.
- **Fencing.** `Lease.fencing_token` increases on every lease of a Step. `Result`, `StepEvents`, `LeaseRenew` and `SecretDelivery` carry it. A message with a token below the Step's current one is rejected; for a `Result` Runtime answers `RESULT_DISPOSITION_REJECTED_STALE` and records the stale-result fact for Platform ingestion (ADR-0044 point 4). The Host must stop work on `LeaseRevoked`.
- **Side-effect keys.** `Assignment.idempotency_key` is Runtime-issued and stable across attempts of the same Step; it is the key the Capability must pass to anything externally visible. `capability_idempotent` reflects the Capability catalog flag used by Runtime under Platform policy ([ADR-0042](adr/0042-durable-execution-with-explicit-restart-semantics.md)); the Host does not decide retries.
- **Attempts.** Runtime applies attempt/recovery semantics under the applicable Platform Policy (ADR-0044 point 5), not a protocol field. `RESULT_OUTCOME_FAILED` is a reported failure; interruption, timeout and lease loss are Runtime-observed and may have no Host `Result`.
- **Timeouts.** `Assignment.deadline` is informative for the Worker; Runtime enforces `timed_out` (ADR-0044 point 3).

## 3. In-process transport (embedded Worker)

The embedded Worker uses the same `Envelope` messages over an in-process, ordered, reliable channel. Differences, all deliberate:
- No WebSocket framing, TLS, enrollment or key challenge: the process boundary is the trust boundary; `Hello`/`Welcome` still run so version negotiation and `Manifest` are exercised by the same code.
- The embedded Host lives and dies with Runtime: after a Runtime restart its `running` Steps are recovered under [ADR-0044](adr/0044-restart-semantics-clarifications-from-the-m1-spike.md) point 2. Acks and resume (`last_ack_id`) therefore do not span restarts for it.
- Messages are still encoded (or at least pass through the same types) so the in-process path cannot drift from the wire path; conformance fixtures run against both ([CONTRACT_VERSIONING](CONTRACT_VERSIONING.md)).

## 4. Security notes

- Host public keys are presented in `Hello` and must match an active Platform-registered key fingerprint in the current Runtime trust projection before challenge proof is accepted. The SHA-256 fingerprint identifies the key; canonical public-key encoding remains to be fixed by the cryptographic profile. It does not replace proof of private-key possession.
- Every Assignment must carry AssignmentAuthorization. Runtime/Host reject a missing envelope or any mismatch between its Project, Assignment, Execution, attempt, Lease, fencing token and Capability fields and the containing Assignment/session. Host also verifies runtimeAudience and hostAudience against the authenticated Runtime session and its own enrolled identity.
- AssignmentAuthorization expiry must be later than issue time and no later than both the source Authorization Context and Lease expiry. Its resource is the PolicyResource object; it authorizes exactly one Capability/resource pair. Secret resources contain names only; secret values travel only through the separately scoped SecretDelivery message.
- Assignment field `grant_ids` (field 11) is deprecated for wire compatibility. New Runtime senders omit it; Grant and Approval references remain Platform-to-Runtime governance context and are not forwarded to the Host.
- Secrets only in `SecretDelivery`, never in `Assignment`, `StepEvents`, `Result` or any error text. `Revision.credential_secret_ref` names a secret delivered separately; it is not the credential.
- `SecretValue.value` is `bytes` so it can be zeroed; implementations must not log protocol frames that can contain it.
- Events carry text already redacted on the Host (known secret values removed before leaving it) and are redacted again by Runtime and, before durable capture, Platform ([DATA_ARCHITECTURE §5](DATA_ARCHITECTURE.md#5-retention-and-redaction)).
- `OutputRef.claimed_sha256` is a claim; the Platform hashes content itself.
- Platform owns Policy, Grants and Approval decisions. Runtime validates the bounded authorization context and attenuates it to the exact Assignment/Lease; the Host receives only the minimum authorized context and never evaluates Policy or receives a reusable Project-wide credential (EXECUTION_ENVIRONMENTS §3).
- Receiver behavior for unknown fields and unknown `oneof` bodies is **not yet a normative contract decision**. Do not infer cross-version compatibility solely from Protobuf parser defaults. Contracts must specify the behavior for each negotiated major/minor and test old/new producer-consumer combinations before release, consistent with [ADR-0025](adr/0025-api-and-protocol-versioning-policy.md) and [ADR-0083](adr/0083-contracts-owns-cross-product-schemas-and-governance.md).

## 5. Canonical schema source

The canonical Protobuf schema is `packages/contracts/proto/amaru/worker/v1/worker.proto`. This guide intentionally does not duplicate the full message definitions; the earlier inline schema snapshot drifted from the canonical file, including its UsageReport shape and Runtime ownership. Change the canonical `.proto`, update the shared Worker fixtures and run `make contracts-proto` as part of a contract PR. The repository has a committed `buf.yaml` and `baseline/worker-v1.binpb`; see [CONTRACT_VERSIONING](CONTRACT_VERSIONING.md). No Protobuf field or wire behavior is changed by this document.

## 6. Fixtures

The canonical shared corpus is `packages/contracts/fixtures/worker/v1`, indexed by `packages/contracts/fixtures/manifest.json` and consumed by the Go and TypeScript fixture suites. It contains positive and negative protocol examples; do not maintain a second list of executable fixture payloads in this guide. The corpus validates message shape, not Runtime session behavior, Lease fencing, secret isolation or end-to-end result acknowledgement. Those require Runtime/Host conformance and fault tests.

## 7. Evidence levels

| Criterion (issue #7) | Level | Evidence |
|---|---|---|
| Message families cover handshake, enrollment challenge, offer, assignment, lease, events, result, cancel and secret delivery | Documented; **not validated** against a running Runtime Host endpoint | Canonical Protobuf source and shared Worker fixtures exist. |
| In-process transport for the embedded Host | **Integration-tested on Linux for a legacy Go implementation subset only** | ENV-001 covers an embedded Worker, fake Runner, assignment/result/cancel, duplicate results and immediate restart reconciliation in the legacy Go implementation. This is not full Protobuf or target Runtime conformance. |
| Idempotency and Lease fields | Documented; **not validated end to end** | ADR-0042/0044 and protocol schema describe the semantics; the complete Runtime/Host message path remains unvalidated. |
| Protobuf lint/breaking checks | **Configured; not run in this review** | `packages/contracts/buf.yaml`, `baseline/worker-v1.binpb` and `make contracts-proto`. |
| Schemas and fixtures | **Present; not revalidated in this review** | Canonical `.proto`, manifest-driven Worker fixtures and Go/TypeScript fixture consumers exist. |
| Remote wire behavior (reconnect, NAT, proxy, Windows process trees) | **Not validated** | Remains a Runtime/Host integration and fault-testing gate. |

## 8. Open points for the Runtime/Host contract reconciliation

- Exact receiver behavior for unknown `oneof` bodies across negotiated protocol versions.
- Whether `inputs_json`/`data_json` stay `bytes` or move to `google.protobuf.Struct`.
- Chunking threshold and upload protocol for logs/Artifacts; Host uploads must be mediated by Runtime and Platform remains the Artifact/Evidence capture authority.
- AssignmentAuthorization now maps to outer Protobuf Assignment fields 13–15 (Project ID, Assignment ID and authority message) and nested fields 1–16; required-presence and cross-field enforcement must be implemented and tested by Runtime/Host.
- Platform-to-Runtime trust snapshot/change schemas now exist under ADR-0087. Enrollment proof-of-possession, authenticated delivery, issuer-key bootstrap/rotation, revocation freshness and offline limits remain unresolved.
- Source sequence and ResultAck semantics after Runtime commits Execution state/outbox, distinct from Platform Project cursor assignment.
- Negotiated heartbeat/Lease defaults and local/remote conformance across the Runtime endpoint.

Related: [ADR-0029](adr/0029-worker-protocol-over-websocket-and-protobuf.md) · [ADR-0024](adr/0024-remote-worker-registration-identity-and-delivery.md) · [ADR-0042](adr/0042-durable-execution-with-explicit-restart-semantics.md) · [ADR-0044](adr/0044-restart-semantics-clarifications-from-the-m1-spike.md) · [ADR-0087](adr/0087-platform-owns-runtime-registration-and-versioned-trust-projections.md) · [ADR-0088](adr/0088-platform-issues-bounded-authorization-context-and-runtime-attenuates-assignment-authority.md) · [EXECUTION_ENVIRONMENTS](EXECUTION_ENVIRONMENTS.md) · [WP-M1-06](WORK_PACKAGES.md#wp-m1-06-worker-protocol-schemas) (#7) · [WP-M1-02 report](investigations/2026-10-26-wp-m1-02-storage-and-execution.md) (#3).
