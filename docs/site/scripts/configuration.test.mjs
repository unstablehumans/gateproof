import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { fromMarkdown } from 'mdast-util-from-markdown';
import { parse } from 'yaml';

const locales = {
  en: {
    path: 'docs',
    web: ['Use my YAML', 'Load template', 'Validate configuration', 'Effective settings'],
    policy: /server policy/i,
  },
  ru: {
    path: 'i18n/ru/docusaurus-plugin-content-docs/current',
    web: ['Свой YAML', 'Загрузить шаблон', 'Проверить конфигурацию', 'Итоговые настройки'],
    policy: /политик\S* сервера/i,
  },
};

function readGuide(dir) {
  return readFileSync(dir + '/configuration.md', 'utf8');
}

function requireTerms(text, terms) {
  for (const term of terms) assert.ok(text.includes(term), 'Missing ' + term);
}

for (const [lang, { path, web, policy }] of Object.entries(locales)) {
  test(`${lang}: the first example binds go vet to the quick start module`, () => {
    const block = fromMarkdown(readGuide(path)).children.find(n => n.type === 'code');
    assert.equal(block?.lang, 'yaml');
    assert.equal(block.meta, 'example=config-module');
    const { targets, selection } = parse(block.value);
    assert.equal(targets[0].id, 'hello');
    assert.equal(targets[0].path, '.');
    assert.deepEqual(targets[0].gates[0].args, ['vet', './...']);
    assert.equal(targets[0].gates[0].findings, 'stderr');
    assert.deepEqual(selection.include.ids, ['QLT-001']);
  });

  test(`${lang}: the reference explains v1 fields beyond the example`, () => {
    const guide = readGuide(path).replace(/^```yaml[\s\S]*?^```/gm, '');
    requireTerms(guide, ['{#targets}', '{#gates}', '{#limits}', '{#validate}', '0–255']);
    const fields = [
      'version', 'targets',
      'id', 'language', 'path', 'gates', 'name', 'executable', 'args', 'scope', 'timeout',
      'adapter', 'findings', 'file', 'stdout', 'stderr', 'both', 'pattern', 'message',
      'text', 'go-test', 'golangci-lint', 'gitleaks', 'sarif',
      'success.exit_codes', 'blocking.exit_codes', 'rule', 'line',
      'selection.profile', 'standard', 'custom', 'extended',
      'selection.include', 'selection.exclude', 'categories', 'ids',
      'limits.timeout', '15m', 'limits.output_bytes', '1048576', 'locale', 'en', 'ru',
      'report.format', 'terminal', 'json', '--format html',
    ];
    requireTerms(guide, fields.map(field => '`' + field + '`'));
  });

  test(`${lang}: readers can validate overrides and recognize a Web policy refusal`, () => {
    const guide = readGuide(path).replace(/\s+/g, ' ');
    requireTerms(guide, ['gateproof init', 'gateproof validate', '--config', '--target', '--profile',
      '--timeout', '--locale', '"$lab/gateproof"', './assessment.md', './gates.md', './index.md', ...web]);
    assert.match(guide, policy);
  });
}
