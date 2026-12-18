#!/usr/bin/env node
// Mechanically re-verifies docs/must-enforcement.md against the live
// schemas and fixtures it cites, instead of trusting the prose.
//
// For every table row in that file:
//   1. Every schema-path citation it makes is resolved as a literal walk
//      over the raw schema JSON (allOf/0 -> node.allOf[0], etc.), in
//      whichever of the forms the table actually uses:
//        - bare "$defs/<def>[/<tail>]"
//        - "<schema-file>.json#/$defs/<def>[/<tail>]"
//        - "<schema-file>.json#/properties/<prop>[/<tail>]" (root-level)
//        - bare "<def>/<tail>" where <def> is itself a literal $defs key
//      A span that LOOKS like an attempt at one of these forms (matches a
//      recognized prefix, or is a slash-joined run of bare identifiers)
//      but does not resolve is reported as a problem -- it is never
//      silently skipped. Only spans that match none of these forms at all
//      (ordinary field names, file paths, directory mentions) are treated
//      as plain prose.
//   2. Every fixture it cites (conformance/valid/, conformance/invalid/,
//      or examples/) is re-validated live, independently of
//      conformance/invalid/expectations.json, against the schema named by
//      its own filename prefix.
//   3. When a row cites a schema path *and* an invalid fixture together,
//      the row's claim is only correct if that fixture's actual ajv error
//      has a schemaPath containing the cited path's tail, or (for a
//      `required` violation, where the missing property's name lives in
//      error.params.missingProperty rather than schemaPath) names that
//      property. A row can cite a real path that exists in the schema
//      while still being wrong about what it enforces, if a *different*
//      part of that same def rejects the fixture -- this is exactly the
//      bug this script exists to catch (codex's delta review pass 3: an
//      `else/oneOf` citation for a rule actually enforced by that def's
//      `if`/`then` branch).
//
// Rows that cite neither a schema path nor a fixture (runtime-only,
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

const SCHEMA_FILES = {
  "csfs-0.1.schema.json": csfsSchema,
  "schema/csfs-0.1.schema.json": csfsSchema,
  "evidence-0.1.schema.json": evidenceSchema,
  "schema/evidence-0.1.schema.json": evidenceSchema,
};

