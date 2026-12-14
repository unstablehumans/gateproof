import { AxeBuilder } from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

const locales = {
  en: { home: '/', search: 'Search documentation' },
  ru: { home: '/ru/', search: 'Поиск по документации' },
};

async function follow(page, link, destination) {
  await expect(link).toBeVisible();
  await link.focus();
  await expect(link).toBeFocused();
  await page.keyboard.press('Enter');
  await expect(page).toHaveURL(destination);
  await expect(page.locator('html[data-has-hydrated="true"]')).toBeAttached();
}

async function checkArticle(page, info, name, lang, theme, width, anchors) {
  const root = page.locator('html');
  await expect(root).toHaveAttribute('lang', lang);
  await expect(root).toHaveAttribute('data-theme', theme);
  for (const id of anchors) await expect(page.locator(`article #${id}`)).toBeVisible();
  const overflow = await page.locator('html, article pre, article table').evaluateAll(elements =>
    elements.filter(el => el.scrollWidth > el.clientWidth).map(el => [el.tagName, el.scrollWidth]));
  expect.soft(overflow).toEqual([]);
  // Keep the sticky navbar out of the middle of a full-page capture after a deep link.
  await page.evaluate(() => window.scrollTo({ top: 0, behavior: 'instant' }));
  await expect.poll(() => page.evaluate(() => window.scrollY)).toBe(0);
  await page.screenshot({ path: info.outputPath(`${name}-${lang}-${theme}-${width}.png`), fullPage: true });
  const { violations } = await new AxeBuilder({ page })
    .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze();
  expect.soft(violations.map(v => [v.id, v.nodes.map(n => n.target)])).toEqual([]);
}

for (const [lang, { home, search }] of Object.entries(locales)) {
  const other = lang === 'en' ? 'ru' : 'en';
  const workflow = `${home}assessment/`;
  const scan = `${home}cli/#scan`;

  test(`find --trust-remote in the ${lang} CLI reference`, async ({ page }) => {
    await page.goto(home);
    await expect(page.locator('html[data-has-hydrated="true"]')).toBeAttached();
    await page.getByRole('button', { name: search }).press('Enter');
    const dialog = page.getByRole('dialog', { name: search });
    await dialog.getByRole('searchbox').fill('--trust-remote');
    const hit = dialog.locator(`a[href^="${home}cli/"]`).first();
    await follow(page, hit, url => url.pathname === `${home}cli/`);
    await expect(page.locator('article')).toContainText('--trust-remote');
    await expect(page.locator('html')).toHaveAttribute('lang', lang);
  });

  for (const width of [320, 1280]) {
    for (const theme of ['light', 'dark']) {
      test(`navigate ${lang} assessments and CLI in ${theme} at ${width}px`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 850 });
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
        await page.goto(home);
        const link = href => page.locator(`article a[href="${href}"]`).first();
        await follow(page, link(workflow), workflow);
        await checkArticle(page, info, 'assessment', lang, theme, width,
          ['source', 'target', 'selection', 'run', 'stop']);

        await follow(page, link(scan), scan);
        await expect(page.locator('#scan')).toBeInViewport();
        await checkArticle(page, info, 'cli', lang, theme, width, ['scan']);
        await follow(page, page.locator(`a[hreflang="${other}"]`), `${locales[other].home}cli/#scan`);
        await expect(page.locator('#scan')).toBeInViewport();
        await follow(page, page.locator(`a[hreflang="${lang}"]`), scan);
        await follow(page, link(workflow), workflow);
        await expect(page.locator('article #stop')).toBeVisible();

        if (width === 320) await page.locator('.theme-doc-toc-mobile summary').press('Enter');
        await follow(page, page.locator('.table-of-contents a[href="#stop"]:visible'), workflow + '#stop');
        await follow(page, page.locator(`a[hreflang="${other}"]`), `${locales[other].home}assessment/#stop`);
        await expect(page.locator('#stop')).toBeInViewport();
      });
    }
  }
}
