import { AxeBuilder } from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { checkParity } from '../scripts/parity.mjs';
import { follow } from './article.mjs';

const articles = [...checkParity()];
const labels = {
  en: { home: '/', guides: 'Guides', open: 'Open guides', close: 'Close guides',
    outline: 'On this page', search: 'Search documentation', failure: /unavailable/ },
  ru: { home: '/ru/', guides: 'Руководства', open: 'Открыть руководства', close: 'Закрыть руководства',
    outline: 'На этой странице', search: 'Поиск по документации', failure: /недоступен/ },
};

async function openGuide(page, path, width, colorScheme = 'light') {
  await page.setViewportSize({ width, height: 850 });
  await page.emulateMedia({ colorScheme, reducedMotion: 'reduce' });
  await page.goto(path);
  await expect(page.locator('html')).toHaveAttribute('data-has-hydrated', 'true');
  await expect(page.locator('html')).toHaveAttribute('data-theme', colorScheme);
}

function controls(page, lang) {
  const words = labels[lang];
  return {
    menu: page.getByRole('navigation', { name: words.guides, exact: true }),
    drawer: page.getByRole('dialog', { name: words.guides }),
    trigger: page.getByRole('button', { name: words.open }),
    close: page.getByRole('button', { name: words.close }),
  };
}

async function checkLinks(container, lang, path) {
  const current = container.locator('a[aria-current="page"]');
  await expect(current).toHaveAttribute('href', path);
  await expect(current).toBeInViewport();
  const hrefs = await container.getByRole('link').evaluateAll(links => links.map(a => a.getAttribute('href')));
  expect(hrefs.sort()).toEqual(articles.filter(([, doc]) => doc.lang === lang).map(([url]) => url).sort());
}

