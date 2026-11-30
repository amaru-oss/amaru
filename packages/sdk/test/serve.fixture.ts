// Invoked only by the PostgreSQL-tagged `amaru serve` Go test (#18), outside the default Node suite. It drives
// the running Platform through the typed client and appends every response to AMARU_SDK_CAPTURES as one JSON
// line {method, path, status, body}, with path as the OpenAPI template, for the contract check in
// packages/contracts. Phase "write" attaches two Projects and changes one setting; phase "read" runs after a
// restart with the new administrator secret and requires the same durable state.
import assert from "node:assert/strict";
import { appendFile, readFile, writeFile } from "node:fs/promises";
import { createClient } from "../src/index.ts";
import type { components } from "../src/index.ts";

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
