import test from 'node:test';
import assert from 'node:assert/strict';
import { groupSegments } from './segments.mjs';

test('list every index segment in its own language', () => {
  const input = ['ru_abc.pf_index', 'en_123.pf_index', 'en_234.pf_index', 'other.json'];
  assert.deepEqual(groupSegments(input), {
    en: ['en_123.pf_index', 'en_234.pf_index'],
    ru: ['ru_abc.pf_index'],
  });
  assert.throws(() => groupSegments(['ru_abc.pf_index']), /en/);
});
