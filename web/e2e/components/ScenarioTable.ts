import type { Locator } from "@playwright/test";

export function scenarioTable(panel: Locator) {
  return {
    matrix: panel.getByRole("table", {
      name: /^(Scenario × Gate|Сценарий × Проверка)$/,
    }),
    results: panel.getByRole("table", {
      name: /^(Scenario results|Результаты сценариев)$/,
    }),
  };
}
