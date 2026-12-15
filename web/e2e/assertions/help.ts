import { expect, type Page } from "@playwright/test";

// No links from the report or its metadata may appear alongside local help.
export async function checkReportHelp(page: Page, locale: "en" | "ru") {
  const links = page.locator("main a");
  const ru = locale === "ru";
  const base = ru ? "/docs/ru/" : "/docs/";
  await expect(links).toHaveText(
    ru
      ? ["Как читать метрики", "Как разобрать находку"]
      : ["How to read the metrics", "Investigate a finding"],
  );
  for (const [i, section] of ["metrics", "investigate"].entries()) {
    const link = links.nth(i);
    await expect(link).toHaveAttribute(
      "href",
      `${base}reports/?interface=web#${section}`,
    );
    await expect(link).toHaveAttribute("target", "_blank");
    await expect(link).toHaveAttribute("rel", "noopener noreferrer");
  }
}
