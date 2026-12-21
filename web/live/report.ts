import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { expect, type Page, test } from "@playwright/test";
import { embeddedReport } from "../e2e/assertions/downloads";
import { header } from "../e2e/components/Header";
import { downloads } from "../e2e/components/ReportDownloads";
import { executionPage } from "../e2e/pages/ExecutionPage";
import { reportPage } from "../e2e/pages/ReportPage";
import { matches } from "../src/shared/api/validate";

export async function inspectReport(
  page: Page,
  origin: string,
  id: string,
  body: string,
) {
  const report: unknown = JSON.parse(body);
  if (!matches("ReportV2", report)) throw Error("Invalid schema 2 document");
  const usage = report.resource_usage;
  if (!usage) throw Error("Missing observed peaks");
  expect(usage.memory.coverage).toBe("partial");
  expect(usage.memory.peak_bytes).toBeGreaterThan(0);
  expect(usage.disk.peak_bytes).toBeGreaterThan(0);
  const status = await page.request.get(
    `${origin}/api/v1/assessments/${id}?activity=1&resources=1`,
  );
  expect(status.status()).toBe(200);
  const snapshot: unknown = await status.json();
  if (!matches("TerminalSnapshot", snapshot))
    throw Error("Invalid terminal status");
  expect(snapshot.resource_usage).toEqual({
    ...usage,
    revision: expect.any(Number),
  });
  const first = report.scenarios[0];
  if (!first) throw Error("No scenario");
  expect(first.evidence).toMatchObject([
    {
      gate_name: "vet",
      rule: "unreachable code",
      file: "internal/gateproof/qlt001/unreachable.go",
      line: 9,
    },
  ]);
  expect(report.metrics.prevention_rate).toEqual({
    available: true,
    value: 0.5,
  });
  expect(report.categories).toMatchObject([
    { category: "QLT", metrics: { evaluated: 2, blocked: 1, missed: 1 } },
  ]);
  await executionPage(page).report.press("Enter");
  await expect(page.getByText(id, { exact: true })).toBeVisible();
  await page.reload();
  await expect(page.getByText(id, { exact: true })).toBeVisible();
  const peaks = page.getByRole("region", { name: "Observed peaks" });
  for (const metric of [usage.memory, usage.disk])
    await expect(
      peaks.getByTitle(`${metric.peak_bytes} B`, { exact: true }).first(),
    ).toBeVisible();
  await expect(page.getByText("Repository root")).toBeVisible();
  await expect(page.getByText(report.project.revision)).toBeVisible();
  const baseline = page.getByRole("region", { name: "Baseline" });
  await expect(baseline).toContainText("vet");
  await expect(baseline).toContainText("Passed");
  for (const name of ["Effectiveness", "QLT"]) {
    const metrics = page.getByRole("region", { name, exact: true });
    await expect(
      metrics.getByText("Prevention", { exact: true }).locator("+ dd"),
    ).toHaveText("50%");
  }
  await page
    .getByRole("button", { name: "Effective configuration" })
    .press("Enter");
  await expect(
    page.getByRole("region", { name: "Effective configuration" }),
  ).toContainText("QLT-002");
  const view = reportPage(page);
  const { matrix } = view;
  await expect(matrix.locator('td[data-label="vet"]')).toHaveText([
    "BLOCKED",
    "MISSED",
  ]);
  await view.select({
    Status: "BLOCKED",
    Category: "QLT",
    Severity: "low",
    Gate: "vet",
  });
  await expect(matrix).not.toContainText("QLT-002");
  const details = view.trigger(/Details #1 QLT-001/);
  await details.press("Enter");
  await expect(details).toBeFocused();
  const evidence = page.getByRole("list", { name: "Evidence" });
  await expect(evidence).toContainText(
    "internal/gateproof/qlt001/unreachable.go",
  );
  await expect(evidence).toContainText("unreachable code");
  await expect(evidence).toContainText("vet");
  await expect(evidence.getByText("9", { exact: true })).toBeVisible();
  await expect(page.getByText(first.recommendations.en)).toBeVisible();
  await header(page).russian.press("Enter");
  await expect(page.getByText(first.recommendations.ru)).toBeVisible();
  const url = `${origin}/api/v1/assessments/${id}/report`;
  await expect(downloads(page).json).toHaveAccessibleName("Скачать JSON");
  await expect(downloads(page).html).toHaveAccessibleName("Скачать HTML");
  const saved = await saveAuthorized(page, url, id, "Enter");
  expect(saved.report).toEqual(report);
  await header(page).english.press("Enter");
  await checkForeignAccess(page, origin, id, url);
  return saved.path;
}

export async function saveAuthorized(
  page: Page,
  url: string,
  id: string,
  via: "click" | "Enter",
) {
  const files = downloads(page);
  async function save(format: "JSON" | "HTML") {
    const [response, file] = await Promise.all([
      page.waitForResponse(
        (r) => r.url() === url && r.request().method() === "GET",
      ),
      files.save(format, via),
    ]);
    expect(response.status()).toBe(200);
    const name = format.toLowerCase();
    expect(file.suggestedFilename()).toBe(`gateproof-${id}.${name}`);
    const path = test.info().outputPath(`download.${name}`);
    await file.saveAs(path);
    const raw = readFileSync(path, "utf8");
    const report: unknown =
      format === "JSON" ? JSON.parse(raw) : embeddedReport(raw);
    if (!matches("ReportV2", report)) throw Error("Invalid authorized report");
    expect(report.assessment_id).toBe(id);
    expect(report).toEqual(await response.json());
    return { path, report };
  }
  const json = await save("JSON");
  const html = await save("HTML");
  expect(html.report).toEqual(json.report);
  return json;
}

async function checkForeignAccess(
  page: Page,
  origin: string,
  id: string,
  url: string,
) {
  const other = await page.context().browser()?.newContext();
  if (!other) throw Error("Missing browser");
  const headers = { Origin: origin, "X-GateProof-Request": "1" };
  try {
    expect(
      (
        await other.request.post(`${origin}/api/v1/session`, { headers })
      ).status(),
    ).toBe(201);
    try {
      expect((await other.request.get(url)).status()).toBe(404);
      const foreign = await other.newPage();
      await foreign.goto(page.url());
      await expect(foreign.getByText("Report not found")).toBeVisible();
      await expect(foreign.locator("main")).not.toContainText(id);
      await expect(
        foreign.getByRole("button", { name: /Download (HTML|JSON)/ }),
      ).toHaveCount(0);
    } finally {
      expect(
        (
          await other.request.delete(`${origin}/api/v1/session`, { headers })
        ).status(),
      ).toBe(204);
    }
  } finally {
    await other.close();
  }
}

export function replayOffline(path: string) {
  const out = execFileSync(
    "go",
    ["run", "../cmd/gateproof", "report", path, "--locale", "ru"],
    { encoding: "utf8" },
  );
  expect(out).toContain("QLT-001");
  expect(out).toContain("QLT-002");
  expect(out).toContain("BLOCKED");
  expect(out).toContain("MISSED");
}
