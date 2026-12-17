#!/usr/bin/env node
// Conformance validator for CSFS v0.1.
//
// Validates:
//   1. Every software-factory.yaml and resource file under examples/ against
//      schema/csfs-0.1.schema.json (root schema, or the matching $defs entry).
//   2. examples/evidence-record.json against schema/evidence-0.1.schema.json.
//   3. Every fixture under conformance/valid/ (must pass) and
//      conformance/invalid/ (must fail) against the schema named by its
//      filename prefix: "<schemaRef>--description.ext", where schemaRef is
//      "root", "evidence", or a schema.$defs key (e.g. "agent", "stage").
//
// Exits non-zero if any expectation is not met.

import { readFileSync, readdirSync, statSync } from "node:fs";
import { join, dirname, basename } from "node:path";
import { fileURLToPath } from "node:url";
import yaml from "js-yaml";
import Ajv2020 from "ajv/dist/2020.js";
import addFormats from "ajv-formats";

const ROOT = join(dirname(fileURLToPath(import.meta.url)), "..");

function loadJson(path) {
  return JSON.parse(readFileSync(path, "utf8"));
}

const csfsSchema = loadJson(join(ROOT, "schema", "csfs-0.1.schema.json"));
const evidenceSchema = loadJson(join(ROOT, "schema", "evidence-0.1.schema.json"));

const ajv = new Ajv2020({ allErrors: true, strict: false });
addFormats(ajv);
ajv.addSchema(csfsSchema, "csfs");
ajv.addSchema(evidenceSchema, "evidence");

function validatorFor(schemaRef) {
  if (schemaRef === "root") return ajv.getSchema("csfs");
  if (schemaRef === "evidence") return ajv.getSchema("evidence");
  const v = ajv.getSchema(`csfs#/$defs/${schemaRef}`);
  if (!v) throw new Error(`No schema $defs entry named "${schemaRef}"`);
  return v;
}

function readFrontmatter(path) {
  const text = readFileSync(path, "utf8");
  const match = text.match(/^---\r?\n([\s\S]*?)\r?\n---\r?\n?/);
  if (!match) throw new Error(`${path}: missing YAML frontmatter fence`);
  return yaml.load(match[1]) ?? {};
}

function readDoc(path) {
  if (path.endsWith(".json")) return loadJson(path);
  if (path.endsWith(".md")) return readFrontmatter(path);
  return yaml.load(readFileSync(path, "utf8"));
}

let passCount = 0;
let failCount = 0;
const failures = [];

function check(label, schemaRef, doc, expectValid) {
  const validate = validatorFor(schemaRef);
  const valid = validate(doc);
  const ok = expectValid ? valid : !valid;
  if (ok) {
    passCount++;
    console.log(`  ok   ${label}  [${schemaRef}]`);
  } else {
    failCount++;
    const detail = expectValid
      ? ajv.errorsText(validate.errors, { separator: "\n         " })
      : "expected validation to fail, but it passed";
    failures.push(`${label} [${schemaRef}]: ${detail}`);
    console.log(`  FAIL ${label}  [${schemaRef}]`);
    console.log(`         ${detail}`);
  }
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
for (const [dir, expectValid] of [["valid", true], ["invalid", false]]) {
  console.log(`\n== conformance/${dir}/ ==`);
  const base = join(ROOT, "conformance", dir);
  for (const filename of readdirSync(base).sort()) {
    const schemaRef = filename.split("--")[0];
    const doc = readDoc(join(base, filename));
    check(filename, schemaRef, doc, expectValid);
  }
}

console.log(`\n${passCount} passed, ${failCount} failed.`);
if (failCount > 0) {
  process.exitCode = 1;
}
