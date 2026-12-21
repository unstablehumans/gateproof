import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { groups } from '../src/navigation.mjs';

const read = path => readFileSync(path, 'utf8');
const languages = {
  en: ['docs', 'Detection', 'Prevention', 'Miss', 'Escape', 'Scenario Coverage', 'High & Critical', 'Open JSON report'],
  ru: ['i18n/ru/docusaurus-plugin-content-docs/current', 'Обнаружение', 'Предотвращение', 'Пропуски', 'Без блокировки', 'Покрытие', 'Высокая и критическая', 'Открыть JSON-отчёт'],
};

test('readers can continue from a scan or the CLI reference', () => {
  assert.ok(groups.some(group => group.pages.some(item => item.path === '/reports/')));
  for (const [dir] of Object.values(languages)) {
    assert.ok(read(dir + '/assessment.md').includes('./reports.md#example'));
    assert.ok(read(dir + '/cli.md').includes('./reports.md#saved'));
  }
});

for (const [lang, [dir, ...labels]] of Object.entries(languages)) {
  test(lang + ' traces evidence, incomplete states and report import', () => {
    const text = read(dir + '/reports.md');
    if (lang === 'ru') assert.ok(text.includes('report "$lab/report.json" --locale ru'));
    for (const term of ['go:.', 'example.com/hello', '#example', '#verdicts', '#metrics', '#investigate', '#saved', 'BLOCKED', 'DETECTED',
      'MISSED', 'NOT_APPLICABLE', 'INVALID', 'INCONCLUSIVE', 'ERROR', 'TIMEOUT', 'CANCELLED', 'BASELINE_FAILED',
      'LEAK-002', 'QLT-001', 'QLT-002', 'unreachable.go:9', './catalog.md#qlt-001', 'gateproof report',
      'HTML', '64', labels.at(-1), 'example=report-save', 'example=report-matrix']) {
      assert.ok(text.includes(term), term);
    }
  });

  test(lang + ' computes all six rates from the recorded matrix and separates unknowns from zero', () => {
    const matrix = read('examples/report-matrix.text.txt');
    const count = result => matrix.split('\n').filter(line => line.endsWith('  ' + result)).length;
    const [blocked, detected, missed] = ['BLOCKED', 'DETECTED', 'MISSED'].map(count);
    const evaluated = blocked + detected + missed;
    assert.deepEqual([blocked, detected, missed, count('not run')], [1, 0, 1, 1]);
    const section = read(dir + '/reports.md').split('{#metrics}')[1].split('## ')[0];
    const values = [blocked + detected, blocked, missed, detected + missed, evaluated, 0];
    const applicable = 2;
    const highEvaluated = 0;
    values.forEach((value, index) => {
      const total = [evaluated, evaluated, evaluated, evaluated, applicable, highEvaluated][index];
      const rate = total ? value + '/' + total + ' = ' + (100 * value / total) + '%' : 'N/A';
      const line = section.split('\n').find(row => row.startsWith('- **' + labels[index]));
      assert.ok(line?.includes(rate), labels[index] + ' expected ' + rate);
    });
    for (const example of ['0/2 = 0%', '2/3', '1/2 = 50%']) assert.ok(section.includes(example), example);
  });
}

for (const [lang, [dir]] of Object.entries(languages)) {
  test(lang + ' explains observed peaks and missing samples from the assessment workflow', () => {
    const workflow = read(dir + '/assessment.md').split('{#run}')[1].split('## ')[0];
    const [web, cli] = workflow.split('data-interface="cli"');
    assert.ok(web.includes('RSS'));
    assert.ok(cli.includes('--format json'));
    assert.ok(workflow.includes('./reports.md#resources'));
    const resources = read(dir + '/reports.md').split('{#resources}')[1].split('## ')[0];
    for (const term of ['RSS', 'resource_usage', 'peak_bytes', 'sampled', 'partial', 'unavailable']) {
      assert.ok(resources.includes(term), term);
    }
  });
}
