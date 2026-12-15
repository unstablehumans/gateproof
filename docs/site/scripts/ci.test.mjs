import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { groups } from '../src/navigation.mjs';

const read = path => readFileSync(path, 'utf8');

test('the standalone CI shell hands its status to scan and keeps JSON private', () => {
  const script = read('examples/ci-job.sh.txt').trim().replaceAll('\\\n  ', '');
  const lines = script.split('\n');
  assert.deepEqual(lines.slice(0, -1), ['set -eu', 'umask 077', 'mkdir "$REPORT_DIR"', 'gateproof validate >&2']);
  assert.equal(lines.at(-1), 'exec gateproof scan --profile custom --include-id QLT-001 --include-id QLT-002 ' +
    '--min-prevention-rate 50 --format json > "$REPORT_DIR/report.json"');
});

for (const dir of ['docs', 'i18n/ru/docusaurus-plugin-content-docs/current']) {
  test(dir + ' shows exit precedence and threshold edge cases', () => {
    const page = read(dir + '/ci.md');
    for (const term of ['#job', '#threshold', '#exit-codes', 'example=ci-job', 'REPORT_DIR',
      'stderr', 'stdout', 'COMPLETED', '2/3', '67', 'NOT_APPLICABLE', 'BASELINE_FAILED',
      'minimum_percent', 'confirmed', 'incomplete', 'no_results', 'below', 'state',
      './reports.md#metrics', './troubleshooting.md#baseline', './safety.md']) {
      assert.ok(page.includes(term), term);
    }
    const exits = page.split('{#exit-codes}')[1];
    const [priority] = exits.split('- **');
    assert.match(priority, /stdout.*stderr.*\x604\x60/s);
    assert.match(priority, dir === 'docs' ? /redirection/ : /перенаправлен/);
    assert.match(page, dir === 'docs' ? /previous attempt/ : /предыдущей попытки/);
    const codes = [...exits.matchAll(/^- \*\*\x60(\d+)\x60\*\*/gm)].map(match => Number(match[1]));
    assert.deepEqual(codes, [2, 3, 130, 4, 1, 0]);
  });

  test(dir + ' connects CI, safe execution and recovery to reader tasks', () => {
    const index = read(dir + '/index.md');
    for (const name of ['ci', 'safety', 'troubleshooting']) {
      assert.ok(groups.flatMap(group => group.pages).some(page => page.path === '/' + name + '/'));
      assert.ok(index.includes('./' + name + '.md)'));
    }
    for (const id of ['faq', 'glossary']) assert.ok(index.includes('./troubleshooting.md#' + id));
    assert.ok(read(dir + '/cli.md').includes('./ci.md#exit-codes'));
    assert.ok(read(dir + '/reports.md').includes('./ci.md#threshold'));
  });
}
