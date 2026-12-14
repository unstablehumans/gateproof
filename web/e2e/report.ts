import { readFileSync } from "node:fs";
import { expect, type Page } from "@playwright/test";
import { matches } from "../src/shared/api/validate";

export function analysis(page: Page) {
  const panel = page.getByRole("region", {
    name: /^(Scenario analysis|Анализ сценариев)$/,
  });
  const filter = (name: RegExp) => panel.getByRole("combobox", { name });
  const filters = {
    Status: filter(/^(Status|Статус)$/),
    Category: filter(/^(Category|Категория)$/),
    Severity: filter(/^(Severity|Серьёзность)$/),
    Gate: filter(/^(Gate|Проверка)$/),
  };
  return {
    panel,
    filters,
    matrix: panel.getByRole("table", {
      name: /^(Scenario × Gate|Сценарий × Проверка)$/,
    }),
    results: panel.getByRole("table", {
      name: /^(Scenario results|Результаты сценариев)$/,
    }),
    reset: panel.getByRole("button", {
      name: /^(Reset filters|Сбросить фильтры)$/,
    }),
    trigger: (name: RegExp) => panel.getByRole("button", { name }),
    details: (name: RegExp) => panel.getByRole("region", { name }),
    async select(values: Partial<Record<keyof typeof filters, string>>) {
      for (const name of Object.keys(filters) as (keyof typeof filters)[]) {
        const value = values[name];
        if (value !== undefined) await filters[name].selectOption(value);
      }
    },
  };
}

export function downloads(page: Page) {
  const json = page.getByRole("button", {
    name: /^(Download JSON|Скачать JSON)$/,
  });
  const html = page.getByRole("button", {
    name: /^(Download HTML|Скачать HTML)$/,
  });
  async function save(
    format: "JSON" | "HTML",
    via: "click" | "Enter" = "Enter",
  ) {
    const pending = page.waitForEvent("download");
    const button = format === "JSON" ? json : html;
    if (via === "click") await button.click();
    else await button.press(via);
    return pending;
  }
  return { json, html, save };
}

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