function backtickSpans(line) {
  return [...line.matchAll(/`([^`]+)`/g)].map((m) => m[1]);
}

// A literal walk over a raw schema object: segments like
// ["allOf","0","then"] -> node.allOf[0].then. Numeric segments index into
// arrays; everything else is a property name.
function walk(node, segments) {
  let walked = "";
  for (const seg of segments) {
    const key = /^\d+$/.test(seg) ? Number(seg) : seg;
    if (node == null || typeof node !== "object" || !(key in node)) {
      return { ok: false, reason: `no "${seg}" under ${walked || "<root>"}` };
    }
    node = node[key];
    walked += (walked ? "/" : "") + seg;
  }
  return { ok: true, node };
}

// Parses one backtick span as a schema-path citation. Returns:
//   null                           -- not a citation at all; plain prose
//   { ok: false, reason }          -- looked like a citation, didn't resolve
//   { ok: true, tail }             -- resolved; `tail` is the segment list
//                                      after the def name (or after
//                                      "properties", for a root path) --
//                                      used later to cross-check a
//                                      fixture's actual rejection reason.
function parseCitation(span) {
  let rest = span;
  let explicitSchema = null;

  const fileMatch = rest.match(/^([\w./-]+\.json)#\/(.+)$/);
  if (fileMatch) {
    explicitSchema = SCHEMA_FILES[fileMatch[1]];
    if (!explicitSchema) return { ok: false, reason: `citation names unknown schema file "${fileMatch[1]}"` };
    rest = fileMatch[2];
  }

  if (rest.startsWith("$defs/")) {
    const segments = rest.split("/").slice(1);
    const defName = segments.shift();
    const schemas = explicitSchema ? [explicitSchema] : [csfsSchema, evidenceSchema];
    for (const schema of schemas) {
      const def = schema.$defs?.[defName];
      if (def !== undefined) {
        const result = walk(def, segments);
        if (!result.ok) return { ok: false, reason: `$defs.${defName}: ${result.reason}` };
        return { ok: true, tail: segments };
      }
    }
    return { ok: false, reason: `no $defs.${defName} in ${explicitSchema ? "the cited schema file" : "either schema file"}` };
  }

  if (rest.startsWith("properties/")) {
    const schema = explicitSchema || csfsSchema;
    const segments = rest.split("/");
    const result = walk(schema, segments);
    if (!result.ok) return { ok: false, reason: result.reason };
    return { ok: true, tail: segments };
  }

  // A bare "<def>/<tail>" form with no "$defs/" or file prefix at all, e.g.
  // "environment/allOf/0" -- only a candidate if every segment is a plain
  // identifier (no dots, dashes, asterisks, angle brackets), which rules
  // out ordinary file/doc-path mentions like "agents/*/agent.md" or
  // "conformance/invalid/foo--bar.yaml".
  if (/^[A-Za-z][A-Za-z0-9]*(\/[A-Za-z0-9]+)+$/.test(rest)) {
    const segments = rest.split("/");
    const defName = segments.shift();
    for (const schema of [csfsSchema, evidenceSchema]) {
      const def = schema.$defs?.[defName];
      if (def !== undefined) {
        const result = walk(def, segments);
        if (!result.ok) return { ok: false, reason: `$defs.${defName}: ${result.reason}` };
        return { ok: true, tail: segments };
      }
    }
    return { ok: false, reason: `"${defName}" (from bare citation "${rest}") is not a $defs entry in either schema file` };
  }

  return null; // not a citation: a field name, file path, or other prose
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

// Does a fixture's actual ajv error set support the claim encoded by a
// citation's tail segments? A plain schemaPath substring match covers most
// keywords; a `required` violation instead names the missing property in
// error.params.missingProperty, with no trace of it in schemaPath, so that
// is checked separately.
function citationMatchesErrors(tail, errors) {
  if (tail.length === 0) return true; // a whole-def citation makes no finer claim to check
  const tailStr = tail.join("/");
  return (errors || []).some((e) => {
    if ((e.schemaPath || "").includes(tailStr)) return true;
    if ((e.keyword || "") === tail[tail.length - 1]) return true;
    if (e.params?.missingProperty && tail.includes(e.params.missingProperty)) return true;
    return false;
  });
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
  const fixtureRefs = [...new Set(spans.filter((s) => FIXTURE_RE.test(s)))];
  const citationSpans = spans.filter((s) => !FIXTURE_RE.test(s));

  const rowId = line.match(/^\|\s*(L\d+)/)[1];
  const rowPreview = line.slice(0, 100).replace(/\s+/g, " ");

  // 1. Every span that parses as a schema-path citation attempt must
  //    resolve; one that looks like an attempt but doesn't is a problem,
  //    not a skip (fail closed).
  const resolvedTails = [];
  let sawCitation = false;
  for (const span of citationSpans) {
    const result = parseCitation(span);
    if (result === null) continue; // not a citation; ordinary prose
    sawCitation = true;
    if (!result.ok) {
      problems.push(`[${rowId}] \`${span}\`: ${result.reason} (row: ${rowPreview})`);
    } else {
      resolvedTails.push(result.tail);
    }
  }

  if (!sawCitation && fixtureRefs.length === 0) continue; // runtime-only row
  rowsChecked++;

  // 2. Every cited fixture must independently re-validate as expected by
  //    its own location (conformance/invalid -> must fail;
  //    conformance/valid or examples/ -> must pass), and, if the row also
  //    cites a schema path, fail for that specific reason.
  for (const fixturePath of fixtureRefs) {
    const { schemaRef, doc, error } = fixtureToRefAndDoc(fixturePath);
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
      for (const tail of resolvedTails) {
        if (!citationMatchesErrors(tail, errors)) {
          problems.push(
            `[${rowId}] fixture ${fixturePath} is rejected, but not by \`${tail.join("/")}\` as the row claims -- ` +
              `actual error(s): ${(errors || []).map((e) => e.schemaPath || e.keyword).join(", ")} (row: ${rowPreview})`
          );
        }
      }
    } else if (!valid) {
      problems.push(`[${rowId}] ${fixturePath} is cited as a valid/accepted fixture, but [${schemaRef}] rejects it: ${JSON.stringify(errors)} (row: ${rowPreview})`);
    }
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

console.log(`${rowsSeen} rule rows found, ${rowsChecked} mechanically checked (cite a schema path and/or a fixture).`);
console.log(`${problems.length} problem(s) found.`);
for (const p of problems) console.log(`  - ${p}`);
if (problems.length > 0) process.exitCode = 1;
