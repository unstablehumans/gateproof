import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { parse } from 'yaml';

const locales = {
  en: {
    path: 'docs',
    inspect: 'Inspect project',
    setup: ['Clear target', 'Validate configuration', 'Effective settings'],
    status: 'Check status',
    report: ['Access ended', 'Open JSON report'],
  },
  ru: {
    path: 'i18n/ru/docusaurus-plugin-content-docs/current',
    inspect: 'Проверить проект',
    setup: ['Снять выбор', 'Проверить конфигурацию', 'Итоговые настройки'],
    status: 'Проверить состояние',
    report: ['Доступ завершён', 'Открыть JSON-отчёт'],
  },
};

function guide(path) {
  const page = readFileSync(path + '/troubleshooting.md', 'utf8');
  const [, header, body] = page.match(/^---\n([\s\S]*?)\n---\n([\s\S]+)$/);
  const [intro, ...sections] = body.split(/^## .+ \{#([\w-]+)\}$/m);
  const result = { meta: parse(header), intro };
  for (let i = 0; i < sections.length; i += 2) {
    result[sections[i]] = sections[i + 1].replace(/\s+/g, ' ');
  }
  return result;
}

function includesAll(section, terms) {
  for (const term of terms) assert.ok(section?.includes(term), 'Missing ' + term);
}

for (const [lang, labels] of Object.entries(locales)) {
  test(`${lang}: check trust, source and target before retrying setup`, () => {
    const { meta, intro, source, setup } = guide(labels.path);
    assert.equal(meta.id, 'troubleshooting');
    assert.equal(meta.slug, '/troubleshooting');
    includesAll(intro, ['(./safety.md)', '(#faq)', '(#glossary)']);
    includesAll(source, ['HTTPS', '--trust-remote', 'SHA', labels.inspect, '(./assessment.md#source)']);
    includesAll(setup, ['go.mod', '--target', 'gateproof validate', '(./configuration.md#validate)', ...labels.setup]);
  });

  test(`${lang}: distinguish a failed baseline, stalled progress and expired access`, () => {
    const { baseline, execution, results } = guide(labels.path);
    includesAll(baseline, ['BASELINE_FAILED', '(./gates.md#retry)']);
    includesAll(execution, ['TIMEOUT', 'ERROR', 'CANCELLED', labels.status, '(./assessment.md#stop)']);
    includesAll(results, ['gateproof report', 'JSON', '(./reports.md#saved)', ...labels.report]);
  });

  test(`${lang}: follow common questions and glossary entries back to a task`, () => {
    const { faq, glossary } = guide(labels.path);
    includesAll(faq, ['(./safety.md#host)', '(./reports.md#saved)', 'MISSED', '(./ci.md#exit-codes)', 'NOT_APPLICABLE', '(./catalog.md#examples)']);
    includesAll(glossary, ['(./assessment.md#target)', '(./gates.md)', '(#baseline)', '(./reports.md#investigate)']);
  });
}
