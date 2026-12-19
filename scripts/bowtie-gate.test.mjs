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

test('gate separates blocking from non-blocking failures on a small fixture report', () => {
  const schemaDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-schema-'));
  const reportDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-report-'));
  try {
    writeFileSync(
      join(schemaDir, 'used.json'),
      JSON.stringify({ patternProperties: { '^x': true } }),
    );

    const reportLines = [
      { bowtie_version: '0.0.0' },
      {
        seq: 1,
        case: {
          description: 'non-blocking case',
          schema: { title: 'ignored', minLength: 3 },
          tests: [{ description: 'rejects short string', instance: 'ab' }],
        },
      },
      { seq: 1, implementation: 'go-jsonschema', expected: [true], results: [{ valid: false }] },
      {
        seq: 2,
        case: {
          description: 'blocking case',
          schema: { patternProperties: { '^y': { const: 1 } } },
          tests: [{ description: 'matches patterned key', instance: { y1: 1 } }],
        },
      },
      { seq: 2, implementation: 'go-jsonschema', expected: [true], results: [{ valid: false }] },
      {
        seq: 3,
        case: {
          description: 'untouched case',
          schema: { minimum: 0 },
          tests: [{ description: 'accepts non-negative', instance: 5 }],
        },
      },
      { seq: 3, implementation: 'go-jsonschema', expected: [true], results: [{ valid: true }] },
    ];
    const reportPath = join(reportDir, 'report.jsonl');
    writeFileSync(reportPath, reportLines.map((l) => JSON.stringify(l)).join('\n') + '\n');

    let stdout = '';
    let status = 0;
    try {
      stdout = execFileSync(
        'node',
        [GATE_SCRIPT, 'gate', '--schema-dir', schemaDir, reportPath],
        { encoding: 'utf8' },
      );
    } catch (err) {
      stdout = err.stdout;
      status = err.status;
    }

    assert.equal(status, 1);
    assert.match(stdout, /^NON-BLOCKING: 1: non-blocking case :: minLength$/m);
    assert.match(stdout, /^BLOCKING: 2: blocking case :: patternProperties$/m);
    assert.match(stdout, /^SUMMARY: 3 tests, 2 failures \(1 blocking, 1 non-blocking\)$/m);
  } finally {
    rmSync(schemaDir, { recursive: true, force: true });
    rmSync(reportDir, { recursive: true, force: true });
  }
});

