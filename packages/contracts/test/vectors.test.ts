// The same check as vectors_test.go: both languages must agree on the bytes that a signature covers.
import assert from "node:assert/strict";
import { createPublicKey, verify } from "node:crypto";
import { readFileSync } from "node:fs";
import { test } from "node:test";

interface Envelope {
  schemaVersion: number;
  envelopeType: string;
  payload: Record<string, string>;
  signature: { canonicalization: string; keyId: string; value: string };
}
interface Vectors {
  domain: string;
  publicKey: string;
  cases: { name: string; envelope: Envelope; signingInputBase64url?: string; verifies: boolean }[];
}

const vectors = JSON.parse(readFileSync(new URL("../vectors/signatures.json", import.meta.url), "utf8")) as Vectors;
const key = createPublicKey({ key: { kty: "OKP", crv: "Ed25519", x: vectors.publicKey }, format: "jwk" });

for (const c of vectors.cases) {
  test(`signature vector: ${c.name}`, () => {
    const { envelopeType, schemaVersion, payload, signature } = c.envelope;
    // Flat ASCII strings: sorted keys without spaces are the RFC 8785 form.
    const canonical = JSON.stringify(Object.fromEntries(Object.entries(payload).sort(([a], [b]) => (a < b ? -1 : 1))));
    const input = Buffer.from([vectors.domain, envelopeType, schemaVersion, signature.canonicalization, signature.keyId, canonical].join("\n"));
    if (c.signingInputBase64url) assert.equal(input.toString("base64url"), c.signingInputBase64url);
    assert.equal(verify(null, input, key, Buffer.from(signature.value, "base64url")), c.verifies);
  });
}
