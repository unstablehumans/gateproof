import { readFileSync, writeFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { expect, type Page, type TestInfo } from "@playwright/test";
import { matches } from "../../src/shared/api/validate";
import { checkContrast } from "../assertions/accessibility";
import { checkLayout } from "../assertions/layout";
import { header } from "../components/Header";
import { downloads } from "../components/ReportDownloads";
import { test } from "../fixtures/hosted";
import { reportExample } from "../fixtures/responses";
import { reportPage } from "../pages/ReportPage";

const viewer = readFileSync("../internal/report/viewer.html", "utf8");
const hostile =
  '</script><img src="https://example.invalid/x"> & Путь {{REPORT}} $&';

function writeFile(info: TestInfo, data: string) {
  const path = info.outputPath("report.html");
  writeFileSync(
    path,
    viewer.replace("{{REPORT}}", () => data),
  );
  return pathToFileURL(path).href;
}

function sample() {
  const report = reportExample("v2");
  if (!matches("ReportV2", report)) throw Error("Missing example");
  report.selection.format = "html";
  report.selection.locale = "en";
  report.project.name = hostile;
  report.threshold = {
    minimum_percent: 95.5,
    confirmed: true,
    reason: "confirmed",
  };
  const first = report.scenarios[0];
  if (!first) throw Error("Missing scenario");
  report.scenarios.push({
    ...first,
    id: "QLT-001",
    category: "QLT",
    severity: "low",
    verdict: "MISSED",
    gates: [],
    evidence: [],
  });
  return report;
}

async function inspect(page: Page) {
  const usage = page.getByRole("region", { name: "Observed peaks" });
  await expect(usage.getByText("200 B")).toBeVisible();
  await expect(usage.getByText("Partial coverage")).toBeVisible();
  const summary = usage.getByText("Disk at observed peak");
  await expect(usage.getByText("Build cache")).toBeHidden();
  await summary.press("Enter");
  await expect(summary).toBeFocused();
  await expect(usage.getByText("Build cache")).toBeVisible();
  await expect(usage.getByText(/4[\s,]?096 B/)).toBeVisible();
  await expect(page.getByText(hostile)).toBeVisible();
  await reportPage(page).select({
    Status: "BLOCKED",
    Category: "CRYPTO",
    Severity: "high",
    Gate: "lint",
  });
  const details = page.getByRole("button", { name: /Details #1 CRYPTO-001/ });
  await details.press("Enter");
  await expect(details).toBeFocused();
  await expect(details).toHaveAttribute("aria-expanded", "true");
  await expect(page.getByText("QLT-001")).toHaveCount(0);
  return page.locator(".analysis").screenshot();
}

test("the portable file matches the production report, reloads and saves unfiltered JSON offline", async ({
  page,
  local,
  hosted,
}, info) => {
  const report = sample();
  const data = JSON.stringify(report)
    .replaceAll("<", "\\u003c")
    .replace("95.5", "95.500000000000000001");
  await hosted(report, { total: 2 });
  const expected = await inspect(page);

  const errors: string[] = [];
  local.on("request", (request) => {
    if (!request.url().startsWith("file:")) errors.push(request.url());
  });
  local.on("pageerror", (error) => errors.push(error.message));
  local.on("console", (message) => {
    if (message.type() === "error") errors.push(message.text());
  });
  await local.addInitScript(() => {
    for (const key of ["localStorage", "sessionStorage"])
      Object.defineProperty(window, key, {
        get() {
          throw Error("Storage denied");
        },
      });
  });
  await local.goto(writeFile(info, data));
  await expect(local.getByText("Saved report")).toBeVisible();
  await local.reload();
  await expect(local.getByText(/95\.500000000000000001/)).toBeVisible();
  expect((await inspect(local)).equals(expected)).toBe(true);
  await expect(local.locator("img,nav,time,a:not(.skip)")).toHaveCount(0);
  for (const width of [1280, 320]) {
    await local.setViewportSize({ width, height: 850 });
    for (const locale of ["EN", "RU"]) {
      await local
        .getByRole("button", { name: new RegExp(`^${locale}`) })
        .press("Enter");
      for (const theme of ["dark", "light"] as const) {
        await header(local).setTheme(theme);
        await expect(
          local.getByRole("button", { name: /#1 CRYPTO-001/ }),
        ).toHaveAttribute("aria-expanded", "true");
        await expect(
          local.getByText(locale === "RU" ? "Кеш сборки" : "Build cache"),
        ).toBeVisible();
        await checkLayout(local);
        await checkContrast(local);
        await local.screenshot({
          path: info.outputPath(`${locale}-${theme}-${width}.png`),
          fullPage: true,
        });
      }
    }
  }
  const download = local.waitForEvent("download");
  await local.getByRole("button", { name: "Скачать JSON" }).press("Enter");
  expect(readFileSync(await (await download).path(), "utf8")).toBe(data);
  await local.getByRole("button", { name: "Сбросить фильтры" }).press("Enter");
  await expect(local.getByRole("button", { name: /#2 QLT-001/ })).toBeVisible();
  expect(errors).toEqual([]);
});

test("a damaged report cannot trigger a download or remote read", async ({
  page,
}, info) => {
  const requests: string[] = [];
  page.on("request", (r) => requests.push(r.url()));
  const url = writeFile(info, "{private-marker");
  await page.goto(url);
  await expect(page.getByText("Could not load report")).toBeVisible();
  await expect(page.getByText("private-marker")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Download JSON" })).toHaveCount(
    0,
  );
  expect(requests).toEqual([url]);
});

for (const [reason, field] of [
  ["mismatched total", '"other_bytes":513'],
  ["duplicate field", '"other_bytes":0,"other_bytes":512'],
  ["rounded fraction", '"other_bytes":512.000000000000001'],
] as const) {
  test(`offline report rejects invalid disk details (${reason})`, async ({
    local,
  }, info) => {
    const data = JSON.stringify(sample()).replaceAll("<", "\\u003c");
    expect(data).toContain('"other_bytes":512');
    await local.goto(writeFile(info, data.replace('"other_bytes":512', field)));
    await expect(local.getByText("Could not load report")).toBeVisible();
    await expect(
      local.getByRole("button", { name: "Download JSON" }),
    ).toHaveCount(0);
  });
}

test("hosted HTML export remains usable offline after the owner loses access", async ({
  page,
  local,
  hosted,
}, info) => {
  const report = sample();
  report.selection.format = "json";
  await hosted(report, { total: 2 });
  await expect(page.getByText(/Available until/)).toBeVisible();
  const html = page.getByRole("button", { name: "Download HTML" });
  await html.focus();
  for (const width of [320, 1280]) {
    await page.setViewportSize({ width, height: 860 });
    for (const lang of ["EN", "RU"]) {
      await page
        .getByRole("button", { name: new RegExp(`^${lang}`) })
        .press("Enter");
      for (const dark of [false, true]) {
        await header(page).setTheme(dark ? "dark" : "light");
        const button = downloads(page).html;
        await button.focus();
        await expect(button).toBeFocused();
        await checkLayout(page);
        await checkContrast(page);
        await page.screenshot({
          path: info.outputPath(
            `export-${lang}-${dark ? "dark" : "light"}-${width}.png`,
          ),
          fullPage: true,
        });
      }
    }
  }
  const pending = page.waitForEvent("download");
  await page.getByRole("button", { name: "Скачать HTML" }).press("Enter");
  const download = await pending;
  expect(download.suggestedFilename()).toBe(
    `gateproof-${report.assessment_id}.html`,
  );
  const path = info.outputPath("saved.html");
  await download.saveAs(path);
  await page.context().clearCookies();
  await page.close();

  const requests: string[] = [];
  local.on("request", (r) => requests.push(r.url()));
  await local.goto(pathToFileURL(path).href);
  await expect(local.getByText(hostile)).toBeVisible();
  await expect(local.locator("img,nav,time")).toHaveCount(0);
  const json = local.waitForEvent("download");
  await local.getByRole("button", { name: "Download JSON" }).press("Enter");
  expect(JSON.parse(readFileSync(await (await json).path(), "utf8"))).toEqual(
    report,
  );
  expect(requests).toEqual([pathToFileURL(path).href]);
});
