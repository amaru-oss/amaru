// Invoked only by the PostgreSQL-tagged `amaru serve` Go test (#18), outside the default Node suite. It drives
// the running Platform through the typed client and appends every response to AMARU_SDK_CAPTURES as one JSON
// line {method, path, status, body}, with path as the OpenAPI template, for the contract check in
// packages/contracts. Stream frames are recorded as {method, path, status: 101, frame}. Phase "write" attaches two
// Projects and changes one setting; phase "read" runs after a restart with the new administrator secret and
// requires the same durable state.
import assert from "node:assert/strict";
import { appendFile, mkdir, readFile, rename, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { createClient, EventStream } from "../src/index.ts";
import type { components, SocketLike } from "../src/index.ts";

const env = (name: string) => {
  const value = process.env[name];
  if (!value) throw new Error(`Missing fixture input: ${name}`);
  return value;
};
const endpoint = env("AMARU_SDK_ENDPOINT");
const client = createClient({ baseUrl: endpoint, token: env("AMARU_SDK_TOKEN") });
const captures = env("AMARU_SDK_CAPTURES");
const snapshot = env("AMARU_SDK_SNAPSHOT");
const phase = env("AMARU_SDK_PHASE");
type Project = components["schemas"]["Project"];
interface Result { response: Response; data?: unknown; error?: unknown }

// expect checks the status and records the body for the contract check.
const expect = async <R extends Result>(method: string, path: string, status: number, result: R): Promise<R> => {
  assert.equal(result.response.status, status, `${method} ${path}`);
  const body = result.data ?? result.error;
  assert.notEqual(body, undefined, `${method} ${path}: no JSON body`);
  await appendFile(captures, JSON.stringify({ method, path, status, body }) + "\n", { mode: 0o600 });
  return result;
};
const code = (error: unknown) => (error as { error?: { code?: string } } | undefined)?.error?.code;
const unknownExecution = "01J0000000000000000000000Z";

const list = async () => (await expect("GET", "/projects", 200, await client.GET("/projects"))).data!;
const settings = async (projectId: string, importClaudeSkills: boolean) => {
  const result = await expect("GET", "/projects/{projectId}/settings", 200,
    await client.GET("/projects/{projectId}/settings", { params: { path: { projectId } } }));
  assert.deepEqual(result.data, { importClaudeSkills });
};
const detail = async (project: Project) => {
  const result = await expect("GET", "/projects/{projectId}", 200,
    await client.GET("/projects/{projectId}", { params: { path: { projectId: project.id } } }));
  assert.deepEqual(result.data, project);
};

await expect("GET", "/health", 200, await client.GET("/health"));
// Without credentials the Platform answers the contract's error shape.
const anonymous = await fetch(`${endpoint}/projects`);
await expect("GET", "/projects", 401, { response: anonymous, error: await anonymous.json() });
// A secret fixture as a wrong bearer token and as a query token (OBS-001): both are refused, and
// the Go test proves the value appears in no log line or capture.
const secretFixture = env("AMARU_SDK_SECRET_FIXTURE");
const wrongBearer = await fetch(`${endpoint}/projects`, { headers: { Authorization: `Bearer ${secretFixture}` } });
await expect("GET", "/projects", 401, { response: wrongBearer, error: await wrongBearer.json() });
const queryToken = await fetch(`${endpoint}/projects?access_token=${secretFixture}`);
assert.ok(queryToken.status >= 400, "a query token is never accepted");
await queryToken.body?.cancel();

let projects: Project[];
if (phase === "write") {
  assert.deepEqual(await list(), []);
  const invalid = await expect("POST", "/projects", 400,
    await client.POST("/projects", { body: { root: "relative/root" } }));
  assert.equal(code(invalid.error), "invalid_request");
  projects = [];
  for (const name of ["AMARU_SDK_ROOT_A", "AMARU_SDK_ROOT_B"]) {
    projects.push((await expect("POST", "/projects", 200, await client.POST("/projects", { body: { root: env(name) } }))).data!);
  }
  assert.notEqual(projects[0]!.id, projects[1]!.id);
  const updated = await expect("PATCH", "/projects/{projectId}/settings", 200, await client.PATCH("/projects/{projectId}/settings", {
    params: { path: { projectId: projects[0]!.id } }, body: { importClaudeSkills: true },
  }));
  assert.deepEqual(updated.data, { importClaudeSkills: true });
  await writeFile(snapshot, JSON.stringify(projects), { mode: 0o600 });
} else if (phase === "read") {
  projects = JSON.parse(await readFile(snapshot, "utf8")) as Project[];
} else {
  throw new Error(`Unknown fixture phase: ${phase}`);
}

const listed = await list();
assert.equal(listed.length, 2);
assert.deepEqual(new Set(listed.map((p) => p.id)), new Set(projects.map((p) => p.id)));
for (const project of projects) await detail(project);
await settings(projects[0]!.id, true);
await settings(projects[1]!.id, false);

const missing = await expect("GET", "/projects/{projectId}", 404,
  await client.GET("/projects/{projectId}", { params: { path: { projectId: "prj_unknown" } } }));
assert.equal(code(missing.error), "not_found");
for (const project of projects) {
  const projectId = project.id;
  const approvals = await expect("GET", "/projects/{projectId}/approvals", 200,
    await client.GET("/projects/{projectId}/approvals", { params: { path: { projectId } } }));
  assert.deepEqual(approvals.data, []);
  const executions = await expect("GET", "/projects/{projectId}/executions", 200,
    await client.GET("/projects/{projectId}/executions", { params: { path: { projectId } } }));
  assert.deepEqual(executions.data, []);
  const path = { projectId, id: unknownExecution };
  assert.equal(code((await expect("GET", "/projects/{projectId}/executions/{id}", 404,
    await client.GET("/projects/{projectId}/executions/{id}", { params: { path } }))).error), "not_found");
  assert.equal(code((await expect("GET", "/projects/{projectId}/executions/{id}/events", 404,
    await client.GET("/projects/{projectId}/executions/{id}/events", { params: { path } }))).error), "not_found");
  assert.equal(code((await expect("POST", "/projects/{projectId}/executions/{id}/cancel", 404,
    await client.POST("/projects/{projectId}/executions/{id}/cancel", {
      params: { path }, body: { idempotencyKey: `serve-${phase}` },
    }))).error), "not_found");
}

// Event stream (#219, ADR-0075): two SDK clients follow Project A while the sections below change Agents and
// Workflows. Node's WebSocket takes the bearer header through the SDK's factory hook; it sends no Origin.
// Every frame received is recorded for the contract check.
type Seen = { id: string; seq: number; type: string; ids: string[]; regressed?: string[] };
const token = env("AMARU_SDK_TOKEN");
const recorded: Promise<void>[] = [];
const native = (url: string): SocketLike => {
  const ws = new WebSocket(url, { headers: { Authorization: `Bearer ${token}` } } as unknown as string[]);
  const socket: SocketLike = { onopen: null, onmessage: null, onclose: null, onerror: null, close: (code, reason) => ws.close(code, reason) };
  ws.onopen = (ev) => socket.onopen?.(ev);
  ws.onmessage = (ev) => {
    if (typeof ev.data === "string") {
      recorded.push(appendFile(captures, JSON.stringify({ method: "GET", path: "/projects/{projectId}/events", status: 101, frame: JSON.parse(ev.data) }) + "\n", { mode: 0o600 }));
    }
    socket.onmessage?.({ data: ev.data });
  };
  ws.onclose = (ev) => socket.onclose?.(ev);
  ws.onerror = (ev) => socket.onerror?.(ev);
  return socket;
};
const follow = (since?: number, projectId = projects[0]!.id) => {
  const seen: Seen[] = [];
  const resyncs: Array<{ reason: string; resumeFrom: number }> = [];
  const stream = new EventStream({
    baseUrl: endpoint, projectId, since, webSocket: native,
    onEvent: (e) => {
      // Catalog changes carry ids; Work changes carry one id, and a reopen lists its running dependents.
      const data = e.data as { ids?: string[]; id?: string; regressedDependents?: string[] };
      seen.push({ id: e.id, seq: e.seq, type: e.type, ids: data.ids ?? (data.id ? [data.id] : []),
        ...(data.regressedDependents ? { regressed: data.regressedDependents } : {}) });
    },
    onResync: (info) => void resyncs.push(info),
  });
  return { stream, seen, resyncs, done: stream.start() };
};
const until = async (what: string, ok: () => boolean) => {
  for (const end = Date.now() + 15_000; !ok();) {
    if (Date.now() > end) throw new Error(`timed out waiting for ${what}`);
    await new Promise((r) => setTimeout(r, 25));
  }
};
const changes = (seen: Seen[]) => seen.map((e) => `${e.type} ${e.ids.join(",")}`);
const writeChanges = [
  ...Array(3).fill("agent.changed code-reviewer"), "agent.changed disk-agent",
  ...Array(3).fill("workflow.changed release-check"), "workflow.changed hotfix",
];
const followers = phase === "write" ? [follow(), follow()] : [];
// Project B is followed on its own stream; none of Project A's changes may reach it.
const bFollower = phase === "write" ? follow(undefined, projects[1]!.id) : follow(0, projects[1]!.id);

// Agents (#219, ADR-0074): two clients and a person editing files in Project A's working tree.
// A stale edit is a conflict and never overwrites the other client's newer field; a valid file
// edit is visible on the next read; an invalid file keeps the last valid revision.
type Agent = components["schemas"]["Agent"];
const projectId = projects[0]!.id;
const agentsDir = join(env("AMARU_SDK_ROOT_A"), ".amaru", "agents");
const other = createClient({ baseUrl: endpoint, token: env("AMARU_SDK_TOKEN") });
const agentPath = (id: string) => ({ params: { path: { projectId, id } } });
const getAgent = async (id: string, status = 200) =>
  (await expect("GET", "/projects/{projectId}/agents/{id}", status, await client.GET("/projects/{projectId}/agents/{id}", agentPath(id))));
const listAgents = async () => (await expect("GET", "/projects/{projectId}/agents", 200,
  await client.GET("/projects/{projectId}/agents", { params: { path: { projectId } } }))).data!;
if (phase === "write") {
  assert.deepEqual(await listAgents(), []);
  const created = await expect("POST", "/projects/{projectId}/agents", 201, await client.POST("/projects/{projectId}/agents", {
    params: { path: { projectId } }, body: { name: "Code Reviewer", instructions: "Review the diff." },
  }));
  assert.equal(created.data!.id, "code-reviewer");
  assert.equal(created.data!.revision, 1);
  assert.equal(code((await expect("POST", "/projects/{projectId}/agents", 409, await client.POST("/projects/{projectId}/agents", {
    params: { path: { projectId } }, body: { id: "code-reviewer", name: "Again", instructions: "x" },
  }))).error), "conflict");
  // The other client enables worktree writes at revision 1.
  const enabled = await expect("PATCH", "/projects/{projectId}/agents/{id}", 200, await other.PATCH("/projects/{projectId}/agents/{id}", {
    ...agentPath("code-reviewer"), body: { worktreeWrite: true, worktreeCommands: ["go test"], expectedRevision: 1 },
  }));
  assert.equal(enabled.data!.revision, 2);
  // This client still holds revision 1: its full-field edit is refused, nothing is overwritten.
  assert.equal(code((await expect("PATCH", "/projects/{projectId}/agents/{id}", 409, await client.PATCH("/projects/{projectId}/agents/{id}", {
    ...agentPath("code-reviewer"), body: { role: "Reviews Go", worktreeWrite: false, expectedRevision: 1 },
  }))).error), "conflict");
  const fresh = (await getAgent("code-reviewer")).data!;
  assert.equal(fresh.revision, 2);
  assert.equal(fresh.worktreeWrite, true);
  const merged = await expect("PATCH", "/projects/{projectId}/agents/{id}", 200, await client.PATCH("/projects/{projectId}/agents/{id}", {
    ...agentPath("code-reviewer"), body: { role: "Reviews Go", expectedRevision: fresh.revision },
  }));
  assert.equal(merged.data!.revision, 3);
  assert.equal(merged.data!.worktreeWrite, true, "the refetched edit keeps the other client's field");
  assert.equal(merged.data!.role, "Reviews Go");
  // A person adds an Agent file, then saves an invalid edit of the reviewer.
  await mkdir(agentsDir, { recursive: true });
  await writeFile(join(agentsDir, "disk-agent.yaml"), "schemaVersion: 1\nid: disk-agent\nname: From disk\ninstructions: Added in an editor.\n");
  assert.equal((await getAgent("disk-agent")).data!.revision, 1);
  await writeFile(join(agentsDir, "code-reviewer.yaml"), "schemaVersion: 1\nid: code-reviewer\nname: Broken\n");
  const kept = (await getAgent("code-reviewer")).data!;
  assert.equal(kept.revision, 3);
  assert.equal(kept.name, "Code Reviewer", "an invalid file keeps the last valid revision");
  assert.equal(code((await expect("PATCH", "/projects/{projectId}/agents/{id}", 409, await client.PATCH("/projects/{projectId}/agents/{id}", {
    ...agentPath("code-reviewer"), body: { role: "x", expectedRevision: 3 },
  }))).error), "conflict", "an API edit never overwrites an unrecorded file");
  const agents: Agent[] = await listAgents();
  assert.deepEqual(agents.map((a) => [a.id, a.revision]), [["code-reviewer", 3], ["disk-agent", 1]]);
  await writeFile(snapshot + ".agents", JSON.stringify(agents), { mode: 0o600 });
} else {
  const saved: Agent[] = JSON.parse(await readFile(snapshot + ".agents", "utf8"));
  assert.deepEqual(await listAgents(), saved, "Agents survive the restart unchanged");
  const deleted = await other.DELETE("/projects/{projectId}/agents/{id}", {
    params: { path: { projectId, id: "disk-agent" }, query: { expectedRevision: 1 } },
  });
  assert.equal(deleted.response.status, 204);
  assert.equal(code((await getAgent("disk-agent", 404)).error), "not_found");
  assert.deepEqual((await listAgents()).map((a) => a.id), ["code-reviewer"]);
}

// Workflows (#219, ADR-0074): the same rules over .amaru/workflows. Runs are not exercised: they
// keep pinning committed definitions.
type Workflow = components["schemas"]["Workflow"];
const flowsDir = join(env("AMARU_SDK_ROOT_A"), ".amaru", "workflows");
const flowPath = (id: string) => ({ params: { path: { projectId, id } } });
const listFlows = async () => (await expect("GET", "/projects/{projectId}/workflows", 200,
  await client.GET("/projects/{projectId}/workflows", { params: { path: { projectId } } }))).data!;
const getFlow = async (id: string, status = 200) =>
  await expect("GET", "/projects/{projectId}/workflows/{id}", status, await client.GET("/projects/{projectId}/workflows/{id}", flowPath(id)));
const source = async (id: string) => {
  const result = await client.GET("/projects/{projectId}/workflows/{id}/source", { ...flowPath(id), parseAs: "text" });
  assert.equal(result.response.status, 200);
  assert.equal(result.response.headers.get("content-type"), "application/yaml");
  return result.data as string;
};
const ship = [{ id: "ship", name: "Ship", type: "approval" as const, prompt: "Ship it?" }];
if (phase === "write") {
  assert.deepEqual(await listFlows(), []);
  const draft = await expect("POST", "/projects/{projectId}/workflows", 201, await client.POST("/projects/{projectId}/workflows", {
    params: { path: { projectId } }, body: { name: "Release Check", status: "draft" },
  }));
  assert.equal(draft.data!.id, "release-check");
  assert.deepEqual(draft.data!.steps, []);
  // The other client fills the draft and activates it at revision 1.
  const filled = await expect("PATCH", "/projects/{projectId}/workflows/{id}", 200, await other.PATCH("/projects/{projectId}/workflows/{id}", {
    ...flowPath("release-check"), body: { status: "active", steps: ship, layout: { nodes: { ship: { x: 40, y: 80 } } }, expectedRevision: 1 },
  }));
  assert.equal(filled.data!.revision, 2);
  // This client still holds revision 1: its edit is refused and the steps survive.
  assert.equal(code((await expect("PATCH", "/projects/{projectId}/workflows/{id}", 409, await client.PATCH("/projects/{projectId}/workflows/{id}", {
    ...flowPath("release-check"), body: { name: "Release", steps: [], status: "draft", expectedRevision: 1 },
  }))).error), "conflict");
  const fresh = (await getFlow("release-check")).data!;
  const renamed = await expect("PATCH", "/projects/{projectId}/workflows/{id}", 200, await client.PATCH("/projects/{projectId}/workflows/{id}", {
    ...flowPath("release-check"), body: { name: "Release", expectedRevision: fresh.revision },
  }));
  assert.equal(renamed.data!.revision, 3);
  assert.equal(renamed.data!.steps.length, 1, "the refetched edit keeps the other client's steps");
  assert.match(await source("release-check"), /name: Release\n/);
  // A person adds a Workflow file, then saves an invalid edit of the first one.
  await mkdir(flowsDir, { recursive: true });
  await writeFile(join(flowsDir, "hotfix.yaml"), "schemaVersion: 1\nid: hotfix\nname: Hotfix\nstatus: active\nsteps:\n  - id: ship\n    name: Ship\n    type: approval\n    prompt: Ship it?\n");
  assert.equal((await getFlow("hotfix")).data!.revision, 1);
  await writeFile(join(flowsDir, "release-check.yaml"), "schemaVersion: 1\nid: release-check\nname: [broken\n");
  assert.equal((await getFlow("release-check")).data!.revision, 3, "an invalid file keeps the last valid revision");
  assert.match(await source("release-check"), /\[broken/, "the invalid source stays readable so it can be fixed");
  assert.equal(code((await expect("PATCH", "/projects/{projectId}/workflows/{id}", 409, await client.PATCH("/projects/{projectId}/workflows/{id}", {
    ...flowPath("release-check"), body: { name: "x", expectedRevision: 3 },
  }))).error), "conflict", "an API edit never overwrites an unrecorded file");
  const flows: Workflow[] = await listFlows();
  assert.deepEqual(flows.map((w) => [w.id, w.revision]), [["hotfix", 1], ["release-check", 3]]);
  await writeFile(snapshot + ".workflows", JSON.stringify(flows), { mode: 0o600 });
} else {
  const saved: Workflow[] = JSON.parse(await readFile(snapshot + ".workflows", "utf8"));
  assert.deepEqual(await listFlows(), saved, "Workflows survive the restart unchanged");
  const deleted = await other.DELETE("/projects/{projectId}/workflows/{id}", {
    params: { path: { projectId, id: "hotfix" }, query: { expectedRevision: 1 } },
  });
  assert.equal(deleted.response.status, 204);
  assert.equal(code((await getFlow("hotfix", 404)).error), "not_found");
  assert.deepEqual((await listFlows()).map((w) => w.id), ["release-check"]);
}

// Work (#219, ADR-0070, ADR-0076): two clients edit Work in Project A. A retry with the same key returns the
// original outcome, a stale version is a conflict, keys come from the Project's counter and survive the restart,
// and reopening a done Item lists its running dependent on the Event without changing it.
type WorkItem = components["schemas"]["WorkItem"];
type WorkPackage = components["schemas"]["WorkPackage"];
const workChanges: string[] = [];
const itemPath = (id: string) => ({ params: { path: { projectId, id } } });
const listItems = async () => (await expect("GET", "/projects/{projectId}/work-items", 200,
  await client.GET("/projects/{projectId}/work-items", { params: { path: { projectId } } }))).data!;
const listPackages = async () => (await expect("GET", "/projects/{projectId}/work-packages", 200,
  await client.GET("/projects/{projectId}/work-packages", { params: { path: { projectId } } }))).data!;
const editItem = async (by: typeof client, id: string, status: number, body: components["schemas"]["UpdateWorkItem"]) =>
  await expect("PATCH", "/projects/{projectId}/work-items/{id}", status, await by.PATCH("/projects/{projectId}/work-items/{id}", { ...itemPath(id), body }));
const firstItem = (packageId: string) => ({ idempotencyKey: "work-x", packageId, title: "Wire input", workflowId: "release-check" });
if (phase === "write") {
  assert.deepEqual(await listPackages(), []);
  const pkgBody = { idempotencyKey: "work-pkg", title: "Controls" };
  const pkg = await expect("POST", "/projects/{projectId}/work-packages", 201, await client.POST("/projects/{projectId}/work-packages", { params: { path: { projectId } }, body: pkgBody }));
  const again = await expect("POST", "/projects/{projectId}/work-packages", 201, await other.POST("/projects/{projectId}/work-packages", { params: { path: { projectId } }, body: pkgBody }));
  assert.deepEqual(again.data, pkg.data, "a retry returns the original package");
  const packageId = pkg.data!.id;
  workChanges.push(`work.package.changed ${packageId}`);
  const x = (await expect("POST", "/projects/{projectId}/work-items", 201, await client.POST("/projects/{projectId}/work-items", { params: { path: { projectId } }, body: firstItem(packageId) }))).data!;
  assert.equal(x.key, "P1-1");
  assert.equal(x.workflowId, "release-check");
  assert.deepEqual(x.owner, { kind: "human" });
  const y = (await expect("POST", "/projects/{projectId}/work-items", 201, await client.POST("/projects/{projectId}/work-items", {
    params: { path: { projectId } }, body: { idempotencyKey: "work-y", packageId, title: "Jump", dependsOn: [x.id] },
  }))).data!;
  assert.equal(y.key, "P1-2");
  assert.equal(code((await expect("POST", "/projects/{projectId}/work-items", 400, await client.POST("/projects/{projectId}/work-items", {
    params: { path: { projectId } }, body: { idempotencyKey: "work-bad", packageId, title: "Bad", workflowId: "missing" },
  }))).error), "invalid_request");
  // Project B cannot see or use Project A's Work.
  assert.equal(code((await expect("GET", "/projects/{projectId}/work-items/{id}", 404, await client.GET("/projects/{projectId}/work-items/{id}", {
    params: { path: { projectId: projects[1]!.id, id: x.id } },
  }))).error), "not_found");
  // The other client renames x at version 1; this client's edit of version 1 is refused and keeps the rename.
  await editItem(other, x.id, 200, { idempotencyKey: "work-rename", expectedVersion: 1, title: "Wire input mapping" });
  assert.equal(code((await editItem(client, x.id, 409, { idempotencyKey: "work-stale", expectedVersion: 1, intent: "Keyboard only" })).error), "conflict");
  assert.equal((await expect("GET", "/projects/{projectId}/work-items/{id}", 200, await client.GET("/projects/{projectId}/work-items/{id}", itemPath(x.id)))).data!.title, "Wire input mapping");
  assert.equal(code((await editItem(client, y.id, 409, { idempotencyKey: "work-early", expectedVersion: 1, status: "in_progress" })).error), "conflict", "y waits for x");
  await editItem(client, x.id, 200, { idempotencyKey: "work-x-start", expectedVersion: 2, status: "in_progress" });
  await editItem(client, x.id, 200, { idempotencyKey: "work-x-done", expectedVersion: 3, status: "done" });
  await editItem(client, y.id, 200, { idempotencyKey: "work-y-start", expectedVersion: 1, status: "in_progress" });
  const reopened = (await editItem(client, x.id, 200, { idempotencyKey: "work-x-reopen", expectedVersion: 4, status: "in_progress", reopenReason: " Missed gamepad " })).data!;
  assert.equal(reopened.version, 5);
  assert.equal((await expect("GET", "/projects/{projectId}/work-items/{id}", 200, await client.GET("/projects/{projectId}/work-items/{id}", itemPath(y.id)))).data!.version, 2, "the dependent is not changed");
  workChanges.push(...[x.id, y.id, x.id, x.id, x.id, y.id, x.id].map((id) => `work.item.changed ${id}`));
  const items: WorkItem[] = await listItems();
  assert.deepEqual(items.map((i) => [i.key, i.version, i.status]).sort(), [["P1-1", 5, "in_progress"], ["P1-2", 2, "in_progress"]], "lists are ordered by id, not key");
  await writeFile(snapshot + ".work", JSON.stringify({ packages: await listPackages(), items, regressed: [y.id] }), { mode: 0o600 });
} else {
  const saved: { packages: WorkPackage[]; items: WorkItem[]; regressed: string[] } = JSON.parse(await readFile(snapshot + ".work", "utf8"));
  assert.deepEqual(await listPackages(), saved.packages, "Work Packages survive the restart");
  assert.deepEqual(await listItems(), saved.items, "Work Items survive the restart");
  // The first create's retry returns its original key after the restart; the next Item continues the counter.
  const retry = (await expect("POST", "/projects/{projectId}/work-items", 201, await client.POST("/projects/{projectId}/work-items", {
    params: { path: { projectId } }, body: firstItem(saved.packages[0]!.id),
  }))).data!;
  assert.equal(retry.key, "P1-1");
  assert.equal(retry.version, 1, "a replay returns the original outcome, not the current item");
  const z = (await expect("POST", "/projects/{projectId}/work-items", 201, await client.POST("/projects/{projectId}/work-items", {
    params: { path: { projectId } }, body: { idempotencyKey: "work-z", packageId: saved.packages[0]!.id, title: "Crouch" },
  }))).data!;
  assert.equal(z.key, "P1-3");
  workChanges.push(`work.item.changed ${z.id}`);
}

// Two Projects (#191): Project B uses the same Agent and Workflow ids as Project A, has its own Work and its
// own stream, and keeps working while Project A's attached folder is unavailable.
const projectB = projects[1]!.id;
const rootA = env("AMARU_SDK_ROOT_A");
const bChanges: string[] = [];
const inB = (id?: string) => ({ params: { path: id ? { projectId: projectB, id } : { projectId: projectB } } });
const bAgents = async (status = 200) => await expect("GET", "/projects/{projectId}/agents", status, await client.GET("/projects/{projectId}/agents", inB()));
const bFlows = async () => (await expect("GET", "/projects/{projectId}/workflows", 200, await client.GET("/projects/{projectId}/workflows", inB()))).data!;
const bItems = async () => (await expect("GET", "/projects/{projectId}/work-items", 200, await client.GET("/projects/{projectId}/work-items", inB()))).data!;
if (phase === "write") {
  const agent = await expect("POST", "/projects/{projectId}/agents", 201, await other.POST("/projects/{projectId}/agents", {
    ...inB(), body: { name: "Code Reviewer", instructions: "Review B." },
  }));
  assert.equal(agent.data!.revision, 1, "the same id starts its own history in Project B");
  assert.equal((await getAgent("code-reviewer")).data!.instructions === "Review B.", false, "Project A's Agent is untouched");
  bChanges.push("agent.changed code-reviewer");
  // Command keys share one Instance namespace and the Project is part of the request: Project A's key and
  // body sent to Project B conflict, and Project A's outcome is not disclosed (ADR-0070 §4).
  const reused = await expect("POST", "/projects/{projectId}/work-packages", 409, await client.POST("/projects/{projectId}/work-packages", {
    ...inB(), body: { idempotencyKey: "work-pkg", title: "Controls" },
  }));
  assert.equal(code(reused.error), "conflict");
  const pkgB = (await expect("POST", "/projects/{projectId}/work-packages", 201, await client.POST("/projects/{projectId}/work-packages", {
    ...inB(), body: { idempotencyKey: "work-pkg-b", title: "Controls" },
  }))).data!;
  const b1 = (await expect("POST", "/projects/{projectId}/work-items", 201, await client.POST("/projects/{projectId}/work-items", {
    ...inB(), body: { idempotencyKey: "work-b1", packageId: pkgB.id, title: "Jump" },
  }))).data!;
  assert.match(b1.key, /^P2-1$/, "Project B has its own prefix");
  bChanges.push(`work.package.changed ${pkgB.id}`, `work.item.changed ${b1.id}`);
  // Project A cannot depend on Project B's Item.
  const pkgA = (await listPackages())[0]!.id;
  assert.equal(code((await expect("POST", "/projects/{projectId}/work-items", 400, await client.POST("/projects/{projectId}/work-items", {
    params: { path: { projectId } }, body: { idempotencyKey: "work-cross", packageId: pkgA, title: "Cross", dependsOn: [b1.id] },
  }))).error), "invalid_request");

  // Project A's folder becomes unavailable. Its folder-backed reads answer conflict with no detail
  // (ADR-0067); its Platform-held state stays readable; Project B is unaffected.
  const agentsA = await listAgents();
  await rename(rootA, rootA + ".away");
  assert.equal(code((await expect("GET", "/projects", 409, await client.GET("/projects"))).error), "conflict");
  assert.equal(code((await expect("GET", "/projects/{projectId}", 409, await client.GET("/projects/{projectId}", { params: { path: { projectId } } }))).error), "conflict");
  assert.equal(code((await expect("GET", "/projects/{projectId}/agents", 409, await client.GET("/projects/{projectId}/agents", { params: { path: { projectId } } }))).error), "conflict");
  assert.equal(code((await expect("GET", "/projects/{projectId}/workflows", 409, await client.GET("/projects/{projectId}/workflows", { params: { path: { projectId } } }))).error), "conflict");
  assert.equal(code((await expect("POST", "/projects/{projectId}/work-items", 409, await client.POST("/projects/{projectId}/work-items", {
    params: { path: { projectId } }, body: { idempotencyKey: "work-away", packageId: pkgA, title: "Away", workflowId: "release-check" },
  }))).error), "conflict", "a Workflow link cannot be checked while the folder is unavailable");
  assert.equal((await listItems()).length, 2, "Project A's Work stays readable");
  await settings(projectId, true);
  await detail(projects[1]!);
  assert.equal((await bAgents()).data!.length, 1);
  // A person adds a Workflow file to Project B; the background rescan records it although Project A fails.
  const bFlowsDir = join(env("AMARU_SDK_ROOT_B"), ".amaru", "workflows");
  await mkdir(bFlowsDir, { recursive: true });
  await writeFile(join(bFlowsDir, "release-check.yaml"), "schemaVersion: 1\nid: release-check\nname: Release B\nstatus: active\nsteps:\n  - id: ship\n    name: Ship\n    type: approval\n    prompt: Ship it?\n");
  bChanges.push("workflow.changed release-check");
  await until("the background rescan of Project B", () => bFollower.seen.length >= bChanges.length);
  const b2 = (await expect("POST", "/projects/{projectId}/work-items", 201, await client.POST("/projects/{projectId}/work-items", {
    ...inB(), body: { idempotencyKey: "work-b2", packageId: pkgB.id, title: "Crouch", workflowId: "release-check" },
  }))).data!;
  assert.equal(b2.key, "P2-2");
  bChanges.push(`work.item.changed ${b2.id}`);
  // At least one background pass runs while Project A is away, so its failure is logged.
  await new Promise((r) => setTimeout(r, 2_500));
  await rename(rootA + ".away", rootA);
  assert.deepEqual(await listAgents(), agentsA, "Project A recovers with its definitions unchanged");
  assert.equal((await list()).length, 2);
  const flowsB = await bFlows();
  assert.deepEqual(flowsB.map((w) => [w.id, w.name, w.revision]), [["release-check", "Release B", 1]]);
  assert.equal((await getFlow("release-check")).data!.name, "Release", "Project A's Workflow of the same id is its own");
  await until("Project B's changes", () => bFollower.seen.length >= bChanges.length);
  assert.deepEqual(changes(bFollower.seen), bChanges, "Project B's stream carries only Project B's changes");
  await writeFile(snapshot + ".b", JSON.stringify({ agents: (await bAgents()).data, flows: flowsB, items: await bItems(), seen: bFollower.seen }), { mode: 0o600 });
} else {
  const saved = JSON.parse(await readFile(snapshot + ".b", "utf8"));
  assert.deepEqual((await bAgents()).data, saved.agents, "Project B's Agents survive the restart");
  assert.deepEqual(await bFlows(), saved.flows, "Project B's Workflows survive the restart");
  assert.deepEqual(await bItems(), saved.items, "Project B's Work survives the restart");
  await until("Project B's replay", () => bFollower.seen.length >= saved.seen.length);
  assert.deepEqual(bFollower.seen, saved.seen, "Project B's stream replays only its own changes");
}

// Both clients saw every committed change, in cursor order, without reloading; seq only grows.
if (phase === "write") {
  const expected = [...writeChanges, ...workChanges];
  for (const f of followers) await until("the write-phase changes", () => f.seen.length >= expected.length);
  const [a, b] = followers as [ReturnType<typeof follow>, ReturnType<typeof follow>];
  assert.deepEqual(changes(a.seen), expected);
  const reopen = a.seen.at(-1)!;
  assert.deepEqual(reopen.regressed, [a.seen.find((e) => e.type === "work.item.changed" && e.ids[0] !== reopen.ids[0])!.ids[0]], "the reopen lists its running dependent");
  assert.deepEqual(b.seen, a.seen, "two clients observe the same frames");
  a.seen.forEach((e, i) => assert.ok(i === 0 || e.seq > a.seen[i - 1]!.seq, "seq strictly increases"));
  await writeFile(snapshot + ".events", JSON.stringify(a.seen), { mode: 0o600 });
} else {
  // After the restart the journal replays unchanged, and a client resuming from its cursor sees only the
  // deletes made in this phase.
  const saved: Seen[] = JSON.parse(await readFile(snapshot + ".events", "utf8"));
  const replay = follow();
  const resumed = follow(saved.at(-1)!.seq);
  const readChanges = ["agent.changed disk-agent", "workflow.changed hotfix", ...workChanges];
  await until("the replayed journal", () => replay.seen.length >= saved.length + readChanges.length);
  await until("the resumed changes", () => resumed.seen.length >= readChanges.length);
  assert.deepEqual(replay.seen.slice(0, saved.length), saved, "the journal survives the restart with the same ids");
  assert.deepEqual(changes(replay.seen.slice(saved.length)), readChanges);
  assert.deepEqual(resumed.seen, replay.seen.slice(saved.length));
  // A cursor ahead of the journal resyncs instead of waiting for events that do not exist.
  const ahead = follow(1_000_000);
  await until("a resync", () => ahead.resyncs.length > 0);
  assert.equal(ahead.resyncs[0]!.reason, "cursor_ahead");
  assert.equal(ahead.resyncs[0]!.resumeFrom, replay.seen.at(-1)!.seq);
  followers.push(replay, resumed, ahead);
}
for (const f of [...followers, bFollower]) {
  f.stream.stop();
  await f.done;
}
await Promise.all(recorded);
