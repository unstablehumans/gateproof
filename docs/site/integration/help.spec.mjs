import { expect, test } from '@playwright/test';

for (const [lang, home, other, search, unavailable] of [
  ['en', '/docs/', '/docs/ru/', 'Search documentation', /unavailable/],
  ['ru', '/docs/ru/', '/docs/', 'Поиск по документации', /недоступен/],
]) {
  for (const [width, colorScheme] of [[320, 'dark'], [1280, 'light']]) {
    test(`packaged ${lang} help at ${width}px`, async ({ page, context, baseURL }) => {
      const failures = [];
      context.on('weberror', e => failures.push(e.error().message));
      context.on('response', response => {
        if (!response.ok()) failures.push(response.url());
      });
      await context.route('**/*', route => {
        const url = new URL(route.request().url());
        if (url.origin === baseURL && !url.pathname.startsWith('/api/')) return route.continue();
        failures.push(url.href);
        return route.abort();
      });
      await page.addInitScript(locale => {
        if (location.pathname !== '/') return;
        localStorage.setItem('gateproof.locale', locale);
        localStorage.setItem('gateproof.docs.interface', 'cli');
      }, lang);
      await page.goto('/');
      const help = page.waitForEvent('popup');
      await page.locator(`header a[href="${home}"]`).press('Enter');
      const index = await help;
      await expect(index).toHaveURL(baseURL + home);
      await expect(index.locator('html')).toHaveAttribute('data-has-hydrated', 'true');
      await index.close();

      await page.locator('header a[href="#/assessment"]').press('Enter');
      await page.getByRole('button', { name: lang === 'en' ? 'Set up project' : 'Настроить проект' }).press('Enter');
      await page.locator('#source-ref').fill('private-draft');
      const route = 'assessment/?interface=web#source';
      const popup = page.waitForEvent('popup');
      await page.locator(`main a[href="${home + route}"]`).press('Enter');
      const docs = await popup;
      await expect(docs).toHaveURL(baseURL + home + route);
      expect(await docs.evaluate(() => [window.opener, document.referrer])).toEqual([null, '']);
      await docs.setViewportSize({ width, height: 800 });
      await docs.emulateMedia({ colorScheme, reducedMotion: 'reduce' });
      await docs.reload();
      await expect(docs.locator('html')).toHaveAttribute('data-has-hydrated', 'true');
      await expect(docs.locator('html')).toHaveAttribute('data-theme', colorScheme);
      await expect(docs.locator('#source')).toBeInViewport();
      await expect(docs.getByRole('tab', { name: 'Web' }).first()).toHaveAttribute('aria-selected', 'true');
      await docs.locator('a.docs-locale').press('Enter');
      await expect(docs).toHaveURL(baseURL + other + route);
      await expect(docs.locator('#source')).toBeInViewport();
      await expect(docs.locator('html')).toHaveAttribute('data-has-hydrated', 'true');
      await docs.locator('a.docs-locale').press('Enter');
      await expect(docs).toHaveURL(baseURL + home + route);
      await expect(docs.locator('html')).toHaveAttribute('data-has-hydrated', 'true');
      const trigger = docs.getByRole('button', { name: search });
      await docs.route('**/pagefind/segments.json', route => route.abort(), { times: 1 });
      await trigger.press('Enter');
      const dialog = docs.getByRole('dialog', { name: search });
      const field = dialog.getByRole('searchbox');
      await field.fill('JSON');
      await expect(dialog.getByRole('status')).toHaveText(unavailable);
      await field.press('Escape');
      await expect(trigger).toBeFocused();
      if (width === 320) await docs.locator('.guide-toggle').press('Enter');
      await docs.locator(`.guide-menu:visible a[href="${home}web-start/"]`).press('Enter');
      await expect(docs).toHaveURL(baseURL + home + 'web-start/');
      await expect(docs.locator('html')).toHaveAttribute('data-has-hydrated', 'true');
      const screenshot = docs.locator('article img').first();
      await screenshot.scrollIntoViewIfNeeded();
      await expect.poll(() => screenshot.evaluate(el => el.naturalWidth)).toBeGreaterThan(0);
      expect(await docs.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
      await trigger.press('Enter');
      await field.fill('QLT-001');
      await dialog.locator(`a[href^="${home}quick-start/"]`).first().press('Enter');
      await expect(docs.locator('article')).toContainText('QLT-001');
      await expect(docs.locator('html')).toHaveAttribute('lang', lang);
      await expect(page.locator('#source-ref')).toHaveValue('private-draft');
      expect(failures).toEqual([]);
    });
  }
}
