#!/usr/bin/env node
// Mechanically re-verifies docs/must-enforcement.md against the live
// schemas and fixtures it cites, instead of trusting the prose.
//
// For every table row in that file:
//   1. Every `$defs/...` path it cites is resolved as a literal walk over
//      the raw schema JSON (allOf/0 -> node.allOf[0], etc.). A path that
//      does not resolve is reported.
//   2. Every fixture it cites (conformance/valid/, conformance/invalid/,
//      or examples/) is re-validated live, independently of
//      conformance/invalid/expectations.json, against the schema named by
//      its own filename prefix.
//   3. When a row cites a `$defs/...` path *and* an invalid fixture
//      together, the row's claim is only correct if that fixture's actual
//      ajv error has a schemaPath containing the cited path's tail (the
//      part after $defs/<name>/). A row can cite a real path that exists
//      in the schema while still being wrong about what it enforces, if a
//      *different* part of that same def rejects the fixture -- this is
//      exactly the bug this script exists to catch, found by codex's delta
//      review pass 3 (an `else/oneOf` citation for a rule actually enforced
//      by that def's `if`/`then` branch).
//
// Rows that cite neither a `$defs/...` path nor a fixture (runtime-only,
// process-level, or author-responsibility rows) are intentionally not
// checked here -- there is nothing in the schema or fixture set for them
// to be checked against.

import { readFileSync } from "node:fs";
import { join } from "node:path";
import {
  ROOT,
  loadJson,
  csfsSchema,
  evidenceSchema,
  validateDoc,
  readDoc,
  readBody,
} from "./lib.mjs";

const TABLE_PATH = join(ROOT, "docs", "must-enforcement.md");
const text = readFileSync(TABLE_PATH, "utf8");

// Fixtures whose violation is in the Markdown body, not the YAML
// frontmatter -- expectations.json marks these with a "bodyNonEmpty" key
// instead of the usual ajv keyword/path, and their frontmatter is
// intentionally schema-valid (see conformance/validate.mjs's
// "Markdown body content" pass). They are checked via readBody below, not
// via ajv rejection.
const expectations = loadJson(join(ROOT, "conformance", "invalid", "expectations.json"));
const bodyOnlyFixtures = new Set(
  Object.entries(expectations)
    .filter(([, v]) => Object.prototype.hasOwnProperty.call(v, "bodyNonEmpty"))
    .map(([k]) => `conformance/invalid/${k}`)
);

const FIXTURE_RE = /^(conformance\/(valid|invalid)\/|examples\/)[\w./-]+\.(yaml|yml|json|md)$/;
const DEFS_RE = /^\$defs\/[\w./-]+$/;

