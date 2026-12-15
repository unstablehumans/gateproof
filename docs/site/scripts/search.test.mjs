import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';

for (const locale of ['en', 'ru']) {
  test(`${locale} search names its controls and distinguishes failure from no matches`, async () => {
    const file = new URL(`../src/components/Search/${locale}.json`, import.meta.url);
    const labels = JSON.parse(await readFile(file, 'utf8'));
    const keys = ['close', 'empty', 'hint', 'loading', 'open', 'results', 'tabs', 'title', 'unavailable'];
    assert.deepEqual(Object.keys(labels).sort(), keys);
    for (const key of keys) {
      assert.ok(labels[key]?.trim(), `Missing ${locale} search message: ${key}`);
    }
    assert.notEqual(labels.empty, labels.unavailable);
  });
}
