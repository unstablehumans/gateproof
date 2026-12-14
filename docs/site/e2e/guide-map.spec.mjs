import { test, expect } from '@playwright/test';
import { groups, guidePath } from '../src/navigation.mjs';

for (const lang of ['en', 'ru']) {
  test('every ' + lang + ' guide has static local navigation before scripts load', async ({ browser, baseURL }) => {
    const page = await browser.newPage({ baseURL, javaScriptEnabled: false });
    const paths = groups.flatMap(group => group.pages.map(item => guidePath(lang, item.path)));
    for (const path of paths) {
      await page.goto(path);
      const menu = page.getByRole('navigation', { name: lang === 'en' ? 'Guides' : 'Руководства', exact: true });
      await expect(menu).toBeVisible();
      await expect(menu.locator('[aria-current="page"]')).toHaveAttribute('href', path);
      expect(await menu.locator('a').evaluateAll(links => links.map(link => link.getAttribute('href')))).toEqual(paths);
      await expect(page.locator('[data-pagefind-body] nav[aria-label]')).toHaveCount(0);
    }
    await page.close();
  });
}
