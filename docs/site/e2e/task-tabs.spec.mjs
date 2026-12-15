import { expect, test } from '@playwright/test';

const key = 'gateproof.docs.interface';

async function ready(page) {
  await expect(page.locator('html[data-has-hydrated="true"]')).toBeAttached();
}

async function checkSelection(page, name, count) {
  await expect(page.getByRole('tab', { name, selected: true })).toHaveCount(count);
  await expect(page.getByRole('tabpanel', { name })).toHaveCount(count);
  await expect(page.getByRole('tabpanel')).toHaveCount(count);
}

for (const home of ['/', '/ru/']) {
  test(home + ' indexes CLI instructions while Web is active', async ({ page }) => {
    await page.goto(home + 'assessment/');
    await ready(page);
    await checkSelection(page, 'Web', 5);
    await page.getByRole('button', { name: home === '/' ? 'Search documentation' : 'Поиск по документации' }).press('Enter');
    const dialog = page.getByRole('dialog');
    await dialog.getByRole('searchbox').fill('--trust-remote');
    await expect(dialog.getByRole('status')).toContainText(/Web.*CLI/);
    await expect(dialog.locator(`a[href^="${home}assessment/"]`).first()).toBeVisible();
  });

  test(home + ' remembers a keyboard choice across tasks, locales and reloads', async ({ page }) => {
    await page.setViewportSize({ width: 320, height: 740 });
    await page.goto(home + 'assessment/#selection');
    await ready(page);
    await checkSelection(page, 'Web', 5);
    const tabs = page.getByRole('tablist').nth(2);
    const web = tabs.getByRole('tab', { name: 'Web' });
    const cli = tabs.getByRole('tab', { name: 'CLI' });
    await web.press('ArrowRight');
    await expect(cli).toBeFocused();
    await expect(cli).toBeInViewport();
    await checkSelection(page, 'CLI', 5);
    await expect(page.getByText('--trust-remote', { exact: true })).toBeVisible();
    await page.goto(home + 'configuration/#validate');
    await checkSelection(page, 'CLI', 3);
    await expect(page.locator('#validate')).toBeInViewport();
    await page.goto(home + 'reports/#saved');
    await checkSelection(page, 'CLI', 3);
    const translated = (home === '/' ? '/ru/' : '/') + 'reports/#saved';
    const language = page.locator('a[hreflang]');
    await expect(language).toHaveAttribute('href', translated);
    await language.press('Enter');
    await expect(page).toHaveURL(translated);
    await expect(page.locator('html')).toHaveAttribute('lang', home === '/' ? 'ru' : 'en');
    await checkSelection(page, 'CLI', 3);
    await expect(page.locator('#saved')).toBeInViewport();
    await page.reload();
    await checkSelection(page, 'CLI', 3);
    await expect(page.locator('#saved')).toBeInViewport();
    await cli.press('Home');
    await expect(web).toBeFocused();
    await checkSelection(page, 'Web', 3);
  });

  test(home + ' contextual help shows Web without overwriting a CLI preference', async ({ page }) => {
    await page.goto(home);
    await page.evaluate(key => localStorage.setItem(key, 'cli'), key);
    await page.goto(home + 'assessment/?interface=web#target');
    await ready(page);
    await checkSelection(page, 'Web', 5);
    await expect(page.locator('#target')).toBeInViewport();
    expect(await page.evaluate(key => localStorage.getItem(key), key)).toBe('cli');
    await page.getByRole('tab', { name: 'CLI' }).nth(1).press('Enter');
    await checkSelection(page, 'CLI', 5);
    await page.reload();
    await checkSelection(page, 'CLI', 5);
    await expect(page.locator('#target')).toBeInViewport();
  });
}

for (const unavailable of [true, false]) {
  test('tabs remain usable when storage is ' + (unavailable ? 'blocked' : 'invalid'), async ({ page }) => {
    await page.addInitScript(({ key, unavailable }) => {
      if (unavailable) Object.defineProperty(window, 'localStorage', { get() { throw new Error('Denied'); } });
      else localStorage.setItem(key, 'unknown');
    }, { key, unavailable });
    await page.goto('/assessment/');
    await ready(page);
    await checkSelection(page, 'Web', 5);
    await page.getByRole('tab', { name: 'Web' }).first().press('End');
    await checkSelection(page, 'CLI', 5);
    await page.getByRole('tab', { name: 'CLI' }).last().press('ArrowLeft');
    await checkSelection(page, 'Web', 5);
  });
}
