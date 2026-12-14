import { expect, type Page, test } from "@playwright/test";

import { matches } from "../src/shared/api/validate";
import { checkContrast, checkLayout } from "./layout";

const base = "http://127.0.0.1:4174";
// Each browser context owns a session. Release it before the next case
// so parallel suites share the mock's 32 slots without exhausting them.
test.afterEach(async ({ page }) => {
  const response = await page.request.delete(`${base}/api/v1/session`, {
    headers: { Origin: base, "X-GateProof-Request": "1" },
  });
  expect(response.status()).toBe(204);
});

const sample = "https://git.example.test/team/sample.git";
const load = "Load catalog";
const button = (page: Page, name: string | RegExp) =>
  page.getByRole("button", { name });
async function open(page: Page) {
  await page.goto(`${base}/#/assessment`);
  await button(page, "Set up project").click();
  await page.getByLabel("Git URL", { exact: true }).fill(sample);
  await button(page, "Inspect project").press("Enter");
  await expect(button(page, load)).toBeVisible({ timeout: 3000 });
}
test("a failed catalog request can be retried by keyboard without restarting inspection", async ({
  page,
}, info) => {
  const paths: string[] = [];
  page.on("request", (r) => {
    const path = new URL(r.url()).pathname;
    if (path.startsWith("/api/v1/")) paths.push(path.slice(8));
  });
  await open(page);
  let release!: () => void;
  const held = new Promise<void>((done) => {
    release = done;
  });
  await page.route(
    "**/api/v1/scenarios",
    async (route) => {
      await held;
      await route.fulfill({
        status: 503,
        json: { code: "SERVICE_UNAVAILABLE" },
      });
    },
    { times: 1 },
  );
  const read = button(page, load);
  await read.press("Enter");
  await expect(page.getByText("Loading catalog…")).toBeVisible();
  await read.press("Space");
  await page.screenshot({
    path: info.outputPath("pending.png"),
    fullPage: true,
  });
  release();
  await expect(page.getByText(/Service unavailable/)).toBeVisible();
  await expect(read).toBeFocused();
  await read.press("Enter");
  await expect(page.getByText("REL-001", { exact: true })).toBeVisible();
  expect(paths).toEqual([
    "session",
    "capabilities",
    "projects/inspect",
    "scenarios",
    "scenarios",
  ]);
});
const validate = "Validate configuration";
const profile = (page: Page, name: string) =>
  page.getByRole("radio", { name, exact: true });
const toggle = (page: Page, name: string) =>
  page.getByRole("checkbox", { name, exact: true }).press("Space");
async function submit(page: Page) {
  const pending = page.waitForResponse(
    (r) => r.url() === `${base}/api/v1/config/validate`,
  );
  await button(page, validate).press("Enter");
  const response = await pending;
  return {
    request: response.request().postDataJSON(),
    result: await response.json(),
  };
}
test("combine filters, recover from an empty set and restore inherited settings", async ({
  page,
}, info) => {
  await open(page);
  await button(page, load).press("Enter");
  await expect(profile(page, "Use configuration")).toBeChecked();
  await page.keyboard.press("Tab");
  await expect(profile(page, "Use configuration")).toBeFocused();
  await page.keyboard.press("ArrowLeft");
  await expect(profile(page, "custom")).toBeChecked();
  await button(page, validate).press("Enter");
  await expect(page.getByText(/Include at least one/)).toBeVisible();
  await toggle(page, "Include category REL");
  await toggle(page, "Include scenario REL-001");
  await toggle(page, "Exclude scenario REL-002");
  const { request, result } = await submit(page);
  expect(request.selection).toEqual({
    profile: "custom",
    include: { categories: ["REL"], ids: ["REL-001"] },
    exclude: { ids: ["REL-002"] },
  });
  expect(result.scenario_ids).toEqual(["REL-001"]);
  await toggle(page, "Exclude category REL");
  expect((await submit(page)).result.code).toBe("INVALID_SELECTION");
  await expect(page.getByText(/Adjust the filters/)).toBeVisible();
  await page.screenshot({
    path: info.outputPath("rejected.png"),
    fullPage: true,
  });
  await toggle(page, "Exclude category REL");
  expect((await submit(page)).result.scenario_ids).toEqual(["REL-001"]);
  await profile(page, "Use configuration").check();
  const reset = await submit(page);
  expect(reset.request).not.toHaveProperty("selection");
  expect(reset.result.scenario_ids).toEqual(["REL-001", "REL-002"]);
});
const settings = (page: Page) =>
  page.getByRole("region", { name: /Effective settings|Итоговые настройки/ });
