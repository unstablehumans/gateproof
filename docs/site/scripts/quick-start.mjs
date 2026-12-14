import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import {
  existsSync, lstatSync, mkdirSync, mkdtempSync, readdirSync, readFileSync,
  realpathSync, rmSync, unlinkSync, writeFileSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import { delimiter, dirname, isAbsolute, join, sep } from 'node:path';
import { fileURLToPath } from 'node:url';

// Only these literal bytes may reach the CLI. Do not run commands parsed from guides.
const initial = `version: 1
gates:
  - name: vet
    executable: go
    args: [vet, .]
    adapter: text
    findings: stderr
    timeout: 2m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
`;
const recursive = initial.replace('[vet, .]', '[vet, ./...]');
const scenario = 'QLT-001';
const diagnostic = 'internal/gateproof/qlt001/unreachable.go';

export function checkConfig(yaml) {
  assert(yaml.replaceAll('\r\n', '\n') === initial, 'Expected only the reviewed go vet configuration');
}

function checkGate(gates, failed) {
  assert.equal(gates.length, 1);
  assert.partialDeepStrictEqual(gates[0], {
    name: 'vet', executable: 'go', successful: !failed, blocking: failed,
    exit_code: failed ? 1 : 0, findings: failed ? 1 : 0,
  });
}

export function checkReport(report, expected) {
  const stopped = expected === 'BASELINE_FAILED';
  assert.equal(report.state, stopped ? 'BASELINE_FAILED' : 'COMPLETED');
  assert.equal(report.incomplete, stopped);
  assert.equal(report.selection.profile, 'custom');
  assert.equal(report.selection.scenarios, 1);
  assert.deepEqual(report.selection.inventory.map(item => item.id), [scenario]);
  checkGate(report.baseline, stopped);
  assert.equal(report.scenarios.length, stopped ? 0 : 1);
  if (stopped) return;

  const [result] = report.scenarios;
  const blocked = expected === 'BLOCKED';
  assert.equal(result.id, scenario);
  assert.equal(result.incomplete, false);
  assert.equal(result.validation.defect_present, true);
  assert.equal(result.verdict, expected);
  checkGate(result.gates, blocked);
  assert.equal(result.gates[0].verdict, expected);
  assert.equal(result.evidence.length, blocked ? 1 : 0);
  if (blocked) {
    assert.partialDeepStrictEqual(result.evidence[0], {
      gate_name: 'vet', source: 'go', file: diagnostic, line: 9, rule: 'unreachable code', message: 'matched',
    });
  }
}

export function checkSource(project, expected) {
  assert.deepEqual(readdirSync(project).sort(), Object.keys(expected).sort());
  for (const [name, text] of Object.entries(expected)) {
    const path = join(project, name);
    assert(lstatSync(path).isFile() && readFileSync(path, 'utf8') === text, `${name} changed`);
  }
}

function example(name) {
  const path = new URL('../examples/quick-' + name + '.txt', import.meta.url);
  assert(lstatSync(path).isFile(), 'Expected a regular example file');
  return readFileSync(path, 'utf8');
}

export function trustedGo(paths, checkout) {
  const excluded = path => path.startsWith(checkout + sep) || path.split(sep).includes('node_modules');
  for (const dir of paths) {
    const path = join(dir, 'go');
    if (!isAbsolute(dir) || excluded(path) || !existsSync(path)) continue;
    const binary = realpathSync(path);
    if (!excluded(binary)) return binary;
  }
  assert.fail('Install Go on the trusted host first');
}

function experiment(root, cli, go) {
  const project = join(root, 'hello');
  mkdirSync(project);
  const env = {
    PATH: dirname(go) + ':/usr/bin:/bin', HOME: root, TMPDIR: root,
    GOENV: 'off', GOWORK: 'off', GOPROXY: 'off', GOTOOLCHAIN: 'local',
  };
  function run(binary, args, status = 0) {
    const result = spawnSync(binary, args, {
      cwd: project, env, encoding: 'utf8', timeout: 180_000, killSignal: 'SIGKILL',
      stdio: ['ignore', 'pipe', 'pipe'],
    });
    if (result.error) throw result.error;
    assert.equal(result.status, status, `${args[0]}: ${result.stderr}`);
    return result.stdout;
  }

  console.log(run(go, ['version']).trim());
  console.log(run(cli, ['version']).trim());
  run(go, ['mod', 'init', 'example.com/hello']);
  const files = {
    'go.mod': readFileSync(join(project, 'go.mod'), 'utf8'),
    'hello.go': 'package hello\n',
    '.gateproof.yaml': initial,
    'broken.go': 'package hello\nfunc broken() { return; println("unreachable") }\n',
  };
  for (const [name, text] of Object.entries(files)) {
    if (name !== 'go.mod') writeFileSync(join(project, name), text, { flag: 'wx' });
  }

  function scan(expected, excerpt) {
    checkSource(project, files);
    assert.match(run(cli, ['validate']), /Configuration is valid\./);
    checkSource(project, files);
    const args = ['scan', '--profile', 'custom', '--include-id', scenario, '--locale', 'en', '--format', 'json'];
    const json = run(cli, args, expected === 'BASELINE_FAILED' ? 3 : 0);
    checkSource(project, files);
    const report = JSON.parse(json);
    checkReport(report, expected);
    if (excerpt) {
      const path = join(root, expected + '.json');
      writeFileSync(path, json);
      const text = run(cli, ['report', path, '--locale', 'en']);
      assert.match(text, /Baseline\n[^\n]*exit 0[^\n]*success yes/);
      assert(text.split('\n').includes(example(excerpt).replace(/\r?\n$/, '')), `Missing ${excerpt} excerpt`);
      checkSource(project, files);
      console.log(`Baseline passed. ${scenario}  ${expected}`);
      if (expected === 'BLOCKED') {
        const line = `Evidence: vet  ${diagnostic}:${report.scenarios[0].evidence[0].line} unreachable code`;
        assert(text.includes(line), 'Missing terminal evidence');
        console.log(line);
      }
    } else {
      console.log('BASELINE_FAILED. No scenarios started.');
    }
  }

  scan('BASELINE_FAILED');
  run(go, ['vet', '.'], 1);
  checkSource(project, files);
  unlinkSync(join(project, 'broken.go'));
  delete files['broken.go'];
  run(go, ['vet', '.']);
  scan('MISSED', 'miss.text');
  files['.gateproof.yaml'] = recursive;
  writeFileSync(join(project, '.gateproof.yaml'), recursive);
  scan('BLOCKED', 'block.text');
}

if (import.meta.main) {
  const cli = process.argv[2];
  assert(process.argv.length === 3 && cli && isAbsolute(cli), 'Provide an absolute path to a trusted GateProof binary');
  checkConfig(example('vet.yaml'));
  const checkout = realpathSync(fileURLToPath(new URL('../../../', import.meta.url)));
  const temp = realpathSync(tmpdir());
  assert(!(temp + sep).startsWith(checkout + sep), 'Choose a temporary directory outside the checkout');
  const root = mkdtempSync(join(temp, 'gateproof-guide-'));
  try {
    experiment(root, cli, trustedGo(process.env.PATH.split(delimiter), checkout));
  } finally {
    rmSync(root, { force: true, recursive: true });
  }
}
