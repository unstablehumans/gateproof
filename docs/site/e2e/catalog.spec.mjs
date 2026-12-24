import { AxeBuilder } from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { follow } from './article.mjs';

const locales = {
  en: { home: '/', guides: 'Guides', open: 'Open guides', search: 'Search documentation' },
  ru: { home: '/ru/', guides: 'Руководства', open: 'Открыть руководства', search: 'Поиск по документации' },
};

async function expectEntry(page, lang) {
  await expect(page.locator('html')).toHaveAttribute('lang', lang);
  await expect(page.locator('html')).toHaveAttribute('data-has-hydrated', 'true');
  const heading = page.locator('article #leak-002');
  await expect(heading).toContainText('LEAK-002');
  await expect(heading).toBeInViewport({ ratio: 0.95 });
  await expect.poll(() => heading.evaluate(el =>
    el.getBoundingClientRect().top >= document.querySelector('header.navbar').getBoundingClientRect().bottom
  )).toBe(true);
}

async function checkLayout(page) {
  const overflow = await page.locator('html, article, article :is(pre, p, li, dd, table)').evaluateAll(nodes =>
    nodes.filter(el => el.scrollWidth > el.clientWidth).map(el => [el.tagName, el.textContent.slice(0, 80)]));
  expect.soft(overflow).toEqual([]);
  // Inline paths and tokens may extend into a sidebar without widening the whole page.
  const clipped = await page.locator('article .markdown').evaluate(article => {
    const { left, right } = article.getBoundingClientRect();
    return [...article.querySelectorAll('code')].filter(el =>
      [...el.getClientRects()].some(rect => rect.left < left - 1 || rect.right > right + 1)
    ).map(el => el.textContent);
  });
  expect.soft(clipped).toEqual([]);
  const { violations } = await new AxeBuilder({ page })
    .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze();
  expect(violations.map(v => [v.id, v.nodes.map(n => n.target)])).toEqual([]);
}

for (const [lang, words] of Object.entries(locales)) {
  const other = lang === 'en' ? 'ru' : 'en';
  const catalog = words.home + 'catalog/';
  const entry = catalog + '#leak-002';

  test(`search for LEAK-002 and return to selection in ${lang}`, async ({ page }) => {
    await page.goto(words.home);
    await expect(page.locator('html')).toHaveAttribute('data-has-hydrated', 'true');
    await page.getByRole('button', { name: words.search }).press('Enter');
    const dialog = page.getByRole('dialog', { name: words.search });
    await dialog.getByRole('searchbox').fill('LEAK-002');
    await follow(page, dialog.locator(`a[href="${entry}"]`), entry);
    await expectEntry(page, lang);
    const selection = words.home + 'assessment/#selection';
    await follow(page, page.locator(`article a[href="${selection}"]`).first(), selection);
    await expect(page.locator('#selection')).toBeInViewport();
  });

  for (const width of [320, 1280]) {
    for (const theme of ['light', 'dark']) {
      test(`browse the ${lang} scenario catalog in ${theme} at ${width}px`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 850 });
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
        await page.goto(words.home);
        await expect(page.locator('html')).toHaveAttribute('data-has-hydrated', 'true');
        if (width === 320) await page.getByRole('button', { name: words.open }).press('Enter');
        const menu = page.getByRole(width === 320 ? 'dialog' : 'navigation', { name: words.guides });
        await follow(page, menu.locator(`a[href="${catalog}"]`), catalog);
        if (width === 320) await page.locator('.theme-doc-toc-mobile summary').press('Enter');
        await follow(page, page.locator('.table-of-contents a[href="#cat-leak"]:visible'), catalog + '#cat-leak');
        await expect(page.locator('#cat-leak')).toBeInViewport();
        if (width === 320) {
          await expect(page.locator('.theme-doc-toc-mobile')).toHaveJSProperty('open', false);
          await expect(page.locator('#cat-leak')).toBeFocused();
        }

        await page.goto(catalog + '#crypto-002');
        await expect(page.locator('html')).toHaveAttribute('data-has-hydrated', 'true');
        await expect(page.locator('article #crypto-002')).toBeInViewport();
        const prefix = lang === 'en' ? 'Diagnostic prefix' : 'Начало диагностики';
        await expect(page.locator('article p').filter({ hasText: 'internal/gateproof/crypto002/defect.go' }))
          .toContainText(prefix + ' "G502: Blocklisted import crypto/des"');
        await page.screenshot({ path: info.outputPath(`diagnostic-${lang}-${theme}-${width}.png`) });

        await page.goto(entry);
        await expectEntry(page, lang);
        await page.reload();
        await expectEntry(page, lang);
        await expect(page.locator('html')).toHaveAttribute('data-theme', theme);
        await page.screenshot({ path: info.outputPath(`catalog-${lang}-${theme}-${width}.png`) });
        await checkLayout(page);

        // Docusaurus can briefly drop the document class during hydration.
        const shift = await page.locator('#leak-002').evaluate(heading => {
          const classes = document.documentElement.classList;
          const offset = () => heading.getBoundingClientRect().top + window.scrollY;
          const before = offset();
          classes.remove('docs-doc-id-catalog');
          const delta = offset() - before;
          classes.add('docs-doc-id-catalog');
          return delta;
        });
        expect(shift).toBe(0);

        const home = locales[other].home;
        await follow(page, page.locator(`a[hreflang="${other}"]`), home + 'catalog/#leak-002');
        await expectEntry(page, other);
        const gates = home + 'gates/';
        await follow(page, page.locator(`article a[href^="${gates}"]`).first(), url => url.pathname === gates);
      });
    }
  }
}
