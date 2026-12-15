import AxeBuilder from "@axe-core/playwright";
import { expect, type Page } from "@playwright/test";
export async function checkAccessibility(page: Page) {
  const { violations } = await new AxeBuilder({ page }).analyze();
  expect(violations).toEqual([]);
}

export async function checkContrast(page: Page) {
  const problems = await page.evaluate(() => {
    // Composite translucent status backgrounds over the rendered panel.
    const ctx = document.createElement("canvas").getContext("2d");
    if (!ctx) throw new Error("Missing canvas context");
    function luminance(context: CanvasRenderingContext2D, ...layers: string[]) {
      for (const color of layers) {
        context.fillStyle = color;
        context.fillRect(0, 0, 1, 1);
      }
      const rgb = context.getImageData(0, 0, 1, 1).data;
      return [0.2126, 0.7152, 0.0722].reduce((sum, weight, i) => {
        const c = (rgb[i] ?? 0) / 255;
        return (
          sum +
          weight * (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4)
        );
      }, 0);
    }

    const issues: string[] = [];
    const panel = getComputedStyle(
      document.querySelector("header") ?? document.body,
    ).backgroundColor;
    const targets = document.querySelectorAll(
      "nav a, a[href^='/docs/'], header button, header fieldset, form input, form textarea, form button, section:has(#config-status) :is(button, fieldset, textarea, #config-status), main label:has(input[type=radio]), main input:is([type=checkbox],[type=radio]):focus-visible, .analysis select, .analysis button, section:has(#native-warning) button, .execution :is(button, a, [role=status]), .status-label, dd",
    );
    for (const element of targets) {
      const style = getComputedStyle(element);
      const check = (
        color: string,
        min: number,
        cue: string,
        surface = style.backgroundColor,
      ) => {
        const background = luminance(ctx, panel, surface);
        const foreground = luminance(ctx, panel, surface, color);
        const ratio =
          (Math.max(foreground, background) + 0.05) /
          (Math.min(foreground, background) + 0.05);
        if (ratio < min)
          issues.push(`${element.textContent} ${cue}: ${ratio.toFixed(2)}`);
      };
      check(style.color, 4.5, "text");
      if (style.outlineStyle === "solid") {
        check(style.outlineColor, 3, "focus");
        if (parseFloat(style.outlineOffset) > 0) {
          // A focused filter can sit on a tinted category row inside the panel.
          let surface = element.parentElement;
          while (
            surface &&
            getComputedStyle(surface).backgroundColor === "rgba(0, 0, 0, 0)"
          )
            surface = surface.parentElement;
          check(
            style.outlineColor,
            3,
            "outer focus",
            surface ? getComputedStyle(surface).backgroundColor : panel,
          );
        }
      }
      if (
        style.borderTopStyle === "solid" &&
        parseFloat(style.borderTopWidth) > 0
      ) {
        check(style.borderTopColor, 3, "edge");
        check(style.borderTopColor, 3, "outer edge", panel);
      }
    }
    return issues;
  });
  expect(problems).toEqual([]);
}
