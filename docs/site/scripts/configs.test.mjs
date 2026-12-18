import assert from 'node:assert/strict';
import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import test from 'node:test';
import { parse, stringify } from 'yaml';
import { checkConfig, checkReferences, readConfigs, validateConfigs } from './configs.mjs';

const vet = readFileSync('examples/quick-vet.yaml.txt', 'utf8');

test('all ten configurations are complete, shared by EN/RU and cover the registered adapters', () => {
  const configs = readConfigs();
  assert.equal(configs.size, 10);
  const adapters = [...configs].filter(([name]) => name.startsWith('gate-'))
    .map(([, text]) => parse(text).gates[0].adapter);
  assert.deepEqual(adapters.sort(), ['gitleaks', 'go-test', 'golangci-lint', 'pattern', 'sarif', 'text']);
});

test('only a real YAML block in the expected guide counts as a recipe', () => {
  const block = '~~~yaml example=config-module\nversion: 1\n~~~';
  const scoped = block.replace('config-module', 'config-scoped') + '\n\n' + block.replace('config-module', 'config-common');
  const path = 'ru/configuration.md';
  checkReferences(path, block + '\n\n' + scoped);
  for (const changed of [
    '', block.replace('yaml', 'text'), block.replace('yaml', 'yml'), block.replace('config-module', 'quick-vet'),
    `<!--\n${block}\n-->`, block + '\n\n' + block, block + '\n\n' + block.replace('config-module', 'extra'),
  ]) assert.throws(() => checkReferences(path, changed + '\n\n' + scoped), /ru\/configuration.md/);
});

test('rejects empty, malformed or incomplete examples without printing content', () => {
  for (const source of ['', 'version: [SYNTHETIC', 'version: 1\ngates: []', vet.replace('version: 1', 'version: 2')]) {
    assert.throws(() => checkConfig('gate-vet', source), error =>
      error.message.includes('gate-vet') && !error.message.includes('SYNTHETIC'));
  }
  for (const field of ['name', 'executable', 'args', 'adapter', 'findings', 'timeout', 'success', 'blocking']) {
    const config = parse(vet);
    delete config.gates[0][field];
    assert.throws(() => checkConfig('gate-vet', stringify(config)), /gate-vet/);
  }
});

test('validates the target example separately and detects misplaced or incomplete adapters', () => {
  checkConfig('gate-vet', vet);
  assert.throws(() => checkConfig('config-common', vet), /config-common/);
  assert.throws(() => checkConfig('config-module', vet), /config-module/);
  assert.throws(() => checkConfig('gate-test', vet), /gate-test/);
  assert.throws(() => checkConfig('gate-pattern', vet.replace('adapter: text', 'adapter: pattern')), /pattern/);
  assert.throws(() => checkConfig('gate-vet', vet.replace('exit_codes: [1]', 'exit_codes: []')), /gate-vet/);
});

test('passes only fixed validate arguments and a private file, then checks rejection and cleanup', () => {
  const configs = new Map([['quick-vet', vet]]);
  const calls = [];
  let directory;
  validateConfigs('/trusted/cli', configs, (command, args, options) => {
    assert.equal(command, '/trusted/cli');
    assert.deepEqual(args, ['validate', '--config', '.gateproof.yaml', '--locale', 'en']);
    assert.deepEqual(options.env, {});
    assert(options.timeout > 0);
    directory = options.cwd;
    const yaml = readFileSync(join(directory, '.gateproof.yaml'), 'utf8');
    calls.push(parse(yaml).gates[0].adapter);
    return calls.length === 1 ? { status: 0 } : { status: 2, stderr: 'gates[0].adapter: Invalid setting' };
  });
  assert.deepEqual(calls, ['text', 'unregistered']);
  assert.equal(existsSync(directory), false);
});

test('rejects invalid examples, unrelated failures and a CLI accepting the negative control', () => {
  const configs = new Map([['quick-vet', vet]]);
  for (const status of [2, 4, null]) {
    assert.throws(() => validateConfigs('/trusted/cli', configs, () => ({ status })), /quick-vet/);
  }
  for (const invalid of [{ status: 0 }, { status: 2 }, { status: 2, stderr: 'cannot read file' }, { status: 4 }]) {
    let count = 0;
    assert.throws(() => validateConfigs('/trusted/cli', configs,
      () => count++ === 0 ? { status: 0 } : invalid), /negative control/);
  }
});
