import { chromium, expect, type Page } from "@playwright/test";

export async function verifySite(page: Page, base: string, revision: string) {
  const failures: string[] = [];
  const root = new URL(base);
  page.on("pageerror", (error) => failures.push(error.message));
  page.on("requestfailed", (request) => failures.push(request.url()));
  page.on("request", (request) => {
    const url = new URL(request.url());
    if (
      url.origin !== root.origin ||
      !(
        url.pathname === root.pathname ||
        url.pathname.startsWith(`${root.pathname}assets/`)
      )
    )
      failures.push(request.url());
  });
  page.on("response", (response) => {
    if (response.status() >= 400) failures.push(response.url());
  });
  page.on("console", (message) => {
    if (message.type() === "error") failures.push(message.text());
  });
  const response = await page.goto(base);
  if (!response?.ok()) throw Error(`HTTP ${response?.status()}`);
  const actual = await page
    .locator("meta[name=revision]")
    .getAttribute("content");
  if (actual !== revision)
    throw Error(`Expected revision ${revision}, saw ${actual}`);
  await expect(page.getByText("Scenario verdicts")).toBeVisible();
  await page.getByRole("link", { name: "View demo report" }).click();
  await expect(
    page.getByRole("heading", { name: "Demo Report" }),
  ).toBeVisible();
  await expect(page.getByRole("button", { name: "Download JSON" })).toHaveCount(
    0,
  );
  await page.getByRole("link", { name: "Online Assessment" }).click();
  await expect(
    page.getByRole("main").getByText("No active assessment"),
  ).toBeVisible();
  const picker = page.getByRole("combobox", { name: "Screen and state" });
  await picker.selectOption("project");
  await page.getByRole("button", { name: "Inspect project" }).click();
  const worker = page.getByRole("radio", { name: /^worker/ });
  await worker.check();
  await expect(worker).toBeChecked();
  await page.getByRole("button", { name: "Validate configuration" }).click();
  await expect(page.getByText("Configuration validated.")).toBeVisible();
  await expect(worker).toBeChecked();
  await picker.selectOption("mixed");
  const matrix = page.getByRole("table", { name: "Scenario × Gate" });
  await expect(matrix.getByText("REL-002")).toBeVisible();
  await page.reload();
  await expect(matrix.getByText("REL-001")).toBeVisible();
  await page.getByRole("combobox", { name: "Status" }).selectOption("DETECTED");
  await page.getByRole("combobox", { name: "Gate" }).selectOption("unit");
  await expect(matrix.getByRole("rowheader")).toHaveCount(1);
  await expect(matrix.getByRole("cell", { name: "TIMEOUT" })).toBeVisible();
  await page.getByRole("button", { name: "Reset filters" }).click();
  await expect(matrix.getByText("REL-002")).toBeVisible();
  await page.getByRole("button", { name: "Dark theme" }).click();
  await page.getByRole("button", { name: /Russian/ }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  await expect(page.locator("html")).toHaveAttribute("lang", "ru");
  await expect(
    page.getByRole("heading", { name: "Отчёт об оценке" }),
  ).toBeVisible();
  await expect(page.getByText("Синтетические данные")).toBeVisible();
  expect(failures).toEqual([]);
}

if (import.meta.main) {
  const { PAGE_URL, GITHUB_SHA } = process.env;
  if (!PAGE_URL || !GITHUB_SHA) throw Error("Set PAGE_URL and GITHUB_SHA");
  console.log(`Checking ${PAGE_URL} at ${GITHUB_SHA}`);
  const browser = await chromium.launch();
  try {
    for (let attempt = 1; attempt <= 6; attempt++) {
      const page = await browser.newPage();
      page.setDefaultTimeout(7000);
      try {
        await verifySite(page, PAGE_URL, GITHUB_SHA);
        console.log("Published preview verified");
        break;
      } catch (error) {
        if (attempt === 6) throw error;
        console.warn(`Waiting for publication (attempt ${attempt})`);
        await new Promise((resolve) => setTimeout(resolve, 10000));
      } finally {
        await page.close();
      }
    }
  } finally {
    await browser.close();
  }
}
