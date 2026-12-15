import { expect, test } from '@playwright/test';
import { checkArticle, follow } from './article.mjs';

for (const lang of ['en', 'ru']) {
  const home = lang === 'ru' ? '/ru/' : '/';
  for (const theme of ['light', 'dark']) {
    for (const width of [320, 1280]) {
      test(`Web walkthrough in ${lang} at ${width} in ${theme}`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 850 });
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
        await page.goto(home);
        const start = home + 'web-start/';
        await follow(page, page.locator(`article a[href="${start}"]`).first(), start);
        const images = page.locator('article img');
        await expect(images).toHaveCount(6);
        await expect(page.locator('article pre')).toHaveCount(0);
        for (const image of await images.all()) {
          await image.scrollIntoViewIfNeeded();
          await expect(image).toHaveAttribute('alt', /\S/);
          await expect.poll(() => image.evaluate(img => img.naturalWidth)).toBeGreaterThan(0);
        }
        await checkArticle(page, info, 'web-start', lang, theme, width,
          ['demo', 'project', 'review', 'launch', 'report']);
      });
    }
  }
}
