import { expect, type Page } from "@playwright/test";
import { checkAccessibility } from "./accessibility";

export async function checkLayout(page: Page) {
  const issues = await page.evaluate(() => {
    const problems: string[] = [];
    const elements = [
      ...document.querySelectorAll<HTMLElement>(
        "nav a, a[href^='/docs/'], button, select, input:not([type=file][hidden]), textarea, main label, h1, h2, h3, dt, dd, p, time, .report .status-label, .execution .status-label, .execution a, li code, .analysis :is(label, caption, tbody th, td)",
      ),
    ];
    const boxes = elements.map((el) => el.getBoundingClientRect());
    for (const [index, box] of boxes.entries()) {
      if (box.left < 0 || box.right > innerWidth || !box.width || !box.height) {
        problems.push(`clipped or hidden: ${elements[index]?.textContent}`);
      }
      const element = elements[index];
      if (element?.matches(".analysis .status-label") && box.height > 36)
        problems.push(`broken verdict: ${element.textContent}`);
      for (const [j, other] of boxes.entries()) {
        if (j <= index || element?.contains(elements[j] ?? null)) continue;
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
  await checkAccessibility(page);
}
