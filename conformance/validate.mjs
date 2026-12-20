#!/usr/bin/env node
// Conformance validator for CSFS v0.1.
//
// Validates:
//   1. Every software-factory.yaml and resource file under examples/ against
//      schema/csfs-0.1.schema.json (root schema, or the matching $defs entry).
//   2. examples/evidence-record.json: the DSSE envelope against
//      schema/evidence-0.1.schema.json, its signature against a public key
//      in conformance/keys/, and its decoded payload against that schema's
//      $defs/statement (SPEC.md section 7). The same checks cover every
//      evidence/**/*.dsse.json file in an example factory tree.
//   3. Every fixture under conformance/valid/ (must pass) and
//      conformance/invalid/ (must fail) against the schema named by its
//      filename prefix: "<schemaRef>--description.ext", where schemaRef is
//      "root", "evidence", "statement", or a schema.$defs key (e.g. "agent",
//      "stage"). For conformance/invalid/, conformance/invalid/expectations.json
//      additionally names the error every fixture must fail WITH, so a
//      fixture that fails for the wrong reason is itself reported as a
//      failure (not just "did it fail").
//
// Exits non-zero if any expectation is not met.

import { readdirSync, statSync } from "node:fs";
import { join, basename } from "node:path";
import {
  ROOT,
  loadJson,
  ajv,
  validateDoc,
  readBody,
  readDoc,
} from "./lib.mjs";

const expectations = loadJson(join(ROOT, "conformance", "invalid", "expectations.json"));

// ---- x- extension canary (SPEC.md section 2.3 / 9; blocking issue #5) ----
// Every closed schema object must still accept an unknown "x-" key. The
// static schema audit (see the PR description) checks the schema itself;
// this re-checks it against real documents. DICT_KEYS are the few fields
// whose value is a dictionary keyed by a resource name the author chose
// (a stage name, a secret name, ...): injecting a new key there would add a
// bogus entry to that dictionary, not probe a closed object, so injection
// skips the dictionary's own key set and resumes one level down, inside
// each entry's value (which is itself a closed object and a fair target).
// This does not re-descend through a second layer of nesting inside an
// entry's value (relevant only to params/staffing/gateOverrides' nested
// maps, which no current fixture or example exercises).
const DICT_KEYS = new Set(["mcpServers", "params", "map", "stages", "staffing", "agents", "gateOverrides", "approvals", "checks"]);

function injectCanary(value, key) {
  if (Array.isArray(value)) return value.map((v) => injectCanary(v, key));
  if (value && typeof value === "object") {
    if (key !== null && DICT_KEYS.has(key)) {
      const out = {};
      for (const [k, v] of Object.entries(value)) out[k] = injectCanary(v, null);
      return out;
    }
    // A string value, not a boolean: some open maps this walk still enters
    // (e.g. statement.subject[].digest, mcpServerEntry.env) constrain their
    // values to strings; a string canary passes there too, while still
    // exercising the real target of this check, an unknown key on an
    // otherwise-closed object.
    const out = { "x-conformance-canary": "canary" };
    for (const [k, v] of Object.entries(value)) out[k] = injectCanary(v, k);
    return out;
  }
  return value;
}

const canaryTargets = [];
const bodyNonEmptyTargets = [];

let passCount = 0;
let failCount = 0;

function errorsMatch(errors, expected) {
  if (!expected) return true;
  return errors.some((e) => {
    const keywordOk = !expected.keyword || e.keyword === expected.keyword;
    const pathOk = !expected.instancePathIncludes || (e.instancePath || "").includes(expected.instancePathIncludes);
    const schemaPathOk = !expected.schemaPathIncludes || (e.schemaPath || "").includes(expected.schemaPathIncludes);
    return keywordOk && pathOk && schemaPathOk;
  });
}

