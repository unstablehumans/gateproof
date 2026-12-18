import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { basename, isAbsolute, join } from 'node:path';
import { fromMarkdown } from 'mdast-util-from-markdown';
import { parse, stringify } from 'yaml';
import { checkExamples } from './examples.mjs';

// One reviewed recipe per adapter in internal/app/composition.go.
const adapters = {
  'gate-vet': 'text',
  'gate-test': 'go-test',
  'gate-lint': 'golangci-lint',
  'gate-leaks': 'gitleaks',
  'gate-sarif': 'sarif',
  'gate-pattern': 'pattern',
};
const guides = {
  'gates.md': Object.keys(adapters),
  'configuration.md': ['config-module', 'config-scoped', 'config-common'],
  'quick-start.md': ['quick-vet'],
};

function* markers(node) {
  if (node.type === 'code' && /^ya?ml$/i.test(node.lang)) yield `${node.lang} ${node.meta}`;
  for (const child of node.children ?? []) yield* markers(child);
}

export function checkReferences(path, source) {
  const expected = guides[basename(path)].map(name => 'yaml example=' + name);
  const actual = [...markers(fromMarkdown(source))];
  assert.deepEqual(actual.sort(), expected.sort(), `${path}: expected ${expected}, found ${actual}`);
}

// Check recipe completeness here. GateProof owns the full schema and semantics.
export function checkConfig(name, source) {
  let config;
  try {
    config = parse(source, { logLevel: 'error' });
  } catch {
    throw new Error(`${name}: invalid YAML`);
  }
  assert(config?.version === 1, `${name}: expected version 1`);
  const target = name === 'config-module' || name === 'config-scoped';
  if (target) {
    const module = config.targets?.[0];
    assert(module?.id && module.language === 'go' && module.path, `${name}: expected a Go target`);
  }
  const shared = name === 'config-common';
  if (shared) assert(config.allow_custom_targets === true, `${name}: expected custom paths`);
  const gates = shared ? config.target_gates : target ? config.targets[0].gates : config.gates;
  assert(Array.isArray(gates) && gates.length === 1, `${name}: expected one gate`);
  const [gate] = gates;
  assert(gate?.adapter === (adapters[name] ?? 'text'), `${name}: wrong adapter`);
  for (const key of ['name', 'executable', 'timeout']) {
    assert(typeof gate[key] === 'string' && gate[key].trim(), `${name}: missing ${key}`);
  }
  assert(Array.isArray(gate.args) && gate.args.length, `${name}: missing arguments`);
  assert(['stdout', 'stderr', 'both'].includes(gate.findings) || gate.findings?.file, `${name}: missing findings`);
  if (gate.adapter === 'pattern') assert(gate.pattern, `${name}: missing pattern`);
  for (const key of ['success', 'blocking']) {
    const codes = gate[key]?.exit_codes;
    assert(Array.isArray(codes) && codes.length && codes.every(Number.isInteger), `${name}: missing ${key} codes`);
  }
}

export function readConfigs() {
  // D02 verifies fixture paths, content and identical ordering across languages.
  checkExamples();
  const configs = new Map();
  for (const [page, names] of Object.entries(guides)) {
    for (const dir of ['docs', 'i18n/ru/docusaurus-plugin-content-docs/current']) {
      const path = join(dir, page);
      checkReferences(path, readFileSync(path, 'utf8'));
    }
    for (const name of names) {
      const source = readFileSync(`examples/${name}.yaml.txt`, 'utf8');
      checkConfig(name, source);
      configs.set(name, source);
    }
  }
  return configs;
}

export function validateConfigs(binary, configs, run = spawnSync) {
  assert(isAbsolute(binary), 'Provide an absolute path to a trusted CLI');
  const cwd = mkdtempSync(join(tmpdir(), 'gateproof-configs-'));
  function validate(source, locale = 'en') {
    writeFileSync(join(cwd, '.gateproof.yaml'), source);
    const result = run(binary, ['validate', '--config', '.gateproof.yaml', '--locale', locale], {
      cwd, env: {}, encoding: 'utf8', timeout: 5000, stdio: ['ignore', 'pipe', 'pipe'],
    });
    if (result.error) throw result.error;
    return result;
  }

  try {
    for (const [name, source] of configs) {
      const { status, stderr } = validate(source);
      assert.equal(status, 0, `${name}: validation failed (exit ${status}) ${stderr ?? ''}`);
    }
    const invalid = parse(configs.get('quick-vet'));
    invalid.gates[0].adapter = 'unregistered';
    const { status, stderr } = validate(stringify(invalid));
    assert(status === 2 && stderr?.includes('gates[0].adapter'), 'Expected negative control to reject the adapter');
    const scoped = configs.get('config-scoped');
    if (scoped) {
      for (const [source, field] of [
        [{ include: [] }, 'source.include'],
        [{ include: ['SYNTHETIC_ANCESTOR/child'], exclude: ['SYNTHETIC_ANCESTOR'] }, 'source.exclude'],
        [{ include: ['SYNTHETIC_PATTERN/*'] }, 'source.include[0]'],
      ]) {
        for (const locale of ['en', 'ru']) {
          const result = validate(stringify({ ...parse(scoped), source }), locale);
          assert(result.status === 2 && result.stderr?.includes(field) && !result.stderr.includes('SYNTHETIC'),
            `Expected a safe ${locale} diagnostic for ${field}`);
        }
      }
    }
  } finally {
    rmSync(cwd, { recursive: true, force: true });
  }
}

if (import.meta.main) {
  assert(process.argv.length === 3, 'Provide an absolute path to a trusted CLI');
  const configs = readConfigs();
  validateConfigs(process.argv[2], configs);
  console.log(`Validated ${configs.size} configurations. Unknown adapter and invalid source paths rejected.`);
}
