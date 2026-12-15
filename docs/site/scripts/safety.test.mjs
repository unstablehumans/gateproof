import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { fromMarkdown } from 'mdast-util-from-markdown';
import { toString } from 'mdast-util-to-string';

const locales = {
  en: {
    path: 'docs',
    host: [/stop/i, /trusted host/i, /natively/, /without container isolation/, /production/, /network/, /dependencies/],
    source: [/ignored/, /public/, /private/, /read-only/, /Effective settings/],
    privacy: [/Use my YAML/, /24 hours/, /Available until/, /Open JSON report/, /without upload/, /never expire/],
  },
  ru: {
    path: 'i18n/ru/docusaurus-plugin-content-docs/current',
    host: [/остановитесь/i, /доверенн\S* хост/i, /напрямую/, /без контейнерной изоляции/, /рабочей инфраструктуре/, /сет[ьи]/, /зависимост/],
    source: [/игнориру/, /публичн/, /приватн/, /только для чтения/, /Итоговые настройки/],
    privacy: [/Свой YAML/, /24 часа/, /Доступен до/, /Открыть JSON-отчёт/, /без отправки/, /без срока действия/],
  },
};

function links(node) {
  if (node.type === 'link') return [node.url];
  return node.children?.flatMap(links) ?? [];
}

function checkSection(page, anchor, patterns, destinations) {
  const { children } = fromMarkdown(readFileSync(page.path + '/safety.md', 'utf8'));
  const start = children.findIndex(node => node.type === 'heading' && node.depth === 2 &&
    toString(node).endsWith('{#' + anchor + '}'));
  assert.ok(start >= 0, 'Missing #' + anchor);
  const next = children.findIndex((node, i) => i > start && node.type === 'heading' && node.depth === 2);
  const section = children.slice(start + 1, next < 0 ? undefined : next);
  const text = toString(section).replace(/\s+/g, ' ');
  for (const pattern of [...page[anchor], ...patterns]) assert.match(text, pattern);
  const urls = section.flatMap(links);
  for (const url of destinations) assert.ok(urls.includes(url), 'Missing link to ' + url);
}

for (const [lang, page] of Object.entries(locales)) {
  test(lang + ': stop before unsafe native execution or external Go requests', () => {
    checkSection(page, 'host', [/CLI/, /Web/, /proxy\.golang\.org/], ['./ci.md']);
  });

  test(lang + ': review local files, Git access and the approved revision', () => {
    checkSection(page, 'source', [/\.env/, /HTTPS/, /--trust-remote/, /SHA/],
      ['./assessment.md#source', './troubleshooting.md#source']);
  });

  test(lang + ': distinguish server data from local files and protect both', () => {
    checkSection(page, 'privacy', [/JSON/, /HTML/, /gateproof report/], ['./reports.md#saved']);
  });
}
