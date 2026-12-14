import assert from 'node:assert/strict';
import { globSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { fromMarkdown } from 'mdast-util-from-markdown';
import { toString } from 'mdast-util-to-string';
import { parse } from 'yaml';

function nonblank(value) {
  return typeof value === 'string' && value.trim().length > 0;
}

function readPage(path, label) {
  const source = readFileSync(path, 'utf8').replaceAll('\r\n', '\n');
  const match = /^---\n([\s\S]*?)\n---\n([\s\S]*)$/.exec(source);
  assert(match, `${label}: missing front matter`);
  const { id, title, slug } = parse(match[1]) ?? {};
  assert(nonblank(id), `${label}: missing id`);
  assert(nonblank(title), `${label}: missing title`);
  assert(nonblank(slug) && slug.startsWith('/'), `${label}: invalid route ${slug}`);
  const { children } = fromMarkdown(match[2]);
  const body = children.filter(node => node.type !== 'heading');
  assert(nonblank(toString(body, { includeHtml: false })), `${label}: empty body`);
  const sections = new Set();
  for (const node of children) {
    if (node.type !== 'heading') continue;
    const anchor = /\{#([^\s}]+)\}\s*$/.exec(toString(node))?.[1];
    if (!anchor) continue;
    assert(!sections.has(anchor), `${label}: duplicate section #${anchor}`);
    sections.add(anchor);
  }
  return { id, route: slug.replace(/\/?$/, '/'), sections };
}

function readLocale(root, lang, directory, routes) {
  const path = join(root, 'src/messages', lang + '.json');
  let messages;
  try {
    messages = JSON.parse(readFileSync(path, 'utf8'));
  } catch (error) {
    throw new Error(`${path}: ${error.message}`, { cause: error });
  }
  assert(messages && typeof messages === 'object' && !Array.isArray(messages), `${path}: expected message map`);
  const pages = new Map();
  const ids = new Map();
  const cwd = join(root, directory);
  for (const file of globSync('**/*.{md,mdx}', { cwd })) {
    const page = readPage(join(cwd, file), `${lang} ${file}`);
    assert(!ids.has(page.id), `${lang} ${file}: duplicate id ${page.id} with ${ids.get(page.id)}`);
    const route = lang === 'ru' ? '/ru' + page.route : page.route;
    assert(!routes.has(route), `${lang} ${file}: duplicate route ${route} with ${routes.get(route)}`);
    routes.set(route, `${lang} ${file}`);
    ids.set(page.id, file);
    pages.set(file, page);
  }
  return { pages, messages };
}

export function checkParity(root = '.') {
  const routes = new Map();
  const en = readLocale(root, 'en', 'docs', routes);
  const ru = readLocale(root, 'ru', 'i18n/ru/docusaurus-plugin-content-docs/current', routes);
  const keys = new Set([...Object.keys(en.messages), ...Object.keys(ru.messages)]);
  assert(keys.size, 'en/ru: no messages');
  const missing = [];
  for (const key of keys) {
    if (!nonblank(en.messages[key])) missing.push('en ' + key);
    if (!nonblank(ru.messages[key])) missing.push('ru ' + key);
  }
  assert(!missing.length, `Missing or blank messages: ${missing.join(', ')}`);

  const articles = new Map();
  for (const file of new Set([...en.pages.keys(), ...ru.pages.keys()])) {
    const a = en.pages.get(file);
    const b = ru.pages.get(file);
    assert(a && b, `en/ru ${file}: missing ${a ? 'ru' : 'en'} page`);
    assert.equal(a.id, b.id, `${file}: en id ${a.id}, ru id ${b.id}`);
    assert.equal(a.route, b.route, `${file}: en route ${a.route}, ru route ${b.route}`);
    assert.deepEqual(a.sections, b.sections,
      `${file}: en sections [${[...a.sections]}], ru sections [${[...b.sections]}]`);
    const russian = '/ru' + a.route;
    articles.set(a.route, { lang: 'en', counterpart: russian, sections: a.sections });
    articles.set(russian, { lang: 'ru', counterpart: a.route, sections: b.sections });
  }
  assert(articles.size, 'en/ru: no articles');
  return articles;
}

if (import.meta.main) checkParity();
