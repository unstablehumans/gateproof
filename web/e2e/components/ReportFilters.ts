import type { Locator } from "@playwright/test";

export function reportFilters(panel: Locator) {
  const filter = (name: RegExp) => panel.getByRole("combobox", { name });
  const filters = {
    Status: filter(/^(Status|Статус)$/),
    Category: filter(/^(Category|Категория)$/),
    Severity: filter(/^(Severity|Серьёзность)$/),
    Gate: filter(/^(Gate|Проверка)$/),
  };
  return {
    filters,
    reset: panel.getByRole("button", {
      name: /^(Reset filters|Сбросить фильтры)$/,
    }),
    async select(values: Partial<Record<keyof typeof filters, string>>) {
      for (const name of Object.keys(filters) as (keyof typeof filters)[]) {
        const value = values[name];
        if (value !== undefined) await filters[name].selectOption(value);
      }
    },
  };
}
