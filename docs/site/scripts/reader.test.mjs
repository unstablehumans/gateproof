import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';
import { fromMarkdown } from 'mdast-util-from-markdown';
import { toString } from 'mdast-util-to-string';

const readme = 'https://github.com/unstablehumans/gateproof/blob/main/README.md#';

const pages = {
  en: {
    file: 'docs/index.md',
    language: /English README/,
    precautions: [/review the project/i, /run natively/, /trusted host/, /without access to sensitive/],
    run: /run an assessment/i,
    saved: /without running another assessment/,
    open: /Open JSON report/,
    local: /locally without uploading/,
  },
  ru: {
    file: 'i18n/ru/docusaurus-plugin-content-docs/current/index.md',
    language: /README на английском/,
    precautions: [/проверьте проект/i, /выполняются напрямую/, /доверенном хосте/, /без доступа к конфиденциальным/],
    run: /запустите оценку/i,
    saved: /без повторного запуска оценки/,
    open: /Открыть JSON-отчёт/,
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

function checkPath(section, channel, instructions) {
  const item = fromMarkdown(section).children
    .filter(node => node.type === 'list')
    .flatMap(list => list.children)
    .find(item => toString(item).startsWith(channel));
  assert.ok(item, `Missing ${channel} path`);
  const links = item.children[0].children.filter(node => node.type === 'link');
  for (const [anchor, label] of Object.entries(instructions)) {
    const link = links.find(node => node.url === readme + anchor);
    assert.ok(link, `Missing ${channel} link to ${anchor}`);
    assert.match(toString(link), label);
  }
}

for (const [locale, page] of Object.entries(pages)) {
  test(`${locale}: readers see the trust boundary before choosing a run path`, async () => {
    const { intro, assess } = await readEntry(page.file);
    assert.ok(!intro.includes(readme), 'README link before safety guidance');
    const beforeLinks = toString(fromMarkdown(assess.split('](')[0])).replace(/\s+/g, ' ');
    for (const precaution of page.precautions) assert.match(beforeLinks, precaution);
    const task = fromMarkdown(assess).children.find(n => n.type === 'list').children[0];
    const guide = task.children[0].children.find(n => n.url === './assessment.md');
    assert.match(toString(guide), page.run);
    for (const term of ['CLI', 'Web', 'Git']) assert.ok(toString(task).includes(term));
  });

  test(`${locale}: readers can open saved JSON without another assessment`, async () => {
    const { report } = await readEntry(page.file);
    const outcome = report.replace(/\s+/g, ' ');
    assert.match(report.split(readme)[0], page.language);
    assert.match(report.split(readme)[0], /`main`/);
    assert.match(outcome, page.saved);
    checkPath(report, 'CLI', { 'run-from-the-project-root': /gateproof report/ });
    checkPath(report, 'Web', { 'open-a-saved-json-report-in-web': page.open });
    assert.match(outcome, page.local);
  });
}