test("explicit discovery, confirmed file and command-free template", async ({
  page,
}, info) => {
  await open(page);
  await button(page, "Use my YAML").click();
  await page.locator("input[type=file]").setInputFiles("mock/explicit.yaml");
  await expect(page.getByText("Document loaded.")).toBeVisible();
  const discovery = await submit(page);
  expect(discovery.result.assessment_id).toBeTruthy();
  const summary = settings(page);
  await expect(summary).toContainText("Choose a target");
  await expect(page.getByRole("radio", { name: /^api/ })).not.toBeChecked();
  await summary.screenshot({ path: info.outputPath("discovery.png") });
  await page.getByRole("radio", { name: /^api/ }).check();
  await expect(summary).toHaveCount(0);
  await submit(page);
  await expect(summary).toContainText("10.5 s");
  await expect(summary).toContainText("4096 bytes");
  await expect(summary).not.toContainText("executable");
  page.once("dialog", (dialog) => dialog.accept());
  await button(page, "Load template").click();
  await expect(page.getByLabel("YAML document")).toHaveValue("version: 1\n");
  await expect(summary).toHaveCount(0);
  await submit(page);
  await expect(summary).toContainText("Review incomplete");
  await expect(summary).toContainText("No gates");
  await summary.screenshot({ path: info.outputPath("incomplete.png") });
});
test("late catalog conflict clears a review and allows a fresh check", async ({
  page,
}, info) => {
  await page.setViewportSize({ width: 320, height: 800 });
  await open(page);
  await page.getByRole("radio", { name: /^api/ }).check();
  await submit(page);
  await expect(settings(page)).toBeVisible();
  await page.route(
    "**/api/v1/scenarios",
    async (route) => {
      const response = await route.fetch();
      const json = { ...(await response.json()), catalog_version: "changed" };
      expect(matches("Catalog", json)).toBe(true);
      await route.fulfill({ response, json });
    },
    { times: 1 },
  );
  await button(page, load).click();
  await expect(page.getByText(/Catalog mismatch/)).toBeVisible();
  await expect(settings(page)).toHaveCount(0);
  await page.screenshot({
    path: info.outputPath("mismatch.png"),
    fullPage: true,
  });
  await button(page, /Reload catalog/).click();
  await expect(profile(page, "Use configuration")).toBeChecked();
  await submit(page);
  await expect(settings(page)).toBeVisible();
  await page.reload();
  await expect(settings(page)).toHaveCount(0);
});
for (const width of [320, 1280])
  for (const locale of ["en", "ru"])
    for (const theme of ["dark", "light"])
      test(`selection ${width} ${locale} ${theme}`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 900 });
        const requests: string[] = [];
        page.on("request", (r) => {
          if (r.url().includes("/api/")) requests.push(r.url());
        });
        await open(page);
        await page.getByRole("radio", { name: /^worker/ }).press("Space");
        await button(page, load).press("Enter");
        await profile(page, "custom").check();
        await toggle(page, "Include category REL");
        await toggle(page, "Exclude scenario REL-002");
        await page
          .getByText("Conditions", { exact: true })
          .first()
          .press("Enter");
        const { result } = await submit(page);
        const review = settings(page);
        await expect(review).toContainText("REL-001");
        await expect(review).toContainText("services/worker");
        await expect(page.locator("body")).not.toContainText(
          result.assessment_id,
        );
        const before = requests.slice();
        if (locale === "ru") {
          const lang = button(page, /Russian|Русский/);
          await lang.press("Enter");
          await expect(lang).toBeFocused();
          await expect(page.getByText("Модуль Go").first()).toBeVisible();
        }
        if (theme === "light") {
          const mode = button(page, /Dark theme|Тёмная тема/);
          await mode.press("Enter");
          await expect(mode).toBeFocused();
        }
        await expect(profile(page, "custom")).toBeChecked();
        await expect(page.getByRole("checkbox", { checked: true })).toHaveCount(
          2,
        );
        await expect(review).toContainText("REL-001");
        expect(requests).toEqual(before);
        for (const control of [
          profile(page, "custom"),
          page.getByRole("checkbox", { checked: true }).first(),
          page.getByRole("checkbox", { checked: true }).last(),
        ]) {
          await control.focus();
          await expect(control).toHaveCSS("outline-style", "solid");
          await checkContrast(page);
        }
        await checkLayout(page);
        await checkContrast(page);
        const selection = page.getByRole("region", {
          name: /Scenario selection|Выбор сценариев/,
        });
        await selection.screenshot({ path: info.outputPath("selection.png") });
        await review.screenshot({ path: info.outputPath("review.png") });
        await page.screenshot({
          path: info.outputPath("full.png"),
          fullPage: true,
        });
      });
