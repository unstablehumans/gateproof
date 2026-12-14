import type { Page } from "@playwright/test";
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
