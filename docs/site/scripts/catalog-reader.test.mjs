import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { parse } from 'yaml';

const pages = {
  en: { dir: 'docs', load: 'Load catalog', conditions: 'Conditions' },
  ru: {
    dir: 'i18n/ru/docusaurus-plugin-content-docs/current',
    load: 'Загрузить каталог',
    conditions: 'Условия',
  },
};

function article(dir) {
  const page = readFileSync(dir + '/catalog.md', 'utf8');
  const [guide] = page.split('{/* catalog:start */}');
  const [, header, body] = guide.match(/^---\n([\s\S]*?)\n---\n([\s\S]+)$/);
  const [intro, examples] = body.split(/^## .+ \{#examples\}$/m);
  return { meta: parse(header), guide, intro, examples };
}

function includesAll(text, terms) {
  for (const term of terms) assert.ok(text.includes(term), 'Missing ' + term);
}

for (const [lang, { dir, load, conditions }] of Object.entries(pages)) {
  test(`${lang}: readers can look up a scenario and return to selection or gate setup`, () => {
    const { meta, guide, intro } = article(dir);
    assert.equal(meta.id, 'catalog');
    assert.equal(meta.slug, '/catalog');
    assert.equal(meta.toc_max_heading_level, 2);
    includesAll(intro, ['gateproof scenarios list', 'gateproof scenarios show', load, conditions,
      'services/api/internal/gateproof/qlt001/unreachable.go', 'CWE', 'standard', 'extended', 'custom']);
    includesAll(guide, ['(./assessment.md#selection)', '(./gates.md)', '(./index.md)']);
  });

  test(`${lang}: worked examples distinguish a match, unrelated output and an unmet requirement`, () => {
    const { examples } = article(dir);
    assert.ok(examples, 'Missing #examples');
    includesAll(examples, ['(#qlt-001)', 'unreachable.go', 'unreachable code', 'cmd/dead.go',
      '(#leak-002)', 'go.mod', 'go.opentelemetry.io/otel/trace', 'NOT_APPLICABLE']);
    assert.match(examples, /`go vet \.`.*MISSED.*`go vet \.\/\.\.\.`.*BLOCKED/s);
  });
}
