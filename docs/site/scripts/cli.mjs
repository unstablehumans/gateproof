import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { isAbsolute } from 'node:path';
import { fromMarkdown } from 'mdast-util-from-markdown';
import { toString } from 'mdast-util-to-string';

// Reviewed against cmd/gateproof. The root section documents shared flags once.
const commands = {
  '': { args: '[command]', flags: ['-h', '--help', '--locale'] },
  help: { args: '[command]' },
  init: {},
  validate: { flags: ['--config'] },
  scenarios: { args: '[command]' },
  'scenarios list': {},
  'scenarios show': { args: 'ID' },
  scan: {
    args: '[source]',
    flags: [
      '--config', '--target', '--target-path', '--ref', '--trust-remote', '--profile',
      '--include-id', '--exclude-id', '--include-category', '--exclude-category',
      '--parallel', '--timeout', '--format', '--min-prevention-rate',
    ],
  },
  report: { args: 'FILE', flags: ['--format'] },
  update: { flags: ['--check', '--version', '--prerelease'] },
  version: {},
};

function syntax(command) {
  return ['gateproof', command, commands[command].args].filter(Boolean).join(' ');
}

function compare(label, expected, actual) {
  const missing = expected.filter(name => !actual.includes(name));
  const extra = actual.filter(name => !expected.includes(name));
  const changes = [
    missing.length && 'missing ' + missing.join(', '),
    extra.length && 'unexpected ' + extra.join(', '),
  ].filter(Boolean);
  assert(!changes.length, `${label}: ${changes.join('. ')}`);
}

function checkOptions(label, nodes, flags) {
  const text = nodes.map(node => toString(node)).join('\n');
  const extra = /\bgateproof\s+[\w-]+(?: [\w-]+)?/.exec(text);
  assert(!extra, `${label}: unexpected command "${extra?.[0]}"`);
  compare(label, flags, text.match(/(?<![\w-])--?[A-Za-z][^\s,`<>)]*/g) ?? []);
}

export function checkReference(source, path) {
  const sections = new Map();
  const intro = [];
  let current;
  const body = source.replace(/^---\r?\n[\s\S]*?\n---\r?\n/, '');
  for (const node of fromMarkdown(body).children) {
    if (node.type === 'heading' && node.depth === 2) {
      current = /\{#([\w-]+)\}$/.exec(toString(node))?.[1];
      assert(current && !sections.has(current), `${path}: missing or duplicate command anchor #${current}`);
      const heading = toString(node).split('{#')[0].trim();
      if (current === 'global') {
        checkOptions(path + ' #global', [node], []);
      } else {
        assert.equal(heading, current.replaceAll('-', ' '), `${path} #${current}: unexpected heading "${heading}"`);
      }
      sections.set(current, []);
    } else {
      (sections.get(current) ?? intro).push(node);
    }
  }

  checkOptions(path, intro, []);
  const anchor = command => command.replaceAll(' ', '-') || 'global';
  compare(path, Object.keys(commands).map(anchor), [...sections.keys()]);
  for (const [command, { flags = [] }] of Object.entries(commands)) {
    const label = `${path} #${anchor(command)}`;
    const nodes = sections.get(anchor(command));
    const usage = toString(nodes[0]);
    assert.equal(usage, syntax(command), `${label}: expected "${syntax(command)}", found "${usage}"`);
    checkOptions(label, nodes.slice(1), flags);
  }
}

export function checkHelp(command, text) {
  const label = syntax(command);
  const lines = text.split(/\r?\n/).map(line => line.trim());
  const usage = lines.find(line => line.startsWith('gateproof '))?.replace('[команда]', '[command]')
    .replace('[параметры]', '[options]').replace(/\s+/g, ' ');
  assert.equal(usage, label + ' [options]', `${label}: unexpected usage "${usage}"`);

  const start = lines.findIndex(line => /^(Commands|Команды)$/.test(line));
  const end = lines.findIndex(line => /^(Options|Параметры)$/.test(line));
  assert(end >= 0, `${label}: no help options`);
  const children = start < 0 ? [] : lines.slice(start + 1, end).filter(Boolean).map(line => line.split(/\s/)[0]);
  const prefix = command ? command + ' ' : '';
  const expected = Object.keys(commands).filter(name => name.startsWith(prefix))
    .map(name => name.slice(prefix.length)).filter(name => name && !name.includes(' '));
  compare(label + ' commands', expected, children);

  const options = lines.slice(end + 1).flatMap(line => {
    const names = /^(-[^\s,]+,\s*)?-[^\s,]+/.exec(line)?.[0];
    return names?.split(/,\s*/) ?? [];
  });
  compare(label + ' options', [...commands[''].flags, ...(commands[command].flags ?? [])], options);
}

if (import.meta.main) {
  const binary = process.argv[2];
  assert(process.argv.length === 3 && binary && isAbsolute(binary), 'Provide an absolute path to a trusted CLI');
  for (const path of ['docs/cli.md', 'i18n/ru/docusaurus-plugin-content-docs/current/cli.md']) {
    checkReference(readFileSync(path, 'utf8'), path);
  }
  for (const locale of ['en', 'ru']) {
    for (const command of Object.keys(commands)) {
      // Only fixed command paths from the inventory are passed to the CLI.
      const args = command ? command.split(' ') : [];
      const help = execFileSync(binary, [...args, '--help', '--locale', locale], {
        encoding: 'utf8', env: {}, timeout: 5000, stdio: ['ignore', 'pipe', 'pipe'],
      });
      checkHelp(command, help);
    }
    console.log(`${locale}: checked ${Object.keys(commands).length} command paths against CLI help`);
  }
}
