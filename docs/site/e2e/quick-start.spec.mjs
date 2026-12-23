import { AxeBuilder } from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

const guides = {
  en: { home: '/', title: 'Quick start', copy: 'Copy code to clipboard', copied: 'Copied' },
  ru: { home: '/ru/', title: 'Быстрый старт', copy: 'Скопировать в буфер обмена', copied: 'Скопировано' },
};

async function checkGuide(page, lang) {
  const { home, title } = guides[lang];
  await expect(page).toHaveURL(url => url.pathname === `${home}quick-start/`);
  const root = page.locator('html');
  await expect(root).toHaveAttribute('lang', lang);
  await expect(root).toHaveAttribute('data-has-hydrated', 'true');
  await expect(page.locator('article h1')).toHaveText(title);
  for (const id of ['before', 'install', 'build', 'project', 'run', 'compare', 'recovery']) {
    await expect(page.locator(`article #${id}`)).toBeVisible();
  }
  return page.locator('article pre code').allTextContents();
}

for (const [lang, { home, title, copy, copied }] of Object.entries(guides)) {
  const other = lang === 'en' ? 'ru' : 'en';

  for (const width of [320, 1280]) {
    for (const theme of ['light', 'dark']) {
      test(`follow the ${lang} quick start in ${theme} at ${width}px`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 850 });
        await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' });
        // Capture the write without sharing a system clipboard between parallel tests.
        await page.addInitScript(() => {
          navigator.clipboard.writeText = async text => { window.copiedExample = text; };
        });
        await page.goto(home);
        const entry = page.locator(`article a[href="${home}quick-start/"]`);
        await expect(entry).toHaveAccessibleName(new RegExp(`^${title}`));
        await entry.press('Enter');
        const examples = await checkGuide(page, lang);
        const root = page.locator('html');
        await expect(root).toHaveAttribute('data-theme', theme);
        expect(await root.evaluate(el => el.scrollWidth)).toBeLessThanOrEqual(width);
        await page.screenshot({ path: info.outputPath(`quick-${lang}-${theme}-${width}.png`), fullPage: true });
        const { violations } = await new AxeBuilder({ page })
          .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze();
        expect(violations.map(v => [v.id, v.nodes.map(n => n.target)])).toEqual([]);

        const overflow = await page.locator('article pre').evaluateAll(blocks =>
          blocks.filter(el => el.scrollWidth > el.clientWidth).map(el => el.innerText));
        expect.soft(overflow).toEqual([]);
        for (const index of [0, 1]) {
          const block = page.locator('article .theme-code-block').nth(index);
          const lines = await block.locator('.token-line').allTextContents();
          if (index === 0) expect(lines).toEqual(["curl -qfsSL --proto '=https' https://github.com/unstablehumans/gateproof/releases/download/v0.1.1-preview.1/install.sh | sh"]);
          else expect(lines[0]).toBe('lab=$(mktemp -d) || exit 1');
          const button = block.getByRole('button', { name: copy });
          await expect(button).toHaveCSS('opacity', '1');
          await button.focus();
          await expect(button).toBeFocused();
          await expect(button).toHaveCSS('opacity', '1');
          await page.keyboard.press('Enter');
          await expect(block.getByRole('button', { name: copied })).toBeFocused();
          expect(await page.evaluate(() => window.copiedExample)).toBe(lines.join('\n'));
        }

        if (width === 320) await page.locator('.theme-doc-toc-mobile summary').press('Enter');
        await page.locator('.table-of-contents a[href="#compare"]:visible').press('Enter');
        await expect(page).toHaveURL(/#compare$/);
        await page.reload();
        await expect(root).toHaveAttribute('data-has-hydrated', 'true');
        await expect(page.locator('#compare')).toBeInViewport();
        await expect.poll(() => page.locator('#compare').evaluate(el =>
          el.getBoundingClientRect().top >= document.querySelector('header.navbar').getBoundingClientRect().bottom
        )).toBe(true);

        await page.locator(`a[hreflang="${other}"]`).press('Enter');
        expect(await checkGuide(page, other)).toEqual(examples);
        await expect(page).toHaveURL(/#compare$/);
        await expect(page.locator('#compare')).toBeInViewport();
        const destination = guides[other].home;
        await page.locator(`article a[href="${destination}"]`).press('Enter');
        await expect(page).toHaveURL(destination);
        await expect(page.locator('#report')).toBeVisible();
      });
    }
  }
}
