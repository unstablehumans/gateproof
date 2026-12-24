import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { isAbsolute } from 'node:path';
import { isDeepStrictEqual } from 'node:util';

// The public display contract is defined by cmd/gateproof/scenarios.go.
// Pair the localized applicability labels so a changed prerequisite cannot pass unnoticed.
const formats = {
  en: {
    title: 'catalog version', columns: 'ID Version Category Severity Optional Description',
    yes: 'yes', no: 'no', language: 'Implementation', applicability: 'Applicability',
    evidence: 'Expected Evidence', file: 'File', rule: 'Rule', message: 'Message contains', diagnostic: 'Diagnostic prefix',
    recommendations: 'Recommendations',
    conditions: [
      'No additional project dependencies required',
      'Requires a direct or indirect dependency on go.opentelemetry.io/otel/trace',
    ],
  },
  ru: {
    title: 'Версия каталога', columns: 'ID Версия Категория Серьёзность Опциональный Описание',
    yes: 'да', no: 'нет', language: 'Реализация', applicability: 'Применимость',
    evidence: 'Подтверждение дефекта', file: 'Файл', rule: 'Правило', message: 'Фрагмент сообщения', diagnostic: 'Начало диагностики',
    recommendations: 'Рекомендации',
    conditions: [
      'Дополнительные зависимости проекта не требуются',
      'Необходима прямая или косвенная зависимость от go.opentelemetry.io/otel/trace',
    ],
  },
};

function field(line, label, context) {
  const prefix = label + ': ';
  assert(line?.startsWith(prefix) && line.slice(prefix.length).trim(), `${context}: expected ${label}`);
  return line.slice(prefix.length);
}

function table(text, locale, context) {
  const format = formats[locale];
  const [title, columns, ...rows] = text.replace(/\r?\n$/, '').split(/\r?\n/);
  const version = field(title, format.title, context);
  assert(/^\d+\.\d+\.\d+(?:-[\w.-]+)?$/.test(version), `${context}: invalid catalog version`);
  assert(columns?.replace(/ +/g, ' ') === format.columns && rows.length, `${context}: expected scenario table`);
  return { version, rows };
}

function summary(row, locale, context) {
  const match = /^([A-Z]+-\d{3}) +(\d+\.\d+\.\d+) +([A-Z]+) +(low|medium|high|critical) +(\S+) +(\S.*)$/.exec(row);
  assert(match, `${context}: malformed scenario row or missing description`);
  const [, id, version, category, severity, value, description] = match;
  assert(id.startsWith(category + '-'), `${context}: category mismatch for ${id}`);
  const { yes, no } = formats[locale];
  assert(value === yes || value === no, `${context}: unknown optional label for ${id}`);
  return { id, version, category, severity, optional: value === yes, description };
}

function parseList(text, locale) {
  const { version, rows } = table(text, locale, locale);
  const entries = new Map();
  for (const [index, row] of rows.entries()) {
    const entry = summary(row, locale, `${locale} list line ${index + 3}`);
    assert(!entries.has(entry.id), `${locale}: duplicate ID ${entry.id}`);
    entries.set(entry.id, entry);
  }
  return { version, entries };
}

function parseDetails(text, locale, version, entry) {
  const context = `${locale} ${entry.id}`;
  const format = formats[locale];
  const result = table(text, locale, context);
  const lines = result.rows;
  assert(result.version === version, `${context}: catalog version differs from list`);
  assert(isDeepStrictEqual(summary(lines.shift(), locale, context), entry), `${context}: summary differs from list`);
  const cwe = /^CWE-[1-9]\d*$/.test(lines[0]) ? lines.shift() : '';
  const language = field(lines.shift(), format.language, context);
  assert(language === 'go', `${context}: unknown implementation`);
  const applicability = field(lines.shift(), format.applicability, context);
  assert(format.conditions.includes(applicability), `${context}: unknown applicability`);
  assert(lines.shift() === format.evidence, `${context}: expected evidence heading`);

  function values(label) {
    const items = [];
    while (lines[0]?.startsWith('  ' + label + ':')) {
      items.push(field(lines.shift(), '  ' + label, context));
    }
    return items;
  }
  const files = values(format.file);
  const rules = values(format.rule);
  function parseMessage(quoted) {
    // Go's %q keeps spaces inside quotes. Only accept the supported JSON string subset.
    let message;
    try {
      message = JSON.parse(quoted);
    } catch {
      throw new Error(`${context}: malformed quoted evidence`);
    }
    assert(typeof message === 'string' && message.trim(), `${context}: missing message`);
    return message;
  }
  const messages = values(format.message).map(parseMessage);
  const diagnostics = values(format.diagnostic).map(parseMessage);
  assert(files.length && (rules.length || messages.length || diagnostics.length), `${context}: incomplete evidence`);
  const recommendations = field(lines.shift(), format.recommendations, context);
  assert(!lines.length, `${context}: unexpected data after recommendations`);
  return { ...entry, cwe, language, applicability, files, rules, messages, diagnostics, recommendations };
}

function checkPair(en, ru, fields) {
  for (const key of fields) {
    assert(isDeepStrictEqual(en[key], ru[key]), `en/ru ${en.id}: inconsistent ${key}`);
  }
}

export function readCatalog(binary, run = execFileSync) {
  assert(isAbsolute(binary), 'Provide an absolute path to a trusted GateProof binary');
  function query(locale, id) {
    const action = id ? ['show', id] : ['list'];
    try {
      return run(binary, ['scenarios', ...action, '--locale', locale], {
        env: {}, encoding: 'utf8', timeout: 5000, stdio: ['ignore', 'pipe', 'pipe'],
      });
    } catch {
      throw new Error(`${locale}: scenarios ${action.join(' ')} failed. Check the trusted CLI build.`);
    }
  }

  // Validate both inventories before passing any ID to show.
  const en = parseList(query('en'), 'en');
  const ru = parseList(query('ru'), 'ru');
  assert(en.version === ru.version, 'en/ru: catalog version mismatch');
  const ids = [...en.entries.keys()].sort();
  for (const id of new Set([...ids, ...ru.entries.keys()])) {
    assert(en.entries.has(id) && ru.entries.has(id), `en/ru: missing scenario ${id}`);
    checkPair(en.entries.get(id), ru.entries.get(id), ['version', 'category', 'severity', 'optional']);
  }

  const catalog = { version: en.version, en: [], ru: [] };
  for (const id of ids) {
    const original = parseDetails(query('en', id), 'en', en.version, en.entries.get(id));
    const translated = parseDetails(query('ru', id), 'ru', ru.version, ru.entries.get(id));
    checkPair(original, translated, ['cwe', 'language', 'files', 'rules', 'messages', 'diagnostics']);
    assert(formats.en.conditions.indexOf(original.applicability) === formats.ru.conditions.indexOf(translated.applicability),
      `en/ru ${id}: inconsistent applicability`);
    catalog.en.push(original);
    catalog.ru.push(translated);
  }
  return catalog;
}
