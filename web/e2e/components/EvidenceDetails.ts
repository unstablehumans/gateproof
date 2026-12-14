import type { Locator } from "@playwright/test";

export function evidenceDetails(panel: Locator) {
  return {
    trigger: (name: RegExp) => panel.getByRole("button", { name }),
    details: (name: RegExp) => panel.getByRole("region", { name }),
  };
}
