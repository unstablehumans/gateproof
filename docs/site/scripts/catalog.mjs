import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { globSync, readFileSync, writeFileSync } from 'node:fs';
import { matchesGlob } from 'node:path';

const pages = { en: 'docs/catalog.md', ru: 'i18n/ru/docusaurus-plugin-content-docs/current/catalog.md' };
const lockFile = 'scripts/catalog-hashes.json';
const read = path => readFileSync(path, 'utf8').replaceAll('\r\n', '\n');
const digest = text => createHash('sha256').update(text).digest('hex');
const refresh = 'Build a fresh trusted CLI, review the changes and run pnpm catalog --write /absolute/path/to/gateproof.';

export function fingerprint() {
  const root = '../../';
  const paths = [
    ...globSync('internal/catalog/*.go', { cwd: root }).filter(path => !path.endsWith('_test.go')),
    'internal/domain/version.go', 'internal/domain/category.go', 'internal/domain/language.go',
    'internal/domain/severity.go', 'cmd/gateproof/scenarios.go',
    ...Object.keys(pages).flatMap(lang => [
      'internal/i18n/locales/' + lang + '.yaml', 'docs/site/scripts/catalog-' + lang + '.json',
    ]),
    'docs/site/scripts/catalog.mjs', 'docs/site/scripts/catalog-cli.mjs',
  ].sort();
  const ids = [];
  const inputs = paths.map(path => {
    let text = read(root + path);
    if (path.startsWith('internal/catalog/')) {
      for (const [, id] of text.matchAll(/^\s*ID:\s*"([A-Z]+-\d+)",/gm)) ids.push(id);
    }
    if (path.endsWith('.yaml')) {
      text = text.split('\n').filter(line => /^cli\.(catalog\.|version\.catalog:)/.test(line)).join('\n');
    }
    return [path, text];
  });
  assert(ids.length && new Set(ids).size === ids.length, 'Check catalog ID declarations');
  return { paths, ids: ids.sort(), hash: digest(JSON.stringify(inputs)) };
}

export function checkWorkflow(workflow, paths) {
  assert(workflow.on.push.branches.includes('main'), 'Check catalog changes on main');
  for (const event of ['pull_request', 'push']) {
    const filters = workflow.on[event].paths;
    for (const path of paths) {
      assert(filters.some(pattern => matchesGlob(path, pattern)), event + ' skips catalog input ' + path);
    }
  }
}

const start = '{/* catalog:start */}';
const end = '{/* catalog:end */}';

export function blocks(text) {
  const parts = text.split(start);
  const tail = parts[1]?.split(end);
  assert(parts.length === 2 && tail.length === 2 && !parts[0].includes(end), 'Check catalog markers');
  return { before: parts[0], facts: tail[0].trim(), after: tail[1] };
}

export function insert(text, facts) {
  const { before, after } = blocks(text);
  return before + start + '\n\n' + facts + '\n\n' + end + after;
}

// Treat catalog strings as data even when they contain Markdown or JSX punctuation.
function prose(value) {
  assert(value && !/[\r\n]/.test(value), 'Expected a line of catalog text');
  return value.replace(/[&<>`{}\[\]*_\\|]/g, char => '&#' + char.codePointAt(0) + ';');
}

function code(value) {
  assert(value && !/[`\r\n]/.test(value), 'Invalid catalog literal');
  return '`' + value + '`';
}

export function render(lang, version, rows, ids, text = JSON.parse(read('scripts/catalog-' + lang + '.json'))) {
  function checkLabel(value, key) {
    assert(typeof value === 'string' && /^[\p{L}\p{N}][\p{L}\p{N} .-]*$/u.test(value),
      'Check plain text label ' + key + ' in catalog-' + lang + '.json');
  }
  for (const key of ['version', 'count', 'entryVersion', 'standard', 'optional', 'defect',
    'requires', 'evidence', 'fix', 'rule', 'contains', 'diagnostic']) {
    checkLabel(text[key], key);
  }
  const sorted = [...rows].sort((a, b) => Buffer.compare(Buffer.from(a.id), Buffer.from(b.id)));
  assert.deepEqual(sorted.map(row => row.id), ids, 'Check catalog inventory against source');
  const lines = [text.version + ' ' + code(version) + ' · ' + text.count + ' ' + rows.length];
  let category;
  for (const row of sorted) {
    assert(/^[A-Z]+-\d+$/.test(row.id) && row.id.split('-')[0] === row.category);
    if (category !== row.category) {
      category = row.category;
      checkLabel(text.categories?.[category], category);
      lines.push('## ' + category + ' · ' + text.categories[category] + ' {#cat-' + category.toLowerCase() + '}');
    }
    lines.push('### ' + row.id + ' {#' + row.id.toLowerCase() + '}');
    lines.push([code(row.language), text.entryVersion + ' ' + code(row.version), code(row.severity),
      row.optional ? text.optional : text.standard, row.cwe && code(row.cwe)].filter(Boolean).join(' · '));
    lines.push('**' + text.defect + '** ' + prose(row.description));
    lines.push('**' + text.requires + '** ' + prose(row.applicability));
    const evidence = [row.files.map(code).join(', ')];
    if (row.rules.length) evidence.push(text.rule + ' ' + row.rules.map(code).join(', '));
    if (row.messages.length) evidence.push(text.contains + ' ' + row.messages.map(m => code(JSON.stringify(m))).join(', '));
    if (row.diagnostics.length) evidence.push(text.diagnostic + ' ' + row.diagnostics.map(m => code(JSON.stringify(m))).join(', '));
    lines.push('**' + text.evidence + '** ' + evidence.join(' · '));
    lines.push('**' + text.fix + '** ' + prose(row.recommendations));
  }
  return lines.join('\n\n');
}

export function verify(state, transform = text => text) {
  const lock = JSON.parse(read(lockFile));
  assert.equal(lock.source, state.hash, 'Stale catalog inputs. ' + refresh);
  for (const [lang, path] of Object.entries(pages)) {
    const { facts } = blocks(transform(read(path)));
    assert.equal(digest(facts), lock[lang], path + ' has edited catalog facts. ' + refresh);
    const ids = [...facts.matchAll(/^### ([A-Z]+-\d+) /gm)].map(match => match[1]);
    assert.deepEqual(ids, state.ids, path + ' has incomplete catalog inventory');
  }
}

if (import.meta.main) {
  const [mode, binary] = process.argv.slice(2);
  assert(['--write', '--check'].includes(mode) && process.argv.length === 4, refresh);
  const { readCatalog } = await import('./catalog-cli.mjs');
  const state = fingerprint();
  const data = readCatalog(binary);
  const outputs = new Map();
  const lock = { source: state.hash };
  for (const [lang, path] of Object.entries(pages)) {
    const facts = render(lang, data.version, data[lang], state.ids);
    outputs.set(path, insert(read(path), facts));
    lock[lang] = digest(facts);
  }
  outputs.set(lockFile, JSON.stringify(lock, null, 2) + '\n');
  for (const [path, expected] of outputs) {
    if (mode === '--write') writeFileSync(path, expected);
    else assert(read(path) === expected, 'Stale catalog in ' + path + '. ' + refresh);
  }
  verify(state);
  console.log('Verified ' + state.ids.length + ' scenarios in each language, catalog ' + data.version);
}
