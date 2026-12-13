import { readFileSync } from "node:fs";
import { expect, type Page, type Route, type TestInfo } from "@playwright/test";
import { matches, type Wire } from "../src/shared/api/validate";
import { checkContrast, checkLayout } from "./layout";

export function reply<K extends "Report" | "Session" | "Snapshot" | "ApiError">(
  route: Route,
  schema: K,
  json: Wire[K],
  status = 200,
) {
  expect(route.request().method()).toBe("GET");
  expect(matches(schema, json), schema).toBe(true);
  return route.fulfill({ status, json });
}

export async function inspectDetails(page: Page, info: TestInfo) {
  const trigger = page.getByRole("button", {
    name: /(Details|Подробности) #1 REL-001/,
  });
  await trigger.press("Enter");
  await expect(trigger).toBeFocused();
  await expect(trigger).toHaveAttribute("aria-expanded", "true");
  const details = page.getByRole("region", {
    name: /(Full scenario|Все данные сценария) #1 REL-001/,
  });
  await expect(
    details.getByText(
      /Check the returned error|Проверяйте возвращаемую ошибку/,
    ),
  ).toBeVisible();
  await expect(details.getByText("TIMEOUT")).toBeVisible();
  await checkLayout(page);
  await checkContrast(page);
  const lines = await details.locator("h3 code").evaluate((el) => {
    const range = document.createRange();
    range.selectNodeContents(el);
    return range.getClientRects().length;
  });
  expect(lines).toBe(1);
  await page
    .getByRole("table", { name: /Scenario results|Результаты сценариев/ })
    .screenshot({ path: info.outputPath("details.png") });
  await trigger.press("Space");
  await expect(details).toHaveCount(0);
}

export async function saveJSON(page: Page) {
  const wait = page.waitForEvent("download");
  await page
    .getByRole("button", { name: /Download JSON|Скачать JSON/ })
    .press("Enter");
  const file = await wait;
  const report: unknown = JSON.parse(readFileSync(await file.path(), "utf8"));
  if (!matches("Report", report)) throw Error("Invalid JSON report");
  expect(file.suggestedFilename()).toBe(
    `gateproof-${report.assessment_id}.json`,
  );
  return report;
}
