import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { checkHelp, checkReference } from './cli.mjs';

for (const path of ['docs/cli.md', 'i18n/ru/docusaurus-plugin-content-docs/current/cli.md']) {
  test(`${path} covers the reviewed commands, arguments and options`, () => {
    const source = readFileSync(path, 'utf8');
    checkReference(source, path);
    assert.match(source, /--target-path PATH/);
    assert.match(source, /\(\.\/assessment\.md\)/);
    assert.match(source, /\(\.\/index\.md\)/);
    assert.match(source, /\{#scan\}/);
  });

  for (const [flag, change] of [
    ['--parallel.name', source => source.replace('--parallel', '--parallel.name')],
    ['--extra', source => source.replace('{#global}', '--extra {#global}')],
    ['--bogus', source => source + '\n\n<details>--bogus</details>'],
  ]) {
    test(`${path} rejects ${flag} anywhere in the reference`, () => {
      assert.throws(() => checkReference(change(readFileSync(path, 'utf8')), path),
        error => error.message.includes(path) && error.message.includes(flag));
    });
  }

  test(`${path} reports missing, invented and misplaced entries`, () => {
    const source = readFileSync(path, 'utf8');
    for (const [change, detail] of [
      [source.replace('gateproof scenarios show ID', 'gateproof scenarios show'), 'show'],
      [source.replace('gateproof init', 'gateproof invent'), 'invent'],
      [source.replace(/^## version [\s\S]*/m, ''), 'version'],
      [source.replace('--parallel', '--workers'), '--parallel'],
      [source.replace('## scan {#scan}', '## export {#scan}'), 'export'],
      [source.replace('## scan {#scan}', '## scan {#scan}\n\n`gateproof scan [source]`\n\n`gateproof publish`'), 'publish'],
      [source.replace('## ', '`--extra`\n\n## '), '--extra'],
      [source.replace('-h`', '-H`'), '-h'],
      [source.replaceAll('--locale', 'language'), '--locale'],
      [source.replaceAll('--parallel', 'jobs').replace('gateproof version`', 'gateproof version`\n\n`--parallel`'), '--parallel'],
      [source + '\n\n`--invented`', '--invented'],
      [source + '\n\n## export {#export}\n\n`gateproof export`', 'export'],
    ]) {
      assert.throws(() => checkReference(change, path), error =>
        error.message.includes(path) && error.message.includes(detail));
    }
  });
}

const help = `Usage
  gateproof scenarios [command] [options]

Commands
  list         Short text
  show         Other text

Options
  -h, --help            Show help
  --locale              Message language
`;

test('compares nested command and inherited option names independently of help descriptions', () => {
  checkHelp('scenarios', help);
  const ru = help.replace('Usage', 'Использование').replace('Commands', 'Команды')
    .replace('Options', 'Параметры').replace('[command] [options]', '[команда] [параметры]')
    .replace('Short text', 'Список сценариев').replace('Message language', 'Язык сообщений');
  checkHelp('scenarios', ru);
  for (const [text, detail] of [
    [help.replace('show', 'details'), 'show'],
    [help.replace('show', 'extra\n  show'), 'extra'],
    [help.replace('--locale', '--locale.name'), '--locale.name'],
    [help.replace('--locale', '--language'), '--locale'],
    [help.replace('-h, ', ''), '-h'],
    [help + '  -V  New alias\n', '-V'],
    [help + '  --misspelled  Something\n', '--misspelled'],
    [help.replace('[command]', 'ID'), 'ID'],
  ]) {
    assert.throws(() => checkHelp('scenarios', text), error =>
      error.message.includes('scenarios') && error.message.includes(detail));
  }
});
