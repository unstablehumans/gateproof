import { readFileSync } from "node:fs";
import { expect } from "@playwright/test";
import { matches } from "../../src/shared/api/validate";
import { checkContrast } from "../assertions/accessibility";
import { checkLayout } from "../assertions/layout";
import { displays, header } from "../components/Header";
import { mockOrigin } from "../fixtures/mock-session";
import { checked } from "../fixtures/responses";
import { validationURL as checkURL, test } from "../fixtures/test";

const success = /^(Configuration validated|Конфигурация проверена)\.$/;
const marker = "version: synthetic-private-value";

test("W04 editor binds targets, upload, template and diagnostics without losing keyboard focus", async ({
  page,
  project,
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
  await project.openEditor();
  await project.target(/^worker/).check();
  await project.validate.press("Enter");
  await expect(page.getByText(success)).toBeVisible();
  await expect(project.validate).toBeFocused();
  await project.editor.explicit.click();
  await project.editor.template.press("Enter");
  await expect(project.editor.yaml).toHaveValue("version: 1\n");
  await expect(page.getByText("Document loaded.")).toBeVisible();
  await expect(project.editor.template).toBeFocused();
  await project.editor.yaml.fill("version: 1\nlimits:\n  timeout: 1h\n");
  await project.validate.press("Enter");
  await expect(page.getByText(success)).toBeVisible();
  const choose = page.waitForEvent("filechooser");
  await project.editor.file.press("Enter");
  page.once("dialog", (dialog) => dialog.accept());
  const contents = readFileSync("mock/explicit.yaml");
  await (await choose).setFiles({
    name: "synthetic-private-file.yml",
    mimeType: "text/plain",
    buffer: contents,
  });
  await expect(project.editor.yaml).toHaveValue(contents.toString());
  await expect(page.getByText("Document loaded.")).toBeVisible();
  await expect(project.editor.file).toBeFocused();
  await expect(project.editor.input).toHaveValue("");
  await project.validate.press("Enter");
  await expect(page.getByText(/Clear the target/)).toBeVisible();
  await page.getByRole("button", { name: /Clear target/ }).click();
  await project.validate.press("Enter");
  await expect(page.getByText(success)).toBeVisible();
  await expect(page.getByRole("radio")).toHaveCount(1);
  await expect(page.getByRole("radio")).not.toBeChecked();
  await project.editor.yaml.fill(marker);
  await project.validate.press("Enter");
  await expect(page.getByText(/Line 1.*Column 10/)).toBeVisible();
  await expect(project.validate).toBeFocused();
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
    ].map((p) => `${mockOrigin}/api/v1/${p}`),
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
  await project.editor.yaml.fill("version: 1\ngates: []");
  await project.validate.press("Enter");
  await expect(page.getByText(/Server policy/)).toBeVisible();
  await project.editor.yaml.fill("\\".repeat(525000));
  await project.validate.press("Enter");
  await expect(page.getByText(/Request rejected/)).toBeVisible();
  await page.reload();
  await expect(project.editor.yaml).toHaveCount(0);
  await project.openEditor("https://git.example.test/team/empty.git");
  await expect(project.editor.yaml).toHaveValue("");
});

for (const { width, locale, theme } of displays)
  test(`configuration ${width} ${locale} ${theme}`, async ({
    page,
    project,
  }, info) => {
    await page.setViewportSize({ width, height: 800 });
    await project.openEditor();
    await project.editor.explicit.press("Enter");
    const area = project.editor.yaml;
    await expect(area).toBeEditable();
    await area.fill("version: 1");
    await area.press("End");
    await area.press("Enter");
    await expect(area).toHaveValue("version: 1\n");
    await area.fill(`version: 1\n# ${"x".repeat(220)}`);
    expect(await area.evaluate((el) => el.clientWidth >= el.scrollWidth)).toBe(
      true,
    );
    await area.press("Tab");
    await expect(project.validate).toBeFocused();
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
    await project.validate.press("Enter");
    await expect(page.getByText(/Line 1.*Column 10/)).toBeVisible();
    const original = await area.inputValue();
    if (locale === "ru") {
      const language = header(page).russian;
      await language.press("Enter");
      await expect(language).toBeFocused();
    }
    if (theme === "light") {
      const light = header(page).toggle;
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
    const panel = project.editor.panel;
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
    await project.validate.press("Enter");
    await expect(page.getByText(success)).toBeVisible();
    await expect(project.validate).toBeFocused();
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
  project,
}, info) => {
  await project.openEditor();
  const api = project.target(/^api/);
  await api.check();
  await project.editor.explicit.click();
  const document =
    "version: 1\ntargets:\n  - id: module\n    language: go\n    path: services/new-module\n";
  await project.editor.input.setInputFiles({
    name: "project.yaml",
    mimeType: "text/yaml",
    buffer: Buffer.from(document),
  });
  await expect(project.editor.yaml).toHaveValue(document);
  const review = JSON.parse(
    readFileSync("../api/examples/setup.json", "utf8"),
  )[7].response;
  const discovery = {
    ...review,
    allow_custom_targets: false,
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
  await project.validate.press("Enter");
  await expect(page.getByText(/Clear the target/)).toBeVisible();
  await page.getByRole("button", { name: /Clear target/ }).press("Enter");
  await expect(api).toBeFocused();
  await project.validate.press("Enter");
  const target = page.getByRole("radio", {
    name: /^module.*services\/new-module/,
  });
  await expect(page.getByRole("radio")).toHaveCount(1);
  await expect(target).toBeVisible();
  await expect(target).not.toBeChecked();
  await target.press("Space");
  await expect(target).toBeChecked();
  await project.editor.yaml.fill("version: 1\n");
  await expect(api).toBeVisible();
  await expect(api).not.toBeChecked();
  await expect(target).toHaveCount(0);
  await expect(page.getByText(/Target selection cleared/)).toBeVisible();
  await page.screenshot({ path: info.outputPath("reset.png"), fullPage: true });
  await page.reload();
  await expect(project.editor.yaml).toHaveCount(0);
  await project.openEditor();
  await project.editor.explicit.click();
  await expect(project.editor.yaml).toHaveValue("");
});

test("policy recovery is explicit, accessible and editable before review", async ({
  page,
  project,
}, info) => {
  const inspectURL = `${mockOrigin}/api/v1/projects/inspect`;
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
    return r.fulfill({
      status: 403,
      json: checked("ApiError", { code: "POLICY_DENIED" }),
    });
  });
  await project.openEditor();
  await page.getByRole("radio", { name: /^go:/ }).press("Space");
  await project.validate.press("Enter");
  const load = project.editor.example;
  await expect(load).toBeVisible();
  for (const locale of ["en", "ru"]) {
    if (locale === "ru") await header(page).russian.press("Enter");
    for (const theme of ["light", "dark"]) {
      await header(page).toggle.press("Enter");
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
  await expect(project.editor.yaml).toBeFocused();
  await expect(project.editor.yaml).toHaveValue(
    readFileSync("live/vet.yaml", "utf8"),
  );
  expect(reviews).toBe(1);
  await expect(page.getByRole("checkbox")).toHaveCount(0);
  await project.validate.press("Enter");
  await expect(page.getByText(/Серверная политика/)).toBeVisible();
  await expect(load).toHaveCount(0);
  expect(reviews).toBe(2);
});
