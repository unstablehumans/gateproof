import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { fromMarkdown } from 'mdast-util-from-markdown';
import { toString } from 'mdast-util-to-string';

const pages = [
  { lang: 'en', root: 'docs', title: 'Quick start', trust: /trusted host/i, native: /natively/ },
  { lang: 'ru', root: 'i18n/ru/docusaurus-plugin-content-docs/current',
    title: 'Быстрый старт', trust: /доверенн\S* хост/i, native: /напрямую/ },
];

function readPage(file) {
  const source = readFileSync(file, 'utf8').replace(/^---[\s\S]*?\n---\s*/, '');
  return fromMarkdown(source).children;
}

for (const { lang, root, title, trust, native } of pages) {
  test(`${lang}: the index leads to the quick start and links to the next task`, () => {
    const index = readPage(root + '/index.md');
    const link = index.flatMap(node => node.children ?? []).find(node => node.url === './quick-start.md');
    assert.ok(link, 'Missing quick start link after the introduction');
    assert.ok(toString(link).startsWith(title));
    for (const url of ['./assessment.md', './cli.md']) {
      assert.ok(readFileSync(root + '/index.md', 'utf8').includes('(' + url + ')'), url);
    }
    assert.ok(readFileSync(root + '/quick-start.md', 'utf8').includes('(./assessment.md)'));
    const end = readPage(root + '/quick-start.md').at(-1);
    assert.ok(end.children.some(node => node.url === './index.md' && toString(node).trim()));
  });

  test(`${lang}: prerequisites precede the commands and both runs use the same scan`, () => {
    const nodes = readPage(root + '/quick-start.md');
    const intro = toString(nodes.slice(0, nodes.findIndex(n => n.type === 'code'))).replace(/\s+/g, ' ');
    for (const term of [trust, native, /macOS/, /Linux/, /Go 1\.26/, /main/]) assert.match(intro, term);
    const [installer, ...blocks] = nodes.filter(n => n.type === 'code');
    assert.equal(installer.meta, 'example=distribution');
    assert.equal(installer.value, "curl -qfsSL --proto '=https' https://github.com/unstablehumans/gateproof/releases/download/v0.1.1-preview.1/install.sh | sh");
    assert.ok(readFileSync('../../README.md', 'utf8').includes(['```sh', installer.value, '```'].join('\n')));
    assert.deepEqual(blocks.map(n => n.meta), [
      'example=quick-build', 'example=quick-project', 'example=quick-vet',
      'example=quick-validate', 'example=quick-scan', 'example=quick-miss',
      'example=quick-scan', 'example=quick-block',
    ]);
    assert.match(blocks[4].value, /scan --profile custom --include-id QLT-001 --locale en/);
    assert.equal(blocks[4].value, blocks[6].value);
    assert.equal(blocks[5].value, 'QLT-001  MISSED');
    assert.equal(blocks[7].value, 'QLT-001  BLOCKED');
  });

  test(`${lang}: readers can compare gate scope, match evidence and retry a failed baseline`, () => {
    const nodes = readPage(root + '/quick-start.md');
    const compare = nodes.findIndex(n => n.type === 'heading' && toString(n).endsWith('{#compare}'));
    assert.ok(compare > 0);
    assert.match(toString(nodes.slice(0, compare)), /Baseline.*exit 0/s);
    const result = toString(nodes.slice(compare));
    assert.match(result, /args: \[vet, \.\].*args: \[vet, \.\/\.\.\.\].*QLT-001  BLOCKED/s);
    assert.match(result, /Evidence.*unreachable\.go:9.*unreachable code/s);
    assert.match(toString(nodes), /BASELINE_FAILED.*go vet \..*scan/s);
  });
}
