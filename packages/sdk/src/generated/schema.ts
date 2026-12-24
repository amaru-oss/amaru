/**
 * GENERATED FILE. DO NOT EDIT.
 * Source: packages/contracts/openapi/openapi.yaml, by openapi-typescript.
 * Regenerate with `pnpm run generate` in packages/sdk; `make sdk-ts` fails when this file is stale.
 */
export interface paths {
    "/health": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Liveness + versions. Unauthenticated, Host-checked health probe.
         * @description Before aggregate readiness or during shutdown, admission returns 503 with the existing internal Error envelope; no healthy metadata is advertised.
         */
        get: operations["getHealth"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/launch-codes": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /**
         * Native CLI/Desktop only; issue a single-use 256-bit code, valid for 60 seconds.
         * @description Empty body. Administrator bearer only, no Cookie or Origin. All auth responses use no-store and no-referrer.
         */
        post: operations["createLaunchCode"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/launch": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Exchange one launch code for an eight-hour absolute browser session.
         * @description Exact bound Host required. Consume once, set host-only HttpOnly SameSite=Strict Path=/ cookie and redirect to /. No redirect parameter. Secure where permitted on loopback. No-store and no-referrer, including errors.
         */
        get: operations["exchangeLaunchCode"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/session": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Read CSRF token and absolute expiry of an existing browser session; never renew.
         * @description Cookie only. No-store and no-referrer. No foreign-Origin response or wildcard CORS.
         */
        get: operations["getSession"];
        put?: never;
        post?: never;
        /**
         * Revoke only this browser session and expire its cookie.
         * @description Cookie plus exact allowed Origin and matching X-Amaru-CSRF required. No-store and no-referrer.
         */
        delete: operations["deleteSession"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Projects attached to this Platform.
         * @description Requires the current human Instance administrator. Inspects one captured active clone per Project using bounded read-only Git. Returns all attached Projects ordered by stored name then id, or no results. 409 conflict when a known Project has an unavailable/mismatched clone or invalid config; other store/process failures are 500 internal. Errors are redacted. Reads never change clone selection.
         */
        get: operations["listProjects"];
        put?: never;
        /**
         * Attach a usable Git Project root (idempotent).
         * @description Requires the current human Instance administrator. 400 invalid_request for an invalid body, non-absolute, missing or unusable root/repository/config; 409 conflict if another identity owns the root; other store/process failures are 500 internal. Errors are redacted. Inspection uses bounded read-only Git without network or hooks. Reattach preserves stored metadata/settings/history and selects this canonical clone. A committed attach remains committed if authorization is lost before the response; retry explicitly selects that clone again. Optional branch, remote and repositories fields are omitted. No execution authority is granted.
         */
        post: operations["attachProject"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        /** @description Requires the current human Instance administrator. Returns stored metadata and one captured active clone inspected through bounded read-only Git, without network or hooks. Unknown or malformed Project ids are 404 not_found; known unavailable/mismatched clones or invalid config are 409 conflict; other store/process failures are 500 internal. Errors are redacted; no other root is substituted. config.present refers to a regular committed .amaru/config.yaml blob at inspected HEAD; dirty working-tree edits are ignored. Successful inspection has git.present true. Optional branch, remote and repositories fields are omitted. */
        get: operations["getProject"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/providers": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["listProviders"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/capabilities": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** @description Capabilities usable in workflow tool/system steps - the built-in vendor-neutral catalog plus every capability a provider offers, each with its canonical spec (inputs, output roles) and the providers offering it. */
        get: operations["listCapabilities"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/executions": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        get: operations["listExecutions"];
        put?: never;
        /**
         * @description Resolves `capability` (and optional `providerId`) to a provider and starts the execution.
         *     `idempotencyKey` is required and makes retries safe under ADR-0058. `input` is `{prompt}` for agent.run or `{artifactId}` for asset.generate. Optional `workItemId` links the execution to a Work Item (not_found if unknown). Errors: invalid_request, provider_unavailable (no provider / not available), conflict.
         */
        post: operations["createExecution"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/executions/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        get: operations["getExecution"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/executions/{id}/evidence": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        /** @description Everything the Platform recorded about one Execution, read in one metadata snapshot (FEAT-ART-002, ADR-0071). `metadata` is covered by `metadataDigest`; `availability` reports Artifact bytes at read time, outside the digest and the snapshot. Missing Evidence is listed in `metadata.completeness`, never inferred. Raw Step inputs and context documents are not returned; their hashes are. A non-administrator is `forbidden` before any read; an unknown, malformed or foreign Project or Execution is `not_found`. A read over the single-query limits (10,000 metadata records or 16 MiB encoded) is `conflict` with `details.reason: evidence_query_limit` and no partial bundle. Storage, encoding and timeout failures are `internal`. Every response, including errors, is `Cache-Control: no-store`. */
        get: operations["getExecutionEvidence"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/executions/{id}/cancel": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /** @description Requires `idempotencyKey`. A retry of the same key and normalized request returns the original command result, even after the Execution ends. A new cancellation of a terminal Execution is `conflict`. Conflicting key reuse is `conflict`; command records have no automatic expiry in M3 (ADR-0058). */
        post: operations["cancelExecution"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/executions/{id}/events": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        /** @description Persisted events of one Execution, oldest first, up to `limit` (default 1000, max 1000) after the Project cursor `after` (a `seq`). Unlike the live stream this survives Platform restarts and buffer eviction. Page with `nextCursor`. Internal journal entries without a public event shape are omitted, so `seq` values may skip; `nextCursor` still advances past them. A cursor outside the retained window answers `resync` with no events: reload state through the HTTP queries, then resume from `resync.resumeFrom`. */
        get: operations["listExecutionEvents"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/events": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        /** @description WebSocket upgrade, one stream per Project. The first frame is `Hello`, then `Event` frames with strictly increasing `seq` (the per-Project cursor; every event carries `id`, `projectId`, `resource` and optional `correlationId`). `seq` may skip numbers: event kinds without a public shape are not delivered, and a skip is not loss. `since=<seq>` replays retained events with seq > since. When the cursor cannot be served the server sends one `ResyncRequired` frame and closes normally (1000); the client reloads state through the HTTP queries, then resumes from `resumeFrom`. Clients send no data messages. Native clients use an Authorization bearer header without Origin or Cookie. Browsers use the same-origin session cookie and an allowed Origin. Query token parameters are rejected. The server closes the socket with 1008 when the session expires, logs out or loses access, with 1013 when the client cannot keep up, and with 1001 on shutdown; the client resumes with `since`. Beyond the Instance's stream limits the upgrade answers 429 `rate_limited`. */
        get: operations["events"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/work-packages": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        get: operations["listWorkPackages"];
        put?: never;
        /** @description The Platform assigns the id (a ULID). New packages start as `planned` at version 1. A retry with the same `idempotencyKey` and request returns the original package with the same status; the same key with another request, in any Project, is `conflict` (ADR-0070 §4). The commit emits one `work.package.changed` Event. */
        post: operations["createWorkPackage"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/work-packages/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        get: operations["getWorkPackage"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        /** @description Applies the patch to the version the caller read (`expectedVersion`); any other stored version is `conflict` and nothing changes. Only a human sets the status, along its documented edges; another move is `conflict`. Success increments `version` once and emits one `work.package.changed` Event. Errors - invalid_request, not_found (unknown or another Project's package), conflict. */
        patch: operations["updateWorkPackage"];
        trace?: never;
    };
    "/projects/{projectId}/work-items": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        get: operations["listWorkItems"];
        put?: never;
        /** @description The Platform assigns the id (a ULID) and the display key (`P<counter>-<n>`, unique per Instance and never reused; ADR-0070 §2). New items start as `todo` at version 1. An omitted owner is `{"kind":"human"}`. A retry with the same `idempotencyKey` and request returns the original item and key. The commit emits one `work.item.changed` Event. Errors - invalid_request (including a `workflowId` that names no live Workflow of the Project, or a dependency outside it), not_found (unknown or another Project's package), conflict (a reused key, or no key left to allocate). */
        post: operations["createWorkItem"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/work-items/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        get: operations["getWorkItem"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        /** @description Status is set by the user and never derived from executions. `blockedReason` is only kept while status is `blocked`. The patch applies to `expectedVersion`; another stored version is `conflict` and nothing changes. Dependency changes apply before a status change, and starting an item whose dependencies are not all done is `conflict`. Reopening a done item (`done` → `in_progress`) needs `reopenReason`, which the `work.item.changed` Event records with the running dependents (`regressedDependents`); they are not changed. Errors - invalid_request, not_found, conflict. */
        patch: operations["updateWorkItem"];
        trace?: never;
    };
    "/projects/{projectId}/workflows": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        get: operations["listWorkflows"];
        put?: never;
        /** @description Persisted at `.amaru/workflows/<id>.yaml`; the id is the body's `id` or derived from `name`. Errors - invalid_request, conflict (id already exists, or an unrecorded file is present). */
        post: operations["createWorkflow"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/workflows/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        get: operations["getWorkflow"];
        put?: never;
        post?: never;
        /** @description Removes `.amaru/workflows/<id>.yaml`; recorded revisions are kept. Errors - not_found, conflict (`expectedRevision` is stale, or the file has an unrecorded or invalid edit). */
        delete: operations["deleteWorkflow"];
        options?: never;
        head?: never;
        /** @description The body names the `expectedRevision` the caller read. Errors - not_found, invalid_request, conflict (the Workflow is at another revision, is deleted, or its file has an unrecorded or invalid edit). */
        patch: operations["updateWorkflow"];
        trace?: never;
    };
    "/projects/{projectId}/workflows/{id}/source": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        /** @description The workflow file exactly as stored in the active clone (`.amaru/workflows/<id>.yaml`), after a rescan. Read-only preview; an invalid file is still returned so it can be fixed. */
        get: operations["getWorkflowSource"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/workflows/{id}/run": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /** @description Starts one Execution through the normal execution path, carrying a Step Execution per workflow step (`steps`). Executable steps run sequentially, one provider run each; the first failure stops later steps. Trigger steps are skipped and tool/system steps without an available capability provider are unsupported - never reported as successful. The Execution carries `workflowId`. `workItemId` is linked only when given, never inferred. Errors - not_found (workflow or work item), conflict (workflow not active, or a step's Agent is disabled), invalid_request (no executable steps, or a step's Agent does not exist), provider_unavailable. A step with an `agentId` runs on its Agent's resolved provider and records an Agent snapshot on its Step Execution; the run-level `providerId` applies only to agent steps without an `agentId`. */
        post: operations["runWorkflow"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/agents": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        /** @description The project's Agent catalog, ordered by id. */
        get: operations["listAgents"];
        put?: never;
        /** @description Persisted at `.amaru/agents/<id>.yaml`. Errors - invalid_request, conflict (id already exists). Retire an Agent in use with status `disabled`; an Agent no Workflow refers to can be deleted. */
        post: operations["createAgent"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/agents/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        get: operations["getAgent"];
        put?: never;
        post?: never;
        /** @description Removes `.amaru/agents/<id>.yaml`; recorded revisions are kept. Errors - not_found, conflict (a Workflow step still refers to the Agent - disable it instead - or `expectedRevision` is stale). */
        delete: operations["deleteAgent"];
        options?: never;
        head?: never;
        /** @description The body names the `expectedRevision` the caller read. Errors - not_found, invalid_request, conflict (the Agent is at another revision, or is deleted). */
        patch: operations["updateAgent"];
        trace?: never;
    };
    "/projects/{projectId}/teams": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        /** @description The project's Teams, ordered by id. */
        get: operations["listTeams"];
        put?: never;
        /** @description Persisted at `.Amaru/teams/<id>.json`. Errors - invalid_request, conflict (id exists). */
        post: operations["createTeam"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/teams/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        get: operations["getTeam"];
        put?: never;
        post?: never;
        /** @description Errors - not_found, conflict (a workflow step still uses the team). */
        delete: operations["deleteTeam"];
        options?: never;
        head?: never;
        patch: operations["updateTeam"];
        trace?: never;
    };
    "/projects/{projectId}/settings": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        /** @description The project's Platform-owned discovery preferences (ADR-0064); all off by default. */
        get: operations["getSettings"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch: operations["updateSettings"];
        trace?: never;
    };
    "/projects/{projectId}/artifacts": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        /** @description Markdown notes with a `type` frontmatter key, scanned read-only from the project. Filters combine with AND. */
        get: operations["listArtifacts"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/artifacts/{id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        /** @description The id is the project-relative note path (slashes are not escaped), e.g. `/artifacts/Assets/Player.md`. */
        get: operations["getArtifact"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/work-packages/{id}/delivery-loop": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: components["schemas"]["WorkPackageId"];
            };
            cookie?: never;
        };
        /** @description The delivery loop ledger of a Work Package: per-Work-Item phase, attempts, runs, pull request and decisions. Platform state; Work Items and Executions stay authoritative. Replaces the prototype route `/work-packages/{id}/delivery loop`, which was registered by the server but missing from the contract. 404 `not_found` for an unknown package or one without a delivery loop. */
        get: operations["getDeliveryLoop"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/approvals": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        /** @description Approvals of the Project, newest request first. Filter by `state` (default `requested`). Read-only; deciding stays on the decision route. */
        get: operations["listApprovals"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/approvals/{approvalId}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                approvalId: components["schemas"]["Ulid"];
            };
            cookie?: never;
        };
        /** @description One Approval with the Evidence it binds. */
        get: operations["getApproval"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/projects/{projectId}/approvals/{approvalId}/decision": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                approvalId: components["schemas"]["Ulid"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        /** @description A human principal approves or rejects a `requested` Approval. `idempotencyKey` is required; identical retries return the original decision and conflicting reuse is `conflict` (ADR-0058, no automatic expiry in M3). Only humans may decide (ADR-0036); the decider is the authenticated principal, never a body field. Errors: `not_found`; `forbidden` when the role, Team or separation-of-duties rule is not met (recorded as an Event, the Approval is unchanged); `conflict` when the Approval is not `requested` or `evidenceDigest` differs from its current digest. Use-time reuse and re-request rules are decided by ADR-0048 (accepted 2026-10-26). */
        post: operations["decideApproval"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/artifact-transfers": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /** Open a transfer, or find the one with this uploadId. */
        post: operations["openArtifactTransfer"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/artifact-transfers/{transferId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** State and offset, to resume. */
        get: operations["getArtifactTransfer"];
        put?: never;
        post?: never;
        /** Abandon the transfer and delete its bytes. */
        delete: operations["abandonArtifactTransfer"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/artifact-transfers/{transferId}/chunks/{offset}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        /** Send the next chunk. A repeated chunk with the same digest has no effect. */
        put: operations["putArtifactChunk"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/artifact-transfers/{transferId}/complete": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        /** Verify size and digest of the whole object and store it. */
        post: operations["completeArtifactTransfer"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/artifact-reads/{grantId}": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /** Read the object that the grant names. */
        get: operations["readArtifact"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        /** LaunchCode */
        LaunchCode: {
            code: string;
            expiresAt: components["schemas"]["Timestamp"];
        };
        /** BrowserSession */
        BrowserSession: {
            csrfToken: string;
            expiresAt: components["schemas"]["Timestamp"];
        };
        StreamFrame: components["schemas"]["Frame"];
        /**
         * ErrorCode
         * @enum {unknown}
         */
        ErrorCode: "invalid_request" | "unauthorized" | "forbidden_origin" | "forbidden" | "not_found" | "provider_unavailable" | "protocol_mismatch" | "conflict" | "rate_limited" | "needs_grant" | "internal";
        /** Error */
        Error: {
            error: {
                code: components["schemas"]["ErrorCode"];
                message: string;
                details?: Record<string, never>;
            };
        };
        /**
         * ProtocolVersion
         * @constant
         */
        ProtocolVersion: 1;
        /**
         * Timestamp
         * Format: date-time
         */
        Timestamp: string;
        /** Health */
        Health: {
            /** @constant */
            status: "ok";
            platformVersion: string;
            protocolVersion: components["schemas"]["ProtocolVersion"];
            startedAt: components["schemas"]["Timestamp"];
            uptimeSec: number;
        };
        /** Project */
        Project: {
            id: string;
            name: string;
            /** @description Absolute native path of the project root. Informational; identity is `id`. */
            root: string;
            /** @description External Git repositories linked in .amaru/repositories.yaml. An entry with `error` is never used. Omitted by the initial Project inspection implementation. */
            repositories?: {
                id: string;
                path: string;
                remote?: string;
                error?: string;
            }[];
            config: {
                /** @description Whether a regular .amaru/config.yaml blob exists at the inspected HEAD. Dirty working-tree edits are ignored; malformed or unsafe config fails inspection. */
                present: boolean;
                /** @description Relative committed config path, .amaru/config.yaml when present. */
                path?: string;
            };
            git: {
                /** @description True after successful bounded read-only Git inspection. Unavailable or unusable Git fails the operation. */
                present: boolean;
                /** @description Optional inspected branch; omitted by the initial implementation. */
                branch?: string;
                /** @description Optional sanitized origin URL, never contacted. Omitted by the initial implementation; raw remotes are never disclosed. */
                remote?: string;
            };
        };
        /**
         * ProjectList
         * @description Projects attached to this Platform (GET /projects), ordered by name.
         */
        ProjectList: components["schemas"]["Project"][];
        /**
         * AttachProject
         * @description POST /projects body. Reattaching a usable clone preserves stored Project metadata and atomically selects that clone; last committed attach wins. A root owned by another identity is a conflict.
         */
        AttachProject: {
            /** @description Absolute native path of an existing directory in a non-bare, non-shallow Git repository with a commit and valid Project identity/config. Canonical repository root is selected; no execution permission is granted. */
            root: string;
        };
        /**
         * ProviderKind
         * @enum {unknown}
         */
        ProviderKind: "agent" | "tool" | "pipeline";
        /**
         * CapabilityId
         * @description Dotted identifier, e.g. agent.run. Data, not an enum: new capabilities are additive.
         */
        CapabilityId: string;
        /** ProviderStatus */
        ProviderStatus: {
            available: boolean;
            version?: string;
            /** @description Why unavailable, e.g. "executable not found". */
            reason?: string;
        };
        /** PortName */
        PortName: string;
        /** MediaType */
        MediaType: string;
        /**
         * PortSpec
         * @description One named input or output of a capability. Output ports are files; their name is the output role.
         */
        PortSpec: {
            name: components["schemas"]["PortName"];
            /** @enum {unknown} */
            kind: "text" | "number" | "bool" | "enum" | "file";
            mediaTypes?: components["schemas"]["MediaType"][];
            required?: boolean;
            enum?: string[];
            description?: string;
        };
        /**
         * OutputPortSpec
         * @description An output port: always a file; its name is the output role.
         */
        OutputPortSpec: components["schemas"]["PortSpec"] & {
            /** @constant */
            kind?: "file";
        };
        /**
         * CapabilitySpec
         * @description Vendor-neutral contract of a capability: named inputs and output roles.
         */
        CapabilitySpec: {
            id: components["schemas"]["CapabilityId"];
            title: string;
            description?: string;
            inputs: components["schemas"]["PortSpec"][];
            outputs: components["schemas"]["OutputPortSpec"][];
        };
        /**
         * Connection
         * @description User-level configuration of a provider that needs one. Secret values are never returned, only whether each is set.
         */
        Connection: {
            enabled: boolean;
            secrets: {
                [key: string]: boolean;
            };
        };
        /** Provider */
        Provider: {
            id: string;
            kind: components["schemas"]["ProviderKind"];
            name: string;
            capabilities: components["schemas"]["CapabilityId"][];
            status: components["schemas"]["ProviderStatus"];
            /** @description Capability specs the provider publishes (custom capabilities or extra optional inputs). Others use the built-in catalog. */
            specs?: components["schemas"]["CapabilitySpec"][];
            /** @description Secret names the provider needs (values are write-only). */
            secrets?: string[];
            /** @description Sends project data to a remote service; disabled until the user enables it. */
            network?: boolean;
            connection?: components["schemas"]["Connection"];
        };
        /** ProviderList */
        ProviderList: components["schemas"]["Provider"][];
        /** ProviderId */
        ProviderId: string;
        /** CapabilityOffer */
        CapabilityOffer: {
            providerId: components["schemas"]["ProviderId"];
            name: string;
            available: boolean;
            spec?: components["schemas"]["CapabilitySpec"];
        };
        /**
         * CapabilityInfo
         * @description A capability usable in workflow tool/system steps: canonical spec plus the providers offering it (GET /v1/capabilities).
         */
        CapabilityInfo: {
            id: components["schemas"]["CapabilityId"];
            title: string;
            description?: string;
            inputs: components["schemas"]["PortSpec"][];
            outputs: components["schemas"]["OutputPortSpec"][];
            builtin: boolean;
            providers: components["schemas"]["CapabilityOffer"][];
        };
        /** CapabilityList */
        CapabilityList: components["schemas"]["CapabilityInfo"][];
        /**
         * Checkout
         * @description A Platform-managed Git worktree; path is project-relative.
         */
        Checkout: {
            path: string;
            branch: string;
            base: string;
        };
        /**
         * ExecutionState
         * @description Execution state (DOMAIN_MODEL 5.1). `waiting`: a Step awaits an Approval or a Worker. Clients must tolerate new values.
         * @enum {unknown}
         */
        ExecutionState: "queued" | "running" | "waiting" | "succeeded" | "failed" | "cancelled";
        /** ExecutionError */
        ExecutionError: {
            code: string;
            message: string;
        };
        /**
         * WorkItemId
         * @description Stable internal id of a Work Item: a ULID. Never reused.
         */
        WorkItemId: string;
        /**
         * WorkflowId
         * @description Lowercase slug that names the file `.amaru/workflows/<id>.yaml`, e.g. release-check. Immutable.
         */
        WorkflowId: string;
        /**
         * StepType
         * @enum {unknown}
         */
        StepType: "trigger" | "agent" | "tool" | "system" | "review" | "approval";
        /**
         * StepState
         * @description Step Execution state (DOMAIN_MODEL 5.2, ADR-0042, ADR-0044). Prototype `unsupported` is `refused` with a reason. Clients must tolerate new values.
         * @enum {unknown}
         */
        StepState: "pending" | "skipped" | "refused" | "awaiting_approval" | "queued" | "leased" | "running" | "succeeded" | "failed" | "timed_out" | "interrupted" | "cancelled";
        /**
         * AgentId
         * @description Human-referenceable slug, e.g. godot-developer. Immutable.
         */
        AgentId: string;
        /**
         * AgentResolution
         * @description preference: a providerPreference entry; fallback: preference set but unmet, first available used; default: no preference, first available used.
         * @enum {unknown}
         */
        AgentResolution: "preference" | "fallback" | "default";
        /**
         * SkillUse
         * @description Audit record of one Skill injected into a Step's context.
         */
        SkillUse: {
            name: components["schemas"]["AgentId"];
            version: string;
            /** @description SHA-256 of the Skill body. */
            hash: string;
        };
        /**
         * ResolvedAgent
         * @description Snapshot of the Agent a step ran with, recorded when the run is planned. A full copy: the run stays reconstructable after the Agent changes.
         */
        ResolvedAgent: {
            /**
             * @description strict: the provider ran with its own MCP servers, connectors and native skills shut out. ambient: it also saw whatever the user configured for that CLI. Absent on snapshots recorded before.
             * @enum {string}
             */
            toolIsolation?: "strict" | "ambient";
            worktreeWrite?: boolean;
            /** @description Shell command prefixes run in an OS sandbox in the worktree. Needs worktreeWrite. */
            worktreeCommands?: string[];
            id: components["schemas"]["AgentId"];
            name: string;
            role?: string;
            instructions: string;
            model?: string;
            providerPreference: components["schemas"]["ProviderId"][];
            providerId: components["schemas"]["ProviderId"];
            resolution: components["schemas"]["AgentResolution"];
            /** @description Revision of the Agent definition this snapshot was taken from. */
            revision: number;
            /** @description Hash of that revision (Agent.hash), so the definition is identified by content as well as by number. */
            hash: string;
            /** @description Skills injected into the Step's context, in injection order. Name, version and content hash identify what ran without storing Skill history. */
            skills?: components["schemas"]["SkillUse"][];
        };
        /**
         * TeamRole
         * @description A role label inside a Team, unique per Team.
         */
        TeamRole: string;
        /** StepTeam */
        StepTeam: {
            teamId: components["schemas"]["AgentId"];
            role: components["schemas"]["TeamRole"];
        };
        /**
         * StepVerdict
         * @description A review step's outcome. `changes_requested` fails the step, which ends the run.
         */
        StepVerdict: {
            /** @enum {unknown} */
            outcome: "approved" | "changes_requested";
            notes?: string;
        };
        /**
         * ApprovalState
         * @description The human gate of an approval step. While `pending` the step stays `running` and the run waits for a person.
         */
        ApprovalState: {
            /** @enum {unknown} */
            status: "pending" | "approved" | "rejected";
            message: string;
            note?: string;
            requestedAt: components["schemas"]["Timestamp"];
            decidedAt?: components["schemas"]["Timestamp"];
        };
        /** Sha256Hex */
        Sha256Hex: string;
        /**
         * OutputFile
         * @description A file a capability step produced. sha256/bytes are computed by the Platform (empty sha256 only when no inspector is configured).
         */
        OutputFile: {
            /** @description Where asset storage holds a copy (asset.upload). */
            url?: string;
            role: components["schemas"]["PortName"];
            path: string;
            mediaType: string;
            sha256: components["schemas"]["Sha256Hex"] | "";
            bytes: number;
        };
        /**
         * UsageSource
         * @description Provenance of a usage number (ADR-0033): reported by the provider, estimated by Amaru, or unknown. Unknown is never stored as zero.
         * @enum {unknown}
         */
        UsageSource: "reported" | "estimated" | "unknown";
        /**
         * UsageReport
         * @description The measurements of one usage record, without Platform identity. This is what a Provider or Worker reports (ADR-0033). Every number is a measurement with a source; `value` is absent when the source is `unknown`.
         */
        UsageReport: {
            provider?: string;
            model?: string;
            inputTokens?: {
                value?: number;
                source: components["schemas"]["UsageSource"];
            } & (unknown & unknown);
            outputTokens?: {
                value?: number;
                source: components["schemas"]["UsageSource"];
            } & (unknown & unknown);
            cacheReadTokens?: {
                value?: number;
                source: components["schemas"]["UsageSource"];
            } & (unknown & unknown);
            cacheWriteTokens?: {
                value?: number;
                source: components["schemas"]["UsageSource"];
            } & (unknown & unknown);
            credits?: {
                value?: number;
                source: components["schemas"]["UsageSource"];
            } & (unknown & unknown);
            wallDurationMs?: {
                value?: number;
                source: components["schemas"]["UsageSource"];
            } & (unknown & unknown);
            cost?: {
                amount?: string;
                currency?: string;
                source: components["schemas"]["UsageSource"];
                /** @description Required when source is estimated. */
                priceTableVersion?: string;
            } & (unknown & unknown & unknown);
            environmentId?: string;
            costClass?: string;
        };
        /**
         * UsageRecord
         * @description One usage record of a Step Execution (OBS-002, ADR-0033). Every number is a measurement with a source; `value` is absent when the source is `unknown`. Replaces the prototype `Usage` shape. Cost is a decimal string with its currency, never a float.
         */
        UsageRecord: {
            id?: string;
            stepExecutionId: string;
            capturedAt: components["schemas"]["Timestamp"];
        } & components["schemas"]["UsageReport"];
        /**
         * ExternalRef
         * @description Provider-side job of a remote step.
         */
        ExternalRef: {
            providerId: components["schemas"]["ProviderId"];
            jobId: string;
            submittedAt: components["schemas"]["Timestamp"];
        };
        /**
         * StepExecution
         * @description Execution state of one workflow step inside a workflow run. The parent Execution stays the canonical overall run.
         */
        StepExecution: {
            stepId: string;
            name: string;
            type: components["schemas"]["StepType"];
            capability?: components["schemas"]["CapabilityId"];
            /** @description Decided when the run is planned: whether this step can run at all. Progress counts only executable steps. */
            executable: boolean;
            state: components["schemas"]["StepState"];
            reason?: string;
            startedAt?: components["schemas"]["Timestamp"];
            endedAt?: components["schemas"]["Timestamp"];
            error?: components["schemas"]["ExecutionError"];
            outputs?: string[];
            agent?: components["schemas"]["ResolvedAgent"];
            team?: components["schemas"]["StepTeam"];
            /** @description The agent's final text for an agent or review step (capped); what a review step reads. */
            answer?: string;
            /** @description The step a review or approval step looks at. */
            reviews?: string;
            verdict?: components["schemas"]["StepVerdict"];
            approval?: components["schemas"]["ApprovalState"];
            providerId?: components["schemas"]["ProviderId"];
            /** @description Capability input the step ran with (variables and data edges substituted). Provenance; never credentials. */
            input?: {
                [key: string]: string;
            };
            files?: components["schemas"]["OutputFile"][];
            /** @description Usage records of this Step Execution (ADR-0033); empty or absent when the provider reported nothing. */
            usage?: components["schemas"]["UsageRecord"][];
            external?: components["schemas"]["ExternalRef"];
        } & (unknown & unknown & unknown);
        /** Execution */
        Execution: {
            checkout?: components["schemas"]["Checkout"];
            id: string;
            projectId: string;
            /** @description Capability of the Execution's only Step. Absent when the Execution has more than one Step; `steps` is authoritative. */
            capability?: components["schemas"]["CapabilityId"];
            /** @description Provider that ran the Execution's only Step, when the Platform recorded it. Absent otherwise. */
            providerId?: string;
            /** @description What was requested. Present on executions created by this Platform; user-authored text, never credentials. */
            input?: {
                prompt?: string;
                /** @description Artifact id (project-relative note path) for asset.generate. */
                artifactId?: string;
            } & (unknown | unknown);
            state: components["schemas"]["ExecutionState"];
            createdAt: components["schemas"]["Timestamp"];
            startedAt?: components["schemas"]["Timestamp"];
            endedAt?: components["schemas"]["Timestamp"];
            error?: components["schemas"]["ExecutionError"];
            /** @description Work Item this execution was started for. Absent for executions not tied to a Work Item. Not a status: a Work Item's status never mirrors its executions. */
            workItemId?: components["schemas"]["WorkItemId"];
            /** @description Workflow this execution was started from (POST /workflows/{id}/run). Absent otherwise. */
            workflowId?: components["schemas"]["WorkflowId"];
            /** @description Project-relative files the execution produced (asset.generate; workflow runs: the union of step outputs). Absent otherwise. */
            outputs?: string[];
            /** @description Ordered Step Executions of the run, in planned order: the authoritative description of what the Execution runs. getExecution and cancelExecution responses include them. */
            steps?: components["schemas"]["StepExecution"][];
        } & (unknown & unknown & unknown);
        /** ExecutionList */
        ExecutionList: components["schemas"]["Execution"][];
        /** CreateExecution */
        CreateExecution: {
            capability: components["schemas"]["CapabilityId"];
            providerId?: string;
            input: {
                prompt?: string;
                /** @description Artifact id (project-relative note path) for asset.generate. */
                artifactId?: string;
            } & (unknown | unknown);
            /** @description Caller-generated key for one command request; conflicting reuse is conflict (ADR-0058). */
            idempotencyKey: string;
            workItemId?: components["schemas"]["WorkItemId"];
        };
        /**
         * FailureCode
         * @description Why something failed, as a closed set. The text of an error stays in Runtime, because it can hold paths, prompts or secrets.
         * @enum {unknown}
         */
        FailureCode: "timed_out" | "idle_timed_out" | "agent_failed" | "check_failed" | "process_failed" | "output_invalid" | "input_rejected" | "capability_unavailable" | "isolation_unavailable" | "lease_lost" | "authority_expired" | "authority_revoked" | "budget_exceeded" | "provider_unavailable" | "interrupted" | "internal";
        /**
         * EvidenceExecutionSnapshot
         * @description The captured Execution in an Evidence response: identity, state and times (ADR-0111). It is not Execution.json, which may hold prompts, inputs and answers. Per-Step facts are in `metadata.steps`.
         */
        EvidenceExecutionSnapshot: {
            id: string;
            projectId: string;
            state: components["schemas"]["ExecutionState"];
            createdAt: components["schemas"]["Timestamp"];
            startedAt?: components["schemas"]["Timestamp"];
            endedAt?: components["schemas"]["Timestamp"];
            workItemId?: components["schemas"]["WorkItemId"];
            workflowId?: components["schemas"]["WorkflowId"];
            failureCode?: components["schemas"]["FailureCode"];
        };
        /**
         * Digest
         * @description `sha256:` followed by 64 lowercase hex characters.
         */
        Digest: string;
        ContextRef: {
            format: string;
            hash: components["schemas"]["Digest"];
            createdAt: components["schemas"]["Timestamp"];
            /** @description How many items the assembled context holds. The document itself is not returned. */
            items: number;
        };
        ArtifactVersionRef: {
            artifactId: string;
            version: number;
            hash: components["schemas"]["Digest"];
            size: number;
            mediaType: string;
            path?: string;
            attemptId: string;
            createdAt: components["schemas"]["Timestamp"];
        };
        UsageCapture: {
            attemptId: string;
            capturedAt: components["schemas"]["Timestamp"];
            reports: components["schemas"]["UsageReport"][];
        };
        StepEvidence: {
            stepId: string;
            state?: components["schemas"]["StepState"];
            startedAt?: components["schemas"]["Timestamp"];
            endedAt?: components["schemas"]["Timestamp"];
            failureCode?: components["schemas"]["FailureCode"];
            /** @description The Step's current attempt, when it was leased. */
            attemptId?: string;
            /** @description Hash of the Step's inputs; the inputs themselves are not returned. */
            inputsHash?: components["schemas"]["Digest"];
            agent?: components["schemas"]["ResolvedAgent"];
            skills: components["schemas"]["SkillUse"][];
            context?: components["schemas"]["ContextRef"];
            /** @description Artifact versions the Step produced, ordered by Artifact id. */
            artifacts: components["schemas"]["ArtifactVersionRef"][];
            /** @description Accepted Worker-result receipts, by attempt. An empty `reports` list is an accepted result that reported no usage; usage is then unknown, not zero. */
            usage: components["schemas"]["UsageCapture"][];
        };
        EvidenceEvent: {
            seq: number;
            /** @description The journal kind, such as `step.succeeded` or `execution.cancel_requested`. Clients show an unknown kind as unknown. */
            kind: string;
            at: components["schemas"]["Timestamp"];
            /** @description The public Step id, for a Step's Event. */
            stepId?: string;
        };
        /**
         * Ulid
         * @description Crockford base32 ULID (POLICY_AND_APPROVAL_SHAPES conventions).
         */
        Ulid: string;
        /**
         * ApprovalGate
         * @description What the Approval gates. `capability` is present for `policy_required`.
         */
        ApprovalGate: {
            /** @enum {unknown} */
            kind: "step_approval" | "policy_required" | "work_item_acceptance";
            stepExecutionId?: string;
            workItemId?: components["schemas"]["WorkItemId"];
            capability?: string;
            policyEvaluationId?: string;
        };
        /**
         * PolicyResource
         * @description What the action touches; `type` selects the matching rule. Secrets appear by name only.
         */
        PolicyResource: {
            /** @enum {unknown} */
            type: "git_ref" | "url" | "host" | "path" | "plugin" | "secret" | "tracker_item" | "deploy_target" | "pull_request" | "repository";
        } & {
            [key: string]: unknown;
        };
        /**
         * ApprovalOccurrence
         * @description The one occurrence an Approval authorizes: (Step Execution id, Capability, resource). Decided by ADR-0048 (accepted 2026-10-26, Q56).
         */
        ApprovalOccurrence: {
            stepExecutionId: string;
            capability: string;
            resource: components["schemas"]["PolicyResource"];
        };
        /**
         * Role
         * @description Fixed role set, no custom roles (ADR-0038). Clients must tolerate new values.
         * @enum {unknown}
         */
        Role: "owner" | "admin" | "maintainer" | "contributor" | "viewer";
        /**
         * Principal
         * @description Whoever or whatever a request or decision is attributed to (ADR-0038). Only `human` may decide an Approval. `agent` and `trigger` require a human `sponsor`: for `trigger` that is ADR-0048 (accepted 2026-10-26, Q57); the `agent` rule is in POLICY_AND_APPROVAL_SHAPES section 2.
         */
        Principal: {
            /** @enum {unknown} */
            kind: "human" | "agent" | "trigger" | "plugin";
            id: string;
            displayName?: string;
            organizationRole?: components["schemas"]["Role"];
            projectRole?: components["schemas"]["Role"] | null;
            /** @description Id of the accountable human principal. */
            sponsor?: string;
            teams?: string[];
        } & (unknown & unknown);
        /**
         * ApprovalRequirement
         * @description Copied from the Policy output at request time so a later configuration change does not rewrite what the approver was asked to satisfy.
         */
        ApprovalRequirement: {
            minRole: components["schemas"]["Role"];
            requiredTeam?: string;
            separationOfDuties?: {
                enabled: boolean;
                differFrom?: ("initiator" | "agentSponsor")[];
                /** @enum {unknown} */
                reason?: "single_user_install";
            };
            expiresAt?: components["schemas"]["Timestamp"];
        };
        /**
         * EvidenceItem
         * @description One reference into the Evidence view an Approval was shown (POLICY_AND_APPROVAL_SHAPES 3.2). References and hashes only; never content or secrets.
         */
        EvidenceItem: {
            /** @constant */
            kind: "execution";
            id: string;
        } | {
            /** @constant */
            kind: "step_execution";
            id: string;
        } | {
            /** @constant */
            kind: "commit";
            sha: string;
            repository: string;
        } | {
            /** @constant */
            kind: "diff";
            hash: components["schemas"]["Digest"];
        } | {
            /** @constant */
            kind: "artifact";
            id: string;
            hash: components["schemas"]["Digest"];
        } | {
            /** @constant */
            kind: "check_result";
            id: string;
            hash: components["schemas"]["Digest"];
            /** @enum {unknown} */
            outcome: "passed" | "failed" | "errored" | "skipped";
        } | {
            /** @constant */
            kind: "definition";
            commit: string;
            contentHash: components["schemas"]["Digest"];
            dirty: boolean;
        } | {
            /** @constant */
            kind: "step_inputs";
            hash: components["schemas"]["Digest"];
        } | {
            /** @constant */
            kind: "skill";
            id: string;
            hash: components["schemas"]["Digest"];
        } | {
            /** @constant */
            kind: "agent";
            id: string;
            hash: components["schemas"]["Digest"];
        } | {
            /** @constant */
            kind: "context";
            id: string;
            hash: components["schemas"]["Digest"];
        };
        /** ApprovalDecisionRecord */
        ApprovalDecisionRecord: {
            /** @enum {unknown} */
            outcome: "approved" | "rejected";
            approver: components["schemas"]["Principal"];
            /** @description Free text. Must not contain secret values. */
            rationale?: string;
            decidedAt: components["schemas"]["Timestamp"];
        };
        /**
         * Approval
         * @description A human decision bound to specific Evidence (ADR-0036). `approved` and `rejected` are terminal and immutable. `occurrence` and the use-time digest check are decided by ADR-0048 (accepted 2026-10-26, Q56).
         */
        Approval: {
            /** @constant */
            schemaVersion: 1;
            id: components["schemas"]["Ulid"];
            organizationId?: components["schemas"]["Ulid"];
            projectId: string;
            /** @enum {unknown} */
            state: "requested" | "approved" | "rejected" | "expired" | "voided";
            gate: components["schemas"]["ApprovalGate"];
            occurrence?: components["schemas"]["ApprovalOccurrence"];
            requester: components["schemas"]["Principal"];
            requirement: components["schemas"]["ApprovalRequirement"];
            evidence: {
                digest: components["schemas"]["Digest"];
                items: components["schemas"]["EvidenceItem"][];
            };
            decision?: components["schemas"]["ApprovalDecisionRecord"];
            requestedAt: components["schemas"]["Timestamp"];
            replaces?: components["schemas"]["Ulid"] | null;
            voidedBy?: string | null;
        } & (unknown & unknown & unknown & unknown & unknown);
        AuditRecord: {
            seq: number;
            at: components["schemas"]["Timestamp"];
            kind: string;
            actor: string;
            /** @enum {unknown} */
            actorKind: "human" | "platform" | "policy";
            targetType: string;
            targetId: string;
            projectId?: string;
            reason: string;
        };
        Completeness: {
            /** @enum {unknown} */
            kind: "context" | "diff" | "log" | "check" | "usage" | "workspace_snapshot";
            stepId?: string;
            attemptId?: string;
            /** @enum {unknown} */
            status: "captured" | "pending" | "unavailable" | "expired" | "not_applicable";
            /**
             * @description Why the Evidence is not captured. `not_recorded`: the Step ended and the Platform holds no record of this kind, without knowing why. Clients show an unknown future value as unknown.
             * @enum {unknown}
             */
            reason?: "recorder_not_implemented" | "producer_failed" | "not_yet_produced" | "not_recorded";
        } & unknown;
        EvidenceMetadata: {
            execution: components["schemas"]["EvidenceExecutionSnapshot"];
            /** @description The Execution was in a terminal state at the snapshot. Terminal does not mean complete. */
            terminal: boolean;
            /** @constant */
            consistency: "snapshot";
            /** @description Per-Step Evidence, in the Execution's Step order. */
            steps: components["schemas"]["StepEvidence"][];
            /** @description Every Execution Event in its per-Execution sequence, contiguous from 1: what happened and when, without payload. A Step's state is in `steps`. */
            events: components["schemas"]["EvidenceEvent"][];
            approvals: components["schemas"]["Approval"][];
            /** @description Audit log entries of this Execution's Approvals, in sequence order. */
            audit: components["schemas"]["AuditRecord"][];
            completeness: components["schemas"]["Completeness"][];
        };
        BlobAvailability: {
            hash: components["schemas"]["Digest"];
            /** @enum {unknown} */
            status: "available" | "missing" | "expired" | "not_checked";
            checkedAt?: components["schemas"]["Timestamp"];
        } & unknown;
        /**
         * ExecutionEvidence
         * @description Everything the Platform recorded about one Execution, read in one metadata snapshot (FEAT-ART-002, ADR-0071). `metadata` is covered by `metadataDigest`; `availability` reports stored bytes at read time and is outside the digest. Absent Evidence is listed in `metadata.completeness`, never inferred.
         */
        ExecutionEvidence: {
            metadata: components["schemas"]["EvidenceMetadata"];
            /** @description Server-issued SHA-256 identity of the deterministic public `metadata` projection. Opaque to clients; not an Approval Evidence digest. */
            metadataDigest: components["schemas"]["Digest"];
            availability: components["schemas"]["BlobAvailability"][];
            $defs: {
                EvidenceMetadata: {
                    execution: components["schemas"]["EvidenceExecutionSnapshot"];
                    /** @description The Execution was in a terminal state at the snapshot. Terminal does not mean complete. */
                    terminal: boolean;
                    /** @constant */
                    consistency: "snapshot";
                    /** @description Per-Step Evidence, in the Execution's Step order. */
                    steps: components["schemas"]["StepEvidence"][];
                    /** @description Every Execution Event in its per-Execution sequence, contiguous from 1: what happened and when, without payload. A Step's state is in `steps`. */
                    events: components["schemas"]["EvidenceEvent"][];
                    approvals: components["schemas"]["Approval"][];
                    /** @description Audit log entries of this Execution's Approvals, in sequence order. */
                    audit: components["schemas"]["AuditRecord"][];
                    completeness: components["schemas"]["Completeness"][];
                };
                StepEvidence: {
                    stepId: string;
                    state?: components["schemas"]["StepState"];
                    startedAt?: components["schemas"]["Timestamp"];
                    endedAt?: components["schemas"]["Timestamp"];
                    failureCode?: components["schemas"]["FailureCode"];
                    /** @description The Step's current attempt, when it was leased. */
                    attemptId?: string;
                    /** @description Hash of the Step's inputs; the inputs themselves are not returned. */
                    inputsHash?: components["schemas"]["Digest"];
                    agent?: components["schemas"]["ResolvedAgent"];
                    skills: components["schemas"]["SkillUse"][];
                    context?: components["schemas"]["ContextRef"];
                    /** @description Artifact versions the Step produced, ordered by Artifact id. */
                    artifacts: components["schemas"]["ArtifactVersionRef"][];
                    /** @description Accepted Worker-result receipts, by attempt. An empty `reports` list is an accepted result that reported no usage; usage is then unknown, not zero. */
                    usage: components["schemas"]["UsageCapture"][];
                };
                EvidenceEvent: {
                    seq: number;
                    /** @description The journal kind, such as `step.succeeded` or `execution.cancel_requested`. Clients show an unknown kind as unknown. */
                    kind: string;
                    at: components["schemas"]["Timestamp"];
                    /** @description The public Step id, for a Step's Event. */
                    stepId?: string;
                };
                ContextRef: {
                    format: string;
                    hash: components["schemas"]["Digest"];
                    createdAt: components["schemas"]["Timestamp"];
                    /** @description How many items the assembled context holds. The document itself is not returned. */
                    items: number;
                };
                ArtifactVersionRef: {
                    artifactId: string;
                    version: number;
                    hash: components["schemas"]["Digest"];
                    size: number;
                    mediaType: string;
                    path?: string;
                    attemptId: string;
                    createdAt: components["schemas"]["Timestamp"];
                };
                UsageCapture: {
                    attemptId: string;
                    capturedAt: components["schemas"]["Timestamp"];
                    reports: components["schemas"]["UsageReport"][];
                };
                AuditRecord: {
                    seq: number;
                    at: components["schemas"]["Timestamp"];
                    kind: string;
                    actor: string;
                    /** @enum {unknown} */
                    actorKind: "human" | "platform" | "policy";
                    targetType: string;
                    targetId: string;
                    projectId?: string;
                    reason: string;
                };
                Completeness: {
                    /** @enum {unknown} */
                    kind: "context" | "diff" | "log" | "check" | "usage" | "workspace_snapshot";
                    stepId?: string;
                    attemptId?: string;
                    /** @enum {unknown} */
                    status: "captured" | "pending" | "unavailable" | "expired" | "not_applicable";
                    /**
                     * @description Why the Evidence is not captured. `not_recorded`: the Step ended and the Platform holds no record of this kind, without knowing why. Clients show an unknown future value as unknown.
                     * @enum {unknown}
                     */
                    reason?: "recorder_not_implemented" | "producer_failed" | "not_yet_produced" | "not_recorded";
                } & unknown;
                BlobAvailability: {
                    hash: components["schemas"]["Digest"];
                    /** @enum {unknown} */
                    status: "available" | "missing" | "expired" | "not_checked";
                    checkedAt?: components["schemas"]["Timestamp"];
                } & unknown;
            };
        };
        /** CancelExecution */
        CancelExecution: {
            /** @description Caller-generated key for one command request; conflicting reuse is conflict (ADR-0058). */
            idempotencyKey: string;
            reason?: string;
        };
        /**
         * EventBase
         * @description Common fields of every persisted event (WRK-003). `seq` is the per-Project cursor: strictly increasing, and the value a client sends to resume. It may skip numbers on the wire, because event kinds without a public shape are not delivered (ADR-0075); a skipped number is not a lost event. `id` is stable across redelivery (clients deduplicate on it). `resource` names what the event is about; `correlationId` links events caused by the same request or Execution.
         */
        EventBase: {
            id: components["schemas"]["Ulid"];
            seq: number;
            type: string;
            time: components["schemas"]["Timestamp"];
            projectId: string;
            executionId?: string;
            resource: {
                type: string;
                id: string;
            };
            correlationId?: string;
            data: Record<string, never>;
        };
        /**
         * ExecutionLifecycle
         * @description created / started / waiting / completed / cancelled. Terminal events are final.
         */
        ExecutionLifecycle: components["schemas"]["EventBase"] & {
            /** @enum {unknown} */
            type?: "execution.created" | "execution.started" | "execution.waiting" | "execution.completed" | "execution.cancelled";
            data?: {
                /** @enum {unknown} */
                state: "queued" | "running" | "waiting" | "succeeded" | "cancelled";
            };
        };
        /** ExecutionFailed */
        ExecutionFailed: components["schemas"]["EventBase"] & {
            /** @constant */
            type?: "execution.failed";
            data?: {
                /** @constant */
                state: "failed";
                error: {
                    code: string;
                    message: string;
                };
            };
        };
        /**
         * ExecutionOutput
         * @description Provider-neutral output chunk. `stream` is a role, not a pipe: message = agent prose, log = diagnostics.
         */
        ExecutionOutput: components["schemas"]["EventBase"] & {
            /** @constant */
            type?: "execution.output";
            data?: {
                /** @enum {unknown} */
                stream: "message" | "log";
                text: string;
                /** @description Workflow step this output belongs to; absent outside workflow runs. */
                stepId?: string;
            };
        };
        /** ExecutionProgress */
        ExecutionProgress: components["schemas"]["EventBase"] & {
            /** @constant */
            type?: "execution.progress";
            data?: {
                message: string;
                percent?: number;
            };
        };
        /**
         * ExecutionStep
         * @description A Step Execution of a workflow run changed state. `failed` carries `error`; `skipped`/`refused` carry `reason`; `succeeded` may carry `outputs`.
         */
        ExecutionStep: components["schemas"]["EventBase"] & {
            /** @constant */
            type?: "execution.step";
            data?: {
                stepId: string;
                /** @enum {unknown} */
                state: "pending" | "skipped" | "refused" | "awaiting_approval" | "queued" | "leased" | "running" | "succeeded" | "failed" | "timed_out" | "interrupted" | "cancelled";
                reason?: string;
                error?: {
                    code: string;
                    message: string;
                };
                outputs?: string[];
                providerId?: string;
                files?: components["schemas"]["OutputFile"][];
                usage?: components["schemas"]["UsageReport"][];
                external?: components["schemas"]["ExternalRef"];
                verdict?: components["schemas"]["StepVerdict"];
                approval?: components["schemas"]["ApprovalState"];
            } & (unknown & unknown);
        };
        /**
         * ArtifactGenerated
         * @description Files produced by an asset.generate execution, published just before it completes.
         */
        ArtifactGenerated: components["schemas"]["EventBase"] & {
            /** @constant */
            type?: "artifact.generated";
            data?: {
                paths: string[];
            };
        };
        /** PlatformState */
        PlatformState: components["schemas"]["EventBase"] & {
            /** @constant */
            type?: "platform.state";
            data?: {
                /** @enum {unknown} */
                state: "ready" | "shutting_down";
            };
        };
        /**
         * CatalogChanged
         * @description Agent, Workflow or Team definitions changed, through the API or on disk; `ids` are the ones that changed. Clients refetch the list (ADR-0074).
         */
        CatalogChanged: components["schemas"]["EventBase"] & {
            /** @enum {unknown} */
            type?: "agent.changed" | "workflow.changed" | "team.changed";
            data?: {
                ids: string[];
            };
        };
        /**
         * WorkChanged
         * @description A Work Package or Work Item was created or updated by a committed command (ADR-0074 §2). Clients apply the versioned data or refetch.
         */
        WorkChanged: components["schemas"]["EventBase"] & ({
            /** @enum {unknown} */
            type?: "work.package.changed" | "work.item.changed";
            data?: {
                /** @description The Work Package or Work Item id. */
                id: string;
                /** @description The Package of a Work Item; absent for a Work Package. */
                packageId?: string;
                /**
                 * @description What the command did. No API deletes Work yet, so deleted is not produced (ADR-0074 §2).
                 * @enum {unknown}
                 */
                change: "created" | "updated" | "deleted";
                /** @description The version the command produced, or for deleted the last version (ADR-0070 §4). */
                version: number;
                /** @description The status after the change: a WorkPackageStatus or WorkItemStatus. */
                status: string;
                /** @description Present only when the status changed. */
                previousStatus?: string;
                /** @description The trimmed reason of a done → in_progress move of a Work Item, and only then (ADR-0070 §3). */
                reopenReason?: string;
                /** @description On a reopened Work Item only: the in_progress Work Items of the same Project that depend on it, sorted ascending. They are not changed (ADR-0076 §4). */
                regressedDependents?: string[];
                /** @description Who made the change: the authenticated human. A label is display text when one is known, never a credential. */
                actor: {
                    /** @constant */
                    kind: "human";
                    label?: string;
                };
            };
        } & (unknown & unknown & unknown));
        /**
         * DeliveryLoopDecisionEvent
         * @description The delivery loop recorded a decision.
         */
        DeliveryLoopDecisionEvent: components["schemas"]["EventBase"] & {
            /** @constant */
            type?: "delivery_loop.decision";
            data?: {
                packageId: string;
                decision: Record<string, never>;
            };
        };
        /**
         * CheckoutEvent
         * @description A Platform worktree was prepared or removed.
         */
        CheckoutEvent: components["schemas"]["EventBase"] & {
            /** @enum {unknown} */
            type?: "checkout.prepared" | "checkout.removed";
            data?: {
                workItemId: string;
                checkout: Record<string, never>;
            };
        };
        /**
         * PullRequestEvent
         * @description A normalized pull request event from the Git host. Never the raw payload.
         */
        PullRequestEvent: components["schemas"]["EventBase"] & {
            /** @enum {unknown} */
            type?: "pr.opened" | "pr.closed" | "pr.merged" | "pr.reviewed" | "pr.commented" | "pr.updated";
            data?: {
                repo: string;
                number: number;
                action: string;
                branch?: string;
                url?: string;
                merged?: boolean;
                reviewState?: string;
                /** @enum {unknown} */
                source: "webhook" | "resync" | "reconcile";
                deliveryId?: string;
            };
        };
        /**
         * CheckEvent
         * @description A check suite, check run or workflow run finished on the Git host (or the startup resync re-read a pull request awaiting CI). Never the raw payload.
         */
        CheckEvent: components["schemas"]["EventBase"] & {
            /** @constant */
            type?: "pr.checks";
            data?: {
                repo: string;
                sha: string;
                branch?: string;
                /** @enum {unknown} */
                source: "webhook" | "resync" | "reconcile";
                deliveryId?: string;
            };
        };
        /**
         * IssueEvent
         * @description A normalized issue event from the Git host; issue intake re-syncs the repository. Never the raw payload.
         */
        IssueEvent: components["schemas"]["EventBase"] & {
            /** @constant */
            type?: "issue.changed";
            data?: {
                repo: string;
                number: number;
                /** @enum {unknown} */
                action: "opened" | "edited" | "closed" | "reopened" | "labeled" | "unlabeled";
                /** @enum {unknown} */
                source: "webhook";
                deliveryId?: string;
            };
        };
        /**
         * ReconcileCompleted
         * @description One periodic (or startup) reconcile pass against the Git host finished. error is at most 200 characters and never a secret.
         */
        ReconcileCompleted: components["schemas"]["EventBase"] & {
            /** @constant */
            type?: "reconcile.completed";
            data?: {
                /** @enum {unknown} */
                scope: "delivery_loop";
                ok: boolean;
                partial: boolean;
                created: number;
                updated: number;
                unchanged: number;
                errors: number;
                error?: string;
                durationMs: number;
            };
        };
        /**
         * ApprovalEvent
         * @description Approval state change: previous and new state plus the evidence digest (POLICY_AND_APPROVAL_SHAPES 3.3). No rationale text and no secrets.
         */
        ApprovalEvent: components["schemas"]["EventBase"] & {
            /** @enum {unknown} */
            type?: "approval.requested" | "approval.approved" | "approval.rejected" | "approval.expired" | "approval.voided";
            data?: {
                approvalId: components["schemas"]["Ulid"];
                /** @enum {unknown} */
                previousState?: "requested" | "approved" | "rejected" | "expired" | "voided";
                /** @enum {unknown} */
                state: "requested" | "approved" | "rejected" | "expired" | "voided";
                evidenceDigest: components["schemas"]["Digest"];
                replaces?: components["schemas"]["Ulid"];
            };
        };
        /**
         * PolicyEvaluated
         * @description Every Policy evaluation is recorded (ADR-0037): the input hash, the decision and the reason codes.
         */
        PolicyEvaluated: components["schemas"]["EventBase"] & {
            /** @constant */
            type?: "policy.evaluated";
            data?: {
                requestId: components["schemas"]["Ulid"];
                /** @enum {unknown} */
                decision: "allow" | "require_approval" | "deny";
                inputHash: components["schemas"]["Digest"];
                reasonCodes: string[];
            };
        };
        /**
         * GrantChanged
         * @description A Grant was created, lapsed or revoked (ADR-0037).
         */
        GrantChanged: components["schemas"]["EventBase"] & {
            /** @enum {unknown} */
            type?: "grant.created" | "grant.lapsed" | "grant.revoked";
            data?: {
                grantId: components["schemas"]["Ulid"];
                /** @enum {unknown} */
                status: "active" | "lapsed" | "revoked" | "expired";
            };
        };
        /**
         * UsageRecorded
         * @description A usage record was captured for a Step Execution (OBS-002, ADR-0033). The numbers are on the UsageRecord; the event carries only the reference.
         */
        UsageRecorded: components["schemas"]["EventBase"] & {
            /** @constant */
            type?: "usage.recorded";
            data?: {
                stepExecutionId: string;
                usageRecordId: string;
            };
        };
        /**
         * ResultRejectedStale
         * @description A Worker result carried a fencing token below the Step's current one and was rejected (ADR-0044 point 4).
         */
        ResultRejectedStale: components["schemas"]["EventBase"] & {
            /** @constant */
            type?: "result.rejected_stale";
            data?: {
                attemptId: string;
                presentedToken: number;
                currentToken: number;
            };
        };
        /**
         * Event
         * @description A seq-numbered event frame. Clients must ignore unknown event types and unknown fields (additive evolution within v1, ADR-0025).
         */
        Event: components["schemas"]["ExecutionLifecycle"] | components["schemas"]["ExecutionFailed"] | components["schemas"]["ExecutionOutput"] | components["schemas"]["ExecutionProgress"] | components["schemas"]["ExecutionStep"] | components["schemas"]["ArtifactGenerated"] | components["schemas"]["PlatformState"] | components["schemas"]["CatalogChanged"] | components["schemas"]["WorkChanged"] | components["schemas"]["DeliveryLoopDecisionEvent"] | components["schemas"]["CheckoutEvent"] | components["schemas"]["PullRequestEvent"] | components["schemas"]["CheckEvent"] | components["schemas"]["IssueEvent"] | components["schemas"]["ReconcileCompleted"] | components["schemas"]["ApprovalEvent"] | components["schemas"]["PolicyEvaluated"] | components["schemas"]["GrantChanged"] | components["schemas"]["UsageRecorded"] | components["schemas"]["ResultRejectedStale"];
        /**
         * ResyncRequired
         * @description Sent instead of replay when the requested cursor cannot be served (older than retained history, or ahead of `lastSeq`). The client must reload state through the HTTP API and resume from `resumeFrom`.
         */
        ResyncRequired: {
            /** @constant */
            type: "resync_required";
            /** @enum {unknown} */
            reason: "cursor_too_old" | "cursor_ahead" | "history_unavailable";
            resumeFrom: number;
        };
        /**
         * EventList
         * @description Persisted events of one Project or Execution, oldest first. `nextCursor` is the `seq` to resume from. When the requested cursor cannot be served the list carries `resync` and no events (no partial history alongside it).
         */
        EventList: {
            events: components["schemas"]["Event"][];
            nextCursor?: number;
            resync?: components["schemas"]["ResyncRequired"];
        };
        /**
         * WorkPackageId
         * @description Stable internal id of a Work Package: a ULID. Never reused.
         */
        WorkPackageId: string;
        /**
         * WorkPackageStatus
         * @enum {unknown}
         */
        WorkPackageStatus: "planned" | "active" | "completed" | "cancelled";
        /** WorkPackage */
        WorkPackage: {
            id: components["schemas"]["WorkPackageId"];
            title: string;
            summary: string;
            status: components["schemas"]["WorkPackageStatus"];
            /** @description Domain revision of this record: 1 on create, one more on every update (ADR-0070 §4). Not an Event cursor. */
            version: number;
            createdAt: components["schemas"]["Timestamp"];
            updatedAt: components["schemas"]["Timestamp"];
        };
        /** WorkPackageList */
        WorkPackageList: components["schemas"]["WorkPackage"][];
        /** CreateWorkPackage */
        CreateWorkPackage: {
            /** @description Caller-generated key for one command request; a retry with the same request returns the original outcome, and conflicting reuse is conflict (ADR-0058, ADR-0070 §4). */
            idempotencyKey: string;
            title: string;
            summary?: string;
        };
        /**
         * UpdateWorkPackage
         * @description A patch of one Work Package. It must change at least one field besides the command metadata.
         */
        UpdateWorkPackage: {
            /** @description Caller-generated key for one command request; a retry with the same request returns the original outcome, and conflicting reuse is conflict (ADR-0058, ADR-0070 §4). */
            idempotencyKey: string;
            /** @description The version the caller read; any other stored version is conflict and nothing changes (ADR-0070 §4). */
            expectedVersion: number;
            title?: string;
            summary?: string;
            status?: components["schemas"]["WorkPackageStatus"];
        };
        /**
         * IssueDep
         * @description One issue another issue is blocked by. Only a blocker closed as completed is resolved.
         */
        IssueDep: {
            repo: string;
            number: number;
            /** @enum {unknown} */
            state: "open" | "closed";
            /** @description completed | not_planned | duplicate | reopened */
            stateReason?: string;
        };
        /**
         * IssueRef
         * @description The issue a Work Item was imported from (WorkItem.external); (repo, number) identifies it.
         */
        IssueRef: {
            /** @constant */
            provider: "github";
            repo: string;
            number: number;
            url?: string;
            updatedAt: components["schemas"]["Timestamp"];
            /** @enum {unknown} */
            state: "open" | "closed";
            labels?: string[];
            /** @description GitHub issue dependencies: the issues this one is blocked by. */
            blockedBy?: components["schemas"]["IssueDep"][];
        };
        /**
         * WorkKey
         * @description Display key of a Work Item, <PROJECTKEY>-<n>, unique per Instance. For people to read and cite; the ULID id is the identity. Format proposed, not decided.
         */
        WorkKey: string;
        /**
         * WorkItemStatus
         * @enum {unknown}
         */
        WorkItemStatus: "todo" | "in_progress" | "blocked" | "done";
        /**
         * WorkOwner
         * @description The responsible human. Agents and Teams are assignees, not owners (DOMAIN_MODEL section 7).
         */
        WorkOwner: {
            /** @enum {unknown} */
            kind: "human";
            label?: string;
        };
        /** WorkItem */
        WorkItem: {
            dependsOn?: components["schemas"]["WorkItemId"][];
            /** @description The linked Workflow id as stored; the Workflow may since have been deleted (ADR-0076 §2). */
            workflowId?: components["schemas"]["WorkflowId"];
            /** @description Not set by the Platform yet: no issue import exists (ADR-0076 §3). */
            external?: components["schemas"]["IssueRef"];
            id: components["schemas"]["WorkItemId"];
            key: components["schemas"]["WorkKey"];
            packageId: components["schemas"]["WorkPackageId"];
            title: string;
            intent: string;
            status: components["schemas"]["WorkItemStatus"];
            blockedReason?: string;
            owner: components["schemas"]["WorkOwner"];
            /** @description Domain revision of this record: 1 on create, one more on every update (ADR-0070 §4). Not an Event cursor. */
            version: number;
            createdAt: components["schemas"]["Timestamp"];
            updatedAt: components["schemas"]["Timestamp"];
        } & unknown;
        /** WorkItemList */
        WorkItemList: components["schemas"]["WorkItem"][];
        /** CreateWorkItem */
        CreateWorkItem: {
            /** @description Caller-generated key for one command request; a retry with the same request returns the original outcome, and conflicting reuse is conflict (ADR-0058, ADR-0070 §4). */
            idempotencyKey: string;
            dependsOn?: components["schemas"]["WorkItemId"][];
            /** @description A Workflow of the same Project whose recorded head is not deleted; absent or empty means no link (ADR-0076 §2). */
            workflowId?: components["schemas"]["WorkflowId"] | "";
            packageId: components["schemas"]["WorkPackageId"];
            title: string;
            intent?: string;
            /** @description Responsible human. Omitted means {"kind":"human"} with no label; a label is display text, never a principal (ADR-0070 §1). */
            owner?: components["schemas"]["WorkOwner"];
        };
        /**
         * UpdateWorkItem
         * @description A patch of one Work Item. It must change at least one field besides the command metadata. Omitted fields are kept; an empty dependsOn clears the dependencies, and an empty workflowId clears the link.
         */
        UpdateWorkItem: {
            /** @description Caller-generated key for one command request; a retry with the same request returns the original outcome, and conflicting reuse is conflict (ADR-0058, ADR-0070 §4). */
            idempotencyKey: string;
            /** @description The version the caller read; any other stored version is conflict and nothing changes (ADR-0070 §4). */
            expectedVersion: number;
            dependsOn?: components["schemas"]["WorkItemId"][];
            /** @description A Workflow of the same Project whose recorded head is not deleted, or empty to clear the link (ADR-0076 §2). */
            workflowId?: components["schemas"]["WorkflowId"] | "";
            title?: string;
            intent?: string;
            status?: components["schemas"]["WorkItemStatus"];
            blockedReason?: string;
            owner?: components["schemas"]["WorkOwner"];
            /** @description Required exactly when a done Work Item moves to in_progress, and refused otherwise; surrounding whitespace is trimmed and the rest must not be empty. Recorded on the work.item.changed Event, not on the Item (ADR-0070 §3). */
            reopenReason?: string;
        };
        /**
         * WorkflowStatus
         * @enum {unknown}
         */
        WorkflowStatus: "draft" | "active" | "archived";
        /**
         * WorkflowType
         * @enum {unknown}
         */
        WorkflowType: "pipeline" | "task";
        /**
         * WorkflowStep
         * @description WHAT happens; providers decide HOW. `id` is an author-chosen slug, unique in the Workflow. Agent steps run; tool/system steps run only when they declare a `capability` a provider offers. `trigger` is a StepExecution type and is not accepted in a Workflow definition.
         */
        WorkflowStep: {
            id: string;
            name: string;
            type: components["schemas"]["StepType"] & unknown;
            prompt?: string;
            /** @description Semantic operation for a tool/system step (e.g. model.validate). Names WHAT, never a provider or MCP server. */
            capability?: components["schemas"]["CapabilityId"];
            /** @description Agent step only: the project Agent that runs this step. `prompt` is then the task; persona, provider and model come from the Agent. Existence and status are checked when a run starts. */
            agentId?: components["schemas"]["AgentId"];
            /** @description Agent and review steps: select the Agent through a Team role instead of agentId. On a review step they name the reviewer. */
            teamId?: components["schemas"]["AgentId"];
            role?: components["schemas"]["TeamRole"];
            /** @description Review and approval steps: the id of the earlier step whose output is reviewed. Required on a review step. */
            reviews?: string;
            /** @description Explicit named input for the capability (e.g. {"file": "models/hero.blend"}); values may use {{variable}}. Providers validate it. */
            input?: {
                [key: string]: string;
            };
            /** @description Overrides the Step's default wall-clock timeout (FEAT-WFL-004). Not on approval steps. */
            timeoutSeconds?: number;
        } & (unknown & unknown & unknown & unknown & unknown & unknown);
        /** WorkflowVariable */
        WorkflowVariable: {
            name: string;
            value: string;
        };
        /**
         * WorkflowEdge
         * @description `from` runs before `to`. With fromPort+toPort it is a data edge: input toPort of `to` receives the path of `from`'s output with role fromPort.
         */
        WorkflowEdge: {
            from: string;
            fromPort?: components["schemas"]["PortName"];
            to: string;
            toPort?: components["schemas"]["PortName"];
        };
        /**
         * WorkflowLayout
         * @description Editor node positions by step id. UI data only.
         */
        WorkflowLayout: {
            nodes: {
                [key: string]: {
                    x: number;
                    y: number;
                };
            };
        };
        /**
         * Workflow
         * @description A reviewable graph of Steps, stored at `.amaru/workflows/<id>.yaml`. `revision`, `hash`, `createdAt` and `updatedAt` are recorded by the Platform. A draft may have no steps; an active Workflow has at least one.
         */
        Workflow: {
            id: components["schemas"]["WorkflowId"];
            name: string;
            description: string;
            status: components["schemas"]["WorkflowStatus"];
            type: components["schemas"]["WorkflowType"];
            steps: components["schemas"]["WorkflowStep"][];
            variables: components["schemas"]["WorkflowVariable"][];
            createdAt: components["schemas"]["Timestamp"];
            updatedAt: components["schemas"]["Timestamp"];
            edges?: components["schemas"]["WorkflowEdge"][];
            layout?: components["schemas"]["WorkflowLayout"];
            /** @description Revision of this definition; starts at 1 and grows by one per recorded change. Deleting and recreating continue the same sequence. */
            revision: number;
            /** @description SHA-256 of the canonical definition without Platform-recorded fields. Equal hashes mean equal definitions. */
            hash: string;
        };
        /** WorkflowList */
        WorkflowList: components["schemas"]["Workflow"][];
        /**
         * CreateWorkflow
         * @description `id` is optional: derived from `name` when absent. A duplicate id is a conflict. Defaults: status active, type pipeline. A Workflow without steps must be a draft.
         */
        CreateWorkflow: {
            id?: components["schemas"]["WorkflowId"];
            name: string;
            description?: string;
            status?: components["schemas"]["WorkflowStatus"];
            type?: components["schemas"]["WorkflowType"];
            steps?: components["schemas"]["WorkflowStep"][];
            variables?: components["schemas"]["WorkflowVariable"][];
            edges?: components["schemas"]["WorkflowEdge"][];
            layout?: components["schemas"]["WorkflowLayout"];
        };
        /**
         * UpdateWorkflow
         * @description Fields present replace the stored value; `steps`/`variables`/`edges` replace the whole list. The id is immutable (not accepted). `expectedRevision` is required.
         */
        UpdateWorkflow: {
            name?: string;
            description?: string;
            status?: components["schemas"]["WorkflowStatus"];
            type?: components["schemas"]["WorkflowType"];
            steps?: components["schemas"]["WorkflowStep"][];
            variables?: components["schemas"]["WorkflowVariable"][];
            edges?: components["schemas"]["WorkflowEdge"][];
            layout?: components["schemas"]["WorkflowLayout"];
            /** @description The revision the caller read; another revision is a conflict. */
            expectedRevision: number;
        };
        /** RunWorkflow */
        RunWorkflow: {
            providerId?: string;
            workItemId?: components["schemas"]["WorkItemId"];
            /** @description Caller-generated key for one command request; conflicting reuse is conflict (ADR-0058). */
            idempotencyKey: string;
        };
        /**
         * AgentModel
         * @description Opaque to the Platform; the provider decides whether it is valid.
         */
        AgentModel: string;
        /**
         * AgentStatus
         * @enum {unknown}
         */
        AgentStatus: "active" | "disabled";
        /**
         * Agent
         * @description A reusable participant definition, stored at `.amaru/agents/<id>.yaml`. `skills` are Skill names, each resolved to a trusted Skill when a run starts; `requestedCapabilities` is a declaration, never enforced.
         */
        Agent: {
            worktreeWrite?: boolean;
            /** @description Shell command prefixes run in an OS sandbox in the worktree. Needs worktreeWrite. */
            worktreeCommands?: string[];
            id: components["schemas"]["AgentId"];
            name: string;
            role?: string;
            instructions: string;
            requestedCapabilities: components["schemas"]["CapabilityId"][];
            providerPreference: components["schemas"]["ProviderId"][];
            /** @description Model per agent provider id; wins over `model` for that provider. */
            models?: {
                [key: string]: components["schemas"]["AgentModel"];
            };
            model?: components["schemas"]["AgentModel"];
            status: components["schemas"]["AgentStatus"];
            createdAt: components["schemas"]["Timestamp"];
            updatedAt: components["schemas"]["Timestamp"];
            /** @description Revision of this definition; starts at 1 and grows by one per recorded change. Deleting and recreating continue the same sequence. */
            revision: number;
            /** @description SHA-256 of the canonical definition without timestamps. Equal hashes mean equal definitions. */
            hash: string;
        };
        /** AgentList */
        AgentList: components["schemas"]["Agent"][];
        /**
         * CreateAgent
         * @description `id` is optional: derived from `name` when absent. A duplicate id is a conflict.
         */
        CreateAgent: {
            worktreeWrite?: boolean;
            /** @description Shell command prefixes run in an OS sandbox in the worktree. Needs worktreeWrite. */
            worktreeCommands?: string[];
            id?: components["schemas"]["AgentId"];
            name: string;
            role?: string;
            instructions: string;
            requestedCapabilities?: components["schemas"]["CapabilityId"][];
            providerPreference?: components["schemas"]["ProviderId"][];
            /** @description Model per agent provider id; wins over `model` for that provider. */
            models?: {
                [key: string]: components["schemas"]["AgentModel"];
            };
            model?: components["schemas"]["AgentModel"];
            status?: components["schemas"]["AgentStatus"];
        };
        /**
         * UpdateAgent
         * @description Fields present replace the stored value; lists replace the whole list. The id is immutable (not accepted). `expectedRevision` is required.
         */
        UpdateAgent: {
            worktreeWrite?: boolean;
            /** @description Shell command prefixes run in an OS sandbox in the worktree. Needs worktreeWrite. */
            worktreeCommands?: string[];
            name?: string;
            role?: string;
            instructions?: string;
            requestedCapabilities?: components["schemas"]["CapabilityId"][];
            providerPreference?: components["schemas"]["ProviderId"][];
            /** @description Model per agent provider id; wins over `model` for that provider. */
            models?: {
                [key: string]: components["schemas"]["AgentModel"];
            };
            /** @description Empty string clears the model. */
            model?: string;
            status?: components["schemas"]["AgentStatus"];
            /** @description The revision the caller read. If the Agent has moved on, the update is rejected with `conflict` (lost-update guard). */
            expectedRevision: number;
        };
        /** TeamMember */
        TeamMember: {
            agentId: components["schemas"]["AgentId"];
            role: components["schemas"]["TeamRole"];
        };
        /**
         * Team
         * @description A named set of Agents with roles, stored at `.amaru/teams/<id>.json`. Runs nothing by itself.
         */
        Team: {
            id: components["schemas"]["AgentId"];
            name: string;
            description?: string;
            members: components["schemas"]["TeamMember"][];
            /** @description When true the Platform refuses a plan in which a review step uses the Agent that produced the reviewed work. */
            separationOfDuties: boolean;
            createdAt: components["schemas"]["Timestamp"];
            updatedAt: components["schemas"]["Timestamp"];
        };
        /** TeamList */
        TeamList: components["schemas"]["Team"][];
        /** CreateTeam */
        CreateTeam: {
            id?: components["schemas"]["AgentId"];
            name: string;
            description?: string;
            members?: components["schemas"]["TeamMember"][];
            separationOfDuties?: boolean;
        };
        /** UpdateTeam */
        UpdateTeam: {
            name?: string;
            description?: string;
            members?: components["schemas"]["TeamMember"][];
            separationOfDuties?: boolean;
        };
        /**
         * ProjectSettings
         * @description The project's Platform-owned discovery preferences (ADR-0064). Every switch is off by default and only widens what Amaru reads.
         */
        ProjectSettings: {
            /** @description List .claude/skills/*\/SKILL.md as read-only Skills, untrusted until the user trusts their content. */
            importClaudeSkills: boolean;
        };
        /** UpdateSettings */
        UpdateSettings: {
            importClaudeSkills?: boolean;
        };
        /**
         * ArtifactId
         * @description Project-relative slash path of the note, e.g. Assets/Player.md.
         */
        ArtifactId: string;
        /**
         * Artifact
         * @description A user-owned Markdown note with frontmatter, indexed read-only by the Platform.
         */
        Artifact: {
            id: components["schemas"]["ArtifactId"];
            path: string;
            title: string;
            type: string;
            status?: string;
            tags: string[];
            engines: string[];
            format?: string;
            files: string[];
            workItems: components["schemas"]["WorkItemId"][];
            modifiedAt: components["schemas"]["Timestamp"];
        };
        /** ArtifactList */
        ArtifactList: components["schemas"]["Artifact"][];
        /** DeliveryLoopRun */
        DeliveryLoopRun: {
            /** @enum {unknown} */
            kind: "implement" | "review";
            attempt: number;
            executionId: string;
            state: components["schemas"]["ExecutionState"];
            error?: components["schemas"]["ExecutionError"];
            /** @description The item was blocked while this run was live; the run is cancelled and its result ignored. */
            abandoned?: boolean;
        };
        /** PullRequest */
        PullRequest: {
            number: number;
            url: string;
            branch: string;
            /** @enum {unknown} */
            state: "open" | "merged" | "closed";
            commit?: string;
            draft?: boolean;
        };
        /**
         * CIState
         * @description What the delivery loop knows about the CI checks of an item's pull request (requireChecks).
         */
        CIState: {
            headSha: string;
            /** @enum {unknown} */
            state: "pending" | "success" | "failure";
            repairs: number;
            handled?: string[];
            lastFailure?: string;
            /**
             * @description The classification behind lastFailure; ci_unavailable means the host never ran the job (quota, billing), so no repair or rerun was spent.
             * @enum {unknown}
             */
            lastFailureClass?: "recoverable" | "pre_existing" | "infra" | "ambiguous" | "ci_unavailable";
            /** @description Earlier heads the delivery loop waited on; their checks never validate the current head. */
            superseded?: string[];
        };
        /**
         * BaseState
         * @description The last outcome of bringing an item's branch up to date with the base branch.
         */
        BaseState: {
            sha: string;
            /** @enum {unknown} */
            state: "current" | "refreshed" | "conflict" | "diverged" | "error";
            detail?: string;
            conflicts?: string[];
            at: components["schemas"]["Timestamp"];
        };
        /** LocalCheckResult */
        LocalCheckResult: {
            name: string;
            command: string[];
            /** @enum {unknown} */
            outcome: "passed" | "failed" | "unavailable" | "timeout" | "invalid";
            exitCode: number;
            startedAt: components["schemas"]["Timestamp"];
            endedAt: components["schemas"]["Timestamp"];
            durationMs: number;
            /** @description Head and tail of the output, bounded; truncated says the middle was cut. */
            output?: string;
            truncated?: boolean;
            detail?: string;
        };
        /**
         * LocalCheckState
         * @description What the delivery loop knows about the local checks of an item's pull request head. Source is always local: this is not hosted CI.
         */
        LocalCheckState: {
            /** @constant */
            source: "local";
            headSha: string;
            configHash: string;
            /** @enum {unknown} */
            state: "running" | "interrupted" | "cancelled" | "passed" | "failed" | "unavailable" | "timeout" | "invalid";
            runs: number;
            repairs: number;
            results?: components["schemas"]["LocalCheckResult"][];
            handled?: string[];
            runKey?: string;
        };
        /** ExcludedFile */
        ExcludedFile: {
            path: string;
            reason: string;
        };
        /** DeliveryLoopItem */
        DeliveryLoopItem: {
            /** @enum {unknown} */
            phase: "waiting" | "implementing" | "validating" | "reviewing" | "awaiting_ci" | "awaiting_merge" | "done" | "blocked" | "needs_grant" | "paused";
            attempt: number;
            runs?: components["schemas"]["DeliveryLoopRun"][];
            checkout?: components["schemas"]["Checkout"];
            pr?: components["schemas"]["PullRequest"];
            feedback?: string;
            /**
             * @description resume: an unblocked item is checking its delivered pull request before anything is redone.
             * @enum {unknown}
             */
            parkedFor?: "implement" | "review" | "preflight" | "resume" | "";
            /** @description Attempts granted when a person moved a blocked item back. */
            extraAttempts?: number;
            ci?: components["schemas"]["CIState"];
            /** @description When a paused item (provider quota or session limit) tries again. */
            resumeAt?: components["schemas"]["Timestamp"];
            /**
             * @description The phase the item was blocked in; unblocking resumes from it when the delivered work is still usable.
             * @enum {unknown}
             */
            blockedIn?: "waiting" | "implementing" | "validating" | "reviewing" | "awaiting_ci" | "awaiting_merge" | "needs_grant" | "paused";
            /** @description The pull request head an approved review covered. */
            reviewedSha?: string;
            base?: components["schemas"]["BaseState"];
            local?: components["schemas"]["LocalCheckState"];
            /** @description New files the last commit left out as agent scratch; they stay in the worktree. */
            excluded?: components["schemas"]["ExcludedFile"][];
            /** @description Scratch-looking files committed because the policy's commitInclude names them. */
            allowed?: string[];
            /** @description Runtime controller restarts that interrupted the current attempt; they spend no attempt. Any recovery ceiling comes from the effective Platform-owned Delivery Loop policy, not a hard-coded schema constant. */
            restartRecoveries?: number;
            /** @description Index into runs from which review runs count toward the review budget; a person's unblock moves it. */
            reviewFloor?: number;
        };
        /**
         * DeliveryLoopDecision
         * @description One thing the delivery loop did and the event that caused it.
         */
        DeliveryLoopDecision: {
            at: components["schemas"]["Timestamp"];
            triggerSeq?: number;
            triggerType: string;
            /** @enum {unknown} */
            source?: "event" | "webhook" | "startup" | "resync" | "reconcile" | "grant" | "provider_pause" | "local_check";
            workItemId?: components["schemas"]["WorkItemId"];
            action: string;
            reason: string;
            executionId?: string;
        };
        /**
         * DeliveryLoopLedger
         * @description GET /v1/projects/{projectId}/work-packages/{id}/delivery-loop. Platform-owned governance projection; Work Items are Platform-authoritative and Execution records remain Runtime-authoritative.
         */
        DeliveryLoopLedger: {
            packageId: components["schemas"]["WorkPackageId"];
            items: {
                [key: string]: components["schemas"]["DeliveryLoopItem"];
            };
            decisions: components["schemas"]["DeliveryLoopDecision"][];
            completedAt?: components["schemas"]["Timestamp"];
        };
        /** @enum {unknown} */
        state: "requested" | "approved" | "rejected" | "expired" | "voided";
        /** ApprovalList */
        ApprovalList: components["schemas"]["Approval"][];
        /**
         * DecideApproval
         * @description Body of the decision endpoint. Only a human principal may decide (ADR-0036); the decider is the authenticated principal, never a body field.
         */
        DecideApproval: {
            /** @enum {unknown} */
            outcome: "approved" | "rejected";
            /** @description The digest the approver was shown; a mismatch with the Approval is `conflict`. */
            evidenceDigest: components["schemas"]["Digest"];
            rationale?: string;
            /** @description Caller-generated key for one command request; conflicting reuse is conflict (ADR-0058). */
            idempotencyKey: string;
        };
        /**
         * OpenTransfer
         * @description Every field must equal the grant. The same `uploadId` returns the transfer that exists.
         */
        OpenTransfer: {
            uploadId: components["schemas"]["Ulid"];
            grantId: components["schemas"]["Ulid"];
            digest: components["schemas"]["Digest"];
            size: number;
            mediaType: string;
        };
        /**
         * Transfer
         * @description `receivedBytes` is the offset of the next chunk.
         */
        Transfer: {
            transferId: components["schemas"]["Ulid"];
            uploadId: components["schemas"]["Ulid"];
            /** @enum {unknown} */
            state: "open" | "complete" | "abandoned" | "expired";
            receivedBytes: number;
            size: number;
            maxChunkBytes: number;
            expiresAt: components["schemas"]["Timestamp"];
            /** @description Verified digest of the whole object. */
            digest?: components["schemas"]["Digest"];
        } & unknown;
        /**
         * CompleteTransfer
         * @description The receiver hashes what it stored and compares. A difference is a conflict and the bytes are deleted.
         */
        CompleteTransfer: {
            digest: components["schemas"]["Digest"];
            size: number;
        };
        /**
         * Hello
         * @description First frame on every stream connection. Not part of the seq stream. `lastSeq` is the highest seq emitted so far (0 if none); a client whose cursor is above it must resync.
         */
        Hello: {
            /** @constant */
            type: "hello";
            /** @constant */
            protocolVersion: 1;
            platformVersion: string;
            lastSeq: number;
        };
        /**
         * Frame
         * @description Any frame on the event stream.
         */
        Frame: components["schemas"]["Hello"] | components["schemas"]["ResyncRequired"] | components["schemas"]["Event"];
    };
    responses: {
        /** @description Error. Status mapping: invalid_request 400, unauthorized 401, forbidden_origin 403, forbidden 403, not_found 404, conflict 409, rate_limited 429, needs_grant 403 (the action needs a Grant), provider_unavailable 422, protocol_mismatch 426, internal 500. */
        Error: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/json": components["schemas"]["Error"];
            };
        };
    };
    parameters: {
        /** @description Id returned by POST /projects. */
        ProjectId: string;
        ExecutionId: string;
    };
    requestBodies: never;
    headers: never;
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
    getHealth: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Health"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    createLaunchCode: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Launch code; never log or persist it. */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["LaunchCode"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    exchangeLaunchCode: {
        parameters: {
            query: {
                code: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Code-free root; session credential only in Set-Cookie. */
            303: {
                headers: {
                    Location?: "/";
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Error"];
        };
    };
    getSession: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Session metadata; contains no session credential. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["BrowserSession"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    deleteSession: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Session revoked; expired Set-Cookie. */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Error"];
        };
    };
    listProjects: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProjectList"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    attachProject: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["AttachProject"];
            };
        };
        responses: {
            /** @description The attached Project with preserved stored metadata and captured clone inspection. */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Project"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    getProject: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Project"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    listProviders: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProviderList"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    listCapabilities: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CapabilityList"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    listExecutions: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ExecutionList"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    createExecution: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateExecution"];
            };
        };
        responses: {
            /** @description Created */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Execution"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    getExecution: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: components["parameters"]["ExecutionId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Execution"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    getExecutionEvidence: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: components["parameters"]["ExecutionId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ExecutionEvidence"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    cancelExecution: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: components["parameters"]["ExecutionId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CancelExecution"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Execution"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    listExecutionEvents: {
        parameters: {
            query?: {
                limit?: number;
                after?: number;
            };
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: components["parameters"]["ExecutionId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["EventList"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    events: {
        parameters: {
            query?: {
                since?: number;
                executionId?: string;
            };
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Switching Protocols */
            101: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Error"];
        };
    };
    listWorkPackages: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WorkPackageList"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    createWorkPackage: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateWorkPackage"];
            };
        };
        responses: {
            /** @description Created */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WorkPackage"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    getWorkPackage: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WorkPackage"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    updateWorkPackage: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateWorkPackage"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WorkPackage"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    listWorkItems: {
        parameters: {
            query?: {
                packageId?: string;
            };
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WorkItemList"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    createWorkItem: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateWorkItem"];
            };
        };
        responses: {
            /** @description Created */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WorkItem"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    getWorkItem: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WorkItem"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    updateWorkItem: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateWorkItem"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WorkItem"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    listWorkflows: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["WorkflowList"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    createWorkflow: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateWorkflow"];
            };
        };
        responses: {
            /** @description Created */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Workflow"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    getWorkflow: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Workflow"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    deleteWorkflow: {
        parameters: {
            query: {
                expectedRevision: number;
            };
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Deleted */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Error"];
        };
    };
    updateWorkflow: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateWorkflow"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Workflow"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    getWorkflowSource: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/yaml": string;
                };
            };
            default: components["responses"]["Error"];
        };
    };
    runWorkflow: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody?: {
            content: {
                "application/json": components["schemas"]["RunWorkflow"];
            };
        };
        responses: {
            /** @description Created */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Execution"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    listAgents: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AgentList"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    createAgent: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateAgent"];
            };
        };
        responses: {
            /** @description Created */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Agent"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    getAgent: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Agent"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    deleteAgent: {
        parameters: {
            query: {
                expectedRevision: number;
            };
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Deleted */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Error"];
        };
    };
    updateAgent: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateAgent"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Agent"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    listTeams: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TeamList"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    createTeam: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateTeam"];
            };
        };
        responses: {
            /** @description Created */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Team"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    getTeam: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Team"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    deleteTeam: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Deleted */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Error"];
        };
    };
    updateTeam: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateTeam"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Team"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    getSettings: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProjectSettings"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    updateSettings: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateSettings"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProjectSettings"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    listArtifacts: {
        parameters: {
            query?: {
                type?: string;
                workItemId?: string;
            };
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ArtifactList"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    getArtifact: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Artifact"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    getDeliveryLoop: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                id: components["schemas"]["WorkPackageId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["DeliveryLoopLedger"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    listApprovals: {
        parameters: {
            query?: {
                state?: components["schemas"]["state"];
            };
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ApprovalList"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    getApproval: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                approvalId: components["schemas"]["Ulid"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Approval"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    decideApproval: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                /** @description Id returned by POST /projects. */
                projectId: components["parameters"]["ProjectId"];
                approvalId: components["schemas"]["Ulid"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["DecideApproval"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Approval"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    openArtifactTransfer: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["OpenTransfer"];
            };
        };
        responses: {
            /** @description Open */
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Transfer"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    getArtifactTransfer: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                transferId: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Transfer"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    abandonArtifactTransfer: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                transferId: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Done */
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Error"];
        };
    };
    putArtifactChunk: {
        parameters: {
            query?: never;
            header: {
                /** @description SHA-256 of this chunk as in RFC 9530, `sha-256=:<base64>:`. */
                "Content-Digest": string;
            };
            path: {
                transferId: string;
                offset: number;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/octet-stream": unknown;
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Transfer"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    completeArtifactTransfer: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                transferId: string;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CompleteTransfer"];
            };
        };
        responses: {
            /** @description OK */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Transfer"];
                };
            };
            default: components["responses"]["Error"];
        };
    };
    readArtifact: {
        parameters: {
            query?: never;
            header?: {
                Range?: string;
            };
            path: {
                grantId: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description All bytes */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/octet-stream": unknown;
                };
            };
            /** @description The requested range */
            206: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/octet-stream": unknown;
                };
            };
            default: components["responses"]["Error"];
        };
    };
}
