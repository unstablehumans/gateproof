import { constants, globSync, lstatSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { fromMarkdown } from 'mdast-util-from-markdown';
import { parseDocument } from 'yaml';

const english = 'docs';
const russian = 'i18n/ru/docusaurus-plugin-content-docs/current';
const template = '../developer/product-page-template.md';

function* blocks(node, page) {
  // CommonMark treats HTML and adjacent Markdown as one opaque node.
  // Docusaurus can still turn fences inside that node into copyable code.
  if (node.type === 'html') {
    const at = page + ':' + node.position.start.line;
    if (/<pre\b/i.test(node.value)) throw new Error(at + ': use fenced examples instead of raw pre');
    if (/^\s*(?:```|~~~)/m.test(node.value)) {
      throw new Error(at + ': separate examples from HTML or JSX with blank lines');
    }
  }
  if (node.type === 'code') yield node;
  for (const child of node.children ?? []) yield* blocks(child, page);
}

function readText(path) {
  return readFileSync(path, {
    encoding: 'utf8',
    flag: constants.O_RDONLY | constants.O_NOFOLLOW,
  }).replace(/\r\n?/g, '\n');
}

function verifyBlock(root, block, location) {
  const { lang, meta, value } = block;
  const name = /^example=([a-zA-Z0-9][a-zA-Z0-9_-]*)$/.exec(meta)?.[1];
  if (!lang || !/^[a-zA-Z0-9][a-zA-Z0-9_-]*$/.test(lang) || !name) {
    throw new Error(`${location}: expected language and example=name with safe identifiers`);
  }

  const file = `${name}.${lang}.txt`;
  const label = `${location}: ${file}`;
  const dir = join(root, 'examples');
  const path = join(dir, file);
  if (!lstatSync(dir, { throwIfNoEntry: false })?.isDirectory() ||
      !lstatSync(path, { throwIfNoEntry: false })?.isFile()) {
    throw new Error(`${label}: missing regular fixture or symlink in path`);
  }
  // The Markdown parser already removed the newline before the closing fence.
  const expected = readText(path).replace(/\n$/, '');
  if (!expected.trim()) throw new Error(`${label}: blank example`);
  if (expected !== value) throw new Error(`${label}: block differs from fixture`);

  // Parser errors may quote the input. Only report the file and format.
  try {
    if (lang.toLowerCase() === 'json') JSON.parse(value);
    if (/^ya?ml$/i.test(lang) && parseDocument(value).errors.length) throw new Error();
  } catch {
    throw new Error(`${label}: invalid ${lang} syntax`);
  }
  return file;
}

function references(root, page) {
  const tree = fromMarkdown(readText(join(root, page)));
  return Array.from(blocks(tree, page), block => {
    const location = `${page}:${block.position.start.line}`;
    return { location, file: verifyBlock(root, block, location) };
  });
}

export function checkExamples(root = '.') {
  const pages = dir => new Set(globSync('**/*.{md,mdx}', { cwd: join(root, dir) }));
  const en = pages(english);
  const ru = pages(russian);
  for (const file of en.union(ru)) {
    if (!en.has(file) || !ru.has(file)) {
      throw new Error(`${file}: missing ${en.has(file) ? 'Russian' : 'English'} page`);
    }
    const original = references(root, join(english, file));
    const translated = references(root, join(russian, file));
    for (let i = 0; i < Math.max(original.length, translated.length); i++) {
      const a = original[i];
      const b = translated[i];
      if (a?.file !== b?.file) {
        const ref = item => item ? `${item.location} ${item.file}` : 'missing';
        throw new Error(`${file}: example ${i + 1} differs in EN (${ref(a)}) and RU (${ref(b)})`);
      }
    }
  }
  if (!references(root, template).length) throw new Error(`${template}: missing example`);
}

if (import.meta.main) {
  try {
    checkExamples();
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
