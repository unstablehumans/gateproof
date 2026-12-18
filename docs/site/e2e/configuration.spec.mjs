import { expect, test } from '@playwright/test';
import { checkArticle, follow } from './article.mjs';

const homes = { en: '/', ru: '/ru/' };
const guides = {
  configuration: ['source', 'targets', 'common', 'gates', 'limits', 'validate'],
  gates: ['vet', 'test', 'lint', 'leaks', 'sarif', 'pattern'],
};

async function followGuide(page, path) {
  const link = page.locator(`article a[href^="${path}"]`).first();
  await follow(page, link, url => url.pathname === path);
  // The URL can change while the previous page still has a link with the same href.
  const article = path.split('/').at(-2);
  await expect(page.locator('.docs-doc-id-' + article + ' article h1')).toBeVisible();
}

async function copyExamples(page, lang) {
  const blocks = page.locator('article .theme-code-block.language-yaml');
  await expect(blocks.first()).toBeVisible();
  for (const block of await blocks.all()) {
    const code = (await block.locator('.token-line').allTextContents()).join('\n');
    expect(code).toMatch(/^version: 1$/m);
    const copy = block.getByRole('button', { name: lang === 'en' ? 'Copy code to clipboard' : 'Скопировать в буфер обмена' });
    await expect(copy).toHaveCSS('opacity', '1');
    await copy.press('Enter');
    await expect(block.getByRole('button', { name: lang === 'en' ? 'Copied' : 'Скопировано' })).toBeFocused();
    expect(await page.evaluate(() => window.copiedExample)).toBe(code);
  }
}

for (const [lang, home] of Object.entries(homes)) {
  const other = lang === 'en' ? 'ru' : 'en';

  test(`reach ${lang} configuration from the assessment and gate guides`, async ({ page }) => {
    await page.goto(home);
    await followGuide(page, home + 'assessment/');
    await followGuide(page, home + 'configuration/');
    await page.goto(home);
    await followGuide(page, home + 'gates/');
    await followGuide(page, home + 'configuration/');
  });

  for (const width of [320, 1280]) {
    for (const theme of ['light', 'dark']) {
      test(`configure gates in ${lang} ${theme} at ${width}px`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 850 });
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
        // Keep copied examples local to each parallel browser context.
        await page.addInitScript(() => {
          navigator.clipboard.writeText = async text => { window.copiedExample = text; };
        });
        await page.goto(home);
        for (const [name, anchors] of Object.entries(guides)) {
          await followGuide(page, `${home}${name}/`);
          await checkArticle(page, info, name, lang, theme, width, anchors);
          await copyExamples(page, lang);

          if (name === 'configuration') {
            await page.locator('#source').evaluate(heading =>
              heading.scrollIntoView({ block: 'start', behavior: 'instant' }));
            await expect(page.locator('#source')).toBeInViewport();
            await page.screenshot({ path: info.outputPath(`source-${lang}-${theme}-${width}.png`) });
            const policy = page.locator('article table').filter({ hasText: 'false' });
            await policy.evaluate(table => table.scrollIntoView({ block: 'center', behavior: 'instant' }));
            await expect(policy).toBeInViewport();
            await page.screenshot({ path: info.outputPath(`policy-${lang}-${theme}-${width}.png`) });
          }

          const hash = '#' + anchors.at(-1);
          const section = `${name}/${hash}`;
          if (width === 320) await page.locator('.theme-doc-toc-mobile summary').press('Enter');
          await follow(page, page.locator(`.table-of-contents a[href="${hash}"]:visible`), home + section);
          await expect(page.locator(hash)).toBeInViewport();
          for (const locale of [other, lang]) {
            await follow(page, page.locator(`a[hreflang="${locale}"]`), homes[locale] + section);
            await expect(page.locator('html')).toHaveAttribute('lang', locale);
            await expect(page.locator(hash)).toBeInViewport();
          }
        }
      });
    }
  }
}
