import { readFileSync } from "node:fs";
import { expect, type Page, test } from "@playwright/test";
import { matches } from "../src/shared/api/validate";
import { checkContrast, checkLayout } from "./layout";

const mock = "http://127.0.0.1:4174/#/assessment";
const sample = "https://git.example.test/team/sample.git";
const inspect = /Inspect project|Проверить проект/;
const validate = /Validate configuration|Проверить конфигурацию/;
const explicit = /Use my YAML|Свой YAML/;
const file = /Load file|Загрузить файл/;
const template = /Load template|Загрузить шаблон/;
const success = /^(Configuration validated|Конфигурация проверена)\.$/;
const checkURL = "http://127.0.0.1:4174/api/v1/config/validate";
const marker = "version: synthetic-private-value";
const yaml = (page: Page) =>
  page.getByRole("textbox", { name: /YAML document|Документ YAML/ });
const button = (page: Page, name: RegExp) => page.getByRole("button", { name });
async function open(page: Page, url = sample) {
  await page.goto(mock);
  await button(page, /Set up project/).click();
  await page.getByRole("textbox", { name: "Git URL" }).fill(url);
  await button(page, inspect).click();
  await expect(button(page, validate)).toBeVisible();
}
test("W04 editor binds targets, upload, template and diagnostics without losing keyboard focus", async ({
  page,
}, info) => {
  await page.setViewportSize({ width: 320, height: 800 });
  const paths: string[] = [];
  const errors: string[] = [];
  page.on("request", (r) => {
    if (new URL(r.url()).pathname.startsWith("/api/")) paths.push(r.url());
  });
  page.on("console", (m) => {
    if (
      m.text().includes(marker) ||
      (m.type() === "error" && !m.text().includes("Failed to load resource"))
    )
      errors.push(m.text());
  });
  page.on("pageerror", (err) => errors.push(err.message));
  await open(page);
  await page.getByRole("radio", { name: /^worker/ }).check();
  await button(page, validate).press("Enter");
  await expect(page.getByText(success)).toBeVisible();
  await expect(button(page, validate)).toBeFocused();
  await button(page, explicit).click();
  await button(page, template).press("Enter");
  await expect(yaml(page)).toHaveValue("version: 1\n");
  await expect(page.getByText("Document loaded.")).toBeVisible();
  await expect(button(page, template)).toBeFocused();
  await yaml(page).fill("version: 1\nlimits:\n  timeout: 1h\n");
  await button(page, validate).press("Enter");
  await expect(page.getByText(success)).toBeVisible();
  const choose = page.waitForEvent("filechooser");
  await button(page, file).press("Enter");
  page.once("dialog", (dialog) => dialog.accept());
  const contents = readFileSync("mock/explicit.yaml");
  await (await choose).setFiles({
    name: "synthetic-private-file.yml",
    mimeType: "text/plain",
    buffer: contents,
  });
  await expect(yaml(page)).toHaveValue(contents.toString());
  await expect(page.getByText("Document loaded.")).toBeVisible();
  await expect(button(page, file)).toBeFocused();
  await expect(page.locator("input[type=file]")).toHaveValue("");
  await button(page, validate).press("Enter");
  await expect(page.getByText(/Clear the target/)).toBeVisible();
  await button(page, /Clear target/).click();
  await button(page, validate).press("Enter");
  await expect(page.getByText(success)).toBeVisible();
  await expect(page.getByRole("radio")).toHaveCount(1);
  await expect(page.getByRole("radio")).not.toBeChecked();
  await yaml(page).fill(marker);
  await button(page, validate).press("Enter");
  await expect(page.getByText(/Line 1.*Column 10/)).toBeVisible();
  await expect(button(page, validate)).toBeFocused();
  await page.screenshot({
    path: info.outputPath("w04-invalid.png"),
    fullPage: true,
  });
  expect(paths).toEqual(
    [
      "session",
      "capabilities",
      "projects/inspect",
      "config/validate",
      "config/template",
      ...Array(4).fill("config/validate"),
    ].map((p) => `http://127.0.0.1:4174/api/v1/${p}`),
  );
  expect(
    await page.evaluate(() =>
      JSON.stringify([
        history.state,
        localStorage,
        sessionStorage,
        location.href,
      ]),
    ),
  ).not.toContain("synthetic-private");
  expect(errors).toEqual([]);
  await yaml(page).fill("version: 1\ngates: []");
  await button(page, validate).press("Enter");
  await expect(page.getByText(/Server policy/)).toBeVisible();
  await yaml(page).fill("\\".repeat(525000));
  await button(page, validate).press("Enter");
  await expect(page.getByText(/Request rejected/)).toBeVisible();
  await page.reload();
  await expect(yaml(page)).toHaveCount(0);
  await open(page, "https://git.example.test/team/empty.git");
  await expect(yaml(page)).toHaveValue("");
});

