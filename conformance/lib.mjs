// Shared schema-loading and validation plumbing for conformance/validate.mjs
// and conformance/check-must-table.mjs, so both tools run the same ajv
// instance against the same schemas and never drift apart on what counts as
// valid.

import { readFileSync, readdirSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";
import crypto from "node:crypto";
import yaml from "js-yaml";
import Ajv2020 from "ajv/dist/2020.js";
import addFormats from "ajv-formats";

export const ROOT = join(dirname(fileURLToPath(import.meta.url)), "..");

export function loadJson(path) {
  return JSON.parse(readFileSync(path, "utf8"));
}

export const csfsSchema = loadJson(join(ROOT, "schema", "csfs-0.1.schema.json"));
export const evidenceSchema = loadJson(join(ROOT, "schema", "evidence-0.1.schema.json"));

// Public keys an evidence record's DSSE signature can be verified against
// (SPEC.md section 7). Each file is a PEM public key with a leading
// "# keyid: <id>" comment line naming the keyid it answers for; only the
// public half ever lives in this repository.
const KEYS_DIR = join(ROOT, "conformance", "keys");
export const publicKeys = {};
for (const filename of readdirSync(KEYS_DIR)) {
  if (!filename.endsWith(".pub")) continue;
  const pem = readFileSync(join(KEYS_DIR, filename), "utf8");
  const m = pem.match(/^#\s*keyid:\s*(\S+)/m);
  if (!m) throw new Error(`${filename}: missing a "# keyid: <id>" header comment`);
  publicKeys[m[1]] = crypto.createPublicKey(pem);
}

// DSSE's Pre-Authentication Encoding (PAE); see
// https://github.com/secure-systems-lab/dsse#signature-definition.
export function dssePae(payloadType, bodyBytes) {
  const typeBytes = Buffer.from(payloadType, "utf8");
  return Buffer.concat([
    Buffer.from(`DSSEv1 ${typeBytes.length} `, "utf8"),
    typeBytes,
    Buffer.from(` ${bodyBytes.length} `, "utf8"),
    bodyBytes,
  ]);
}

export function verifyEnvelopeSignatures(doc) {
  const bodyBytes = Buffer.from(doc.payload, "base64");
  const message = dssePae(doc.payloadType, bodyBytes);
  for (const signature of doc.signatures) {
    const key = publicKeys[signature.keyid];
    if (!key) return { ok: false, reason: `no known public key for keyid "${signature.keyid}" (see conformance/keys/)` };
    const sigBytes = Buffer.from(signature.sig, "base64");
    if (!crypto.verify(null, message, key, sigBytes)) {
      return { ok: false, reason: `signature by keyid "${signature.keyid}" does not verify against the DSSE pre-authentication encoding of payload` };
    }
  }
  return { ok: true };
}

export const ajv = new Ajv2020({ allErrors: true, strict: false });
addFormats(ajv);
ajv.addSchema(csfsSchema, "csfs");
ajv.addSchema(evidenceSchema, "evidence");

export function getValidator(schemaRef) {
  if (schemaRef === "root") return ajv.getSchema("csfs");
  if (schemaRef === "evidence") return ajv.getSchema("evidence");
  if (schemaRef === "statement") return ajv.getSchema("evidence#/$defs/statement");
  const v = ajv.getSchema(`csfs#/$defs/${schemaRef}`);
  if (!v) throw new Error(`No schema $defs entry named "${schemaRef}"`);
  return v;
}

// An "evidence" document is a DSSE envelope: validate the envelope itself,
// cryptographically verify every listed signature over the DSSE
// pre-authentication encoding of payload (SPEC.md section 7 requires a
// signed record, not just one shaped like one), then base64-decode payload
// and validate the decoded JSON against $defs/statement. All three steps
// must pass for the record as a whole to be valid; whichever fails first is
// reported with that step's errors, so a fixture can isolate one violation.
export function validateEvidence(doc) {
  const envelopeValidate = getValidator("evidence");
  const envelopeValid = envelopeValidate(doc);
  if (!envelopeValid) {
    return { valid: false, errors: envelopeValidate.errors, step: "envelope" };
  }
  const sigResult = verifyEnvelopeSignatures(doc);
  if (!sigResult.ok) {
    return { valid: false, errors: [{ message: sigResult.reason, keyword: "signature-verification", instancePath: "/signatures" }], step: "signature" };
  }
  let statement;
  try {
    statement = JSON.parse(Buffer.from(doc.payload, "base64").toString("utf8"));
  } catch (e) {
    return { valid: false, errors: [{ message: `payload did not decode to JSON: ${e.message}`, keyword: "payload-decode", instancePath: "/payload" }], step: "payload-decode" };
  }
  const statementValidate = getValidator("statement");
  const statementValid = statementValidate(statement);
  if (!statementValid) {
    return { valid: false, errors: statementValidate.errors, step: "statement" };
  }
  return { valid: true, errors: null, step: null };
}

export function validateDoc(schemaRef, doc) {
  if (schemaRef === "evidence") return validateEvidence(doc);
  const validate = getValidator(schemaRef);
  const valid = validate(doc);
  return { valid, errors: valid ? null : validate.errors, step: null };
}

export function readFrontmatter(path) {
  const text = readFileSync(path, "utf8");
  const match = text.match(/^---\r?\n([\s\S]*?)\r?\n---\r?\n?/);
  if (!match) throw new Error(`${path}: missing YAML frontmatter fence`);
  return yaml.load(match[1]) ?? {};
}

// The Markdown body after the frontmatter fence. SPEC.md section 2.1
// requires evaluator.md's body (the grading rubric) to be non-empty; that
// text is no part of the YAML frontmatter the schema validates, so it needs
// its own check (see the "Markdown body content" pass in validate.mjs).
export function readBody(path) {
  const text = readFileSync(path, "utf8");
  const match = text.match(/^---\r?\n[\s\S]*?\r?\n---\r?\n?([\s\S]*)$/);
  if (!match) throw new Error(`${path}: missing YAML frontmatter fence`);
  return match[1];
}

export function readDoc(path) {
  if (path.endsWith(".json")) return loadJson(path);
  if (path.endsWith(".md")) return readFrontmatter(path);
  return yaml.load(readFileSync(path, "utf8"));
}
