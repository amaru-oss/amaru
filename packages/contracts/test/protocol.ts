// Checks on Protobuf messages that proto3 cannot express. Keep equivalent to protocol_test.go; both read
// proto/required.json.
import { readFileSync } from "node:fs";
import type { DescMessage } from "@bufbuild/protobuf";

type JsonObject = Record<string, unknown>;

const required = JSON.parse(readFileSync(new URL("../proto/required.json", import.meta.url), "utf8")) as Record<string, string[]>;

function object(value: unknown): JsonObject | undefined {
  return typeof value === "object" && value !== null && !Array.isArray(value) ? (value as JsonObject) : undefined;
}

function unset(value: unknown): boolean {
  return value == null || value === "" || value === false || String(value) === "0" || (Array.isArray(value) && value.length === 0) || (typeof value === "string" && value.endsWith("_UNSPECIFIED"));
}

/** Required fields that are absent, empty or zero, at any depth. An unset enum counts as absent. */
export function requiredFieldErrors(message: DescMessage, value: unknown, path = "", ids = new Set<string>()): Set<string> {
  const doc = object(value) ?? {};
  for (const name of required[message.typeName] ?? []) {
    const one = message.oneofs.find((o) => o.name === name);
    const field = message.fields.find((f) => f.jsonName === name);
    const missing = one ? !one.fields.some((f) => doc[f.jsonName] != null) : field?.proto.proto3Optional ? doc[name] == null : unset(doc[name]);
    if (missing) ids.add(`required@${path}/${name}`);
  }
  for (const f of message.fields) {
    if (f.fieldKind === "message" && doc[f.jsonName] != null && !f.message.typeName.startsWith("google.protobuf.")) {
      requiredFieldErrors(f.message, doc[f.jsonName], `${path}/${f.jsonName}`, ids);
    }
  }
  return ids;
}

/** An Assignment whose authority is the standalone variant (ADR-0110). Returns whether it is. */
export function standaloneAuthorityErrors(assignment: JsonObject, authenticatedHostId: string | undefined, ids: Set<string>): boolean {
  const authority = object(assignment["standaloneAuthorization"]);
  if (!authority) return false;
  const at = "/assignment/standaloneAuthorization/";
  for (const name of ["projectId", "dispatchId"]) if (!unset(assignment[name])) ids.add(`mode@/assignment/${name}`);
  const bind = (outer: JsonObject, name: string) => {
    if (String(outer[name] ?? "") !== String(authority[name] ?? "")) ids.add(`binding@${at}${name}`);
  };
  for (const name of ["assignmentId", "executionId", "stepId", "attemptId", "capability", "configurationSnapshotDigest", "idempotencyKey"]) bind(assignment, name);
  const lease = object(assignment["lease"]);
  if (lease) {
    bind(lease, "leaseId");
    bind(lease, "fencingToken");
    if (Date.parse(String(authority["expiresAt"])) > Date.parse(String(lease["expiresAt"]))) ids.add(`bound@${at}expiresAt`);
  }
  if (authenticatedHostId && authority["audienceWorkerId"] !== authenticatedHostId) ids.add(`binding@${at}audienceWorkerId`);
  return true;
}
