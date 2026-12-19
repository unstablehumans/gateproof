import { expect } from "@playwright/test";
import { matches } from "../../src/shared/api/validate";
import { checkContrast } from "../assertions/accessibility";
import { checkLayout } from "../assertions/layout";
import { displays, header } from "../components/Header";
import { reply } from "../fixtures/responses";
import { type MockProject, test } from "../fixtures/test";

test("a failed catalog request can be retried by keyboard without restarting inspection", async ({
  page,
  project,
  pause,
}, info) => {
  const paths: string[] = [];
  page.on("request", (r) => {
    const path = new URL(r.url()).pathname;
    if (path.startsWith("/api/v1/")) paths.push(path.slice(8));
  });
  await project.openSelection();
  await pause.route(
    "**/api/v1/scenarios",
    async (route) => {
      await pause.pending;
      await reply(route, "ApiError", { code: "SERVICE_UNAVAILABLE" }, 503);
    },
    { times: 1 },
  );
  const read = project.catalog;
  await read.press("Enter");
  await expect(page.getByText("Loading catalog…")).toBeVisible();
  await read.press("Space");
  await page.screenshot({
    path: info.outputPath("pending.png"),
    fullPage: true,
  });
  pause.release();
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

async function submit(project: MockProject) {
  const response = await project.requestReview();
  return {
    request: response.request().postDataJSON(),
    result: await response.json(),
  };
}
test("combine filters, recover from an empty set and restore inherited settings", async ({
  page,
  project,
}, info) => {
  await project.openSelection();
  await project.catalog.press("Enter");
  await expect(project.selection.profile("Use configuration")).toBeChecked();
  await page.keyboard.press("Tab");
  await expect(project.selection.profile("Use configuration")).toBeFocused();
  await page.keyboard.press("ArrowLeft");
  await expect(project.selection.profile("custom")).toBeChecked();
  await project.validate.press("Enter");
  await expect(page.getByText(/Include at least one/)).toBeVisible();
  await project.selection.option("Include category REL").press("Space");
  await project.selection.option("Include scenario REL-001").press("Space");
  await project.selection.option("Exclude scenario REL-002").press("Space");
  const { request, result } = await submit(project);
  expect(request.selection).toEqual({
    profile: "custom",
    include: { categories: ["REL"], ids: ["REL-001"] },
    exclude: { ids: ["REL-002"] },
  });
  expect(result.scenario_ids).toEqual(["REL-001"]);
  await project.selection.option("Exclude category REL").press("Space");
  expect((await submit(project)).result.code).toBe("INVALID_SELECTION");
  await expect(page.getByText(/Adjust the filters/)).toBeVisible();
  await page.screenshot({
    path: info.outputPath("rejected.png"),
    fullPage: true,
  });
  await project.selection.option("Exclude category REL").press("Space");
  expect((await submit(project)).result.scenario_ids).toEqual(["REL-001"]);
  await project.selection.profile("Use configuration").check();
  const reset = await submit(project);
  expect(reset.request).not.toHaveProperty("selection");
  expect(reset.result.scenario_ids).toEqual(["REL-001", "REL-002"]);
});
test("explicit discovery, confirmed file and command-free template", async ({
  page,
  project,
}, info) => {
  await project.openSelection();
  await project.editor.explicit.click();
  await project.editor.input.setInputFiles("mock/explicit.yaml");
  await expect(page.getByText("Document loaded.")).toBeVisible();
  const discovery = await submit(project);
  expect(discovery.result.assessment_id).toBeUndefined();
  expect(discovery.result.target_preview).toBeUndefined();
  expect(discovery.result.allow_custom_targets).toBe(false);
  const summary = project.review;
  await expect(summary).toContainText("Choose a target");
  await expect(project.target(/^api/)).not.toBeChecked();
  await summary.screenshot({ path: info.outputPath("discovery.png") });
  await project.target(/^api/).check();
  await expect(summary).toHaveCount(0);
  await submit(project);
  await expect(summary).toContainText("10.5 s");
  await expect(summary).toContainText("4096 bytes");
  await expect(summary).not.toContainText("executable");
  page.once("dialog", (dialog) => dialog.accept());
  await project.editor.template.click();
  await expect(page.getByLabel("YAML document")).toHaveValue("version: 1\n");
  await expect(summary).toHaveCount(0);
  await submit(project);
  await expect(summary).toContainText("Review incomplete");
  await expect(summary).toContainText("No gates");
  await summary.screenshot({ path: info.outputPath("incomplete.png") });
});
test("late catalog conflict clears a review and allows a fresh check", async ({
  page,
  project,
}, info) => {
  await page.setViewportSize({ width: 320, height: 800 });
  await project.openSelection();
  await project.target(/^api/).check();
  await submit(project);
  await expect(project.review).toBeVisible();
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
  await project.catalog.click();
  await expect(page.getByText(/Catalog mismatch/)).toBeVisible();
  await expect(project.review).toHaveCount(0);
  await page.screenshot({
    path: info.outputPath("mismatch.png"),
    fullPage: true,
  });
  await page.getByRole("button", { name: /Reload catalog/ }).click();
  await expect(project.selection.profile("Use configuration")).toBeChecked();
  await submit(project);
  await expect(project.review).toBeVisible();
  await page.reload();
  await expect(project.review).toHaveCount(0);
});
for (const { width, locale, theme } of displays)
  test(`selection ${width} ${locale} ${theme}`, async ({
    page,
    project,
  }, info) => {
    await page.setViewportSize({ width, height: 900 });
    const requests: string[] = [];
    page.on("request", (r) => {
      if (r.url().includes("/api/")) requests.push(r.url());
    });
    await project.openSelection();
    await project.target(/^worker/).press("Space");
    await project.catalog.press("Enter");
    await project.selection.profile("custom").check();
    await project.selection.option("Include category REL").press("Space");
    await project.selection.option("Exclude scenario REL-002").press("Space");
    await page.getByText("Conditions", { exact: true }).first().press("Enter");
    const { result } = await submit(project);
    const review = project.review;
    await expect(review).toContainText("REL-001");
    await expect(review).toContainText("services/worker");
    await expect(page.locator("body")).not.toContainText(result.assessment_id);
    const before = requests.slice();
    if (locale === "ru") {
      const lang = header(page).russian;
      await lang.press("Enter");
      await expect(lang).toBeFocused();
      await expect(page.getByText("Модуль Go").first()).toBeVisible();
    }
    if (theme === "light") {
      const mode = header(page).toggle;
      await mode.press("Enter");
      await expect(mode).toBeFocused();
    }
    await expect(project.selection.profile("custom")).toBeChecked();
    await expect(page.getByRole("checkbox", { checked: true })).toHaveCount(2);
    await expect(review).toContainText("REL-001");
    expect(requests).toEqual(before);
    for (const control of [
      project.selection.profile("custom"),
      page.getByRole("checkbox", { checked: true }).first(),
      page.getByRole("checkbox", { checked: true }).last(),
    ]) {
      await control.focus();
      await expect(control).toHaveCSS("outline-style", "solid");
      await checkContrast(page);
    }
    await checkLayout(page);
    await checkContrast(page);
    const selection = project.selection.panel;
    await selection.screenshot({ path: info.outputPath("selection.png") });
    await review.screenshot({ path: info.outputPath("review.png") });
    await page.screenshot({
      path: info.outputPath("full.png"),
      fullPage: true,
    });
  });
test("long catalog data and gate names wrap at 320px and stay literal", async ({
  page,
  project,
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
  await project.openSelection();
  await project.target(/^api/).check();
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
  await project.catalog.click();
  await project.selection.profile("extended").check();
  await page.route(
    "**/api/v1/config/validate",
    async (route) => {
      const response = await route.fetch();
      const json = {
        ...(await response.json()),
        scenario_ids: [id],
        gate_names: [label],
      };
      json.target_preview.gates = [{ name: label, directory: "." }];
      expect(matches("Review", json)).toBe(true);
      await route.fulfill({ response, json });
    },
    { times: 1 },
  );
  await submit(project);
  await expect(project.review).toContainText(id);
  await header(page).russian.click();
  await expect(project.review).toContainText(label);
  await expect(page.locator("main img")).toHaveCount(0);
  await checkLayout(page);
  await checkContrast(page);
  await project.review.screenshot({ path: info.outputPath("long.png") });
  await page.route("**/api/v1/config/validate", (route) =>
    route.fulfill({ status: 401, contentType: "text/html", body: marker }),
  );
  await expect(project.validate).toHaveAccessibleName("Проверить конфигурацию");
  await project.validate.click();
  await expect(page.getByRole("textbox").first()).toHaveValue("");
  await expect(project.review).toHaveCount(0);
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
test("contrast guard detects a hidden checkbox focus cue", async ({
  page,
  project,
}) => {
  await project.openSelection();
  await project.catalog.press("Enter");
  await project.selection.profile("custom").check();
  const box = page.getByRole("checkbox").first();
  await box.press("Space");
  await page.addStyleTag({
    content:
      "input[type=checkbox]:focus-visible{outline-color:var(--color-selected)}",
  });
  await expect(checkContrast(page)).rejects.toThrow(/focus/);
});

for (const { width, locale, theme } of displays)
  test(`directory review ${width} ${locale} ${theme}`, async ({
    page,
    project,
  }, info) => {
    await page.setViewportSize({ width, height: 900 });
    await project.openEditor();
    await project.validate.press("Enter");
    const path = page.getByRole("textbox", {
      name: /Target directory|Каталог оценки/,
    });
    await expect(path).toBeVisible();
    await path.fill("services/api/internal");
    await project.validate.press("Enter");
    await expect(project.review).toContainText(
      "custom:go:services/api/internal",
    );
    await expect(project.review).toContainText("go.mod");
    await header(page).apply(locale, theme);
    await path.focus();
    await expect(path).toHaveCSS("outline-style", "solid");
    await checkLayout(page);
    await checkContrast(page);
    await project.review.screenshot({
      path: info.outputPath("directories.png"),
    });
    await page.screenshot({
      path: info.outputPath("manual.png"),
      fullPage: true,
    });
    await project.consent.check();
    await path.fill("services/api");
    await expect(project.consent).toHaveCount(0);
    await project.validate.press("Enter");
    await expect(project.review).toContainText("api · go · services/api");
    await expect(project.consent).not.toBeChecked();
  });

for (const path of ["services/api", "services/api/internal"])
  test(`launch sends the reviewed path ${path}`, async ({ page, project }) => {
    await project.openEditor();
    await project.validate.click();
    await page.getByRole("textbox", { name: "Target directory" }).fill(path);
    const response = await project.requestReview();
    const setup = response.request().postDataJSON();
    expect(setup.target_path).toBe(path);
    expect(setup.target_id).toBeUndefined();
    await project.consent.check();
    const posted = page.waitForRequest(
      (r) =>
        r.method() === "POST" && r.url().endsWith("/assessments?activity=1"),
    );
    await project.launch.click();
    const request = await posted;
    expect(request.postDataJSON().setup).toEqual(setup);
    expect((await request.response())?.status()).toBe(202);
  });
