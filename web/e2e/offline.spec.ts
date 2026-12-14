import { readFileSync, writeFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { expect, type Page, type TestInfo, test } from "@playwright/test";
import { matches, type Wire } from "../src/shared/api/validate";
import { reply } from "./evidence";
import { checkContrast, checkLayout } from "./layout";

const viewer = readFileSync("../internal/report/viewer.html", "utf8");
const hostile = '</script><img src="https://example.invalid/x"> & Путь';

function writeFile(info: TestInfo, data: string) {
  const path = info.outputPath("report.html");
  writeFileSync(
    path,
    viewer.replace("{{REPORT}}", () => data),
  );
  return pathToFileURL(path).href;
}

function sample() {
  const report: unknown = JSON.parse(
    readFileSync("../api/examples/report-v2.json", "utf8"),
  )[0].response;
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

async function online(page: Page, report: Wire["ReportV2"]) {
  const expires_at = "2038-01-02T03:04:05Z";
  const { assessment_id, state, baseline } = report;
  const root = `/api/v1/assessments/${assessment_id}`;
  await page.route("/api/v1/session", (route) =>
    reply(route, "Session", { expires_at }),
  );
  await page.route(root, (route) =>
    reply(route, "Snapshot", {
      expires_at,
      assessment_id,
      state,
      baseline,
      completed: 2,
      total: 2,
      sequence: 11,
      logs: [],
      truncated: false,
      report: "available",
    }),
  );
  await page.route(`${root}/report`, (route) => reply(route, "Report", report));
  await page.goto(`/#/assessment/${assessment_id}/report`);
}

async function inspect(page: Page) {
  await expect(page.getByText(hostile)).toBeVisible();
  for (const [name, value] of Object.entries({
    Status: "BLOCKED",
    Category: "CRYPTO",
    Severity: "high",
    Gate: "lint",
  })) {
    await page.getByRole("combobox", { name, exact: true }).selectOption(value);
  }
  const details = page.getByRole("button", { name: /Details #1 CRYPTO-001/ });
  await details.press("Enter");
  await expect(details).toBeFocused();
  await expect(details).toHaveAttribute("aria-expanded", "true");
  await expect(page.getByText("QLT-001")).toHaveCount(0);
  return page.locator(".analysis").screenshot();
}

test("the portable file matches the production report, reloads and saves unfiltered JSON offline", async ({
  page,
  browser,
}, info) => {
  const report = sample();
  const data = JSON.stringify(report)
    .replaceAll("<", "\\u003c")
    .replace("95.5", "95.500000000000000001");
  await online(page, report);
  const expected = await inspect(page);
  const context = await browser.newContext({ offline: true });
  const local = await context.newPage();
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
  await expect(local.locator("img,nav,time")).toHaveCount(0);
  for (const width of [1280, 320]) {
    await local.setViewportSize({ width, height: 850 });
    for (const locale of ["EN", "RU"]) {
      await local
        .getByRole("button", { name: new RegExp(`^${locale}`) })
        .press("Enter");
      for (const theme of ["dark", "light"]) {
        const button = local.getByRole("button", {
          name: /Dark theme|Тёмная тема/,
        });
        if (
          (await button.getAttribute("aria-pressed")) !==
          String(theme === "dark")
        )
          await button.press("Space");
        await expect(
          local.getByRole("button", { name: /#1 CRYPTO-001/ }),
        ).toHaveAttribute("aria-expanded", "true");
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
  await context.close();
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