test('gate exits 2 on a malformed report line', () => {
  const schemaDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-schema-'));
  const reportDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-report-'));
  try {
    writeFileSync(join(schemaDir, 'used.json'), JSON.stringify({ type: 'string' }));
    const badLine = 'not valid json';
    const reportPath = join(reportDir, 'report.jsonl');
    writeFileSync(reportPath, `${badLine}\n`);

    let stderr = '';
    let status = 0;
    try {
      execFileSync('node', [GATE_SCRIPT, 'gate', '--schema-dir', schemaDir, reportPath], {
        encoding: 'utf8',
      });
    } catch (err) {
      stderr = err.stderr;
      status = err.status;
    }

    assert.equal(status, 2);
    assert.match(stderr, new RegExp(badLine.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')));
  } finally {
    rmSync(schemaDir, { recursive: true, force: true });
    rmSync(reportDir, { recursive: true, force: true });
  }
});

test('gate treats an errored case touching a blocking keyword as blocking', () => {
  const schemaDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-schema-'));
  const reportDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-report-'));
  try {
    writeFileSync(
      join(schemaDir, 'used.json'),
      JSON.stringify({ patternProperties: { '^z': true } }),
    );

    const reportLines = [
      {
        seq: 1,
        case: {
          description: 'errored case',
          schema: { patternProperties: { '^z': { type: 'string' } } },
          tests: [{ description: 'errored test', instance: { z1: 'x' } }],
        },
      },
      { seq: 1, implementation: 'go-jsonschema', errored: true },
    ];
    const reportPath = join(reportDir, 'report.jsonl');
    writeFileSync(reportPath, reportLines.map((l) => JSON.stringify(l)).join('\n') + '\n');

    let stdout = '';
    let status = 0;
    try {
      stdout = execFileSync(
        'node',
        [GATE_SCRIPT, 'gate', '--schema-dir', schemaDir, reportPath],
        { encoding: 'utf8' },
      );
    } catch (err) {
      stdout = err.stdout;
      status = err.status;
    }

    assert.equal(status, 1);
    assert.match(stdout, /^BLOCKING: 1: errored case :: patternProperties$/m);
    assert.match(stdout, /^SUMMARY: 1 tests, 1 failures \(1 blocking, 0 non-blocking\)$/m);
  } finally {
    rmSync(schemaDir, { recursive: true, force: true });
    rmSync(reportDir, { recursive: true, force: true });
  }
});

test('gate ignores a skipped case', () => {
  const schemaDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-schema-'));
  const reportDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-report-'));
  try {
    writeFileSync(
      join(schemaDir, 'used.json'),
      JSON.stringify({ patternProperties: { '^z': true } }),
    );

    const reportLines = [
      {
        seq: 1,
        case: {
          description: 'skipped case',
          schema: { patternProperties: { '^z': { type: 'string' } } },
          tests: [{ description: 'skipped test', instance: { z1: 'x' } }],
        },
      },
      { seq: 1, implementation: 'go-jsonschema', skipped: true },
    ];
    const reportPath = join(reportDir, 'report.jsonl');
    writeFileSync(reportPath, reportLines.map((l) => JSON.stringify(l)).join('\n') + '\n');

    const stdout = execFileSync(
      'node',
      [GATE_SCRIPT, 'gate', '--schema-dir', schemaDir, reportPath],
      { encoding: 'utf8' },
    );

    assert.doesNotMatch(stdout, /BLOCKING/);
    assert.doesNotMatch(stdout, /NON-BLOCKING/);
    assert.match(stdout, /^SUMMARY: 0 tests, 0 failures \(0 blocking, 0 non-blocking\)$/m);
  } finally {
    rmSync(schemaDir, { recursive: true, force: true });
    rmSync(reportDir, { recursive: true, force: true });
  }
});

test('gate ignores a per-test skipped entry inside a results array, but still counts a per-test errored entry as a blocking failure', () => {
  const schemaDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-schema-'));
  const reportDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-report-'));
  try {
    writeFileSync(
      join(schemaDir, 'used.json'),
      JSON.stringify({ patternProperties: { '^z': true } }),
    );

    const reportLines = [
      {
        seq: 1,
        case: {
          description: 'mixed errored and skipped case',
          schema: { patternProperties: { '^z': { type: 'string' } } },
          tests: [
            { description: 'errored test', instance: { z1: 'x' } },
            { description: 'skipped test', instance: { z2: 'y' } },
          ],
        },
      },
      {
        seq: 1,
        implementation: 'go-jsonschema',
        expected: [true, true],
        results: [{ errored: true }, { skipped: true }],
      },
    ];
    const reportPath = join(reportDir, 'report.jsonl');
    writeFileSync(reportPath, reportLines.map((l) => JSON.stringify(l)).join('\n') + '\n');

    let stdout = '';
    let status = 0;
    try {
      stdout = execFileSync(
        'node',
        [GATE_SCRIPT, 'gate', '--schema-dir', schemaDir, reportPath],
        { encoding: 'utf8' },
      );
    } catch (err) {
      stdout = err.stdout;
      status = err.status;
    }

    assert.equal(status, 1);
    assert.equal((stdout.match(/^BLOCKING:/gm) ?? []).length, 1);
    assert.doesNotMatch(stdout, /skipped test/);
    assert.match(stdout, /^BLOCKING: 1: mixed errored and skipped case :: patternProperties$/m);
    assert.match(stdout, /^SUMMARY: 1 tests, 1 failures \(1 blocking, 0 non-blocking\)$/m);
  } finally {
    rmSync(schemaDir, { recursive: true, force: true });
    rmSync(reportDir, { recursive: true, force: true });
  }
});

test('gate exits 2 on a result line whose seq has no matching case', () => {
  const schemaDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-schema-'));
  const reportDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-report-'));
  try {
    writeFileSync(join(schemaDir, 'used.json'), JSON.stringify({ type: 'string' }));
    const orphanLine = { seq: 1, implementation: 'go-jsonschema', expected: [true], results: [{ valid: true }] };
    const reportPath = join(reportDir, 'report.jsonl');
    writeFileSync(reportPath, `${JSON.stringify(orphanLine)}\n`);

    let stderr = '';
    let status = 0;
    try {
      execFileSync('node', [GATE_SCRIPT, 'gate', '--schema-dir', schemaDir, reportPath], {
        encoding: 'utf8',
      });
    } catch (err) {
      stderr = err.stderr;
      status = err.status;
    }

    assert.equal(status, 2);
    assert.match(stderr, /seq 1/);
  } finally {
    rmSync(schemaDir, { recursive: true, force: true });
    rmSync(reportDir, { recursive: true, force: true });
  }
});

test('gate exits 2 on a case line missing a tests array', () => {
  const schemaDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-schema-'));
  const reportDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-report-'));
  try {
    writeFileSync(join(schemaDir, 'used.json'), JSON.stringify({ type: 'string' }));
    const badCaseLine = { seq: 1, case: { description: 'no tests field', schema: { type: 'string' } } };
    const reportPath = join(reportDir, 'report.jsonl');
    writeFileSync(reportPath, `${JSON.stringify(badCaseLine)}\n`);

    let stderr = '';
    let status = 0;
    try {
      execFileSync('node', [GATE_SCRIPT, 'gate', '--schema-dir', schemaDir, reportPath], {
        encoding: 'utf8',
      });
    } catch (err) {
      stderr = err.stderr;
      status = err.status;
    }

    assert.equal(status, 2);
    assert.match(stderr, /tests/);
  } finally {
    rmSync(schemaDir, { recursive: true, force: true });
    rmSync(reportDir, { recursive: true, force: true });
  }
});

test('gate exits 2 on a report line that is the JSON literal null, without crashing', () => {
  const schemaDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-schema-'));
  const reportDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-report-'));
  try {
    writeFileSync(join(schemaDir, 'used.json'), JSON.stringify({ type: 'string' }));
    const reportPath = join(reportDir, 'report.jsonl');
    writeFileSync(reportPath, 'null\n');

    let stderr = '';
    let status = 0;
    try {
      execFileSync('node', [GATE_SCRIPT, 'gate', '--schema-dir', schemaDir, reportPath], {
        encoding: 'utf8',
      });
    } catch (err) {
      stderr = err.stderr;
      status = err.status;
    }

    assert.equal(status, 2);
    assert.match(stderr, /null/);
  } finally {
    rmSync(schemaDir, { recursive: true, force: true });
    rmSync(reportDir, { recursive: true, force: true });
  }
});

test('gate accepts a header line and a did_fail_fast trailer line around a normal case', () => {
  const schemaDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-schema-'));
  const reportDir = mkdtempSync(join(tmpdir(), 'bowtie-gate-report-'));
  try {
    writeFileSync(join(schemaDir, 'used.json'), JSON.stringify({ type: 'string' }));

    const reportLines = [
      { implementations: {}, bowtie_version: '2026.11.4', metadata: {}, dialect: 'x', started: 'now' },
      {
        seq: 1,
        case: {
          description: 'untouched case',
          schema: { minimum: 0 },
          tests: [{ description: 'accepts non-negative', instance: 5 }],
        },
      },
      { seq: 1, implementation: 'go-jsonschema', expected: [true], results: [{ valid: true }] },
      { did_fail_fast: false },
    ];
    const reportPath = join(reportDir, 'report.jsonl');
    writeFileSync(reportPath, reportLines.map((l) => JSON.stringify(l)).join('\n') + '\n');

    const stdout = execFileSync(
      'node',
      [GATE_SCRIPT, 'gate', '--schema-dir', schemaDir, reportPath],
      { encoding: 'utf8' },
    );

    assert.match(stdout, /^SUMMARY: 1 tests, 0 failures \(0 blocking, 0 non-blocking\)$/m);
  } finally {
    rmSync(schemaDir, { recursive: true, force: true });
    rmSync(reportDir, { recursive: true, force: true });
  }
});

test('keywords subcommand exits 2 on an extra positional argument', () => {
  const dir = mkdtempSync(join(tmpdir(), 'bowtie-gate-keywords-'));
  try {
    writeFileSync(join(dir, 'a.json'), JSON.stringify({ type: 'string' }));

    let status = 0;
    try {
      execFileSync('node', [GATE_SCRIPT, 'keywords', dir, 'extra'], { encoding: 'utf8' });
    } catch (err) {
      status = err.status;
    }

    assert.equal(status, 2);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
});
