import { AxeBuilder } from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { follow } from './article.mjs';

const homes = { en: '/', ru: '/ru/' };

async function checkHeading(page, id) {
  const heading = page.locator(`article #${id}`);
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
  expect(violations.map(v => [v.id, v.nodes.map(n => n.target)])).toEqual([]);
}

for (const [lang, home] of Object.entries(homes)) {
  const other = lang === 'en' ? 'ru' : 'en';
  const reports = home + 'reports/';
  for (const width of [320, 1280]) {
    for (const theme of ['light', 'dark']) {
      test(`read ${lang} reports in ${theme} at ${width}px`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 850 });
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
        await page.goto(home + '#report');
        const root = page.locator('html');
        await expect(root).toHaveAttribute('data-has-hydrated', 'true');
        await checkHeading(page, 'report');
        const articleLink = href => page.locator(`article a[href="${href}"]`).first();
        await follow(page, articleLink(reports + '#saved'), reports + '#saved');
        await checkHeading(page, 'saved');

        for (const id of ['example', 'verdicts', 'investigate', 'resources', 'metrics']) {
          if (width === 320) await page.locator('.theme-doc-toc-mobile summary').press('Enter');
          const link = page.locator(`.table-of-contents a[href="#${id}"]:visible`);
          await follow(page, link, reports + '#' + id);
          await checkHeading(page, id);
          if (id === 'resources') {
            await page.screenshot({ path: info.outputPath(`resources-${lang}-${theme}-${width}.png`) });
          }
          if (width === 320) await expect(page.locator('article #' + id)).toBeFocused();
        }

        await page.reload();
        await expect(root).toHaveAttribute('data-has-hydrated', 'true');
        await expect(root).toHaveAttribute('lang', lang);
        await expect(root).toHaveAttribute('data-theme', theme);
        await checkHeading(page, 'metrics');
        await page.screenshot({ path: info.outputPath(`reports-${lang}-${theme}-${width}.png`) });
        await checkLayout(page);
        const fractions = page.locator('article code').filter({ hasText: /^\d+\/\d+ =/ });
        await expect(fractions).toHaveCount(7);
        expect(await fractions.evaluateAll(nodes => nodes.every(el => el.getClientRects().length === 1))).toBe(true);

        await follow(page, page.locator(`a[hreflang="${other}"]`), homes[other] + 'reports/#metrics');
        await expect(root).toHaveAttribute('lang', other);
        await checkHeading(page, 'metrics');
        const scenario = homes[other] + 'catalog/#qlt-001';
        await follow(page, articleLink(scenario), scenario);
        await checkHeading(page, 'qlt-001');
        await expect(page.locator('article #qlt-001')).toContainText('QLT-001');
      });
    }
  }
}
