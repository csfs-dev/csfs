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
  const [schemaDir] = args;
  if (!schemaDir) {
    usageError('usage: bowtie-gate.mjs keywords <schema-dir>');
  }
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
    let entry;
    try {
      entry = JSON.parse(line);
    } catch (err) {
      usageError(`invalid JSON in report line: ${line}`);
    }

    if (entry.case) {
      cases.set(entry.seq, entry.case);
      continue;
    }

    const caseObj = cases.get(entry.seq);
    if (!caseObj || entry.skipped) {
      continue;
    }

    const tests = caseObj.tests ?? [];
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
