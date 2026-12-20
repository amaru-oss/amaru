# Worker / Execution Host Protocols `amaru.worker.v1` and `amaru.worker.v2`

Status: **Draft contracts; canonical Protobuf sources and fixtures exist** in `packages/contracts`. v1 remains the unchanged legacy major; v2 adds the canonical Project and attenuated Assignment authority required by ADR-0082/0094. No running Runtime endpoint or cross-product conformance is claimed by this document. The canonical sources are `packages/contracts/proto/amaru/worker/v1/worker.proto` and `packages/contracts/proto/amaru/worker/v2/worker.proto`. In the tables below, W means Execution Host (the existing wire term is Worker) and R means Runtime.

Applies [ADR-0094](adr/0094-worker-v2-carries-scoped-assignment-authority.md) (v2 scope-complete Assignment and no unsafe downgrade), [ADR-0029](adr/0029-worker-protocol-over-websocket-and-protobuf.md) (WebSocket + Protobuf, package `amaru.worker.v1`), [ADR-0024](adr/0024-remote-worker-registration-identity-and-delivery.md) (Host enrollment, Ed25519 identity, revision and secrets), [ADR-0042](adr/0042-durable-execution-with-explicit-restart-semantics.md), [ADR-0044](adr/0044-restart-semantics-clarifications-from-the-m1-spike.md), [ADR-0082](adr/0082-runtime-owns-execution-host-assignment-and-lease.md), [ADR-0087](adr/0087-runtime-owns-durable-execution-and-restart-recovery.md) and [ADR-0088](adr/0088-nats-remains-platform-infrastructure-runtime-owns-host-delivery.md), and [ADR-0095](adr/0095-platform-owns-runtime-registration-and-versioned-trust-projections.md). Platform remains authoritative for Runtime/Host enrollment and trust projections in Platform-managed mode; in standalone mode, the local operator authorizes Worker enrollment and Runtime owns its local Worker trust state under accepted ADR-0109. Runtime is the operational protocol peer and owns Host sessions, Assignments, Leases, fencing and result disposition in both modes. Contracts owns the wire definition. Lifecycle: [EXECUTION_ENVIRONMENTS §3](EXECUTION_ENVIRONMENTS.md#3-worker-lifecycle-and-protocol-draft).

**Mode scope:** this wire contract and its current v2 AssignmentAuthorization describe Platform-managed remote Execution Hosts/Workers. Standalone Runtime local execution uses the embedded/local Host path and does not require Platform enrollment or a remote Worker. Accepted ADR-0109 also requires optional standalone remote Workers: the local operator approves enrollment and Runtime owns the local trust/authorization boundary. However, the current v2 Assignment binds authority to Platform Dispatch/Authorization Context and is not sufficient for standalone remote Workers. Q76 remains open for transport, peer authentication and a Runtime-local Assignment authority variant proposed in [ADR-0110](adr/0110-standalone-runtime-issues-bounded-assignment-authority-to-remote-workers.md). Do not claim standalone remote Worker protocol support is implemented or contract-complete until those contracts and conformance tests exist.

## 1. Message map

| Family | Messages | Direction | Source rule |
|---|---|---|---|
| Handshake and enrollment | `Hello`, `Welcome`, `ChallengeResponse`, `Authenticated` | W→R, R→W, W→R, R→W | Host proves its enrolled identity to Runtime. Platform supplies Host registration/public key/revocation and a versioned trust projection in managed mode; standalone Runtime validates its operator-approved local Worker registration from its own durable trust store. |
| Offer | `Offer` | W→R | Pull-based dispatch: the Host announces free slots to Runtime. |
| Assignment | v1 `Assignment`; v2 `Assignment`, `AcceptAttempt`, `RejectAttempt` | R→W, W→R | v1 remains unchanged and lacks explicit Project scope/attenuated authority. v2 Assignment carries Project/Dispatch identity, snapshot digests and required Platform-bound AssignmentAuthorization for managed mode. A standalone Runtime-local authority variant is proposed in [ADR-0110](adr/0110-standalone-runtime-issues-bounded-assignment-authority-to-remote-workers.md) and remains under Q76 review; Runtime owns accept/reject disposition in both modes. |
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
- The embedded Host lives and dies with Runtime: after a Runtime restart its `running` Steps are recovered under [ADR-0087](adr/0087-runtime-owns-durable-execution-and-restart-recovery.md), which relocates ADR-0044's embedded-Host restart rule to Runtime. Acks and resume (`last_ack_id`) therefore do not span restarts for it.
- Messages are still encoded (or at least pass through the same types) so the in-process path cannot drift from the wire path; conformance fixtures run against both ([CONTRACT_VERSIONING](CONTRACT_VERSIONING.md)).

## 4. Security notes

- Secrets only in `SecretDelivery`, never in `Assignment`, `StepEvents`, `Result` or any error text. `Revision.credential_secret_ref` names a secret delivered separately; it is not the credential.
- `SecretValue.value` is `bytes` so it can be zeroed; implementations must not log protocol frames that can contain it.
- Events carry text already redacted on the Host (known secret values removed before leaving it) and are redacted again by Runtime and, before durable capture, Platform ([DATA_ARCHITECTURE §5](DATA_ARCHITECTURE.md#5-retention-and-redaction)).
- `OutputRef.claimed_sha256` is a claim; the Platform hashes content itself.
- Platform owns Policy, Grants and Approval decisions. Runtime validates the bounded authorization context and attenuates it to the exact Assignment/Lease; the Host receives only the minimum authorized context and never evaluates Policy or receives a reusable Project-wide credential (EXECUTION_ENVIRONMENTS §3).
- Receiver behavior for unknown fields and unknown `oneof` bodies is **not yet a normative contract decision**. Do not infer cross-version compatibility solely from Protobuf parser defaults. Contracts must specify the behavior for each negotiated major/minor and test old/new producer-consumer combinations before release, consistent with [ADR-0025](adr/0025-api-and-protocol-versioning-policy.md) and [ADR-0083](adr/0083-contracts-owns-cross-product-schemas-and-governance.md).

## 5. Canonical schema source

The canonical Protobuf schemas are `packages/contracts/proto/amaru/worker/v1/worker.proto` and `packages/contracts/proto/amaru/worker/v2/worker.proto`. v2 imports unchanged v1 handshake, Lease, event, result and control messages, but uses its own Envelope and scope-complete Assignment. This guide does not duplicate the full message definitions. Change the canonical `.proto`, update shared Worker fixtures and run `make contracts-proto` as part of a contract PR. The repository has a committed `buf.yaml` and v1 baseline; see [CONTRACT_VERSIONING](CONTRACT_VERSIONING.md).

## 6. Fixtures

The canonical shared corpus is `packages/contracts/fixtures/worker/v1` and `packages/contracts/fixtures/worker/v2`, indexed by `packages/contracts/fixtures/manifest.json` and consumed by the Go and TypeScript fixture suites. It contains positive and negative protocol examples; do not maintain a second list of executable fixture payloads in this guide. The corpus validates message shape, not Runtime session behavior, Lease fencing, secret isolation or end-to-end result acknowledgement. Those require Runtime/Host conformance and fault tests.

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
- v1's missing Project identity and bounded Assignment authorization are resolved only by v2; Runtime must not send new Platform-dispatched Assignments to v1 peers.
- Platform-to-Runtime and Host-to-Runtime machine-identity enrollment/proof-of-possession semantics are defined by accepted [ADR-0096](adr/0096-machine-identity-enrollment-and-proof-of-possession.md), accepted for mode-specific enrollment and proof-of-possession semantics. The protocol requires Ed25519 public-key material (not only a fingerprint) in the authenticated trust view and purpose/issuer/subject/audience/mode-bound challenge proofs. Managed-mode purposes include `runtime_enrollment`, `host_enrollment`, `runtime_platform_session` and `host_runtime_session`; standalone Worker enrollment/session purposes are distinct and domain-separated. A generic enrollment/session purpose is invalid. v1 handshake semantics remain unchanged. Host-side authentication of the Runtime server endpoint is required before proof, Assignment or SecretDelivery; the selected transport must bind the server to the exact Runtime audience. Mutual-authentication bootstrap, numeric revocation freshness/offline policy, wire schemas and Runtime/Host semantic conformance remain open under Q76.
- Runtime report-stream `sourceSequence` and per-Execution Event `executionSequence`/ResultAck semantics after Runtime commits Execution state/outbox, distinct from Host message ordinals and Platform Project cursor assignment. Platform maps per-Execution `executionSequence` to Evidence `seq` without renumbering.
- Negotiated heartbeat/Lease defaults and local/remote conformance across the Runtime endpoint.

Related: [ADR-0029](adr/0029-worker-protocol-over-websocket-and-protobuf.md) · [ADR-0024](adr/0024-remote-worker-registration-identity-and-delivery.md) · [ADR-0042](adr/0042-durable-execution-with-explicit-restart-semantics.md) · [ADR-0044](adr/0044-restart-semantics-clarifications-from-the-m1-spike.md) · [EXECUTION_ENVIRONMENTS](EXECUTION_ENVIRONMENTS.md) · [WP-M1-06](WORK_PACKAGES.md#wp-m1-06-worker-protocol-schemas) (#7) · [WP-M1-02 report](investigations/2026-10-26-wp-m1-02-storage-and-execution.md) (#3).


## 9. Worker v2 scoped Assignment

ADR-0094 introduces `amaru.worker.v2` as a separate major rather than adding security-critical optional fields to v1. The v1 package remains unchanged.

The v2 Envelope reuses unchanged v1 message types for handshake, Offer, Accept/RejectAttempt, Lease renewal/release/revocation, StepEvents, Result/ResultAck, Cancel, SecretDelivery, Drain and protocol errors. Its Assignment field uses the v2 `Assignment` message.

Every v2 Assignment semantically requires:

- `assignment_id`, canonical `project_id` and Platform `dispatch_id`;
- Execution, Step and attempt identity, plus the current Lease and fencing token;
- `configuration_snapshot_digest`;
- exactly one `workflow_snapshot_digest` or `input_snapshot_digest`;
- `inputs_digest`, SHA-256 of the exact `inputs_json` bytes;
- a present `AssignmentAuthorization` repeating Assignment/Project/Dispatch/Execution/Step/attempt/Lease/fencing/Capability identity, plus context ID/digest, Policy revision, operation, resource scope, expiry, revocation epoch and `audience_worker_id`.

Proto3 does not express required scalar presence. The Go and TypeScript fixture harnesses therefore check required v2 Assignment fields in addition to parsing Protobuf. Worker v2 fixture entries carry an `authenticatedHostId` test context so both suites verify `audience_worker_id` equality; they also verify exactly one non-empty resource, authorization expiry no later than Lease expiry, and omission of deprecated `grant_ids`. Runtime/Host conformance must still verify digest formats/bindings, every repeated identity field, Project restrictions, current revocation epoch, and exact Assignment/attempt binding.

`AssignmentAuthorization` is a Runtime-attenuated scope, not the full Platform Authorization Context and not a bearer token. It is meaningful only inside its enclosing Assignment on the authenticated Runtime session. Grant IDs remain references, not authority, and new v2 senders omit the deprecated `grant_ids` field; secret values remain confined to SecretDelivery.

Runtime negotiates the highest common major. It must not downgrade a new Platform-dispatched Assignment to v1 if the Host lacks v2; it selects another eligible v2 Host or fails closed. v1 remains a legacy compatibility path under ADR-0025's previous-major support window, not a path for new Platform-governed Assignments. Embedded/local Hosts use the same v2 Assignment semantics as remote Hosts.
