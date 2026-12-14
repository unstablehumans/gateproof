import { AxeBuilder } from '@axe-core/playwright';
import { expect } from '@playwright/test';

export async function follow(page, link, destination) {
  await expect(link).toBeVisible();
  await link.focus();
  await expect(link).toBeFocused();
  await page.keyboard.press('Enter');
  await expect(page).toHaveURL(destination);
  await expect(page.locator('html[data-has-hydrated="true"]')).toBeAttached();
}

export async function checkArticle(page, info, name, lang, theme, width, anchors) {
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