function check(label, schemaRef, doc, expectValid, expectedError) {
  const { valid, errors } = validateDoc(schemaRef, doc);
  if (expectValid) {
    if (valid) {
      passCount++;
      console.log(`  ok   ${label}  [${schemaRef}]`);
      if (schemaRef !== "evidence") canaryTargets.push({ label, schemaRef, doc });
    } else {
      failCount++;
      console.log(`  FAIL ${label}  [${schemaRef}]`);
      console.log(`         ${ajv.errorsText(errors, { separator: "\n         " })}`);
    }
    return;
  }
  // expectValid === false: the fixture must fail, and (if expectations.json
  // names one) must fail for the specific reason named there.
  if (valid) {
    failCount++;
    console.log(`  FAIL ${label}  [${schemaRef}]: expected validation to fail, but it passed`);
    return;
  }
  if (!errorsMatch(errors, expectedError)) {
    failCount++;
    console.log(`  FAIL ${label}  [${schemaRef}]: failed, but not for the expected reason`);
    console.log(`         expected: ${JSON.stringify(expectedError)}`);
    console.log(`         actual:   ${ajv.errorsText(errors, { separator: "\n                   " })}`);
    return;
  }
  passCount++;
  console.log(`  ok   ${label}  [${schemaRef}]  (correctly rejected: ${expectedError ? JSON.stringify(expectedError) : "unspecified reason"})`);
}

// ---- 1 & 2: examples/ ----
console.log("== examples/ ==");

function walkExampleTree(exampleDir) {
  const factoryPath = join(exampleDir, "software-factory.yaml");
  try {
    statSync(factoryPath);
  } catch {
    return;
  }
  check(`${basename(exampleDir)}/software-factory.yaml`, "root", readDoc(factoryPath), true);

  function walkEvidence(dir, relativeDir) {
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
      const p = join(dir, entry.name);
      const relativePath = `${relativeDir}/${entry.name}`;
      if (entry.isDirectory()) {
        walkEvidence(p, relativePath);
      } else if (entry.isFile() && entry.name.endsWith(".dsse.json")) {
        check(`${basename(exampleDir)}/${relativePath}`, "evidence", readDoc(p), true);
      }
    }
  }
  const evidenceDir = join(exampleDir, "evidence");
  try {
    statSync(evidenceDir);
    walkEvidence(evidenceDir, "evidence");
  } catch (error) {
    if (error.code !== "ENOENT") throw error;
  }

  const resourceGlobs = [
    ["agents", "agent.md", "agent"],
    ["triggers", "trigger.md", "trigger"],
    ["evaluators", "evaluator.md", "evaluator"],
  ];
  for (const [dir, filename, schemaRef] of resourceGlobs) {
    const base = join(exampleDir, dir);
    let entries = [];
    try {
      entries = readdirSync(base, { withFileTypes: true });
    } catch {
      continue;
    }
    for (const entry of entries) {
      if (!entry.isDirectory()) continue;
      const p = join(base, entry.name, filename);
      try {
        statSync(p);
      } catch {
        continue;
      }
      check(`${basename(exampleDir)}/${dir}/${entry.name}/${filename}`, schemaRef, readDoc(p), true);
      if (filename === "evaluator.md") bodyNonEmptyTargets.push({ label: `${basename(exampleDir)}/${dir}/${entry.name}/${filename}`, path: p, expectNonEmpty: true });
    }
  }

  const flatGlobs = [
    ["environments", "environment"],
    ["webhooks", "webhook"],
  ];
  for (const [dir, schemaRef] of flatGlobs) {
    const base = join(exampleDir, dir);
    let entries = [];
    try {
      entries = readdirSync(base, { withFileTypes: true });
    } catch {
      continue;
    }
    for (const entry of entries) {
      if (!entry.isFile() || !entry.name.endsWith(".yaml")) continue;
      const p = join(base, entry.name);
      check(`${basename(exampleDir)}/${dir}/${entry.name}`, schemaRef, readDoc(p), true);
    }
  }

  const suiteGlobs = [
    ["trials", "trialSuite", "trialCase"],
    ["scenarios", "scenarioSuite", "scenarioCase"],
  ];
  for (const [dir, suiteRef, caseRef] of suiteGlobs) {
    const base = join(exampleDir, dir);
    let entries = [];
    try {
      entries = readdirSync(base, { withFileTypes: true });
    } catch {
      continue;
    }
    for (const entry of entries) {
      if (!entry.isDirectory()) continue;
      const suitePath = join(base, entry.name, "suite.yaml");
      try {
        statSync(suitePath);
        check(`${basename(exampleDir)}/${dir}/${entry.name}/suite.yaml`, suiteRef, readDoc(suitePath), true);
      } catch {
        /* no suite.yaml */
      }
      const casesDir = join(base, entry.name, "cases");
      let caseFiles = [];
      try {
        caseFiles = readdirSync(casesDir);
      } catch {
        continue;
      }
      for (const caseFile of caseFiles) {
        const p = join(casesDir, caseFile);
        check(`${basename(exampleDir)}/${dir}/${entry.name}/cases/${caseFile}`, caseRef, readDoc(p), true);
      }
    }
  }
}

