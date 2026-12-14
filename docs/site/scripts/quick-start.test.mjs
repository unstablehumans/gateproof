import assert from 'node:assert/strict';
import { mkdirSync, realpathSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';
import { checkConfig, checkReport, checkSource, trustedGo } from './quick-start.mjs';

test('only the reviewed root go vet gate is accepted as input', () => {
  const yaml = readFileSync('examples/quick-vet.yaml.txt', 'utf8');
  checkConfig(yaml);
  for (const change of [
    yaml.replace('executable: go', 'executable: sh'),
    yaml.replace('[vet, .]', '[test, ./...]'),
    yaml.replace('[vet, .]', '[vet, -vettool=other, .]'),
    yaml.replace('blocking: {exit_codes: [1]}', 'blocking: {exit_codes: [2]}'),
    yaml + '  - name: extra\n    executable: other\n',
  ]) assert.throws(() => checkConfig(change), /go vet/);
});

function gate(failed) {
  return {
    name: 'vet', executable: 'go', successful: !failed, blocking: failed,
    exit_code: failed ? 1 : 0, findings: failed ? 1 : 0,
  };
}

function report(verdict) {
  const stopped = verdict === 'BASELINE_FAILED';
  const blocked = verdict === 'BLOCKED';
  return {
    state: stopped ? verdict : 'COMPLETED', incomplete: stopped,
    selection: { profile: 'custom', scenarios: 1, inventory: [{ id: 'QLT-001' }] },
    baseline: [gate(stopped)],
    scenarios: stopped ? [] : [{
      id: 'QLT-001', verdict, incomplete: false, validation: { defect_present: true },
      gates: [{ ...gate(blocked), verdict }],
      evidence: blocked ? [{
        gate_name: 'vet', source: 'go', file: 'internal/gateproof/qlt001/unreachable.go',
        line: 9, rule: 'unreachable code', message: 'matched',
      }] : [],
    }],
  };
}

for (const verdict of ['MISSED', 'BLOCKED', 'BASELINE_FAILED']) {
  test(`accepts ${verdict} only with the expected baseline and selection`, () => {
    checkReport(report(verdict), verdict);
    for (const change of [
      { baseline: [] }, { baseline: [gate(verdict !== 'BASELINE_FAILED')] },
      { selection: { ...report(verdict).selection, scenarios: 2 } },
      { selection: { ...report(verdict).selection, inventory: [{ id: 'QLT-002' }] } },
      { state: 'FAILED' },
    ]) assert.throws(() => checkReport({ ...report(verdict), ...change }, verdict));
  });
}

test('a failed baseline cannot contain a scenario result', () => {
  const failed = report('BASELINE_FAILED');
  failed.scenarios = report('MISSED').scenarios;
  assert.throws(() => checkReport(failed, 'BASELINE_FAILED'));
});

for (const verdict of ['MISSED', 'BLOCKED']) {
  test(`rejects missing, extra, invalid or misclassified results for ${verdict}`, () => {
    for (const change of [
      r => r.scenarios.pop(),
      r => r.scenarios.push(r.scenarios[0]),
      r => r.scenarios[0].id = 'QLT-002',
      r => r.scenarios[0].verdict = 'ERROR',
      r => r.scenarios[0].validation.defect_present = false,
      r => r.scenarios[0].incomplete = true,
      r => r.scenarios[0].gates[0].verdict = 'INCONCLUSIVE',
      r => r.scenarios[0].gates[0].exit_code = 2,
      r => r.scenarios[0].evidence = report(verdict === 'MISSED' ? 'BLOCKED' : 'MISSED').scenarios[0].evidence,
    ]) {
      const result = report(verdict);
      change(result);
      assert.throws(() => checkReport(result, verdict));
    }
  });
}

test('a blocking exit with unrelated evidence cannot prove detection', () => {
  for (const change of [
    { file: 'hello.go' }, { gate_name: 'other' }, { source: 'other' },
    { rule: 'unrelated error' }, { message: 'not matched' }, { line: 0 }, { line: 10 },
  ]) {
    const result = report('BLOCKED');
    Object.assign(result.scenarios[0].evidence[0], change);
    assert.throws(() => checkReport(result, 'BLOCKED'));
  }
});

test('detects changed, missing and injected files in the original project', t => {
  const cwd = mkdtempSync(join(tmpdir(), 'quick-source-'));
  t.after(() => rmSync(cwd, { recursive: true, force: true }));
  const files = { 'hello.go': 'package hello\n' };
  assert.throws(() => checkSource(cwd, files));
  writeFileSync(join(cwd, 'hello.go'), 'package changed\n');
  assert.throws(() => checkSource(cwd, files));
  writeFileSync(join(cwd, 'hello.go'), files['hello.go']);
  checkSource(cwd, files);
  writeFileSync(join(cwd, 'extra.go'), files['hello.go']);
  assert.throws(() => checkSource(cwd, files));
});

test('the verifier ignores package-manager binaries and checkout paths', () => {
  const dir = mkdtempSync(join(realpathSync(tmpdir()), 'go-path-'));
  try {
    for (const bin of ['checkout', 'node_modules/.bin', 'trusted']) {
      mkdirSync(join(dir, bin), { recursive: true });
      writeFileSync(join(dir, bin, 'go'), '');
    }
    const paths = ['checkout', 'node_modules/.bin', 'trusted'].map(bin => join(dir, bin));
    assert.equal(trustedGo(paths, paths[0]), join(paths[2], 'go'));
    assert.throws(() => trustedGo(paths.slice(0, 2), paths[0]), /Install Go/);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
});
