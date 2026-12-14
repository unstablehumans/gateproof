import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { groups, guidePath } from '../src/navigation.mjs';
import { checkParity } from './parity.mjs';

test('every navigation group contains guides', () => {
  assert(groups.length > 0, 'No navigation groups');
  for (const group of groups) {
    assert(group.pages.length > 0, `Empty navigation group: ${group.label}`);
  }
});

for (const locale of ['en', 'ru']) {
  test(`${locale} navigation links to every published guide exactly once`, () => {
    const articles = checkParity();
    const destinations = new Set();
    for (const { path } of groups.flatMap(group => group.pages)) {
      const destination = guidePath(locale, path);
      const original = articles.get(path);
      assert.equal(original?.lang, 'en', `Unknown guide: ${path}`);
      assert.equal(destination, locale === 'en' ? path : original.counterpart, `${locale} link for ${path}`);
      assert(!destinations.has(destination), `Duplicate navigation link: ${destination}`);
      destinations.add(destination);
    }
    for (const [path, article] of articles) {
      if (article.lang === locale) assert(destinations.has(path), `Missing navigation link: ${path}`);
    }
  });

  test(`${locale} group and guide labels are present and distinct`, () => {
    const messages = JSON.parse(readFileSync(`src/messages/${locale}.json`, 'utf8'));
    const labels = new Set();
    for (const { label } of groups.flatMap(group => [group, ...group.pages])) {
      const text = messages[label];
      assert(typeof text === 'string' && text.trim(), `Missing ${locale} label: ${label}`);
      const normalized = text.trim().replace(/\s+/g, ' ').toLocaleLowerCase(locale);
      assert(!labels.has(normalized), `Duplicate ${locale} label: ${text}`);
      labels.add(normalized);
    }
  });
}
