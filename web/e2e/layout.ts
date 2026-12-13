import AxeBuilder from "@axe-core/playwright";
import { expect, type Page } from "@playwright/test";
export async function checkLayout(page: Page) {
  const issues = await page.evaluate(() => {
    const problems: string[] = [];
    const elements = [
      ...document.querySelectorAll<HTMLElement>(
        "nav a, button, select, h1, h2, h3, dt, dd, p, time, .report .status-label, li code",
      ),
    ];
    const boxes = elements.map((el) => el.getBoundingClientRect());
    for (const [index, box] of boxes.entries()) {
      if (box.left < 0 || box.right > innerWidth || !box.width || !box.height) {
        problems.push(`clipped or hidden: ${elements[index]?.textContent}`);
      }
      for (const other of boxes.slice(index + 1)) {
        if (
          box.left < other.right &&
          box.right > other.left &&
          box.top < other.bottom &&
          box.bottom > other.top
        ) {
          problems.push(`overlap: ${elements[index]?.textContent}`);
        }
      }
    }
    if (document.documentElement.scrollWidth > innerWidth)
      problems.push("overflow");
    return problems;
  });
  expect(issues).toEqual([]);
  const { violations } = await new AxeBuilder({ page }).analyze();
  expect(violations).toEqual([]);
}
