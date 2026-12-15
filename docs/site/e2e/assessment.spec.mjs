import { expect, test } from '@playwright/test';
import { checkArticle, follow } from './article.mjs';

const locales = {
  en: { home: '/', search: 'Search documentation' },
  ru: { home: '/ru/', search: 'Поиск по документации' },
};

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

        await page.getByRole('tab', { name: 'CLI' }).first().press('Enter');
        await checkArticle(page, info, 'assessment-cli', lang, theme, width,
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
