import { readFileSync } from "node:fs";
import { expect, type Page } from "@playwright/test";
import { matches } from "../../src/shared/api/validate";

import { downloads } from "../components/ReportDownloads";
export async function saveJSON(page: Page) {
  const file = await downloads(page).save("JSON");
  const report: unknown = JSON.parse(readFileSync(await file.path(), "utf8"));
  if (!matches("Report", report)) throw Error("Invalid JSON report");
  expect(file.suggestedFilename()).toBe(
    `gateproof-${report.assessment_id}.json`,
  );
  return report;
}

export function embeddedReport(html: string): unknown {
  const data = html.match(
    /<script type="application\/json" id="report">([\s\S]*?)<\/script>/,
  )?.[1];
  if (!data) throw Error("Missing embedded report");
  return JSON.parse(data);
}
