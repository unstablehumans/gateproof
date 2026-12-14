import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { expect, type Page, test } from "@playwright/test";
import { matches } from "../src/shared/api/validate";

export async function inspectReport(
  page: Page,
  origin: string,
  id: string,
  body: string,
) {
  const report: unknown = JSON.parse(body);
  if (!matches("ReportV2", report)) throw Error("Invalid schema 2 document");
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
  await page.getByRole("link", { name: "Open report" }).press("Enter");
  await expect(page.getByText(id, { exact: true })).toBeVisible();
  await page.reload();
  await expect(page.getByText(id, { exact: true })).toBeVisible();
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
  const matrix = page.getByRole("table", { name: "Scenario × Gate" });
  await expect(matrix.locator('td[data-label="vet"]')).toHaveText([
    "BLOCKED",
    "MISSED",
  ]);
  for (const [name, value] of [
    ["Status", "BLOCKED"],
    ["Category", "QLT"],
    ["Severity", "low"],
    ["Gate", "vet"],
  ] as const) {
    await page.getByRole("combobox", { name, exact: true }).selectOption(value);
  }
  await expect(matrix).not.toContainText("QLT-002");
  const details = page.getByRole("button", { name: /Details #1 QLT-001/ });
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
  await page.getByRole("button", { name: /Russian/ }).press("Enter");
  await expect(page.getByText(first.recommendations.ru)).toBeVisible();
  const url = `${origin}/api/v1/assessments/${id}/report`;
  const fresh = page.waitForResponse(
    (r) => r.url() === url && r.status() === 200,
  );
  const saving = page.waitForEvent("download");
  await page.getByRole("button", { name: "Скачать JSON" }).press("Enter");
  expect(await (await fresh).json()).toEqual(report);
  const file = await saving;
  expect(file.suggestedFilename()).toBe(`gateproof-${id}.json`);
  const path = test.info().outputPath("download.json");
  await file.saveAs(path);
  expect(JSON.parse(readFileSync(path, "utf8"))).toEqual(report);
  const htmlRead = page.waitForResponse(
    (r) => r.url() === url && r.status() === 200,
  );
  const htmlSaving = page.waitForEvent("download");
  await page.getByRole("button", { name: "Скачать HTML" }).press("Enter");
  expect(await (await htmlRead).json()).toEqual(report);
  const html = await htmlSaving;
  expect(html.suggestedFilename()).toBe(`gateproof-${id}.html`);
  const portable = test.info().outputPath("download.html");
  await html.saveAs(portable);
  const data = readFileSync(portable, "utf8").match(
    /<script type="application\/json" id="report">([\s\S]*?)<\/script>/,
  )?.[1];
  expect(JSON.parse(data ?? "null")).toEqual(report);
  await page.getByRole("button", { name: /Английский/ }).press("Enter");
  const other = await page.context().browser()?.newContext();
  if (!other) throw Error("Missing browser");
  const headers = { Origin: origin, "X-GateProof-Request": "1" };
  try {
    expect(
      (
        await other.request.post(`${origin}/api/v1/session`, { headers })
      ).status(),
    ).toBe(201);
    expect((await other.request.get(url)).status()).toBe(404);
    const foreign = await other.newPage();
    await foreign.goto(page.url());
    await expect(foreign.getByText("Report not found")).toBeVisible();
    await expect(foreign.locator("main")).not.toContainText(id);
    await expect(
      foreign.getByRole("button", { name: /Download (HTML|JSON)/ }),
    ).toHaveCount(0);
    expect(
      (
        await other.request.delete(`${origin}/api/v1/session`, { headers })
      ).status(),
    ).toBe(204);
  } finally {
    await other.close();
  }
  return () => {
    const out = execFileSync(
      "go",
      ["run", "../cmd/gateproof", "report", path, "--locale", "ru"],
      { encoding: "utf8" },
    );
    expect(out).toContain("QLT-001");
    expect(out).toContain("QLT-002");
    expect(out).toContain("BLOCKED");
    expect(out).toContain("MISSED");
  };
}
