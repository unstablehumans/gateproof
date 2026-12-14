import test from 'node:test';
import assert from 'node:assert/strict';
import { groupSegments } from './segments.mjs';

test('hash each index segment in its own language', () => {
  const input = ['ru_abc.pf_index', 'en_123.pf_index', 'en_234.pf_index', 'other.json'];
  const sha = 'sha256-ungWv48Bz+pBQUDeXa4iI7ADYaOWF3qctBD/YfIAFa0=';
  assert.deepEqual(groupSegments(input, () => 'abc'), {
    en: { 'en_123.pf_index': sha, 'en_234.pf_index': sha },
    ru: { 'ru_abc.pf_index': sha },
  });
  assert.throws(() => groupSegments(['ru_abc.pf_index'], () => 'abc'), /en/);
});
