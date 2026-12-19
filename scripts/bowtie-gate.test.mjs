import test from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdtempSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { walkSchemaKeywords } from './walk.mjs';

const GATE_SCRIPT = fileURLToPath(new URL('./bowtie-gate.mjs', import.meta.url));

test('walkSchemaKeywords ignores property names and const/enum values, recurses through applicators and $defs', () => {
  const schema = {
    properties: { name: { const: 'trap' } },
    $defs: {
      inner: { enum: ['trap2'] },
      used: { type: 'string' },
    },
    allOf: [{ pattern: '^x' }],
  };

  const keywords = walkSchemaKeywords(schema);

  assert.deepEqual(
    keywords,
    new Set(['properties', 'const', '$defs', 'enum', 'allOf', 'pattern', 'type']),
  );
  for (const trap of ['name', 'inner', 'used', 'trap', 'trap2', 'x']) {
    assert.ok(!keywords.has(trap), `should not contain ${trap}`);
  }
});

test('keywords subcommand prints the sorted union of keywords from every schema file in a directory', () => {
  const dir = mkdtempSync(join(tmpdir(), 'bowtie-gate-keywords-'));
  try {
    writeFileSync(
      join(dir, 'a.json'),
      JSON.stringify({ type: 'object', properties: { x: { const: 1 } } }),
    );
    writeFileSync(
      join(dir, 'b.json'),
      JSON.stringify({ allOf: [{ pattern: '^y' }], title: 'ignored' }),
    );

    const stdout = execFileSync('node', [GATE_SCRIPT, 'keywords', dir], { encoding: 'utf8' });

    assert.equal(stdout, 'allOf\nconst\npattern\nproperties\ntype\n');
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
});