const examplesDir = join(ROOT, "examples");
for (const entry of readdirSync(examplesDir, { withFileTypes: true })) {
  if (entry.isDirectory()) walkExampleTree(join(examplesDir, entry.name));
}

const evidencePath = join(examplesDir, "evidence-record.json");
check("evidence-record.json", "evidence", readDoc(evidencePath), true);

// ---- 3: conformance/valid and conformance/invalid ----
console.log("\n== conformance/valid/ ==");
for (const filename of readdirSync(join(ROOT, "conformance", "valid")).sort()) {
  const schemaRef = filename.split("--")[0];
  const path = join(ROOT, "conformance", "valid", filename);
  const doc = readDoc(path);
  check(filename, schemaRef, doc, true);
  if (filename.endsWith(".md")) bodyNonEmptyTargets.push({ label: `conformance/valid/${filename}`, path, expectNonEmpty: true });
}

console.log("\n== conformance/invalid/ ==");
for (const filename of readdirSync(join(ROOT, "conformance", "invalid")).sort()) {
  if (filename === "expectations.json") continue;
  const schemaRef = filename.split("--")[0];
  const path = join(ROOT, "conformance", "invalid", filename);
  const doc = readDoc(path);
  const expected = expectations[filename];
  if (!expected) {
    failCount++;
    console.log(`  FAIL ${filename}: no entry in conformance/invalid/expectations.json`);
    continue;
  }
  if (Object.prototype.hasOwnProperty.call(expected, "bodyNonEmpty")) {
    // This fixture's frontmatter is intentionally schema-valid (per SPEC.md,
    // a runtime should isolate the violation under test); the violation is
    // in the Markdown body, which the dedicated pass below checks.
    check(filename, schemaRef, doc, true);
    bodyNonEmptyTargets.push({ label: `conformance/invalid/${filename}`, path, expectNonEmpty: expected.bodyNonEmpty });
    continue;
  }
  check(filename, schemaRef, doc, false, expected);
}

console.log("\n== Markdown body content ==");
for (const { label, path, expectNonEmpty } of bodyNonEmptyTargets) {
  const nonEmpty = readBody(path).trim().length > 0;
  const ok = nonEmpty === expectNonEmpty;
  if (ok) {
    passCount++;
    console.log(`  ok   ${label} (body ${expectNonEmpty ? "non-empty" : "correctly empty"})`);
  } else {
    failCount++;
    console.log(`  FAIL ${label}: expected body ${expectNonEmpty ? "non-empty" : "empty"}, got ${nonEmpty ? "non-empty" : "empty"}`);
  }
}

console.log("\n== x- extension canary ==");
for (const { label, schemaRef, doc } of canaryTargets) {
  const mutated = injectCanary(doc, null);
  const { valid, errors } = validateDoc(schemaRef, mutated);
  if (valid) {
    passCount++;
    console.log(`  ok   ${label}  [${schemaRef}] (still valid with x- keys injected)`);
  } else {
    failCount++;
    console.log(`  FAIL ${label}  [${schemaRef}]: rejected a document after injecting "x-conformance-canary" into every eligible object`);
    console.log(`         ${ajv.errorsText(errors, { separator: "\n         " })}`);
  }
}

console.log(`\n${passCount} passed, ${failCount} failed.`);
if (failCount > 0) {
  process.exitCode = 1;
}
