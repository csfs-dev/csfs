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

function main() {
  const [subcommand, ...rest] = process.argv.slice(2);
  if (subcommand === 'keywords') {
    runKeywords(rest);
  } else {
    usageError(`unknown subcommand: ${subcommand ?? '(none)'}`);
  }
}

main();
