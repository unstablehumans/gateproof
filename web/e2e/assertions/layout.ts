import { expect, type Locator, type Page } from "@playwright/test";
import { checkAccessibility } from "./accessibility";

export async function checkLayout(page: Page) {
  const issues = await page.evaluate(() => {
    const problems: string[] = [];
    const elements = [
      ...document.querySelectorAll<HTMLElement>(
        "nav a, a[href^='/docs/'], button, select, input:not([type=file][hidden]), textarea, main label, h1, h2, h3, dt, dd, p, time, .report .status-label, .execution .status-label, .execution a, li code, .analysis :is(label, caption, tbody th, td)",
      ),
    ];
    // DOMRects include content above and below a scrolled history. Compare
    // siblings in full, but only the visible portion against outside controls.
    const boxes = elements.map((el) => {
      const rect = el.getBoundingClientRect();
      const list = el.closest(".execution ol");
      if (!list || getComputedStyle(list).overflowY !== "auto")
        return { rect, visible: rect, list: null };
      const clip = list.getBoundingClientRect();
      return {
        rect,
        list,
        visible: {
          top: Math.max(rect.top, clip.top),
          bottom: Math.min(rect.bottom, clip.bottom),
          left: rect.left,
          right: rect.right,
        },
      };
    });
    for (const [index, { rect: box, visible, list }] of boxes.entries()) {
      if (box.left < 0 || box.right > innerWidth || !box.width || !box.height) {
        problems.push(`clipped or hidden: ${elements[index]?.textContent}`);
      }
      const element = elements[index];
      if (element?.matches(".analysis .status-label") && box.height > 36)
        problems.push(`broken verdict: ${element.textContent}`);
      for (const [j, candidate] of boxes.entries()) {
        if (j <= index || element?.contains(elements[j] ?? null)) continue;
        const sameList = list === candidate.list;
        const current = sameList ? box : visible;
        const other = sameList ? candidate.rect : candidate.visible;
        if (
          current.left < other.right &&
          current.right > other.left &&
          Math.max(current.top, other.top) <
            Math.min(current.bottom, other.bottom)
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

export async function checkDiskRows(summary: Locator) {
  const rows = summary.locator("..").locator("dl > div");
  await expect(rows).toHaveCount(7);
  const misaligned = await rows.evaluateAll((items) =>
    items
      .filter((item) => {
        const [label, value] = Array.from(item.children, (child) =>
          child.getBoundingClientRect(),
        );
        return (
          !label ||
          !value ||
          label.top !== value.top ||
          label.right > value.left ||
          value.right > item.getBoundingClientRect().right + 1
        );
      })
      .map((item) => item.textContent),
  );
  expect(misaligned).toEqual([]);
}
