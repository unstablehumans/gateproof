import type { Page } from "@playwright/test";
import { evidenceDetails } from "../components/EvidenceDetails";
import { reportFilters } from "../components/ReportFilters";
import { scenarioTable } from "../components/ScenarioTable";

export function reportPage(page: Page) {
  const panel = page.getByRole("region", {
    name: /^(Scenario analysis|Анализ сценариев)$/,
  });
  return {
    async open(id: string) {
      const url = `/#/assessment/${id}/report`;
      await page.goto(url);
      return url;
    },
    panel,
    ...reportFilters(panel),
    ...scenarioTable(panel),
    ...evidenceDetails(panel),
  };
}