for (const width of [320, 1280])
  for (const locale of ["en", "ru"])
    for (const theme of ["dark", "light"])
      test(`configuration ${width} ${locale} ${theme}`, async ({
        page,
      }, info) => {
        await page.setViewportSize({ width, height: 800 });
        await open(page);
        await button(page, explicit).press("Enter");
        const area = yaml(page);
        await expect(area).toBeEditable();
        await area.fill("version: 1");
        await area.press("End");
        await area.press("Enter");
        await expect(area).toHaveValue("version: 1\n");
        await area.fill(`version: 1\n# ${"x".repeat(220)}`);
        expect(
          await area.evaluate((el) => el.clientWidth >= el.scrollWidth),
        ).toBe(true);
        await area.press("Tab");
        await expect(button(page, validate)).toBeFocused();
        await area.fill("version: invalid\nlimits:\n  timeout: 0s\n");
        const json = {
          code: "INVALID_CONFIG",
          diagnostics: [
            { field: "config", reason: "INVALID", line: 1, column: 10 },
            { field: "limits", reason: "OUT_OF_RANGE", line: 3 },
          ],
        };
        expect(matches("ApiError", json)).toBe(true);
        await page.route(
          checkURL,
          (route) => route.fulfill({ status: 422, json }),
          { times: 1 },
        );
        await button(page, validate).press("Enter");
        await expect(page.getByText(/Line 1.*Column 10/)).toBeVisible();
        const original = await area.inputValue();
        if (locale === "ru") {
          const language = button(page, /Russian|Русский/);
          await language.press("Enter");
          await expect(language).toBeFocused();
        }
        if (theme === "light") {
          const light = button(page, /Dark theme|Тёмная тема/);
          await light.press("Enter");
          await expect(light).toBeFocused();
        }
        await expect(area).toHaveValue(original);
        await expect(
          page.getByText(/Line 1.*Column 10|Строка 1.*Столбец 10/),
        ).toBeVisible();
        await expect(
          page.getByRole("listitem").filter({ hasText: "INVALID" }),
        ).toContainText(/Line 1.*Column 10|Строка 1.*Столбец 10/);
        await expect(
          page.getByRole("listitem").filter({ hasText: "OUT_OF_RANGE" }),
        ).toHaveText(/(Line|Строка) 3$/);
        await checkLayout(page);
        await checkContrast(page);
        const panel = page.getByRole("region", {
          name: /^Configuration$|^Конфигурация$/,
        });
        await panel.screenshot({ path: info.outputPath("error-panel.png") });
        await page.screenshot({
          path: info.outputPath("diagnostics.png"),
          fullPage: true,
        });
        await area.fill("version: 1\n");
        await expect(page.getByText(/OUT_OF_RANGE/)).toHaveCount(0);
        await expect(
          page.getByText(/Line 1.*Column 10|Строка 1.*Столбец 10/),
        ).toHaveCount(0);
        await button(page, validate).press("Enter");
        await expect(page.getByText(success)).toBeVisible();
        await expect(button(page, validate)).toBeFocused();
        await checkLayout(page);
        await checkContrast(page);
        await panel.screenshot({ path: info.outputPath("valid-panel.png") });
        await page.screenshot({
          path: info.outputPath("valid.png"),
          fullPage: true,
        });
      });