for (const [lang, words] of Object.entries(labels)) {
  const other = lang === 'en' ? 'ru' : 'en';
  const quick = words.home + 'quick-start/';
  const gates = words.home + 'gates/';

  for (const width of [320, 1280]) {
    for (const theme of ['light', 'dark']) {
      test(`${lang} guide links in ${theme} at ${width}px`, async ({ page }, info) => {
        await openGuide(page, quick, width, theme);
        const { menu, drawer, trigger, close } = controls(page, lang);
        if (width === 320) {
          await expect(menu).toBeHidden();
          await expect(page.locator('.theme-doc-toc-mobile summary')).toHaveText(words.outline);
          await expect(trigger).toBeVisible();
          await trigger.press('Enter');
          await expect(close).toBeVisible();
          await checkLinks(drawer, lang, quick);
        } else {
          await expect(trigger).toBeHidden();
          await checkLinks(menu, lang, quick);
          const outline = page.getByRole('navigation', { name: words.outline });
          await expect(outline).toBeVisible();
          const left = await menu.boundingBox();
          const text = await page.locator('article .markdown').boundingBox();
          const right = await outline.boundingBox();
          expect(left.x + left.width).toBeLessThanOrEqual(text.x + 1);
          expect(text.x + text.width).toBeLessThanOrEqual(right.x + 1);
        }
        expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
        await page.screenshot({ path: info.outputPath(`nav-${lang}-${theme}-${width}.png`) });
        const { violations } = await new AxeBuilder({ page })
          .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze();
        expect(violations.map(v => [v.id, v.nodes.map(n => n.target)])).toEqual([]);

        const links = width === 320 ? drawer : menu;
        await follow(page, links.locator(`a[href="${gates}"]`), gates);
        await expect(drawer).toBeHidden();
        if (width === 320) await trigger.click();
        await checkLinks(links, lang, gates);
      });
    }
  }

  test(`${lang} guide menu follows deep links and scrolls independently`, async ({ page }) => {
    await openGuide(page, quick + '#compare', 1280);
    await page.reload();
    await expect(page.locator('#compare')).toBeInViewport();
    await checkLinks(controls(page, lang).menu, lang, quick);
    const translated = labels[other].home + 'quick-start/';
    await follow(page, page.locator(`a[hreflang="${other}"]`), translated + '#compare');
    const { menu } = controls(page, other);
    await checkLinks(menu, other, translated);
    await page.setViewportSize({ width: 1280, height: 245 });
    await page.evaluate(() => window.scrollTo(0, 0));
    const links = menu.getByRole('link');
    for (const link of [links.last(), links.first()]) {
      await link.focus();
      await expect(link).toBeInViewport({ ratio: 0.9 });
      expect(await page.evaluate(() => window.scrollY)).toBe(0);
    }
  });

  test(`${lang} drawer contains focus and preserves the reading position`, async ({ page }) => {
    await openGuide(page, quick + '#compare', 320);
    const { trigger, drawer, close } = controls(page, lang);
    await expect(trigger).toBeVisible();
    await expect(page.locator('#compare')).toBeInViewport();
    const top = await page.evaluate(() => window.scrollY);
    for (const action of ['Escape', 'backdrop', 'close']) {
      await trigger.press('Enter');
      await expect(drawer).toBeVisible();
      if (action === 'Escape') {
        await page.locator('article a').first().evaluate(el => el.focus());
        expect(await drawer.evaluate(el => el.contains(document.activeElement))).toBe(true);
        const count = await drawer.getByRole('link').count();
        for (let i = 0; i < count + 3; i++) {
          await page.keyboard.press('Tab');
          // A native modal may briefly transfer focus to browser chrome.
          expect(await drawer.evaluate(el => document.activeElement === document.body ||
            el.contains(document.activeElement))).toBe(true);
        }
        await page.keyboard.press('Escape');
      } else if (action === 'backdrop') {
        await page.mouse.click(318, 425);
      } else {
        await close.click();
      }
      await expect(drawer).toBeHidden();
      await expect(trigger).toBeFocused();
      await expect.poll(() => page.evaluate(() => window.scrollY)).toBe(top);
    }
    await trigger.click();
    await drawer.locator('a[aria-current="page"]').press('Enter');
    await expect(drawer).toBeHidden();
    await expect(page).toHaveURL(url => url.pathname === quick);
  });

  test(`${lang} guides remain usable after search failure and resizing`, async ({ page }) => {
    await page.route('**/pagefind/segments.json', route => route.abort());
    await openGuide(page, quick, 996);
    const { menu, drawer, trigger } = controls(page, lang);
    await expect(trigger).toBeVisible();
    await page.getByRole('button', { name: words.search }).press('Enter');
    const search = page.getByRole('dialog', { name: words.search });
    await search.getByRole('searchbox').fill('JSON');
    await expect(search.getByRole('status')).toHaveText(words.failure);
    await page.keyboard.press('Escape');
    await trigger.click();
    await checkLinks(drawer, lang, quick);
    await page.setViewportSize({ width: 1280, height: 850 });
    await expect(drawer).toBeHidden();
    await expect(trigger).toBeHidden();
    await checkLinks(menu, lang, quick);
    await page.mouse.move(640, 400);
    await page.mouse.wheel(0, 600);
    await expect.poll(() => page.evaluate(() => window.scrollY)).toBeGreaterThan(0);
    await follow(page, menu.locator(`a[href="${gates}"]`), gates);
    await checkLinks(menu, lang, gates);
  });
}

test('the current guide stays in reach on a short screen when the drawer becomes a sidebar', async ({ page }) => {
  await openGuide(page, '/ru/configuration/#validate', 640);
  await page.setViewportSize({ width: 640, height: 285 });
  const { trigger, menu, drawer, close } = controls(page, 'ru');
  await trigger.press('Enter');
  await expect(close).toBeFocused();
  await expect(drawer.locator('a[aria-current]')).toBeInViewport({ ratio: 0.9 });
  await page.setViewportSize({ width: 1024, height: 285 });
  await expect(drawer).toBeHidden();
  await expect(menu.locator('a[aria-current]')).toBeFocused();
  await expect(menu.locator('a[aria-current]')).toBeInViewport({ ratio: 0.9 });
});
