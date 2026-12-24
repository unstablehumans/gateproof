import assert from 'node:assert/strict';
import test from 'node:test';
import { readCatalog } from './catalog-cli.mjs';

const binary = '/trusted/gateproof';
const rows = {
  en: {
    header: 'catalog version: 0.1.0-dev.6\nID  Version Category Severity Optional Description',
    first: 'CONC-001 1.0.0 CONC high yes A race.',
    second: 'QLT-002 1.0.0 QLT low no Parameter <unused>.',
    details: [
      'Implementation: go',
      'Applicability: No additional project dependencies required',
      'Expected Evidence',
      '  File: src/demo.go',
      '  Rule: go-test:data-race',
      'Recommendations: Review the code.',
    ],
    message: '  Message contains: "unused-parameter: parameter "',
  },
  ru: {
    header: 'Версия каталога: 0.1.0-dev.6\nID Версия Категория Серьёзность Опциональный Описание',
    first: 'CONC-001 1.0.0 CONC high да Гонка данных.',
    second: 'QLT-002 1.0.0 QLT low нет Параметр <unused>.',
    details: [
      'Реализация: go',
      'Применимость: Дополнительные зависимости проекта не требуются',
      'Подтверждение дефекта',
      '  Файл: src/demo.go',
      '  Правило: go-test:data-race',
      'Рекомендации: Проверьте код.',
    ],
    message: '  Фрагмент сообщения: "unused-parameter: parameter "',
  },
};

function fixture(change = () => {}) {
  const calls = [];
  function run(file, args, options) {
    assert.equal(file, binary);
    assert.deepEqual(options.env, {});
    assert(!options.shell && options.timeout > 0);
    const locale = args.at(-1);
    const id = args[1] === 'show' ? args[2] : '';
    const expected = id ? ['show', id] : ['list'];
    assert.deepEqual(args, ['scenarios', ...expected, '--locale', locale]);
    calls.push(args);
    const { header, first, second, details, message } = rows[locale];
    let lines = locale === 'en' ? [second, first] : [first, second];
    if (id === 'CONC-001') lines = [first, 'CWE-362', ...details];
    if (id === 'QLT-002') lines = [second, ...details.slice(0, 4), message, details.at(-1)];
    lines.unshift(...header.split('\n'));
    change(lines, locale, id);
    return lines.join('\n') + '\n';
  }
  return { calls, read: () => readCatalog(binary, run) };
}

test('extracts ordered public facts and preserves significant message whitespace', () => {
  const { read, calls } = fixture();
  const catalog = read();
  assert.equal(calls.length, 6);
  assert.equal(catalog.version, '0.1.0-dev.6');
  assert.deepEqual(catalog.en.map(item => item.id), ['CONC-001', 'QLT-002']);
  assert.deepEqual(catalog.ru.map(item => item.id), ['CONC-001', 'QLT-002']);
  assert.deepEqual(catalog.en[0], {
    id: 'CONC-001', version: '1.0.0', category: 'CONC', severity: 'high', optional: true,
    description: 'A race.', cwe: 'CWE-362', language: 'go',
    applicability: 'No additional project dependencies required',
    files: ['src/demo.go'], rules: ['go-test:data-race'], messages: [], diagnostics: [], recommendations: 'Review the code.',
  });
  assert.deepEqual(catalog.ru[1], {
    id: 'QLT-002', version: '1.0.0', category: 'QLT', severity: 'low', optional: false,
    description: 'Параметр <unused>.', cwe: '', language: 'go',
    applicability: 'Дополнительные зависимости проекта не требуются', files: ['src/demo.go'],
    rules: [], messages: ['unused-parameter: parameter '], diagnostics: [], recommendations: 'Проверьте код.',
  });
});

