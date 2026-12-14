import { expect, test as base } from '@playwright/test';
import { AxeBuilder } from '@axe-core/playwright';

const locales = [
  { path: '/', title: 'Search documentation', term: 'assessment', empty: /No results/, unavailable: /unavailable/ },
  { path: '/ru/', title: 'Поиск по документации', term: 'отчёт', empty: /Ничего не найдено/, unavailable: /недоступен/ },
];

async function openSearch(page, title) {
  await expect(page.locator('html[data-has-hydrated="true"]')).toBeAttached();
  const trigger = page.getByRole('button', { name: title });
  await trigger.focus();
  await page.keyboard.press('Enter');
  const dialog = page.getByRole('dialog', { name: title });
  const input = dialog.getByRole('searchbox', { name: title });
  await expect(input).toBeFocused();
  return { trigger, dialog, input, status: dialog.getByRole('status'), hits: dialog.getByRole('link') };
}

async function expectLocalHits(page, hits, path) {
  await expect(hits.first()).toBeVisible();
  for (const link of await hits.all()) {
    const target = new URL(await link.getAttribute('href'), page.url());
    expect(target.origin).toBe(new URL(page.url()).origin);
    expect(target.pathname.startsWith('/ru/')).toBe(path === '/ru/');
  }
}

const marker = 'privatequerytoken';

const test = base.extend({
  page: async ({ page, baseURL }, use) => {
    const leaks = [];
    await page.route('**/*', route => {
      const request = route.request();
      const url = new URL(request.url());
      const payload = [url.href, request.postData(), ...Object.values(request.headers())].join(' ');
      if (url.origin !== new URL(baseURL).origin || payload.includes(marker)) {
        leaks.push(url.href);
        return route.abort();
      }
      return route.continue();
    });
    await use(page);
    expect(leaks).toEqual([]);
  },
});

for (const { path, title, term, empty, unavailable } of locales) {
  test(`find ${term} by keyboard after a literal query without a match`, async ({ page }) => {
    await page.setViewportSize({ width: 320, height: 640 });
    await page.goto(path);
    const { dialog, input, status, hits } = await openSearch(page, title);
    const literal = `<${marker}>${marker}</${marker}>`;
    await input.fill(literal);
    await expect(status).toHaveText(empty);
    await expect(input).toHaveValue(literal);
    await expect(input).toBeFocused();
    await expect(dialog.locator(marker)).toHaveCount(0);
    await expect(hits).toHaveCount(0);
    await input.fill(term);
    await expect(hits.first()).toBeVisible();
    await expect(input).toBeFocused();
    const destination = new URL(await hits.first().getAttribute('href'), page.url());
    await expectLocalHits(page, hits, path);
    expect(await dialog.evaluate(el => el.scrollWidth <= el.clientWidth)).toBe(true);
    const { violations } = await new AxeBuilder({ page }).include('dialog[open]')
      .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze();
    expect(violations.map(v => [v.id, v.nodes.map(n => n.target)])).toEqual([]);
    await page.keyboard.press('Tab');
    await expect(hits.first()).toBeFocused();
    await page.keyboard.press('Enter');
    await expect(dialog).not.toBeVisible();
    await expect(page).toHaveURL(destination.href);
  });

  test(`${title} opens the local quick start for QLT-001`, async ({ page }) => {
    await page.goto(path);
    const { input, dialog, hits } = await openSearch(page, title);
    await input.fill('QLT-001');
    await expectLocalHits(page, hits, path);
    const guide = dialog.locator(`a[href^="${path}quick-start/"]`).first();
    await expect(guide).toBeVisible();
    const destination = new URL(await guide.getAttribute('href'), page.url());
    await guide.press('Enter');
    await expect(page).toHaveURL(destination.href);
    await expect(dialog).not.toBeVisible();
    await expect(page.locator('article')).toContainText('QLT-001');
  });

  test(`${title} recovers from a transient segment failure on the next query`, async ({ page }) => {
    await page.route('**/pagefind/index/*.pf_index', route => route.fulfill({ status: 404 }), { times: 1 });
    await page.goto(path);
    const { input, status, hits } = await openSearch(page, title);
    await input.fill('JSON');
    await expect(status).toHaveText(unavailable);
    await expect(input).toBeFocused();
    await input.fill(term);
    await expect(hits.first()).toBeVisible();
  });

  test(`${title} reports a failure on the actual fetch after preflight`, async ({ page }) => {
    let requests = 0;
    await page.route('**/pagefind/index/*.pf_index', route =>
      ++requests === 2 ? route.fulfill({ status: 404 }) : route.continue());
    await page.goto(path);
    const { input, status, hits } = await openSearch(page, title);
    await input.fill('JSON');
    await expect(status).toHaveText(unavailable);
    await expect(hits).toHaveCount(0);
    await expect(input).toBeFocused();
    await input.fill(term);
    await expect(hits.first()).toBeVisible();
  });

  test(`${title} reports an HTML response instead of a segment`, async ({ page }) => {
    await page.route('**/pagefind/index/*.pf_index', route =>
      route.fulfill({ status: 200, contentType: 'text/html', body: '<p>File missing</p>' }));
    await page.goto(path);
    const { input, status, hits } = await openSearch(page, title);
    await input.fill('JSON');
    await expect(status).toHaveText(unavailable);
    await expect(hits).toHaveCount(0);
    await expect(input).toBeFocused();
  });

  test(`${title} never falls back to the other language when its index is missing`, async ({ page }) => {
    await page.route('**/pagefind/pagefind-entry.json*', async route => {
      const response = await route.fetch();
      const entry = await response.json();
      delete entry.languages[path === '/' ? 'en' : 'ru'];
      await route.fulfill({ response, json: entry });
    });
    await page.goto(path);
    const { input, status, hits } = await openSearch(page, title);
    await input.fill('JSON');
    await expect(status).toHaveText(unavailable);
    await expect(hits).toHaveCount(0);
    await expect(input).toBeFocused();
  });

  for (const asset of ['pagefind-entry.json*', 'index/*.pf_index', 'segments.json']) {
    test(`${title} announces missing ${asset} and leaves navigation usable`, async ({ page }) => {
      await page.route(`**/pagefind/${asset}`, route =>
        asset === 'pagefind-entry.json*' ? route.abort() : route.fulfill({ status: 404 }));
      await page.goto(path);
      const { trigger, dialog, input, status } = await openSearch(page, title);
      await input.fill(asset === 'segments.json' ? marker : term);
      await expect(status).toHaveText(unavailable);
      await expect(status).not.toHaveText(empty);
      await expect(input).toBeFocused();
      await page.keyboard.press('Escape');
      await expect(dialog).not.toBeVisible();
      await expect(trigger).toBeFocused();
      await page.locator('.table-of-contents a[href="#report"]:visible').click();
      await expect(page).toHaveURL(/#report$/);
    });
  }
}

test('JSON finds only the active language before and after a locale change', async ({ page }) => {
  await page.goto('/');
  for (const { path, title, empty } of locales) {
    if (path === '/ru/') await page.locator('a[hreflang="ru"]:visible').first().click();
    const { input, hits, dialog, trigger, status } = await openSearch(page, title);
    // Navigation labels must stay out of the article index.
    await input.fill(path === '/' ? '"GateProof Documentation"' : '"GateProof Документация"');
    await expect(status).toHaveText(empty);
    await input.fill('JSON');
    await expectLocalHits(page, hits, path);
    await expect(dialog.locator(`a[href="${path}#report"]`)).toBeVisible();
    await dialog.getByRole('button').click();
    await expect(trigger).toBeFocused();
  }
});
