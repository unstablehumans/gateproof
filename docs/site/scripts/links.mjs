import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { join, relative } from 'node:path';
import { load } from 'cheerio';
import GithubSlugger from 'github-slugger';
import { fromMarkdown } from 'mdast-util-from-markdown';
import { toString } from 'mdast-util-to-string';
import { checkParity } from './parity.mjs';

const readme = 'https://github.com/unstablehumans/gateproof/blob/main/README.md';

function readmeAnchors(path) {
  const slugger = new GithubSlugger();
  const { children } = fromMarkdown(readFileSync(path, 'utf8'));
  return new Set(children.filter(n => n.type === 'heading').map(n => slugger.slug(toString(n))));
}

function checkArticle($, file, article) {
  const { lang, counterpart, sections } = article;
  assert.equal($('html').attr('lang'), lang, `${file}: expected lang=${lang}`);
  const other = lang === 'en' ? 'ru' : 'en';
  const links = $(`a[hreflang="${other}"]`);
  assert(links.length, `${file}: missing hreflang=${other} link to ${counterpart}`);
  for (const a of links) {
    const href = $(a).attr('href');
    assert.equal(href, counterpart, `${file}: hreflang=${other} points to ${href}, expected ${counterpart}`);
  }
  const targets = new Set($('[id]').map((_, el) => el.attribs.id).get());
  for (const id of sections) assert(targets.has(id), `${file}: missing section #${id}`);
}

function* destinations($, file) {
  for (const el of $('[href], [src], [poster], [srcset]')) {
    const { href, src, poster, srcset, rel } = el.attribs;
    // Error pages have generated SEO metadata pointing to 404.html/.
    if (file.endsWith('/404.html') && (rel === 'canonical' || rel === 'alternate')) continue;
    for (const target of [href, src, poster]) {
      if (target != null) yield { target, anchor: el.name === 'a' };
    }
    if (srcset) {
      for (const item of srcset.split(/,\s+/)) {
        yield { target: item.trim().split(/\s+/)[0] };
      }
    }
  }
}

export function checkLinks(root = '.', markdown = join(root, '../../README.md'), packaged = false) {
  const articles = checkParity(root);
  const headings = readmeAnchors(markdown);
  const build = join(root, packaged ? 'build-package' : 'build');
  const prefix = packaged ? '/docs' : '';
  const files = new Set();
  const pages = new Map();
  for (const entry of readdirSync(build, { recursive: true, withFileTypes: true })) {
    if (!entry.isFile()) continue;
    const path = join(entry.parentPath, entry.name);
    const file = prefix + '/' + relative(build, path);
    files.add(file);
    if (file.endsWith('.html')) pages.set(file, load(readFileSync(path, 'utf8')));
  }
  for (const [route, article] of articles) {
    const file = prefix + route + 'index.html';
    assert(pages.has(file), `Missing generated page ${file}`);
    checkArticle(pages.get(file), file, { ...article, counterpart: prefix + article.counterpart });
  }

  for (const [file, $] of pages) {
    const base = new URL(file.replace(/index\.html$/, ''), 'http://localhost');
    for (const { target, anchor } of destinations($, file)) {
      const error = `${file} → ${target}`;
      assert(URL.canParse(target, base), `${error}: invalid URL`);
      const url = new URL(target, base);
      let path, id;
      try {
        path = decodeURIComponent(url.pathname);
        id = decodeURIComponent(url.hash.slice(1));
      } catch {
        assert.fail(`${error}: malformed URL encoding`);
      }
      if (anchor && url.origin + url.pathname === readme) {
        assert(headings.has(id), `${error}: missing README section`);
        continue;
      }
      if (url.origin !== base.origin) {
        assert(anchor || url.protocol === 'data:', `${error}: external asset`);
        continue;
      }

      const destination = path.endsWith('/') ? path + 'index.html' : path;
      assert(files.has(destination), `${error}: file not found`);
      if (id && pages.has(destination)) {
        const page = pages.get(destination);
        assert(page('[id]').toArray().some(node => node.attribs.id === id), `${error}: missing fragment`);
      }
    }
  }
}

if (import.meta.main) checkLinks('.', undefined, process.argv.includes('--package'));
