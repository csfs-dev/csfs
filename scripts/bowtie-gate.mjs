#!/usr/bin/env node
import { readFileSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import { walkSchemaKeywords } from './walk.mjs';

function usageError(message) {
  process.stderr.write(`${message}\n`);
  process.exit(2);
}

function collectKeywordsFromDir(schemaDir) {
  let entries;
  try {
    entries = readdirSync(schemaDir).filter((name) => name.endsWith('.json'));
  } catch (err) {
    usageError(`cannot read schema dir ${schemaDir}: ${err.message}`);
  }

  const keywords = new Set();
  for (const entry of entries) {
    const path = join(schemaDir, entry);
    let schema;
    try {
      schema = JSON.parse(readFileSync(path, 'utf8'));
    } catch (err) {
      usageError(`cannot parse schema file ${path}: ${err.message}`);
    }
    for (const keyword of walkSchemaKeywords(schema)) {
      keywords.add(keyword);
    }
  }
  return keywords;
}

function runKeywords(args) {
  if (args.length !== 1) {
    usageError('usage: bowtie-gate.mjs keywords <schema-dir>');
  }
  const [schemaDir] = args;
  const keywords = collectKeywordsFromDir(schemaDir);
  const sorted = [...keywords].sort();
  process.stdout.write(sorted.map((k) => `${k}\n`).join(''));
}

function parseGateArgs(args) {
  let schemaDir;
  const positional = [];
  for (let i = 0; i < args.length; i += 1) {
    if (args[i] === '--schema-dir') {
      schemaDir = args[i + 1];
      i += 1;
    } else {
      positional.push(args[i]);
    }
  }
  if (!schemaDir || positional.length !== 1) {
    usageError('usage: bowtie-gate.mjs gate --schema-dir <schema-dir> <report.jsonl>');
  }
  return { schemaDir, reportPath: positional[0] };
}

function readReportLines(reportPath) {
  let content;
  try {
    content = readFileSync(reportPath, 'utf8');
  } catch (err) {
    usageError(`cannot read report file ${reportPath}: ${err.message}`);
  }
  return content.split('\n').filter((line) => line.trim().length > 0);
}

function isPlainObject(value) {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function parseReportLine(line) {
  let entry;
  try {
    entry = JSON.parse(line);
  } catch (err) {
    usageError(`invalid JSON in report line: ${line}`);
  }
  if (!isPlainObject(entry)) {
    usageError(`report line is not a JSON object: ${line}`);
  }
  return entry;
}

function runGate(args) {
  const { schemaDir, reportPath } = parseGateArgs(args);
  const blockingSet = collectKeywordsFromDir(schemaDir);
  const lines = readReportLines(reportPath);

  const cases = new Map();
  const failureLines = [];
  let totalTests = 0;
  let blockingCount = 0;
  let nonBlockingCount = 0;

  for (const line of lines) {
    const entry = parseReportLine(line);

    if (!('seq' in entry)) {
      // header/trailer metadata line (e.g. the run header or a `did_fail_fast` trailer)
      continue;
    }

    if ('case' in entry) {
      const caseObj = entry.case;
      if (!isPlainObject(caseObj) || !('schema' in caseObj) || !Array.isArray(caseObj.tests)) {
        usageError(
          `case line at seq ${entry.seq} missing required fields (case.schema, case.tests array): ${line}`,
        );
      }
      cases.set(entry.seq, caseObj);
      continue;
    }

    if (typeof entry.implementation !== 'string') {
      usageError(`result line at seq ${entry.seq} missing required field "implementation": ${line}`);
    }

    const caseObj = cases.get(entry.seq);
    if (!caseObj) {
      usageError(`result line references unknown case seq ${entry.seq}: ${line}`);
    }

    if (entry.skipped) {
      continue;
    }

    if (!entry.errored && (!Array.isArray(entry.expected) || !Array.isArray(entry.results))) {
      usageError(
        `result line at seq ${entry.seq} missing required fields (expected array, results array): ${line}`,
      );
    }

    const tests = caseObj.tests;
    const schemaKeywords = walkSchemaKeywords(caseObj.schema);
    const blockingIntersection = [...schemaKeywords].filter((k) => blockingSet.has(k)).sort();
    const isBlocking = blockingIntersection.length > 0;

    const expected = entry.expected ?? [];
    const results = entry.results ?? [];

    for (let i = 0; i < tests.length; i += 1) {
      const res = results[i];
      if (res && res.skipped) {
        continue;
      }
      totalTests += 1;
      if (res && typeof res.valid === 'boolean') {
        if (res.valid === expected[i]) {
          continue;
        }
      }

      const label = isBlocking ? 'BLOCKING' : 'NON-BLOCKING';
      const keywordList = isBlocking
        ? blockingIntersection.join(',')
        : [...schemaKeywords].sort().join(',');
      failureLines.push(`${label}: ${entry.seq}: ${caseObj.description} :: ${keywordList}`);
      if (isBlocking) {
        blockingCount += 1;
      } else {
        nonBlockingCount += 1;
      }
    }
  }

  for (const failureLine of failureLines) {
    process.stdout.write(`${failureLine}\n`);
  }
  const totalFailures = blockingCount + nonBlockingCount;
  process.stdout.write(
    `SUMMARY: ${totalTests} tests, ${totalFailures} failures (${blockingCount} blocking, ${nonBlockingCount} non-blocking)\n`,
  );
  process.exit(blockingCount > 0 ? 1 : 0);
}

function main() {
  const [subcommand, ...rest] = process.argv.slice(2);
  if (subcommand === 'keywords') {
    runKeywords(rest);
  } else if (subcommand === 'gate') {
    runGate(rest);
  } else {
    usageError(`unknown subcommand: ${subcommand ?? '(none)'}`);
  }
}

main();
