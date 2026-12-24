import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { parse } from 'yaml';
import { blocks, fingerprint, insert, render, verify, checkWorkflow } from './catalog.mjs';

const row = {
  id: 'QLT-001', version: '1.0.0', category: 'QLT', severity: 'low', optional: false,
  cwe: '', language: 'go', description: '<script>alert(1)</script> {bad} [link](javascript:bad)',
  applicability: 'Example', files: ['internal/check.go'], messages: ['value: '],
  rules: [], diagnostics: [], recommendations: 'Use `vet` & [verify].',
};
const fixture = 'Intro\n\n{/* catalog:start */}\n\n{/* catalog:end */}\n\nAfter\n';

test('replacement keeps authored notes intact and rejects ambiguous boundaries', () => {
  const output = insert(fixture, 'facts');
  assert.equal(blocks(output).facts, 'facts');
  assert.equal(insert(output, 'facts'), output);
  assert.match(output, /^Intro.*After\n$/s);
  for (const broken of ['', fixture + fixture, fixture.replace('catalog:end', 'catalog:wrong')]) {
    assert.throws(() => insert(broken, 'facts'), /marker/);
  }
});

test('catalog text stays inert and message boundaries stay visible', () => {
  const md = render('en', '1.0.0', [row], [row.id]);
  assert.doesNotMatch(md, /<script>|\{bad\}|\[link\]|`vet`/);
  assert.match(md, /"value: "/);
  assert.match(md, /\{#qlt-001\}/);
  assert.throws(() => render('en', '1.0.0', [{...row, rules: ['`bad`']}], [row.id]));
  assert.throws(() => render('en', '1.0.0', [row], ['QLT-001', 'QLT-002']), /inventory/);
  assert.throws(() => render('en', '1.0.0', [row, row], ['QLT-001']), /inventory/);
});

test('Docs CI checks every catalog input on PRs and main pushes', () => {
  const workflow = parse(readFileSync('../../.github/workflows/docs-ci.yml', 'utf8'));
  const { paths } = fingerprint();
  checkWorkflow(workflow, paths);
  for (const event of ['push', 'pull_request']) {
    const candidate = structuredClone(workflow);
    candidate.on[event].paths = ['docs/site/**'];
    assert.throws(() => checkWorkflow(candidate, paths), /catalog/);
  }
});

test('published catalog matches source inputs and generated facts', () => {
  const state = fingerprint();
  verify(state);
  assert.throws(() => verify({...state, hash: 'changed'}), /catalog/);
  assert.throws(() => verify(state, text => text.replace('QLT-001 {#qlt-001}', 'Changed {#qlt-001}')), /catalog/);
});

test('render refuses missing, empty and unsafe field and category translations', () => {
  for (const lang of ['en', 'ru']) {
    const labels = JSON.parse(readFileSync('scripts/catalog-' + lang + '.json', 'utf8'));
    for (const bad of [undefined, ' ', 'one\ntwo', '{1+2}', '<Component />', 42]) {
      for (const key of Object.keys(labels)) {
        const changed = { ...labels, [key]: bad };
        assert.throws(() => render(lang, '1.0.0', [row], [row.id], changed), /label/);
      }
      const changed = { ...labels, categories: { QLT: bad } };
      assert.throws(() => render(lang, '1.0.0', [row], [row.id], changed), /label/);
    }
  }
});
