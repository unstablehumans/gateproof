import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { parse } from 'yaml';

const read = path => readFileSync(path, 'utf8');
const cases = [
  ['vet', 'text', 'stderr'], ['test', 'go-test', 'stdout'],
  ['lint', 'golangci-lint', 'stdout'], ['leaks', 'gitleaks', {file: 'leaks.json'}],
  ['sarif', 'sarif', {file: 'findings.sarif'}], ['pattern', 'pattern', 'stderr'],
];
for (const [id, adapter, findings] of cases) {
  test('gate recipe selects a reviewed scenario and output for ' + adapter, () => {
    const config = parse(read('examples/gate-' + id + '.yaml.txt'));
    assert.deepEqual(config.selection, {profile: 'custom', include: {ids: [id === 'leaks' ? 'SECRET-001' : 'QLT-001']}});
    assert.equal(config.gates.length, 1);
    assert.partialDeepStrictEqual(config.gates[0], {
      adapter, findings, timeout: '5m', success: {exit_codes: [0]}, blocking: {exit_codes: [1]},
    });
  });
}

for (const dir of ['docs', 'i18n/ru/docusaurus-plugin-content-docs/current']) {
  test(dir + ' connects gate setup to the assessment and reference', () => {
    const gates = read(dir + '/gates.md');
    const index = read(dir + '/index.md');
    for (const page of ['gates', 'configuration']) assert.ok(index.includes('(./' + page + '.md)'));
    assert.ok(read(dir + '/assessment.md').includes('(./configuration.md)'));
    for (const page of ['quick-start', 'configuration', 'index']) assert.ok(gates.includes('(./' + page + '.md)'));
    for (const [id] of cases) {
      const section = gates.split('{#' + id + '}')[1]?.split('\n## ')[0];
      assert.ok(section?.includes('example=gate-' + id), id);
      assert.match(section, /BLOCKED|MISSED/);
    }
    assert.match(gates, /SECRET-001/);
    assert.match(gates, /QLT-001/);
    assert.match(gates, /gosec/);
    const retry = gates.split('{#retry}')[1].replace(/\s+/g, ' ');
    assert.match(retry, /separate disposable copy|отдельной временной копии/);
    assert.match(retry, /leaks\.json.*findings\.sarif/);
  });
}
