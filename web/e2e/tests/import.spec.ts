import { readFileSync, writeFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { expect } from "@playwright/test";
import { matches } from "../../src/shared/api/validate";
import { checkContrast } from "../assertions/accessibility";
import { checkReportHelp } from "../assertions/help";
import { checkDiskRows, checkLayout } from "../assertions/layout";
import { displays, header } from "../components/Header";
import { downloads } from "../components/ReportDownloads";
import { test } from "../fixtures/hosted";
import { reportExample } from "../fixtures/responses";
import { homePage } from "../pages/HomePage";
import { importPage } from "../pages/ImportPage";
import { reportPage } from "../pages/ReportPage";

const saved = (name: string) =>
  readFileSync(`../internal/report/testdata/saved/${name}.json`, "utf8");
const legacy = JSON.stringify(reportExample("completed"));
for (const { width, locale, theme } of displays) {
  test(`local ${width} ${locale} ${theme}`, async ({ page }, info) => {
    const local = importPage(page);
    await page.setViewportSize({ width, height: 820 });
    const home = homePage(page);
    await home.open();
    await header(page).apply(locale, theme);
    await home.importReport.press("Enter");
    await expect(page.locator("main")).toBeFocused();
    await page.keyboard.press("Tab");
    const { picker } = local;
    await expect(picker).toBeFocused();
    await expect(picker).toHaveCSS("outline-style", "solid");
    await checkLayout(page);
    await checkContrast(page);
    await page.screenshot({ path: info.outputPath("picker.png") });
    await local.setJSON("<html>private-marker</html>");
    await expect(local.error).toContainText("JSON");
    await expect(page.locator("main")).not.toContainText("private-marker");
    await checkLayout(page);
    await page.screenshot({ path: info.outputPath("error.png") });
    await local.chooseByKeyboard("open", {
      name: "example.json",
      mimeType: "",
      buffer: Buffer.from(legacy),
    });
    await expect(page.locator("h1")).toBeFocused();
    await expect(page.locator("main time,[download]")).toHaveCount(0);
    await checkReportHelp(page, locale);
    const filters = page.getByRole("combobox");
    const view = reportPage(page, locale);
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
    const gate = reportPage(page, locale === "ru" ? "en" : "ru").filters.Gate;
    await expect(gate).toHaveValue("unit");
    await local.setJSON(legacy);
    await expect(gate).toHaveValue("");
    await expect(details).toHaveCount(0);
    const controls = header(page);
    await (locale === "ru" ? controls.russian : controls.english).press(
      "Enter",
    );
    await controls.setTheme(theme);
    const sample = JSON.parse(
      readFileSync("../api/examples/report-v2.json", "utf8"),
    )[0].response;
    if (theme === "dark") {
      const disk = sample.resource_usage.disk;
      disk.peak_breakdown.workspace_bytes +=
        Number.MAX_SAFE_INTEGER - disk.peak_bytes;
      disk.peak_bytes = Number.MAX_SAFE_INTEGER;
    }
    await local.setJSON(JSON.stringify(sample));
    const summary = page.getByText(
      locale === "ru" ? "Состав диска на пике" : "Disk at observed peak",
    );
    await summary.press("Enter");
    await expect(summary).toBeFocused();
    await checkDiskRows(summary);
    await expect(
      page.getByText(locale === "ru" ? "Кеш сборки" : "Build cache"),
    ).toBeVisible();
    await checkLayout(page);
    await checkContrast(page);
    await page
      .getByRole("region", {
        name: locale === "ru" ? "Наблюдаемые пики" : "Observed peaks",
      })
      .screenshot({ path: info.outputPath("peak.png") });
    await local.close.press("Enter");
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
  const local = importPage(page);
  await local.open();
  await expect(local.input).toHaveCount(1);
  page.on("request", (r) => {
    if (!r.url().startsWith("blob:")) unexpected.push(r.url());
  });
  await context.setOffline(true);
  await local.drop([saved("v1")]);
  await expect(page.getByText("archived")).toBeVisible();
  await page.getByRole("button", { name: /#1 TLS-099/ }).click();
  await expect(page.locator("main")).not.toContainText("private-marker");
  await expect(page.getByText(/9,007,199\.254740993/)).toBeVisible();
  await expect(page.getByText("Completeness unknown")).toBeVisible();
  for (const files of [[], [legacy, legacy], [legacy]]) {
    await local.drop(files, files.length < 2);
    await expect(local.error).toContainText("one");
    await expect(page.getByText("archived")).toHaveCount(0);
  }
  await local.drop(['{"schema_version":9}']);
  await expect(local.error).toContainText("version");
  await local.drop(['{"schema_version":2}']);
  await expect(local.error).toContainText("invalid");
  await local.drop(["private-marker"]);
  await expect(local.error).toContainText("JSON");
  const hostile = '<img src="https://example.invalid/private-marker">';
  await local.drop([
    saved("v2-interrupted").replace(
      "assessment-1",
      JSON.stringify(hostile).slice(1, -1),
    ),
  ]);
  await expect(page.getByText(hostile)).toBeVisible();
  await expect(page.locator("main img, main time")).toHaveCount(0);
  await checkReportHelp(page, "en");
  await expect(
    page.getByText("CANCELLED", { exact: true }).first(),
  ).toBeVisible();
  await page.getByRole("button", { name: /#1 CRYPTO-001/ }).click();
  expect(
    await page.evaluate(() => JSON.stringify([location.href, history.state])),
  ).not.toContain("private-marker");
  await expect(local.close).toHaveAccessibleName("Close report");
  await local.close.click();
  expect(unexpected).toEqual([]);
});

test("CLI thresholds, partial counts, early failures and history", async ({
  page,
}) => {
  const local = importPage(page);
  await page.goto("/#/assessment/import?id=private-marker");
  const raw = saved("v2-completed")
    .replace("79.95", "79.95000000000000001")
    .replace("1048576", "9223372036854775807")
    .replace("900000000000", "10800000000000001")
    .replace('"selected": 1', '"partial":0,"selected": 1')
    .replace(
      '"metrics": {\n    "selected"',
      '"metrics": {\n    "partial":1,"selected"',
    );
  await local.setJSON(raw);
  await expect(page.getByText(/79\.95000000000000001%/)).toBeVisible();
  await page.getByRole("button", { name: "Effective configuration" }).click();
  await expect(page.getByText("9223372036854775807")).toBeVisible();
  await expect(page.getByText(/10,800,000\.000000001/)).toBeVisible();
  await expect(
    page.locator("dt").filter({ hasText: "Partial results" }).locator("+ dd"),
  ).toHaveText(["1", "0"]);
  await local.setJSON(saved("v2-baseline"));
  await expect(page.getByText(/stopped before scenarios/)).toBeVisible();
  await expect(page.getByRole("table")).toHaveCount(0);
  await local.setJSON(saved("v2-preparation"));
  await expect(page.getByText("No baseline outcomes recorded.")).toBeVisible();
  await expect(page.getByText("No scenarios were reported.")).toBeVisible();
  await page.getByRole("navigation").getByText("Home").click();
  await page.goBack();
  await expect(local.input).toHaveCount(1);
  await expect(page.locator("main")).not.toContainText(
    /assessment-1|private-marker/,
  );
  await local.setJSON(legacy);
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
  const local = importPage(page);
  await local.open();
  for (const file of files) {
    await local.input.setInputFiles(file);
    await expect(page.locator("h1")).toBeFocused();
    await expect(page.getByText(assessment_id)).toBeVisible();
    await expect(page.locator("main time")).toHaveCount(0);
    const usage = page.getByRole("region", { name: "Observed peaks" });
    if (file === files[1])
      await expect(usage.getByText("Unavailable")).toHaveCount(2);
    else await expect(usage.getByText("200 B")).toBeVisible();
    await expect(local.close).toHaveAccessibleName("Close report");
    await local.close.click();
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
    const local = importPage(page);
    await page.goto(`/${hash}`);
    await local.dropZone.evaluate((target) => {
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
    await expect(local.error).toContainText("64 MiB");
    await local.setJSON(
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
  const local = importPage(page);
  await local.open();
  const raw = saved("v2-completed")
    .replace('"value": 1', '"value": 0.99999999999999999')
    .replace('"value": 0,', '"value": 1e-500,');
  await local.setJSON(raw);
  await expect(page.getByText(">99.99%")).toBeVisible();
  await expect(page.getByText("<0.01%")).toBeVisible();
  await expect(page.getByText("Partial results")).toHaveCount(0);
});