for (const [reason, change] of [
  ['unknown version heading', lines => lines[0] = 'Version: 1.0.0'],
  ['unknown columns', lines => lines[1] += ' Extra'],
  ['missing scenario', lines => lines.pop()],
  ['duplicate ID', lines => lines.push(lines[2])],
  ['unexpected flag', lines => lines[2] = lines[2].replace('CONC-001', '--version')],
  ['path as ID', lines => lines[2] = lines[2].replace('CONC-001', '../CONC-001')],
  ['category mismatch', lines => lines[2] = lines[2].replace(' CONC ', ' QLT ')],
  ['blank translation', lines => lines[2] = lines[2].replace('Гонка данных.', ' ')],
  ['unknown severity', lines => lines[2] = lines[2].replace('high', 'invalid')],
  ['unknown optional label', lines => lines[2] = lines[2].replace('да', 'yes')],
  ['catalog version drift', lines => lines[0] += '.1'],
  ['optional mismatch', lines => lines[2] = lines[2].replace('да', 'нет')],
]) {
  test(`rejects ${reason} in the second list before any detail lookup`, () => {
    const { read, calls } = fixture((lines, locale, id) => {
      if (locale === 'ru' && !id) change(lines);
    });
    assert.throws(read, /ru|RU/);
    assert(!calls.some(args => args[1] === 'show'));
  });
}

for (const [reason, change] of [
  ['summary drift', lines => lines[2] += ' Changed.'],
  ['version drift', lines => lines[0] += '.1'],
  ['unexpected heading', lines => lines[6] = 'Unknown'],
  ['CWE mismatch', lines => lines[3] = 'CWE-222'],
  ['implementation mismatch', lines => lines[4] = 'Реализация: js'],
  ['applicability mismatch', lines => lines[5] = 'Применимость: Необходима прямая или косвенная зависимость от go.opentelemetry.io/otel/trace'],
  ['missing file', lines => lines.splice(7, 1)],
  ['different file', lines => lines[7] += '.other'],
  ['missing rule or message', lines => lines.splice(8, 1)],
  ['different rule', lines => lines[8] += '-other'],
  ['malformed quoted message', lines => lines[8] = '  Фрагмент сообщения: missing quotes'],
  ['empty recommendation', lines => lines[9] = 'Рекомендации:   '],
  ['additional data', lines => lines.push('Private template: synthetic_marker')],
]) {
  test(`rejects ${reason} in localized details without copying the body`, () => {
    const { read } = fixture((lines, locale, id) => {
      if (locale === 'ru' && id === 'CONC-001') change(lines);
    });
    assert.throws(read, e => e.message.includes('CONC-001') && !e.message.includes('synthetic_marker'));
  });
}

test('requires an absolute CLI path before launching anything', () => {
  assert.throws(() => readCatalog('gateproof', () => assert.fail('Unexpected call')), /absolute/);
});

test('source order does not affect output and multiple evidence predicates survive', () => {
  const withEvidence = reverse => fixture((lines, lang, id) => {
    if (!id && reverse) [lines[2], lines[3]] = [lines[3], lines[2]];
    if (id === 'CONC-001') {
      const message = rows[lang].message;
      lines.splice(-1, 0, message, message.replace('unused-parameter: parameter ', 'G401:'));
    }
  }).read();
  const first = withEvidence(false);
  assert.deepEqual(first, withEvidence(true));
  assert.deepEqual(first.en[0].messages, ['unused-parameter: parameter ', 'G401:']);
  assert.deepEqual(first.en[0].rules, ['go-test:data-race']);
});

test('a translated message cannot silently lose a significant space', () => {
  const { read } = fixture((lines, lang, id) => {
    if (lang === 'ru' && id === 'QLT-002') lines[7] = lines[7].replace('parameter "', 'parameter"');
  });
  assert.throws(read, /QLT-002.*messages/);
});

test('a failed command reports its context without echoing subprocess output', () => {
  assert.throws(() => readCatalog(binary, () => { throw new Error('synthetic_marker'); }),
    error => error.message.includes('en: scenarios list') && !error.message.includes('synthetic_marker'));
});

test('diagnostic prefixes stay distinct from substring predicates', () => {
  const { read } = fixture((lines, lang, id) => {
    if (id !== 'QLT-002') return;
    const label = lang === 'en' ? 'Diagnostic prefix' : 'Начало диагностики';
    lines.splice(-1, 0, '  ' + label + ': "G502: Blocklisted import crypto/des"');
  });
  const result = read();
  assert.deepEqual(result.en[1].diagnostics, ['G502: Blocklisted import crypto/des']);
  assert.deepEqual(result.ru[1].messages, ['unused-parameter: parameter ']);
});
