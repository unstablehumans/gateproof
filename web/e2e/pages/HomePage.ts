import type { Page } from "@playwright/test";

export function homePage(page: Page) {
  const main = page.getByRole("main");
  return {
    main,
    open: () => page.goto("/"),
    heading: main.getByRole("heading", {
      name: "GateProof",
      level: 1,
      exact: true,
    }),
    setup: main.getByRole("link", {
      name: /Set up an assessment|Настроить оценку/,
    }),
    demo: main.getByRole("link", {
      name: /View demo report|Открыть демо-отчёт/,
    }),
    importReport: main.getByRole("link", {
      name: /Open JSON report|Открыть JSON-отчёт/,
    }),
  };
}
