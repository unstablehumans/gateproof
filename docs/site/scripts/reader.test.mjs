import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';
import { fromMarkdown } from 'mdast-util-from-markdown';
import { toString } from 'mdast-util-to-string';

const pages = {
  en: {
    file: 'docs/index.md',
    example: /example/i,
    precautions: [/review the project/i, /run natively/, /trusted host/, /without access to sensitive/],
    run: /run an assessment/i,
    saved: /without running another assessment/,
    open: /^Open JSON report$/,
    local: /locally without uploading/,
  },
  ru: {
    file: 'i18n/ru/docusaurus-plugin-content-docs/current/index.md',
    example: /пример/i,
    precautions: [/проверьте проект/i, /выполняются напрямую/, /доверенном хосте/, /без доступа к конфиденциальным/],
    run: /запустите оценку/i,
    saved: /без повторного запуска оценки/,
    open: /^Открыть JSON-отчёт$/,
    local: /локально и не отправляет/,
  },
};

async function readEntry(file) {
  const source = await readFile(file, 'utf8');
  const body = source.replace(/^---[\s\S]*?\n---\s*/, '');
  const [intro, tasks] = body.split(/^## .+ \{#assess\}\s*$/m);
  assert.ok(tasks, 'Missing #assess heading');
  const [assess, report] = tasks.split(/^## .+ \{#report\}\s*$/m);
  assert.ok(report, 'Missing #report heading');
  return { intro, assess, report };
}

function checkSavedPath(nodes, channel, label) {
  const item = nodes
    .filter(node => node.type === 'list')
    .flatMap(list => list.children)
    .find(item => toString(item).startsWith(channel));
  assert.ok(item, `Missing ${channel} path`);
  const action = item.children[0].children.find(node =>
    node.type === 'strong' && label.test(toString(node)) || node.type === 'inlineCode' && label.test(node.value));
  assert.ok(action, 'Missing ' + channel + ' action');
}

for (const [locale, page] of Object.entries(pages)) {
  test(`${locale}: readers see the trust boundary before choosing a run path`, async () => {
    const { intro, assess } = await readEntry(page.file);
    assert.doesNotMatch(intro, /README/);
    const starts = fromMarkdown(assess).children.flatMap(node => node.children ?? [])
      .filter(node => node.type === 'link').map(node => node.url);
    assert.deepEqual(starts.slice(0, 2), ['./web-start.md', './quick-start.md']);
    const beforeLinks = toString(fromMarkdown(assess.split('](')[0])).replace(/\s+/g, ' ');
    for (const precaution of page.precautions) assert.match(beforeLinks, precaution);
    const task = fromMarkdown(assess).children.find(n => n.type === 'list').children[0];
    const guide = task.children[0].children.find(n => n.url === './assessment.md');
    assert.match(toString(guide), page.run);
    for (const term of ['CLI', 'Web', 'Git']) assert.ok(toString(task).includes(term));
  });

  test(`${locale}: readers can open saved JSON without another assessment`, async () => {
    const { report } = await readEntry(page.file);
    const nodes = fromMarkdown(report).children;
    const outcome = toString(nodes).replace(/\s+/g, ' ');
    assert.match(outcome, /JSON/);
    assert.match(outcome, page.saved);
    const links = nodes.flatMap(node => node.children ?? [])
      .filter(node => node.type === 'link' && node.url === './reports.md#saved');
    assert.equal(links.length, 1, 'Use a single shared destination for both paths');
    checkSavedPath(nodes, 'CLI', /gateproof report/);
    checkSavedPath(nodes, 'Web', page.open);
    assert.match(outcome, page.local);
    assert.doesNotMatch(report, /README/);
  });

  test(`${locale}: readers can follow a worked example from the report section`, async () => {
    const { report } = await readEntry(page.file);
    const link = fromMarkdown(report).children.filter(node => node.type === 'paragraph')
      .flatMap(node => node.children).find(node => node.type === 'link' && node.url === './reports.md#example');
    assert.ok(link, 'Missing link to report example');
    assert.match(toString(link), page.example);
  });
}
