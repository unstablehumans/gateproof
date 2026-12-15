import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { groups } from '../src/navigation.mjs';

const tasks = {
  assessment: ['source', 'target', 'selection', 'run', 'stop'],
  configuration: ['selection', 'limits', 'validate'],
  reports: ['example', 'investigate', 'saved'],
};

test('readers can find both starts and common concepts in the opening group', () => {
  assert.deepEqual(groups[0].pages.map(page => page.path), ['/', '/web-start/', '/quick-start/', '/concepts/']);
});

for (const [lang, dir] of [['en', 'docs'], ['ru', 'i18n/ru/docusaurus-plugin-content-docs/current']]) {
  const read = name => readFileSync(dir + '/' + name + '.md', 'utf8');

  test(lang + ' leads from the index to both starts, concepts and the metric example', () => {
    for (const article of ['web-start.md', 'quick-start.md', 'concepts.md', 'reports.md#metrics']) {
      assert.ok(read('index').includes('(./' + article + ')'), article);
    }
    for (const term of ['BLOCKED', 'DETECTED', 'MISSED', 'BASELINE_FAILED', 'NOT_APPLICABLE', './catalog.md', './reports.md#metrics']) {
      assert.ok(read('concepts').includes(term), term);
    }
  });

  test(lang + ' shows how to isolate one gate in the Web demo', () => {
    assert.ok(read('reports').includes('./web-filters.md'));
    for (const term of ['REL-001', 'DETECTED', 'TIMEOUT', 'errcheck', 'orders/store.go', '42', './reports.md#investigate']) {
      assert.ok(read('web-filters').includes(term), term);
    }
  });

  for (const [guide, sections] of Object.entries(tasks)) {
    test(lang + ' keeps shared ' + guide + ' anchors outside complete interface pairs', () => {
      const page = read(guide);
      const tabs = [...page.matchAll(/<TaskTabs section="([\w-]+)">([\s\S]*?)<\/TaskTabs>/g)];
      assert.deepEqual(tabs.map(([, section]) => section), sections);
      for (const [pair, section, content] of tabs) {
        const heading = page.slice(0, page.indexOf(pair)).matchAll(/^## .+ \{#([\w-]+)\}$/gm);
        assert.equal([...heading].at(-1)?.[1], section);
        assert.doesNotMatch(content, /^#/m);
        assert.deepEqual([...content.matchAll(/data-interface="(\w+)"/g)].map(([, key]) => key), ['web', 'cli']);
      }
    });
  }
}
