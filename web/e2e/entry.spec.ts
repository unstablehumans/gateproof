import AxeBuilder from "@axe-core/playwright";
import { test as base, expect, type Page } from "@playwright/test";

const test = base.extend({
  page: async ({ page, baseURL }, use) => {
    const failures: string[] = [];
    page.on("pageerror", (error) => failures.push(error.message));
    page.on("requestfailed", (request) => failures.push(request.url()));
    page.on("response", (response) => {
      if (response.status() >= 400) {
        failures.push(`${response.status()} ${response.url()}`);
      }
      // Vite's SPA fallback can serve index.html with HTTP 200 for a missing asset.
      if (
        response.request().resourceType() !== "document" &&
        response.headers()["content-type"]?.startsWith("text/html")
      ) {
        failures.push(`Received HTML instead of an asset: ${response.url()}`);
      }
    });

    await page.route("**/*", (route) => {
      const url = new URL(route.request().url());
      if (
        url.origin === baseURL &&
        (url.pathname === "/" || url.pathname.startsWith("/assets/"))
      ) {
        return route.continue();
      }
      failures.push(`Unexpected request to ${url.origin}`);
      return route.abort();
    });

    await use(page);
    expect(failures).toEqual([]);
  },
});

test("the built page loads and reloads using only local assets", async ({
  page,
}) => {
  async function expectEntryPage() {
    const heading = page
      .getByRole("main")
      .getByRole("heading", { name: "GateProof", level: 1, exact: true });
    await expect(page).toHaveTitle("GateProof");
    await expect(heading).toBeVisible();
  }

  await page.goto("/");
  await expectEntryPage();
  await page.reload();
  await expectEntryPage();
});

test("keyboard users can skip, navigate and change preferences in place", async ({
  page,
}) => {
  await page.goto("/");
  const main = page.getByRole("main");
  await page.keyboard.press("Tab");
  await expect(
    page.getByRole("link", { name: "Skip to content" }),
  ).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(main).toBeFocused();
  await page.keyboard.press("Shift+Tab");
  const theme = page.getByRole("button", { name: "Dark theme" });
  await expect(theme).toBeFocused();
  await page.keyboard.press("Space");
  await expect(theme).toHaveAttribute("aria-pressed", "false");
  await expect(theme).toBeFocused();
  await page.keyboard.press("Shift+Tab");
  await page.keyboard.press("Shift+Tab");
  await page.keyboard.press("Shift+Tab");
  await expect(
    page.getByRole("link", { name: "Online Assessment" }),
  ).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(main).toBeFocused();
  await page.keyboard.press("Shift+Tab");
  await page.keyboard.press("Shift+Tab");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("button", { name: /Русский/ })).toBeFocused();
  await expect(
    page.getByRole("heading", { name: "Онлайн-оценка" }),
  ).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  await expect(page.locator("html")).toHaveAttribute("lang", "ru");
});

test("supports direct links, history and unknown locations", async ({
  page,
}) => {
  await page.goto("/#/assessment");
  const current = page.locator('nav [aria-current="page"]');
  await expect(current).toHaveText("Online Assessment");
  await page.getByRole("link", { name: "Home" }).click();
  await expect(current).toHaveText("Home");
  await page.goBack();
  await expect(current).toHaveText("Online Assessment");
  await page.goForward();
  await expect(current).toHaveText("Home");
  await page.goto("/#/unrecognized");
  await expect(page).toHaveURL(/#\/$/);
  await expect(current).toHaveText("Home");
});

async function checkLayout(page: Page) {
  const issues = await page.evaluate(() => {
    const problems: string[] = [];
    const elements = [
      ...document.querySelectorAll<HTMLElement>(
        "nav a, button, h1, h2, dt, dd, p",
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

for (const width of [320, 1280]) {
  for (const locale of ["en", "ru"]) {
    for (const theme of ["dark", "light"]) {
      test(`${width}px ${locale} ${theme} keeps both sections accessible`, async ({
        page,
      }) => {
        await page.setViewportSize({ width, height: 800 });
        await page.goto("/");
        if (locale === "ru")
          await page.getByRole("button", { name: /Russian/ }).click();
        if (theme === "light")
          await page
            .getByRole("button", {
              name: locale === "ru" ? "Тёмная тема" : "Dark theme",
            })
            .click();
        await expect(page.locator("html")).toHaveAttribute("lang", locale);
        await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
        await checkLayout(page);
        await page.locator("nav a").nth(1).click();
        await expect(page).toHaveURL(/#\/assessment$/);
        await page.reload();
        await expect(page.locator("html")).toHaveAttribute("lang", locale);
        await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
        await expect(page.locator("nav a").nth(1)).toHaveAttribute(
          "aria-current",
          "page",
        );
        await expect(
          page.getByText(
            locale === "ru" ? "Нет активной оценки" : "No active assessment",
          ),
        ).toBeVisible();
        await checkLayout(page);
        await page.goBack();
        await expect(page.locator("nav a").first()).toHaveAttribute(
          "aria-current",
          "page",
        );
      });
    }
  }
}

test("focus, control edges and text have sufficient contrast in both themes", async ({
  page,
}) => {
  await page.goto("/");
  const theme = page.getByRole("button", { name: "Dark theme" });
  const language = page.getByRole("button", { name: /Russian/ });
  for (const mode of ["dark", "light"]) {
    if (mode === "light") await theme.click();
    await theme.focus();
    await page.keyboard.press("Shift+Tab");
    await expect(language).toBeFocused();
    await language.hover();
    await expect(language).toHaveCSS("outline-style", "solid");

    const problems = await page.evaluate(() => {
      // Composite translucent status backgrounds over the rendered panel.
      const ctx = document.createElement("canvas").getContext("2d");
      if (!ctx) throw new Error("Missing canvas context");
      function luminance(
        context: CanvasRenderingContext2D,
        ...layers: string[]
      ) {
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
        "nav a, header button, header fieldset, .status-label, dd",
      );
      for (const element of targets) {
        const style = getComputedStyle(element);
        const background = luminance(ctx, panel, style.backgroundColor);
        const check = (color: string, min: number, cue: string) => {
          const foreground = luminance(
            ctx,
            panel,
            style.backgroundColor,
            color,
          );
          const ratio =
            (Math.max(foreground, background) + 0.05) /
            (Math.min(foreground, background) + 0.05);
          if (ratio < min)
            issues.push(`${element.textContent} ${cue}: ${ratio.toFixed(2)}`);
        };
        check(style.color, 4.5, "text");
        if (style.outlineStyle === "solid")
          check(style.outlineColor, 3, "focus");
        if (
          style.borderTopStyle === "solid" &&
          parseFloat(style.borderTopWidth) > 0
        )
          check(style.borderTopColor, 3, "edge");
      }
      return issues;
    });
    expect(problems).toEqual([]);
  }
});
