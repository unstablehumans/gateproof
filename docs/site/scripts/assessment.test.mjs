import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { fromMarkdown } from 'mdast-util-from-markdown';

const locales = {
  en: {
    path: 'docs',
    trust: /trusted host/i,
    native: /natively/,
    setup: ['Set up project', 'Inspect project'],
    target: ['Use my YAML', 'Clear target', 'Validate configuration'],
    selection: ['Use configuration', 'Effective settings'],
    launch: 'Launch assessment',
    logs: ["Pause scrolling","Follow latest","UTC","100","exit code","verdict"],
    recovery: ['Check status', 'Cancel assessment', 'Open report'],
  },
  ru: {
    path: 'i18n/ru/docusaurus-plugin-content-docs/current',
    trust: /доверенн\S* хост/i,
    native: /напрямую/,
    setup: ['Настроить проект', 'Проверить проект'],
    target: ['Свой YAML', 'Снять выбор', 'Проверить конфигурацию'],
    selection: ['Из конфигурации', 'Итоговые настройки'],
    launch: 'Запустить оценку',
    logs: ["Приостановить прокрутку","К новым записям","UTC","100","код выхода","вердикт"],
    recovery: ['Проверить состояние', 'Отменить оценку', 'Открыть отчёт'],
  },
};

function guide(path) {
  const source = readFileSync(path + '/assessment.md', 'utf8');
  const [intro, ...sections] = source.split(/^## .+ \{#([\w-]+)\}$/m);
  const result = { intro, sourceText: source };
  for (let i = 0; i < sections.length; i += 2) {
    result[sections[i]] = sections[i + 1].replace(/\s+/g, ' ');
  }
  return result;
}

function links(node) {
  if (node.type === 'link') return [node.url];
  return node.children?.flatMap(links) ?? [];
}

function includesAll(section, terms) {
  for (const term of terms) assert.ok(section?.includes(term), 'Missing ' + term);
}

for (const [lang, labels] of Object.entries(locales)) {
  test(`${lang}: choose a reviewed source and resolve the target before running`, () => {
    const { intro, source, target, sourceText } = guide(labels.path);
    assert.match(intro.replace(/\s+/g, ' '), labels.trust);
    assert.match(intro, labels.native);
    assert.doesNotMatch(intro, /gateproof scan/);
    includesAll(source.split('data-interface="cli"')[1], ['PATH', '"$lab/gateproof"']);
    includesAll(source, ['.env', 'SHA-256', 'HTTPS', '--ref', '--trust-remote', ...labels.setup]);
    includesAll(target, ['go.mod', '--target', '.gateproof.yaml', '--config', ...labels.target]);
    includesAll(links(fromMarkdown(sourceText)), ['./quick-start.md', './quick-start.md#project', './cli.md#scan', './index.md']);
  });

  test(`${lang}: select a bounded workload and confirm completion or cancellation`, () => {
    const { selection, run, stop } = guide(labels.path);
    includesAll(selection, ['standard', 'extended', 'custom', '--profile', 'QLT-001', 'QLT-002',
      '--include-category QLT', '--exclude-id QLT-003', ...labels.selection]);
    includesAll(run, ['--parallel', '1–32', '1–8', 'stderr', 'stdout', 'BASELINE_FAILED', labels.launch]);
    includesAll(run, labels.logs);
    includesAll(stop, ['Ctrl+C', '130', 'CANCELLED', 'COMPLETED', ...labels.recovery]);
  });
}

for (const [lang, labels] of Object.entries(locales)) {
  test(`${lang}: select the configured service from either interface`, () => {
    const { target } = guide(labels.path);
    includesAll(target, ['./configuration.md#targets', 'go:.', 'go:services/api']);
    const [web, cli] = target.split('data-interface="cli"');
    includesAll(web, ['api', 'service1', ...labels.target]);
    includesAll(cli, ['--target api', 'service1']);
  });
}
