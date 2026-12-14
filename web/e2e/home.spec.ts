import { expect, type Page, test } from "@playwright/test";
import { demoReport } from "../src/home/demoReport";
import { reply } from "./evidence";
import { checkContrast, checkLayout } from "./layout";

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

for (const width of [320, 1280])
  for (const locale of ["en", "ru"])
    for (const theme of ["dark", "light"])
      test(`production ${width} ${locale} ${theme}`, async ({
        page,
        baseURL,
      }, info) => {
        const site = `${baseURL}/`;
        const unexpected = observe(page, site);
        await page.setViewportSize({ width, height: 800 });
        await page.goto(site);
        const ru = locale === "ru";
        if (ru) await page.getByRole("button", { name: /Russian/ }).click();
        if (theme === "light")
          await page
            .getByRole("button", { name: /Dark theme|Тёмная тема/ })
            .click();
        const main = page.getByRole("main");
        await expect(page.getByRole("combobox")).toHaveCount(0);
        await expect(
          page.getByRole("navigation").getByRole("link"),
        ).toHaveCount(2);
        await page
          .getByRole("link", {
            name: /Skip to content|К основному содержимому/,
          })
          .press("Enter");
        await expect(main).toBeFocused();
        await page.keyboard.press("Tab");
        const setup = main.getByRole("link", {
          name: /Set up an assessment|Настроить оценку/,
        });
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
        const open = main.getByRole("link", {
          name: /View demo report|Открыть демо-отчёт/,
        });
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
        await expect(main.locator("time, a, [download]")).toHaveCount(0);
        await expect(main.getByRole("button", { name: /JSON/ })).toHaveCount(0);
        await checkLayout(page);
        await checkContrast(page);
        await page.screenshot({
          path: info.outputPath("demo.png"),
          fullPage: true,
        });
        const status = main.getByRole("combobox", {
          name: ru ? "Статус" : "Status",
        });
        await status.selectOption("DETECTED");
        await main
          .getByRole("combobox", { name: ru ? "Проверка" : "Gate" })
          .selectOption("tests");
        const analysis = main.getByRole("region", {
          name: ru ? "Анализ сценариев" : "Scenario analysis",
        });
        await expect(analysis.getByText("TIMEOUT")).toBeVisible();
        await expect(analysis.getByText("QLT-001")).toHaveCount(0);
        await analysis.screenshot({ path: info.outputPath("filtered.png") });
        const trigger = analysis.getByRole("button", { name: /#1 REL-001/ });
        await trigger.press("Enter");
        await expect(trigger).toBeFocused();
        const details = analysis.getByRole("region", { name: /#1 REL-001/ });
        await expect(details.getByText(/Demo Report|Демо-отчёт/)).toBeVisible();
        await expect(details.getByText("orders/store.go")).toBeVisible();
        await expect(details.getByText("TIMEOUT")).toBeVisible();
        await checkLayout(page);
        await checkContrast(page);
        await details.screenshot({ path: info.outputPath("evidence.png") });
        await trigger.press("Space");
        await expect(details).toHaveCount(0);
        await main
          .getByRole("combobox", { name: ru ? "Категория" : "Category" })
          .selectOption("QLT");
        await expect(analysis.getByRole("table")).toHaveCount(0);
        await analysis.screenshot({ path: info.outputPath("empty.png") });
        await analysis
          .getByRole("button", { name: /Reset filters|Сбросить фильтры/ })
          .press("Enter");
        await expect(analysis.getByText("QLT-001").first()).toBeVisible();
        await page.goBack();
        await expect(open).toBeVisible();
        await page.goForward();
        await expect(heading).toBeVisible();
        await expect(status).toHaveValue("");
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
        expect(await page.evaluate(() => Object.keys(sessionStorage))).toEqual(
          [],
        );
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
