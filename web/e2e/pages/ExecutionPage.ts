import type { Page } from "@playwright/test";
export function executionPage(page: Page) {
  return {
    cancel: page.getByRole("button", {
      name: /^(Cancel assessment|Отменить оценку)$/,
    }),
    check: page.getByRole("button", {
      name: /^(Check status|Проверить состояние)$/,
    }),
    retry: page.getByRole("button", { name: "Retry launch", exact: true }),
    report: page.getByRole("link", { name: /^(Open report|Открыть отчёт)$/ }),
    state: (state: string) =>
      page.getByRole("status").getByText(state, { exact: true }),
  };
}