test("discovery after 422 requires an explicit choice and editing the file restores inspection", async ({
  page,
}, info) => {
  await open(page);
  const api = page.getByRole("radio", { name: /^api/ });
  await api.check();
  await button(page, explicit).click();
  const document =
    "version: 1\ntargets:\n  - id: module\n    language: go\n    path: services/new-module\n";
  await page.locator("input[type=file]").setInputFiles({
    name: "project.yaml",
    mimeType: "text/yaml",
    buffer: Buffer.from(document),
  });
  await expect(yaml(page)).toHaveValue(document);
  const review = JSON.parse(
    readFileSync("../api/examples/setup.json", "utf8"),
  )[7].response;
  const discovery = {
    ...review,
    targets: [{ id: "module", language: "go", path: "services/new-module" }],
  };
  const error = { code: "AMBIGUOUS_TARGET" };
  expect(matches("Review", discovery)).toBe(true);
  expect(matches("ApiError", error)).toBe(true);
  await page.route(
    checkURL,
    (route) => {
      const body = route.request().postDataJSON();
      if (!matches("Setup", body)) throw Error("Unexpected setup");
      expect(body.config).toEqual({ source: "explicit", yaml: document });
      return body.target_id
        ? route.fulfill({ status: 422, json: error })
        : route.fulfill({ json: discovery });
    },
    { times: 2 },
  );
  await button(page, validate).press("Enter");
  await expect(page.getByText(/Clear the target/)).toBeVisible();
  await button(page, /Clear target/).press("Enter");
  await expect(api).toBeFocused();
  await button(page, validate).press("Enter");
  const target = page.getByRole("radio", {
    name: /^module.*services\/new-module/,
  });
  await expect(page.getByRole("radio")).toHaveCount(1);
  await expect(target).toBeVisible();
  await expect(target).not.toBeChecked();
  await target.press("Space");
  await expect(target).toBeChecked();
  await yaml(page).fill("version: 1\n");
  await expect(api).toBeVisible();
  await expect(api).not.toBeChecked();
  await expect(target).toHaveCount(0);
  await expect(page.getByText(/Target selection cleared/)).toBeVisible();
  await page.screenshot({ path: info.outputPath("reset.png"), fullPage: true });
  await page.reload();
  await expect(yaml(page)).toHaveCount(0);
  await open(page);
  await button(page, explicit).click();
  await expect(yaml(page)).toHaveValue("");
});

test("policy recovery is explicit, accessible and editable before review", async ({
  page,
}, info) => {
  const inspectURL = "http://127.0.0.1:4174/api/v1/projects/inspect";
  const inspection = {
    revision: "a".repeat(40),
    has_repository_config: true,
    targets: [{ id: "go:.", language: "go", path: "." }],
  };
  expect(matches("Inspection", inspection)).toBe(true);
  await page.route(inspectURL, (r) => r.fulfill({ json: inspection }));
  let reviews = 0;
  await page.route(checkURL, (r) => {
    reviews++;
    return r.fulfill({ status: 403, json: { code: "POLICY_DENIED" } });
  });
  await open(page);
  await page.getByRole("radio", { name: /^go:/ }).press("Space");
  await button(page, validate).press("Enter");
  const load = button(page, /Load go vet example|Загрузить пример go vet/);
  await expect(load).toBeVisible();
  for (const locale of ["en", "ru"]) {
    if (locale === "ru") await button(page, /Russian/).press("Enter");
    for (const theme of ["light", "dark"]) {
      await button(page, /Dark theme|Тёмная тема/).press("Enter");
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
      await expect(page.locator("html")).toHaveAttribute("lang", locale);
      for (const width of [320, 1280]) {
        await page.setViewportSize({ width, height: 800 });
        await load.focus();
        await expect(load).toBeFocused();
        await checkLayout(page);
        await checkContrast(page);
        await page.screenshot({
          path: info.outputPath(`recovery-${locale}-${theme}-${width}.png`),
          fullPage: true,
        });
      }
    }
  }
  await load.press("Enter");
  await expect(yaml(page)).toBeFocused();
  await expect(yaml(page)).toHaveValue(readFileSync("live/vet.yaml", "utf8"));
  expect(reviews).toBe(1);
  await expect(page.getByRole("checkbox")).toHaveCount(0);
  await button(page, validate).press("Enter");
  await expect(page.getByText(/Серверная политика/)).toBeVisible();
  await expect(load).toHaveCount(0);
  expect(reviews).toBe(2);
});
