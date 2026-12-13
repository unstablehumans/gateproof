import { readFileSync } from "node:fs";
import { expect, type Page, test } from "@playwright/test";
import { matches } from "../src/shared/api/validate";
import { inspectDetails, saveJSON } from "./evidence";
import { checkContrast, checkLayout } from "./layout";

const reports = JSON.parse(
  readFileSync("../api/examples/reports.json", "utf8"),
);
const expires_at = "2038-01-02T03:04:05Z";
async function open(
  page: Page,
  kind: "completed" | "partial" | "baseline" | "expired" | "long",
) {
  const report: unknown = structuredClone(
    reports[kind === "partial" ? 1 : 0].response,
  );
  if (!matches("Report", report)) throw new Error("Missing report");
  const { assessment_id, baseline } = report;
  if (kind === "long") {
    const first = report.scenarios[0];
    const gate = first?.gates[0];
    if (!first || !gate) throw Error("Missing sample");
    gate.name = "integration-check-with-a-long-technical-name-east";
    report.scenarios.push({
      ...first,
      id: "REL-002",
      verdict: "MISSED",
      gates: [
        {
          ...gate,
          name: "integration-check-with-a-long-technical-name-west",
          verdict: "MISSED",
        },
      ],
    });
  }
  const failed = kind === "baseline";
  if (failed) {
    const first = baseline[0];
    if (!first) throw new Error("Missing baseline");
    Object.assign(first, { successful: false, blocking: true, exit_code: 1 });
  }
  const status = {
    expires_at,
    assessment_id,
    baseline,
    logs: [],
    truncated: false,
    total: 1,
    sequence: 11,
    completed: failed ? 0 : 1,
    state: failed ? "BASELINE_FAILED" : report.state,
    report: failed ? "unavailable" : "available",
  };
  const root = `/api/v1/assessments/${assessment_id}`;
  const calls: string[] = [];
  await page.route("**/api/**", (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
    calls.push(`${request.method()} ${path}`);
    if (kind === "expired")
      return route.fulfill({
        status: 401,
        json: { code: "SESSION_UNAVAILABLE" },
      });
    if (path === "/api/v1/session")
      return route.fulfill({ json: { expires_at } });
    if (path === root) return route.fulfill({ json: status });
    if (path === `${root}/report`) return route.fulfill({ json: report });
    return route.abort();
  });
  await page.goto(`/#/assessment/${assessment_id}/report`);
  return { calls, root, assessment_id };
}

