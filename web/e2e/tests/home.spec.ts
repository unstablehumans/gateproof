import { expect, type Page, test } from "@playwright/test";
import { demoReport } from "../../src/home/demoReport";
import { checkContrast } from "../assertions/accessibility";
import { checkReportHelp } from "../assertions/help";
import { checkLayout } from "../assertions/layout";
import { displays, header } from "../components/Header";
import { reply } from "../fixtures/responses";
import { homePage } from "../pages/HomePage";
import { reportPage } from "../pages/ReportPage";

const demo = "#/assessment/demo";
function observe(page: Page, base: string) {
  const unexpected: string[] = [];
  page.on("pageerror", (error) => unexpected.push(error.message));
  page.on("console", (message) => {
    if (
      message.type() === "error" ||
      /orders-api|orders\/store|private-input/.test(message.text())
    )
      unexpected.push(message.text());
  });
  page.on("requestfailed", (request) => unexpected.push(request.url()));
  page.on("request", (request) => {
    if (request.url() !== base && !request.url().startsWith(`${base}assets/`))
      unexpected.push(request.url());
  });
  page.on("worker", (worker) => unexpected.push(worker.url()));
  page.on("download", (file) => unexpected.push(file.suggestedFilename()));
  return unexpected;
}

for (const { width, locale, theme } of displays)
  test(`production ${width} ${locale} ${theme}`, async ({
    page,
    baseURL,
  }, info) => {
    const site = `${baseURL}/`;
    const unexpected = observe(page, site);
    await page.setViewportSize({ width, height: 800 });
    const home = homePage(page);
    await home.open();
    const ru = locale === "ru";
    await header(page).apply(locale, theme);
    const { main, setup, demo: open } = home;
    await expect(page.getByRole("combobox")).toHaveCount(0);
    await expect(page.getByRole("navigation").getByRole("link")).toHaveCount(2);
    await page
      .getByRole("link", {
        name: /Skip to content|К основному содержимому/,
      })
      .press("Enter");
    await expect(main).toBeFocused();
    await page.keyboard.press("Tab");
    await expect(setup).toBeFocused();
    await expect(setup).toHaveCSS("outline-style", "solid");
    await expect(setup).toBeInViewport();
    await checkLayout(page);
    await checkContrast(page);
    await page.screenshot({
      path: info.outputPath("home.png"),
      fullPage: true,
    });
    await page.keyboard.press("Tab");
    await expect(open).toBeFocused();
    await expect(open).toHaveCSS("outline-style", "solid");
    await expect(open).toBeInViewport();
    await page.keyboard.press("Enter");
    await expect(page).toHaveURL(site + demo);
    await expect(main).toBeFocused();
    await page.reload();
    const heading = main.getByRole("heading", {
      level: 1,
      name: ru ? "Демо-отчёт" : "Demo Report",
    });
    await expect(heading).toBeVisible();
    await expect(page.locator("nav [aria-current]")).toHaveText(
      ru ? "Онлайн-оценка" : "Online Assessment",
    );
    await expect(main.locator("time, [download]")).toHaveCount(0);
    await checkReportHelp(page, locale);
    await expect(main.getByRole("button", { name: /JSON/ })).toHaveCount(0);
    await checkLayout(page);
    await checkContrast(page);
    await page.screenshot({
      path: info.outputPath("demo.png"),
      fullPage: true,
    });
    const view = reportPage(page, locale);
    const { panel: analysis, filters } = view;
    await expect(analysis).toHaveAccessibleName(
      ru ? "Анализ сценариев" : "Scenario analysis",
    );
    await expect(filters.Status).toHaveAccessibleName(ru ? "Статус" : "Status");
    await expect(filters.Gate).toHaveAccessibleName(ru ? "Проверка" : "Gate");
    await view.select({ Status: "DETECTED", Gate: "tests" });
    await expect(analysis.getByText("TIMEOUT")).toBeVisible();
    await expect(analysis.getByText("QLT-001")).toHaveCount(0);
    await analysis.screenshot({ path: info.outputPath("filtered.png") });
    const trigger = view.trigger(/#1 REL-001/);
    await trigger.press("Enter");
    await expect(trigger).toBeFocused();
    const details = view.details(/#1 REL-001/);
    await expect(details.getByText(/Demo Report|Демо-отчёт/)).toBeVisible();
    await expect(details.getByText("orders/store.go")).toBeVisible();
    await expect(details.getByText("TIMEOUT")).toBeVisible();
    await checkLayout(page);
    await checkContrast(page);
    await details.screenshot({ path: info.outputPath("evidence.png") });
    await trigger.press("Space");
    await expect(details).toHaveCount(0);
    await expect(filters.Category).toHaveAccessibleName(
      ru ? "Категория" : "Category",
    );
    await filters.Category.selectOption("QLT");
    await expect(analysis.getByRole("table")).toHaveCount(0);
    await analysis.screenshot({ path: info.outputPath("empty.png") });
    await view.reset.press("Enter");
    await expect(analysis.getByText("QLT-001").first()).toBeVisible();
    await page.goBack();
    await expect(open).toBeVisible();
    await page.goForward();
    await expect(heading).toBeVisible();
    await expect(filters.Status).toHaveValue("");
    await page
      .getByRole("navigation")
      .getByRole("link", { name: /Home|Главная/ })
      .click();
    await setup.press("Enter");
    await expect(
      main.getByText(/No active assessment|Нет активной оценки/),
    ).toBeVisible();
    await expect(page).toHaveURL(`${site}#/assessment`);
    expect(unexpected).toEqual([]);
    expect(await page.context().cookies()).toEqual([]);
    expect(await page.evaluate(() => Object.keys(sessionStorage))).toEqual([]);
    expect(
      await page.evaluate(() =>
        Object.keys(localStorage).filter(
          (k) => !["gateproof.theme", "gateproof.locale"].includes(k),
        ),
      ),
    ).toEqual([]);
  });

test("injected values cannot replace demo content or authorize its ID", async ({
  page,
}) => {
  const reads: string[] = [];
  await page.addInitScript(() =>
    localStorage.setItem("gateproof.report", "private-input"),
  );
  const id = demoReport.assessment_id;
  page.on("request", (request) => {
    const path = new URL(request.url()).pathname;
    if (path.startsWith("/api/")) reads.push(path);
  });
  await page.route("/api/v1/session", (route) =>
    reply(route, "Session", { setup_expires_at: "2099-01-02T03:04:05Z" }),
  );
  await page.route(`/api/v1/assessments/${id}`, (route) =>
    reply(route, "ApiError", { code: "NOT_FOUND" }, 404),
  );
  await page.goto(`/${demo}?case=project&report=private-input`);
  await expect(page.getByText("orders-api")).toBeVisible();
  await expect(page.getByText(/private-input/)).toHaveCount(0);
  await expect(
    page.getByRole("link", { name: "Skip to content" }),
  ).not.toHaveAttribute("href", /private-input/);
  expect(reads).toEqual([]);
  await page.goto(`/#/assessment/${id}/report?demo=true`);
  await expect(page.getByText("Report not found")).toBeVisible();
  await expect(page.getByText("orders-api")).toHaveCount(0);
  expect(reads).toEqual(["/api/v1/session", `/api/v1/assessments/${id}`]);
});
