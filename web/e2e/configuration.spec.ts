import { readFileSync } from "node:fs";
import { expect, type Page, test } from "@playwright/test";
import { checkContrast, checkLayout } from "./layout";

const mock = "http://127.0.0.1:4174/#/assessment";
const preview = "http://127.0.0.1:4175/gateproof/#/assessment?case=";
const sample = "https://git.example.test/team/sample.git";
const inspect = /Inspect project|Проверить проект/;
const validate = /Validate configuration|Проверить конфигурацию/;
const explicit = /Use my YAML|Свой YAML/;
const file = /Load file|Загрузить файл/;
const template = /Load template|Загрузить шаблон/;
const success = /^(Configuration validated|Конфигурация проверена)\.$/;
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

test("Preview discovery can replace an inspected choice, then restore candidates after a fixed edit", async ({
  page,
}, info) => {
  await page.goto(`${preview}config-discovery`);
  await button(page, inspect).click();
  const api = page.getByRole("radio", { name: /^api/ });
  await api.check();
  await button(page, explicit).click();
  await button(page, file).click();
  await expect(yaml(page)).toHaveValue(/module/);
  await button(page, validate).click();
  await expect(page.getByText(/Clear the target/)).toBeVisible();
  await button(page, /Clear target/).click();
  await button(page, validate).click();
  const target = page.getByRole("radio", { name: /^module/ });
  await expect(target).not.toBeChecked();
  await target.check();
  await button(page, /Apply sample edit/).click();
  await expect(yaml(page)).toHaveValue("version: 1\nlimits:\n  timeout: 1h\n");
  await expect(api).not.toBeChecked();
  await expect(page.getByText(/Target selection cleared/)).toBeVisible();
  await page.screenshot({
    path: info.outputPath("config-reset.png"),
    fullPage: true,
  });
  await page.reload();
  await button(page, inspect).click();
  await button(page, explicit).click();
  await expect(yaml(page)).toHaveValue("");
});
for (const width of [320, 1280])
  for (const locale of ["en", "ru"])
    for (const theme of ["dark", "light"])
      for (const surface of ["app", "preview"]) {
        test(`configuration ${surface} ${width} ${locale} ${theme}`, async ({
          page,
        }, info) => {
          await page.setViewportSize({ width, height: 800 });
          const app = surface === "app";
          if (app) await open(page);
          else {
            await page.goto(`${preview}config-diagnostics`);
            await button(page, inspect).press("Enter");
          }
          await button(page, explicit).press("Enter");
          const area = yaml(page);
          if (app) {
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
            await area.fill(marker);
          } else {
            await expect(area).not.toBeEditable();
            await button(page, file).press("Enter");
            await expect(area).toHaveValue(/invalid/);
          }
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
          if (app) await area.fill("version: 1\n");
          else
            await button(page, /Apply sample edit|Изменить пример/).press(
              "Enter",
            );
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
      }