for (const width of [320, 1280]) {
  for (const locale of ["en", "ru"]) {
    for (const theme of ["dark", "light"]) {
      test(`overview ${width} ${locale} ${theme}`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 800 });
        const { calls, root, assessment_id } = await open(page, "completed");
        await expect(page.getByText(assessment_id)).toBeVisible();
        await page.keyboard.press("Tab");
        await page.keyboard.press("Enter");
        await expect(page.getByRole("main")).toBeFocused();
        await page.keyboard.press("Shift+Tab");
        const toggle = page.getByRole("button", { name: "Dark theme" });
        await expect(toggle).toBeFocused();
        if (theme === "light") await page.keyboard.press("Space");
        await page.keyboard.press("Shift+Tab");
        if (locale === "ru") await page.keyboard.press("Enter");
        const ru = page.getByRole("button", { name: /Russian|Русский/ });
        await expect(ru).toBeFocused();
        await expect(ru).toHaveCSS("outline-style", "solid");
        await expect(page.locator("html")).toHaveAttribute("lang", locale);
        await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
        await expect(page.locator('nav [aria-current="page"]')).toHaveText(
          locale === "ru" ? "Онлайн-оценка" : "Online Assessment",
        );
        await expect(page.getByText("DETECTED").first()).toBeVisible();
        expect(calls).toEqual([
          "GET /api/v1/session",
          `GET ${root}`,
          `GET ${root}/report`,
        ]);
        if (width === 320)
          await expect(page.getByText("sample-1")).toBeInViewport();
        await checkLayout(page);
        const status = page.getByRole("combobox", {
          name: locale === "ru" ? "Статус" : "Status",
        });
        await status.press("d");
        await expect(status).toBeFocused();
        await expect(status).toHaveValue("DETECTED");
        await expect(status).toHaveCSS("outline-style", "solid");
        await checkContrast(page);
        await page
          .getByRole("button", { name: /Reset filters|Сбросить фильтры/ })
          .press("Enter");
        await expect(status).toHaveValue("");
        await expect(page.getByRole("table")).toHaveCount(2);
        expect(calls).toHaveLength(3);
        await page.screenshot({
          path: info.outputPath(`${width}-${locale}-${theme}.png`),
          fullPage: true,
        });
        await inspectDetails(page, info);
      });
    }
  }
}
for (const kind of ["partial", "baseline", "expired"] as const) {
  test(`overview ${kind}`, async ({ page }, info) => {
    const { calls } = await open(page, kind);
    const main = page.getByRole("main");
    if (kind === "partial") {
      await expect(main.getByText("CANCELLED").first()).toBeVisible();
      await expect(
        main.getByRole("table", { name: "Scenario × Gate" }).getByRole("cell"),
      ).toHaveText(["CANCELLED", "Verdict unavailable"]);
      await expect(main.getByText("N/A")).toHaveCount(4);
      await expect(main.getByText("0%")).toBeVisible();
      await expect(main.getByText("Completeness unknown")).toBeVisible();
      await page.getByRole("button", { name: /Details #1/ }).click();
      expect(await saveJSON(page)).toEqual(reports[1].response);
    } else {
      await expect(
        main.getByText(
          kind === "baseline" ? "BASELINE_FAILED" : "Session unavailable",
        ),
      ).toBeVisible();
      await expect(main.getByText("Effectiveness")).toHaveCount(0);
      if (kind === "baseline")
        await expect(main.getByText("Failed", { exact: true })).toBeVisible();
      expect(calls).toHaveLength(kind === "baseline" ? 2 : 1);
    }
    await checkLayout(page);
    await page.screenshot({
      path: info.outputPath(`${kind}.png`),
      fullPage: true,
    });
  });
}

test("production never grants a sample link access from storage or query parameters", async ({
  page,
}) => {
  const reads: string[] = [];
  await page.addInitScript(() =>
    localStorage.setItem("gateproof.preview", "true"),
  );
  await page.route("**/api/**", (route) => {
    reads.push(new URL(route.request().url()).pathname);
    return route.fulfill({
      status: 401,
      json: { code: "SESSION_UNAVAILABLE" },
    });
  });
  await page.goto(
    "/?preview=true#/assessment/face0001-4123-4fdb-8f6e-0123456789ab/report",
  );
  await expect(page.getByText("Session unavailable")).toBeVisible();
  await expect(page.getByRole("combobox")).toHaveCount(0);
  await expect(page.getByText("REL-001")).toHaveCount(0);
  expect(reads).toEqual(["/api/v1/session"]);
});

test("a conflicting filter leaves the exact long gate name readable on mobile", async ({
  page,
}, info) => {
  await page.setViewportSize({ width: 320, height: 800 });
  const name = "integration-check-with-a-long-technical-name-east";
  await open(page, "long");
  const gate = page.getByRole("combobox", { name: "Gate" });
  await gate.selectOption(name);
  await page.getByRole("combobox", { name: "Status" }).selectOption("MISSED");
  const feedback = page.getByRole("status");
  await expect(feedback).toContainText("0 of 2");
  await expect(feedback).toContainText(name);
  await expect(feedback).not.toContainText("west");
  await checkLayout(page);
  await page
    .getByRole("region", { name: "Scenario analysis" })
    .screenshot({ path: info.outputPath("long.png") });
});
