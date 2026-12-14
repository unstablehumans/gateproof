import { AxeBuilder } from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

for (const [lang, url] of [['en', '/'], ['ru', '/ru/']]) {
  test(`static ${lang} article loads and reloads without external services`, async ({ page, baseURL }) => {
    const failures = [];
    page.on('pageerror', e => failures.push(e.message));
    page.on('response', r => { if (r.status() >= 400) failures.push(r.url()); });
    await page.route('**/*', route => {
      if (new URL(route.request().url()).origin === new URL(baseURL).origin) return route.continue();
      failures.push(route.request().url());
      return route.abort();
    });
    await page.goto(url);
    await expect(page.locator('html')).toHaveAttribute('lang', lang);
    await expect(page.locator('main h1')).toBeVisible();
    await page.reload();
    await expect(page.locator('html[data-has-hydrated="true"]')).toBeAttached();
    await expect(page.locator('main h1')).toBeVisible();
    expect(failures).toEqual([]);
  });
}


const labels = {
  en: { docs: 'Documentation', dark: 'Dark theme', outline: 'On this page', skip: 'Skip to main content' },
  ru: { docs: 'Документация', dark: 'Тёмная тема', outline: 'На этой странице', skip: 'Перейти к основному содержимому' },
};

for (const [lang, words] of Object.entries(labels)) {
  const url = lang === 'en' ? '/' : '/ru/';
  const other = lang === 'en' ? 'ru' : 'en';

  test(`switch languages from ${lang} and back`, async ({ page }) => {
    await page.goto(url);
    for (const locale of [other, lang]) {
      await page.locator(`a[hreflang="${locale}"]`).click();
      await page.reload();
      await expect(page.locator('html')).toHaveAttribute('lang', locale);
      await expect(page.getByRole('navigation', { name: labels[locale].docs })).toBeVisible();
      await expect(page.getByText('gateproof report', { exact: true })).toBeVisible();
    }
  });

  for (const width of [320, 1280]) {
    for (const theme of ['light', 'dark']) {
      test(`read ${lang} ${theme} at ${width}px`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 850 });
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
        await page.goto(url);
        const root = page.locator('html');
        await expect(root).toHaveAttribute('data-has-hydrated', 'true');
        await expect(root).toHaveAttribute('data-theme', theme);
        await expect(page.locator('.docs-home[aria-current="page"]')).toBeVisible();
        const language = page.locator('a[hreflang]');
        const caption = width === 320 ? other.toUpperCase() : other === 'en' ? 'English' : 'Русский';
        await expect(language.getByText(caption, { exact: true })).toBeVisible();
        await expect(page.locator('main h1')).toBeVisible();
        expect(await root.evaluate(el => el.scrollWidth)).toBeLessThanOrEqual(width);
        const path = info.outputPath(`${lang}-${theme}-${width}.png`);
        await page.screenshot({ path, fullPage: true });
        const { violations } = await new AxeBuilder({ page })
          .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze();
        expect(violations.map(v => [v.id, v.nodes.map(n => n.target)])).toEqual([]);

        await page.keyboard.press('Tab');
        await expect(page.getByRole('link', { name: words.skip })).toBeFocused();
        await page.keyboard.press('Enter');
        await expect(page.locator('main')).toBeFocused();
        const button = page.getByRole('button', { name: words.dark });
        await button.focus();
        await page.keyboard.press('Space');
        await expect(button).toBeFocused();
        await expect(button).toHaveAttribute('aria-pressed', String(theme === 'light'));
        await expect(root).toHaveAttribute('data-theme', theme === 'dark' ? 'light' : 'dark');
        await expect(root).toHaveAttribute('lang', lang);
        if (width === 320) {
          const outline = page.getByText(words.outline, { exact: true });
          await outline.focus();
          await page.keyboard.press('Enter');
        }
        const target = page.locator('.table-of-contents a[href="#report"]:visible');
        await target.focus();
        await page.keyboard.press('Enter');
        await expect(page).toHaveURL(/#report$/);
        await page.reload();
        await expect(page.locator('#report')).toBeInViewport();
        await expect.poll(() => page.locator('#report').evaluate(el =>
          el.getBoundingClientRect().top >= document.querySelector('header.navbar').getBoundingClientRect().bottom
        )).toBe(true);
      });
    }
  }
}
