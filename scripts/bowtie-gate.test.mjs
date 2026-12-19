import test from 'node:test';
import assert from 'node:assert/strict';
import { walkSchemaKeywords } from './walk.mjs';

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