function backtickSpans(line) {
  return [...line.matchAll(/`([^`]+)`/g)].map((m) => m[1]);
}

// A literal walk over the raw schema object: "allOf/0/then" -> node.allOf[0].then.
// Numeric segments index into arrays; everything else is a property name.
function resolvePath(root, defsRef) {
  const segments = defsRef.split("/").slice(1); // drop leading "$defs"
  const defName = segments.shift();
  let node = root.$defs?.[defName];
  if (node === undefined) return { ok: false, reason: `$defs.${defName} does not exist` };
  let walked = `$defs/${defName}`;
  for (const seg of segments) {
    const key = /^\d+$/.test(seg) ? Number(seg) : seg;
    if (node == null || typeof node !== "object" || !(key in node)) {
      return { ok: false, reason: `no "${seg}" under ${walked}` };
    }
    node = node[key];
    walked += `/${seg}`;
  }
  return { ok: true, node };
}

function schemaRootFor(defsRef) {
  // Both schema files use $defs; "evidence#/$defs/statement"-style citations
  // in this table are always written as a bare "$defs/statement" and mean
  // the evidence schema, since the root csfs schema has no such def -- try
  // csfs first, fall back to evidence.
  const defName = defsRef.split("/")[1];
  if (csfsSchema.$defs?.[defName]) return csfsSchema;
  if (evidenceSchema.$defs?.[defName]) return evidenceSchema;
  return null;
}

// examples/ fixtures don't follow the "<ref>--description.ext" naming
// convention conformance/valid and conformance/invalid fixtures use; the
// handful cited in the table are named explicitly here.
const EXAMPLE_REFS = {
  "examples/evidence-record.json": "evidence",
};

function fixtureToRefAndDoc(fixturePath) {
  const filename = fixturePath.split("/").pop();
  const schemaRef = EXAMPLE_REFS[fixturePath] ?? filename.split("--")[0];
  const absPath = join(ROOT, fixturePath);
  let doc;
  try {
    doc = readDoc(absPath);
  } catch (e) {
    return { error: `could not read ${fixturePath}: ${e.message}` };
  }
  return { schemaRef, doc, absPath };
}

const lines = text.split("\n");
let rowsSeen = 0;
let rowsChecked = 0;
let problems = [];

for (const line of lines) {
  if (!line.startsWith("|")) continue;
  if (/^\|\s*(SPEC\.md|---)/.test(line)) continue; // header / separator rows
  if (!/^\|\s*L\d/.test(line)) continue; // only rule rows, keyed by an "L<n>" SPEC.md line id
  rowsSeen++;

  const spans = backtickSpans(line);
  const defsRefs = [...new Set(spans.filter((s) => DEFS_RE.test(s)))];
  const fixtureRefs = [...new Set(spans.filter((s) => FIXTURE_RE.test(s)))];
  if (defsRefs.length === 0 && fixtureRefs.length === 0) continue; // runtime-only row
  rowsChecked++;

  const rowId = line.match(/^\|\s*(L\d+)/)[1];
  const rowPreview = line.slice(0, 100).replace(/\s+/g, " ");

  // 1. Every cited $defs path must resolve in one of the two schema files.
  const resolved = {};
  for (const ref of defsRefs) {
    const root = schemaRootFor(ref);
    if (!root) {
      problems.push(`[${rowId}] \`${ref}\`: no such $defs entry in either schema file (row: ${rowPreview})`);
      continue;
    }
    const result = resolvePath(root, ref);
    if (!result.ok) {
      problems.push(`[${rowId}] \`${ref}\`: ${result.reason} (row: ${rowPreview})`);
    } else {
      resolved[ref] = true;
    }
  }

  // 2. Every cited fixture must independently re-validate as expected by
  //    its own location (conformance/invalid -> must fail;
  //    conformance/valid or examples/ -> must pass).
  for (const fixturePath of fixtureRefs) {
    const { schemaRef, doc, absPath, error } = fixtureToRefAndDoc(fixturePath);
    if (error) {
      problems.push(`[${rowId}] ${error} (row: ${rowPreview})`);
      continue;
    }
    if (bodyOnlyFixtures.has(fixturePath)) continue; // checked via readBody below instead
    const isInvalid = fixturePath.includes("conformance/invalid/");
    const { valid, errors } = validateDoc(schemaRef, doc);

    if (isInvalid) {
      if (valid) {
        problems.push(`[${rowId}] ${fixturePath} is cited as a rejected fixture, but [${schemaRef}] accepts it (row: ${rowPreview})`);
        continue;
      }
      // 3. If the row also cites a $defs path, that path's tail must appear
      //    in at least one of the fixture's actual ajv errors.
      for (const ref of defsRefs) {
        if (!resolved[ref]) continue; // already reported as unresolved above
        const tail = ref.split("/").slice(2).join("/"); // drop "$defs/<name>"
        const matches = (errors || []).some((e) => (e.schemaPath || "").includes(tail) || (e.keyword || "") === tail.split("/").pop());
        if (!tail) continue; // a bare "$defs/<name>" with no tail names the whole def, nothing finer to match
        if (!matches) {
          problems.push(
            `[${rowId}] fixture ${fixturePath} is rejected, but not by \`${ref}\` as the row claims -- ` +
              `actual schemaPath(s): ${(errors || []).map((e) => e.schemaPath || e.keyword).join(", ")} (row: ${rowPreview})`
          );
        }
      }
    } else {
      if (!valid) {
        problems.push(`[${rowId}] ${fixturePath} is cited as a valid/accepted fixture, but [${schemaRef}] rejects it: ${JSON.stringify(errors)} (row: ${rowPreview})`);
      }
    }

    // The one body-non-emptiness rule (L70) is checked separately below,
    // not via ajv; evaluator--empty-body.md is intentionally schema-valid.
  }
}

// Spot-check the one Markdown-body rule the table cites by name.
if (text.includes("evaluator--empty-body.md")) {
  const p = join(ROOT, "conformance", "invalid", "evaluator--empty-body.md");
  const body = readBody(p).trim();
  if (body.length !== 0) {
    problems.push(`[L70] conformance/invalid/evaluator--empty-body.md is cited as having an empty body, but its body is non-empty`);
  }
}

console.log(`${rowsSeen} rule rows found, ${rowsChecked} mechanically checked (cite a $defs path and/or a fixture).`);
console.log(`${problems.length} problem(s) found.`);
for (const p of problems) console.log(`  - ${p}`);
if (problems.length > 0) process.exitCode = 1;
