import { readFileSync, writeFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { expect, type Page } from "@playwright/test";
import { matches } from "../src/shared/api/validate";
import { test } from "./hosted";
import { checkContrast, checkLayout } from "./layout";
import { displays, preferences } from "./preferences";
import { analysis, downloads } from "./report";
import { reportExample } from "./responses";

const route = "/#/assessment/import";
const saved = (name: string) =>
  readFileSync(`../internal/report/testdata/saved/${name}.json`, "utf8");
const input = (page: Page) => page.locator("input[type=file]");
function choose(page: Page, data: string) {
  return input(page).setInputFiles({
    name: "private-marker.json",
    mimeType: "application/json",
    buffer: Buffer.from(data),
  });
}
async function drop(page: Page, files: string[], url = false) {
  const dataTransfer = await page.evaluateHandle(
    ({ files, url }) => {
      const data = new DataTransfer();
      for (const text of files)
        data.items.add(new File([text], "private-marker.bin"));
      if (url)
        data.items.add(
          "https://example.invalid/private-marker",
          "text/uri-list",
        );
      return data;
    },
    { files, url },
  );
  try {
    await page.locator("[data-drop]").dispatchEvent("drop", { dataTransfer });
  } finally {
    await dataTransfer.dispose();
  }
}
const legacy = JSON.stringify(reportExample("completed"));
for (const { width, locale, theme } of displays) {
  test(`local ${width} ${locale} ${theme}`, async ({ page }, info) => {
    await page.setViewportSize({ width, height: 820 });
    await page.goto("/");
    await preferences(page).apply(locale, theme);
    await page
      .getByRole("link", { name: /Open JSON report|Открыть JSON-отчёт/ })
      .press("Enter");
    await expect(page.locator("main")).toBeFocused();
    await page.keyboard.press("Tab");
    const picker = page.getByRole("button", {
      name: /Choose JSON file|Выбрать JSON-файл/,
    });
    await expect(picker).toBeFocused();
    await expect(picker).toHaveCSS("outline-style", "solid");
    await checkLayout(page);
    await checkContrast(page);
    await page.screenshot({ path: info.outputPath("picker.png") });
    await choose(page, "<html>private-marker</html>");
    await expect(page.getByRole("alert")).toContainText("JSON");
    await expect(page.locator("main")).not.toContainText("private-marker");
    await checkLayout(page);
    await page.screenshot({ path: info.outputPath("error.png") });
    const dialog = page.waitForEvent("filechooser");
    await picker.press("Enter");
    await (await dialog).setFiles({
      name: "example.json",
      mimeType: "",
      buffer: Buffer.from(legacy),
    });
    await expect(page.locator("h1")).toBeFocused();
    await expect(page.locator("main time,main a,[download]")).toHaveCount(0);
    const filters = page.getByRole("combobox");
    const view = analysis(page);
    await view.select({
      Status: "DETECTED",
      Category: "REL",
      Severity: "high",
      Gate: "unit",
    });
    await view.trigger(/#1 REL-001/).press("Enter");
    const details = view.details(/#1 REL-001/);
    await expect(details).toContainText("TIMEOUT");
    await expect(details).toContainText("vet");
    await expect(details).toContainText(
      /Check the returned error|Проверяйте возвращаемую ошибку/,
    );
    await checkLayout(page);
    await checkContrast(page);
    await page.screenshot({
      path: info.outputPath("report.png"),
      fullPage: true,
    });
    await details.screenshot({ path: info.outputPath("details.png") });
    await page
      .getByRole("button", {
        name: locale === "ru" ? /Английский/ : /Russian/,
      })
      .press("Enter");
    await page.getByRole("button", { name: /theme|тема/ }).press("Enter");
    await expect(details).toBeVisible();
    await expect(view.filters.Gate).toHaveValue("unit");
    await choose(page, legacy);
    await expect(view.filters.Gate).toHaveValue("");
    await expect(details).toHaveCount(0);
    await page
      .getByRole("button", { name: /Close report|Закрыть отчёт/ })
      .press("Enter");
    await expect(picker).toBeFocused();
    await expect(filters).toHaveCount(0);
  });
}

test("first drop, retry and inspection work offline without disclosure", async ({
  page,
  context,
}) => {
  const unexpected: string[] = [];
  page.on("console", (m) => {
    if (m.type() === "error" || m.text().includes("private-marker"))
      unexpected.push(m.text());
  });
  page.on("pageerror", (e) => unexpected.push(e.message));
  page.on("download", (d) => unexpected.push(d.suggestedFilename()));
  await page.addInitScript(() => {
    for (const name of ["localStorage", "sessionStorage", "indexedDB"])
      Object.defineProperty(window, name, {
        get() {
          throw new Error("denied");
        },
      });
  });
  await page.goto(route);
  await expect(input(page)).toHaveCount(1);
  page.on("request", (r) => {
    if (!r.url().startsWith("blob:")) unexpected.push(r.url());
  });
  await context.setOffline(true);
  await drop(page, [saved("v1")]);
  await expect(page.getByText("archived")).toBeVisible();
  await page.getByRole("button", { name: /#1 TLS-099/ }).click();
  await expect(page.locator("main")).not.toContainText("private-marker");
  await expect(page.getByText(/9,007,199\.254740993/)).toBeVisible();
  await expect(page.getByText("Completeness unknown")).toBeVisible();
  for (const files of [[], [legacy, legacy], [legacy]]) {
    await drop(page, files, files.length < 2);
    await expect(page.getByRole("alert")).toContainText("one");
    await expect(page.getByText("archived")).toHaveCount(0);
  }
  await drop(page, ['{"schema_version":9}']);
  await expect(page.getByRole("alert")).toContainText("version");
  await drop(page, ['{"schema_version":2}']);
  await expect(page.getByRole("alert")).toContainText("invalid");
  await drop(page, ["private-marker"]);
  await expect(page.getByRole("alert")).toContainText("JSON");
  const hostile = '<img src="https://example.invalid/private-marker">';
  await drop(page, [
    saved("v2-interrupted").replace(
      "assessment-1",
      JSON.stringify(hostile).slice(1, -1),
    ),
  ]);
  await expect(page.getByText(hostile)).toBeVisible();
  await expect(page.locator("main img, main a, main time")).toHaveCount(0);
  await expect(
    page.getByText("CANCELLED", { exact: true }).first(),
  ).toBeVisible();
  await page.getByRole("button", { name: /#1 CRYPTO-001/ }).click();
  expect(
    await page.evaluate(() => JSON.stringify([location.href, history.state])),
  ).not.toContain("private-marker");
  await page.getByRole("button", { name: "Close report" }).click();
  expect(unexpected).toEqual([]);
});

test("CLI thresholds, partial counts, early failures and history", async ({
  page,
}) => {
  await page.goto(`${route}?id=private-marker`);
  const raw = saved("v2-completed")
    .replace("79.95", "79.95000000000000001")
    .replace("1048576", "9223372036854775807")
    .replace("900000000000", "10800000000000001")
    .replace('"selected": 1', '"partial":0,"selected": 1')
    .replace(
      '"metrics": {\n    "selected"',
      '"metrics": {\n    "partial":1,"selected"',
    );
  await choose(page, raw);
  await expect(page.getByText(/79\.95000000000000001%/)).toBeVisible();
  await page.getByRole("button", { name: "Effective configuration" }).click();
  await expect(page.getByText("9223372036854775807")).toBeVisible();
  await expect(page.getByText(/10,800,000\.000000001/)).toBeVisible();
  await expect(
    page.locator("dt").filter({ hasText: "Partial results" }).locator("+ dd"),
  ).toHaveText(["1", "0"]);
  await choose(page, saved("v2-baseline"));
  await expect(page.getByText(/stopped before scenarios/)).toBeVisible();
  await expect(page.getByRole("table")).toHaveCount(0);
  await choose(page, saved("v2-preparation"));
  await expect(page.getByText("No baseline outcomes recorded.")).toBeVisible();
  await expect(page.getByText("No scenarios were reported.")).toBeVisible();
  await page.getByRole("navigation").getByText("Home").click();
  await page.goBack();
  await expect(input(page)).toHaveCount(1);
  await expect(page.locator("main")).not.toContainText(
    /assessment-1|private-marker/,
  );
  await choose(page, legacy);
  await expect(page.getByRole("combobox")).toHaveCount(4);
  await page.reload();
  await expect(page.getByRole("combobox")).toHaveCount(0);
  expect(
    await page.evaluate(() =>
      JSON.stringify([localStorage, sessionStorage, history.state]),
    ),
  ).not.toMatch(/REL-001|deca000|private-marker.json/);
});

test("reopens downloads from authorized Web and both standalone viewers after access loss", async ({
  page,
  hosted: openReport,
}, info) => {
  const report = reportExample("v2");
  if (!matches("ReportV2", report)) throw Error("Invalid fixture");
  const { assessment_id, url: hosted } = await openReport(report);
  const filesOnPage = downloads(page);
  const json = await (await filesOnPage.save("JSON", "click")).path();
  const html = info.outputPath("web.html");
  await (await filesOnPage.save("HTML", "click")).saveAs(html);
  const cli = info.outputPath("cli.html");
  writeFileSync(
    cli,
    readFileSync("../internal/report/viewer.html", "utf8").replace(
      "{{REPORT}}",
      () =>
        saved("v2-completed")
          .replace("assessment-1", assessment_id)
          .replace("terminal", "html"),
    ),
  );
  const files = [json];
  for (const path of [cli, html]) {
    await page.goto(pathToFileURL(path).href);
    files.push(await (await filesOnPage.save("JSON", "click")).path());
  }
  let calls = 0;
  await page.route("/api/v1/session", async (r) => {
    calls++;
    await r.fulfill({ status: 401 });
  });
  await page.goto(route);
  for (const file of files) {
    await input(page).setInputFiles(file);
    await expect(page.locator("h1")).toBeFocused();
    await expect(page.getByText(assessment_id)).toBeVisible();
    await expect(page.locator("main time")).toHaveCount(0);
    await page.getByRole("button", { name: "Close report" }).click();
  }
  expect(calls).toBe(0);
  await page.goto(hosted);
  await expect(page.getByText("Back to setup")).toBeVisible();
  expect(calls).toBe(1);
  await expect(page.getByText(assessment_id)).toHaveCount(0);
});

for (const hash of ["#assessment/import", "#/assessment/%69mport"]) {
  test(`opens a direct link ${hash} with precise nanoseconds and safe retry`, async ({
    page,
  }) => {
    await page.goto(`/${hash}`);
    await page.locator("[data-drop]").evaluate((target) => {
      const files = new DataTransfer();
      files.items.add(
        new File([new Uint8Array(64 * 1024 * 1024 + 1)], "marker"),
      );
      target.dispatchEvent(
        new DragEvent("drop", {
          bubbles: true,
          cancelable: true,
          dataTransfer: files,
        }),
      );
    });
    await expect(page.getByRole("alert")).toContainText("64 MiB");
    await choose(
      page,
      saved("v1")
        .replace("9007199254740993", "9007199254740991")
        .replaceAll('"duration": 1,', '"duration": 9007199254740989,'),
    );
    await expect(page.getByText(/9,007,199\.254740991/)).toBeVisible();
    await page.getByRole("button", { name: /#1 TLS-099/ }).click();
    await expect(page.getByText(/9,007,199\.254740989/)).toBeVisible();
  });
}

test("distinguishes near-endpoint rates and absent partial counts", async ({
  page,
}) => {
  await page.goto(route);
  const raw = saved("v2-completed")
    .replace('"value": 1', '"value": 0.99999999999999999')
    .replace('"value": 0,', '"value": 1e-500,');
  await choose(page, raw);
  await expect(page.getByText(">99.99%")).toBeVisible();
  await expect(page.getByText("<0.01%")).toBeVisible();
  await expect(page.getByText("Partial results")).toHaveCount(0);
});