test("long catalog data and gate names wrap at 320px and stay literal", async ({
  page,
}, info) => {
  await page.setViewportSize({ width: 320, height: 900 });
  const id = `id-${"X".repeat(90)}`;
  const label = `<img src='/probe'>${"Z".repeat(80)}`;
  const marker = "synthetic-private-marker";
  const leaked: string[] = [];
  page.on("console", (m) => {
    if (m.text().includes(marker)) leaked.push(m.text());
  });
  page.on("request", (r) => {
    if (r.url().includes("probe") || r.url().includes(marker))
      leaked.push(r.url());
  });
  await open(page);
  await page.route("**/api/v1/scenarios", async (route) => {
    const response = await route.fetch();
    const json = await response.json();
    json.scenarios.push({
      ...json.scenarios[0],
      id,
      languages: ["future"],
      optional: true,
      cwe: "CWE-1",
      description: { en: label, ru: label },
    });
    expect(matches("Catalog", json)).toBe(true);
    await route.fulfill({ response, json });
  });
  await button(page, load).click();
  await profile(page, "extended").check();
  await page.route(
    "**/api/v1/config/validate",
    async (route) => {
      const response = await route.fetch();
      const json = {
        ...(await response.json()),
        scenario_ids: [id],
        gate_names: [label],
      };
      expect(matches("Review", json)).toBe(true);
      await route.fulfill({ response, json });
    },
    { times: 1 },
  );
  await submit(page);
  await expect(settings(page)).toContainText(id);
  await button(page, /Russian/).click();
  await expect(settings(page)).toContainText(label);
  await expect(page.locator("main img")).toHaveCount(0);
  await checkLayout(page);
  await checkContrast(page);
  await settings(page).screenshot({ path: info.outputPath("long.png") });
  await page.route("**/api/v1/config/validate", (route) =>
    route.fulfill({ status: 401, contentType: "text/html", body: marker }),
  );
  await button(page, "Проверить конфигурацию").click();
  await expect(page.getByRole("textbox").first()).toHaveValue("");
  await expect(settings(page)).toHaveCount(0);
  await expect(page.locator("body")).not.toContainText(marker);
  expect(
    await page.evaluate(() =>
      JSON.stringify([
        history.state,
        localStorage,
        sessionStorage,
        location.href,
      ]),
    ),
  ).not.toContain(marker);
  expect(leaked).toEqual([]);
});
test("contrast guard detects a hidden checkbox focus cue", async ({ page }) => {
  await open(page);
  await button(page, load).press("Enter");
  await profile(page, "custom").check();
  const box = page.getByRole("checkbox").first();
  await box.press("Space");
  await page.addStyleTag({
    content:
      "input[type=checkbox]:focus-visible{outline-color:var(--color-selected)}",
  });
  await expect(checkContrast(page)).rejects.toThrow(/focus/);
});
