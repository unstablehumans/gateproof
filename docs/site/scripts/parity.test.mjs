import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import test from 'node:test';
import { checkParity } from './parity.mjs';

const en = 'docs/index.md';
const ru = 'i18n/ru/docusaurus-plugin-content-docs/current/index.md';
const page = '---\nid: home\nslug: /\ntitle: GateProof\n---\n## CLI {#assess}\nJSON';
const messages = '{"search":"JSON"}';
const sources = {
  [en]: page,
  [ru]: page,
  'src/messages/en.json': messages,
  'src/messages/ru.json': messages,
};

function fixture(t, changes = {}) {
  const root = mkdtempSync(join(tmpdir(), 'docs-parity-'));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  for (const [file, content] of Object.entries({ ...sources, ...changes })) {
    if (content == null) continue;
    mkdirSync(dirname(join(root, file)), { recursive: true });
    writeFileSync(join(root, file), content);
  }
  return root;
}

test('accepts shared technical terms and distinct heading labels', (t) => {
  checkParity(fixture(t, { [ru]: page.replace('CLI', 'Проверка') }));
});

for (const [locale, file] of [['en', en], ['ru', ru]]) {
  const other = file.replace('index.md', 'other.md');
  const ui = `src/messages/${locale}.json`;
  for (const [name, changes, detail] of [
    ['missing page', { [file]: null }, 'index.md'],
    ['orphan page', { [other]: page.replace('home', 'new').replace('slug: /', 'slug: /other/') }, 'other.md'],
    ['mismatched ID', { [file]: page.replace('home', 'start') }, 'start'],
    ['mismatched route', { [file]: page.replace('slug: /', 'slug: /other/') }, '/other'],
    ['duplicate ID', { [other]: page.replace('slug: /', 'slug: /other/') }, 'home'],
    ['duplicate route', { [other]: page.replace('home', 'new') }, 'route'],
    ['missing section', { [file]: page.replace('{#assess}', '') }, 'assess'],
    ['duplicate section', { [file]: page + '\n## More {#assess}' }, 'assess'],
    ['blank title', { [file]: page.replace('GateProof', '"  "') }, 'title'],
    ['blank article', { [file]: page.replace('JSON', ' ') }, 'body'],
    ['malformed messages', { [ui]: '{' }, 'messages'],
    ['invalid message map', { [ui]: 'null' }, 'messages'],
    ['missing key', { [ui]: '{"other":"JSON"}' }, 'search'],
    ['blank message', { [ui]: '{"search":"  "}' }, 'search'],
  ]) {
    test(`${locale} rejects ${name}`, (t) => {
      assert.throws(() => checkParity(fixture(t, changes)), (error) =>
        error.message.includes(locale) && error.message.includes(detail));
    });
  }
}

test('English routes cannot shadow a Russian article', (t) => {
  const translated = page.replace('home', 'other').replace('slug: /', 'slug: /ru/');
  const root = fixture(t, {
    'docs/other.md': translated,
    [ru.replace('index.md', 'other.md')]: translated,
  });
  assert.throws(() => checkParity(root), /duplicate route \/ru\//);
});
