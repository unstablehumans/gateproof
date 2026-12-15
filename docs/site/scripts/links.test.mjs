import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import test from 'node:test';
import { checkLinks } from './links.mjs';

const readme = 'https://github.com/unstablehumans/gateproof/blob/main/README.md';
const heading = '## Run **from** the project root';
const link = `<a href="${readme}#run-from-the-project-root">README</a>`;

function fixture(t, prefix = '') {
  const root = mkdtempSync(join(tmpdir(), 'docs-links-'));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  function put(file, text) {
    const path = join(root, file.replace(/^build\//, prefix ? 'build-package/' : 'build/'));
    mkdirSync(dirname(path), { recursive: true });
    writeFileSync(path, text);
  }
  put('README.md', heading);
  put('build/logo.svg', '<svg/>');
  put('build/404.html', '<link rel="canonical" href="http://localhost/404.html/">');
  for (const lang of ['en', 'ru']) {
    const dir = lang === 'en' ? 'docs' : 'i18n/ru/docusaurus-plugin-content-docs/current';
    put(`src/messages/${lang}.json`, '{"search":"JSON"}');
    for (const slug of ['/', '/guide/']) {
      const id = slug === '/' ? 'index' : 'guide';
      const route = lang === 'en' ? slug : '/ru' + slug;
      const counterpart = lang === 'en' ? '/ru' + slug : slug;
      put(`${dir}/${id}.md`, `---\nid: ${id}\nslug: ${slug}\ntitle: CLI\n---\n## Run {#run}\nJSON`);
      put(`build${route}index.html`, `<html lang="${lang}"><h2 id="run">Run</h2>
        <a hreflang="${lang === 'en' ? 'ru' : 'en'}" href="${prefix}${counterpart}">Switch</a>
        <a href="${prefix}/guide/#run">Guide</a><img src="${prefix}/logo.svg?v=1">${link}</html>`);
    }
  }
  return { put, check: () => checkLinks(root, join(root, 'README.md'), Boolean(prefix)) };
}

test('follows reciprocal non-root links, local resources and Markdown sections offline', (t) => {
  fixture(t).check();
});

test('reports a duplicate route before overwritten output can hide it', (t) => {
  const { put, check } = fixture(t);
  put('docs/guide.md', '---\nid: guide\nslug: /\ntitle: CLI\n---\nRun');
  assert.throws(check, /duplicate route \/.*(guide|index)/);
});

test('a code example cannot replace a renamed README heading', (t) => {
  const { put, check } = fixture(t);
  put('README.md', `## Renamed\n\n    ${heading}`);
  assert.throws(check, /index.html.*README.md#run-from-the-project-root/);
});

for (const [name, target, cause] of [
  ['page', '<a href="../absent/">', '../absent/'],
  ['fragment', '<a href="/ru/#missing">', '/ru/#missing'],
  ['malformed URI', '<a href="/%zz">', '/%zz'],
  ['asset', '<script src="/missing.js"></script>', '/missing.js'],
  ['responsive image', '<img src="/logo.svg" srcset="/logo.svg 1x, /missing.svg 2x">', 'missing.svg'],
  ['stylesheet', '<link rel="stylesheet" href="missing.css">', 'missing.css'],
  ['remote asset', '<img src="https://example.com/leak.png">', 'leak.png'],
  ['language', '<a hreflang="en" href="/">', 'hreflang'],
  ['missing language control', '<link rel="alternate" hreflang="en" href="/guide/">', 'hreflang'],
]) {
  test(`rejects invalid ${name} and names the referring file`, (t) => {
    const { put, check } = fixture(t);
    const control = name.includes('language') ? '' : '<a hreflang="en" href="/guide/">Switch</a>';
    put('build/ru/guide/index.html', `<html lang="ru"><h2 id="run">Run</h2>${control}${target}</html>`);
    assert.throws(check, (error) =>
      error.message.includes('ru/guide/index.html') && error.message.includes(cause));
  });
}

test('packaged pages, translations, assets and sections must stay under /docs/', t => {
  const { put, check } = fixture(t, '/docs');
  check();
  put('build/ru/guide/index.html', `<html lang="ru"><h2 id="run">Run</h2>
    <a hreflang="en" href="/docs/guide/">Switch</a><img src="/logo.svg"></html>`);
  assert.throws(check, /ru\/guide\/index.html.*logo.svg/);
});
