import { AxeBuilder } from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { follow } from './article.mjs';

const homes = { en: '/', ru: '/ru/' };
const guides = [
  { name: 'ci', sections: ['job', 'threshold', 'exit-codes'], capture: 'threshold' },
  { name: 'safety', sections: ['host', 'source', 'privacy'], capture: 'host' },
  {
    name: 'troubleshooting', entry: '#source',
    sections: ['source', 'setup', 'baseline', 'execution', 'results', 'faq', 'glossary'],
    capture: 'baseline',
  },
];

async function checkHeading(page, id) {
  const heading = page.locator(`article h2#${id}`);
  await expect(heading).toBeInViewport({ ratio: 0.95 });
  await expect.poll(() => heading.evaluate(el =>
    el.getBoundingClientRect().top >= document.querySelector('header.navbar').getBoundingClientRect().bottom
  )).toBe(true);
}

async function checkLayout(page) {
  const overflow = await page.locator('html, article, article :is(pre, p, li, dd, table)').evaluateAll(nodes =>
    nodes.filter(el => el.scrollWidth > el.clientWidth).map(el => [el.tagName, el.textContent.slice(0, 80)]));
  expect.soft(overflow).toEqual([]);
  const { violations } = await new AxeBuilder({ page })
    .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze();
  expect.soft(violations.map(v => [v.id, v.nodes.map(n => n.target)])).toEqual([]);
}

for (const [lang, home] of Object.entries(homes)) {
  const other = lang === 'en' ? 'ru' : 'en';
  for (const width of [320, 1280]) {
    for (const theme of ['light', 'dark']) {
      test(`follow ${lang} CI, safety and recovery guides in ${theme} at ${width}px`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 850 });
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
        await page.goto(home);
        const root = page.locator('html');
        await expect(root).toHaveAttribute('data-has-hydrated', 'true');

        for (const { name, entry = '', sections, capture } of guides) {
          const route = home + name + '/';
          const href = route + entry;
          await follow(page, page.locator(`article a[href="${href}"]`).first(), href);
          await expect(root).toHaveAttribute('lang', lang);
          await expect(root).toHaveAttribute('data-theme', theme);
          // A client-side route can change before its article and outline mount.
          await expect(page.locator('article h2#' + sections[0])).toBeVisible();
          if (entry) await checkHeading(page, entry.slice(1));

          for (const id of sections) {
            if (width === 320) await page.locator('.theme-doc-toc-mobile summary').press('Enter');
            const link = page.locator(`.table-of-contents a[href="#${id}"]:visible`);
            await follow(page, link, route + '#' + id);
            await checkHeading(page, id);
            if (width === 320) await expect(page.locator('article #' + id)).toBeFocused();
            if (id === capture) {
              await page.screenshot({ path: info.outputPath(`${name}-${lang}-${theme}-${width}.png`) });
              await checkLayout(page);
            }
          }
        }

        await follow(page, page.locator(`a[hreflang="${other}"]`), homes[other] + 'troubleshooting/#glossary');
        await expect(root).toHaveAttribute('lang', other);
        await checkHeading(page, 'glossary');
      });
    }
  }
}
