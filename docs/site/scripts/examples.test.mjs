import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { existsSync, mkdirSync, mkdtempSync, renameSync, rmSync, symlinkSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import { checkExamples } from './examples.mjs';

const en = 'docs/start/guide.mdx';
const ru = 'i18n/ru/docusaurus-plugin-content-docs/current/start/guide.mdx';
const template = '../developer/product-page-template.md';
const marker = 'synthetic_value';
const first = '~~~yaml example=reader\nname: synthetic_value\n~~~';
const second = '~~~json example=output\n{"ok":true}\n~~~';

function fixture(t) {
  const temp = mkdtempSync(join(tmpdir(), 'docs-examples-'));
  t.after(() => rmSync(temp, { recursive: true, force: true }));
  const root = join(temp, 'site');
  function put(file, text) {
    const path = join(root, file);
    mkdirSync(dirname(path), { recursive: true });
    writeFileSync(path, text);
  }
  put(en, first);
  put(ru, first);
  put('docs/index.md', 'Use `gateproof report`.');
  put(ru.split('/start/')[0] + '/index.md', 'См. `gateproof report`.');
  put(template, first);
  put('examples/reader.yaml.txt', 'name: synthetic_value\n');
  put('examples/output.json.txt', '{"ok":true}');
  return { root, put, check: () => checkExamples(root) };
}

test('checks nested blocks in order and allows translated prose and line endings', (t) => {
  const { put, check } = fixture(t);
  put(en, '1. Run\n\n   ' + first.replaceAll('\n', '\n   ') + '\n\n' + second);
  put(ru, 'Запуск\n\n> ' + first.replaceAll('\n', '\n> ') + '\n\n' + second);
  const body = 'one\ntwo';
  put(template, '```text example=lines\r\none\r\ntwo\r\n```');
  put('examples/lines.text.txt', body + '\n');
  check();
});

test('checks a fenced example separated from details tags', (t) => {
  const { put, check } = fixture(t);
  const wrap = block => '<details>\n<summary>Info</summary>\n\n' + block + '\n\n</details>';
  put(ru, '<details>\n' + first + '\n</details>');
  assert.throws(check, /guide.mdx:1.*blank lines/);
  put(ru, wrap(first));
  put(en, wrap(first));
  check();
  put(en, wrap(first.replace(marker, 'changed')));
  assert.throws(check, /guide.mdx:4.*reader.yaml.txt/);
});

for (const [name, page, diagnostic] of [
  ['fence hidden in HTML', '<details>\n<summary>Info</summary>\n~~~yaml\nkey: [synthetic_value\n~~~\n</details>', /blank lines/],
  ['quoted fence hidden in HTML', '<details>\n> ~~~yaml\n> name: [synthetic_value\n> ~~~\n</details>', /blank lines/],
  ['raw code block', '<pre>synthetic_value</pre>', /fenced/],
  ['indented code', '    synthetic_value', /example=name/],
  ['missing marker', first.replace(' example=reader', ''), /example=name/],
  ['duplicate marker', first.replace('reader', 'reader example=other'), /example=name/],
  ['missing language', first.replace('yaml ', ''), /example=name/],
  ['missing file', first.replace('reader', 'absent'), /absent.yaml.txt/],
  ['unsafe name', first.replace('reader', '../reader'), /example=name/],
  ['unsafe language', first.replace('yaml', '../yaml'), /example=name/],
  ['nested drift', '> ' + first.replaceAll('\n', '\n> ').replace(marker, 'different'), /reader.yaml.txt/],
  ['extra space', first.replace(marker, marker + ' '), /reader.yaml.txt/],
  ['extra newline', first.replace(marker, marker + '\n'), /reader.yaml.txt/],
]) {
  test(`rejects ${name} with page and line, without printing content`, (t) => {
    const { put, check } = fixture(t);
    put(en, 'Title\n\n' + page);
    assert.throws(check, ({ message }) =>
      message.includes(en + ':3') && diagnostic.test(message) && !message.includes(marker));
  });
}

test('rejects reordered or dropped references even when each block matches its file', (t) => {
  const { put, check } = fixture(t);
  put(en, first + '\n\n' + second);
  for (const translated of [second + '\n\n' + first, first, second, 'No examples']) {
    put(ru, translated);
    assert.throws(check, /guide.mdx.*(reader|output)/);
  }
});

test('checks both trees for orphan pages', (t) => {
  const { put, check } = fixture(t);
  put(ru.replace('guide.mdx', 'extra.md'), first);
  assert.throws(check, /extra.md/);
});

test('requires a checked example in the author template', (t) => {
  const { put, check } = fixture(t);
  put(template, 'No blocks');
  assert.throws(check, /product-page-template.md/);
});

for (const [lang, value] of [
  ['yaml', 'name: [synthetic_value'],
  ['yml', 'name: [synthetic_value'],
  ['json', '{"name":"synthetic_value",}'],
  ['text', '  \t'],
]) {
  test(`rejects invalid or blank ${lang} without exposing parser input`, (t) => {
    const { put, check } = fixture(t);
    put(template, `~~~${lang} example=bad\n${value}\n~~~`);
    put(`examples/bad.${lang}.txt`, value);
    assert.throws(check, ({ message }) =>
      message.includes('product-page-template.md:1') && message.includes('bad.') && !message.includes(marker));
  });
}

test('checks fixture drift and normalizes at most one final file newline', (t) => {
  const { put, check } = fixture(t);
  for (const changed of ['other: value', 'name: synthetic_value\n\n', 'name: synthetic_value ']) {
    put('examples/reader.yaml.txt', changed);
    assert.throws(check, /reader.yaml.txt/);
  }
});

for (const name of ['examples', 'examples/reader.yaml.txt']) {
  test(`rejects a symlink at ${name} even when content matches`, (t) => {
    const { root, check } = fixture(t);
    const path = join(root, name);
    const outside = join(root, '../outside');
    renameSync(path, outside);
    symlinkSync(outside, path);
    assert.throws(check, /reader.yaml.txt.*symlink/i);
  });
}

test('the command checks translated content without running snippets and recovers after correction', (t) => {
  const { root, put } = fixture(t);
  const script = fileURLToPath(new URL('./examples.mjs', import.meta.url));
  const run = () => spawnSync(process.execPath, [script], { cwd: root, encoding: 'utf8' });
  const command = 'touch synthetic_value';
  const block = `~~~sh example=run\n${command}\n~~~`;
  put('examples/run.sh.txt', command);
  put(en, block);
  put(ru, block.replace('touch', 'echo'));
  const failure = run();
  assert.equal(failure.status, 1);
  assert.match(failure.stderr, /guide.mdx:1.*run.sh.txt/);
  assert.doesNotMatch(failure.stdout + failure.stderr, /synthetic_value/);
  put(ru, block);
  const success = run();
  assert.equal(success.status, 0, success.stderr);
  assert.equal(existsSync(join(root, marker)), false);
});
