import { readFileSync } from "node:fs";
import { expect } from "@playwright/test";
import { checkContrast } from "../assertions/accessibility";
import { embeddedReport } from "../assertions/downloads";
import { checkLayout } from "../assertions/layout";
import { downloads } from "../components/ReportDownloads";
import { test } from "../fixtures/hosted";
import { reply, reportExample } from "../fixtures/responses";
import { reportPage } from "../pages/ReportPage";

for (const status of [401, 404]) {
  test(`HTML retry needs a fresh read and malformed ${status} revokes both downloads`, async ({
    page,
    hosted,
  }, info) => {
    const report = reportExample("v2");
    const { calls, root } = await hosted(report);
    const files = downloads(page);
    const view = reportPage(page);
    await view.trigger(/Details #1/).press("Enter");
    await expect(view.details(/Full scenario/)).toBeVisible();
    const saved: string[] = [];
    page.on("download", (file) => saved.push(file.suggestedFilename()));
    const path = `${root}/report`;
    const read = `GET ${path}`;
    await page.route(
      path,
      (r) => reply(r, "ApiError", { code: "SERVICE_UNAVAILABLE" }, 503),
      { times: 1 },
    );
    await files.html.press("Enter");
    const failure = page.getByText("Could not download the report. Try again.");
    await expect(failure).toBeVisible();
    await expect(files.html).toBeEnabled();
    await checkLayout(page);
    await checkContrast(page);
    await page.screenshot({ path: info.outputPath("export-retry.png") });
    expect(saved).toEqual([]);
    expect(calls).toEqual(["GET /api/v1/session", `GET ${root}`, read, read]);
    const file = await files.save("HTML");
    expect(embeddedReport(readFileSync(await file.path(), "utf8"))).toEqual(
      report,
    );
    await expect(failure).toHaveCount(0);
    expect(calls.slice(4)).toEqual([read]);
    await page.route(
      path,
      (r) =>
        r.fulfill({ status, contentType: "text/html", body: "private-marker" }),
      { times: 1 },
    );
    await files.html.press("Enter");
    await expect(
      page.getByText(status === 401 ? "Access ended" : "Report not found"),
    ).toBeVisible();
    await expect(page.locator("main")).not.toContainText(
      /private-marker|CRYPTO-001/,
    );
    await expect(page.getByText(report.assessment_id)).toHaveCount(0);
    await expect(page.getByRole("table")).toHaveCount(0);
    await expect(page.getByRole("button", { name: /Download/ })).toHaveCount(0);
    await checkLayout(page);
    expect(calls.slice(4)).toEqual([read, read]);
    expect(saved).toEqual([`gateproof-${report.assessment_id}.html`]);
  });
}
