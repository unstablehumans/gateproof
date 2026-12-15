import { expect, type Request } from "@playwright/test";
import { matches } from "../../src/shared/api/validate";
import { checkContrast } from "../assertions/accessibility";
import { saveJSON } from "../assertions/downloads";
import { inspectDetails } from "../assertions/evidence";
import { checkReportHelp } from "../assertions/help";
import { checkLayout } from "../assertions/layout";
import { displays, header } from "../components/Header";
import { test } from "../fixtures/hosted";
import { longName, open } from "../fixtures/reports";
import { reply, reportExample } from "../fixtures/responses";
import { reportPage } from "../pages/ReportPage";

for (const { width, locale, theme } of displays) {
  test(`overview ${width} ${locale} ${theme}`, async ({
    page,
    hosted,
  }, info) => {
    await page.setViewportSize({ width, height: 800 });
    const { calls, root, assessment_id } = await open(hosted, "completed");
    await expect(page.getByText(assessment_id)).toBeVisible();
    await page.keyboard.press("Tab");
    await page.keyboard.press("Enter");
    await expect(page.getByRole("main")).toBeFocused();
    await page.keyboard.press("Shift+Tab");
    const toggle = page.getByRole("button", { name: "Dark theme" });
    await expect(toggle).toBeFocused();
    if (theme === "light") await page.keyboard.press("Space");
    await page.keyboard.press("Shift+Tab");
    if (locale === "ru") await page.keyboard.press("Enter");
    const ru = header(page).russian;
    await expect(ru).toBeFocused();
    await expect(ru).toHaveCSS("outline-style", "solid");
    await expect(page.locator("html")).toHaveAttribute("lang", locale);
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
    await expect(page.locator('nav [aria-current="page"]')).toHaveText(
      locale === "ru" ? "Онлайн-оценка" : "Online Assessment",
    );
    await expect(page.getByText("DETECTED").first()).toBeVisible();
    await checkReportHelp(page, locale);
    expect(calls).toEqual([
      "GET /api/v1/session",
      `GET ${root}`,
      `GET ${root}/report`,
    ]);
    if (width === 320)
      await expect(page.getByText("sample-1")).toBeInViewport();
    await checkLayout(page);
    const view = reportPage(page, locale);
    const status = view.filters.Status;
    await expect(status).toHaveAccessibleName(
      locale === "ru" ? "Статус" : "Status",
    );
    await status.press("d");
    await expect(status).toBeFocused();
    await expect(status).toHaveValue("DETECTED");
    await expect(status).toHaveCSS("outline-style", "solid");
    await checkContrast(page);
    await view.reset.press("Enter");
    await expect(status).toHaveValue("");
    await expect(page.getByRole("table")).toHaveCount(2);
    expect(calls).toHaveLength(3);
    await page.screenshot({
      path: info.outputPath(`${width}-${locale}-${theme}.png`),
      fullPage: true,
    });
    await inspectDetails(page, info);

    await open(hosted, "long");
    const { matrix } = view;
    await expect(
      matrix.getByRole("columnheader", { name: longName }),
    ).toHaveCount(1);
    await expect(matrix.getByRole("columnheader")).toHaveCount(7);
    for (const text of [
      /No run recorded|Нет записи о запуске/,
      /Ambiguous gate|Несколько запусков/,
      /Verdict unavailable|Вердикт недоступен/,
    ])
      await expect(matrix.getByText(text).first()).toBeVisible();
    await expect(page.getByText("<em>worker</em>")).toBeVisible();
    await expect(
      page.getByRole("listitem").filter({ hasText: "REL-099" }),
    ).toContainText(/Details unavailable|Нет подробностей/);
    await expect(
      page.getByRole("region", {
        name: /Scenarios with incomplete checks|Сценарии с неполными проверками/,
      }),
    ).toContainText("REL-001");
    await expect(matrix.getByText("QLT-001")).toBeVisible();
    await matrix.screenshot({ path: info.outputPath("wide.png") });
    await view.trigger(/#1 REL-001/).press("Enter");
    const details = view.details(/#1 REL-001/);
    await expect(details.getByText(/Unspecified|Не указана/)).toBeVisible();
    await expect(
      details.getByText(/No matching run|Запуск не найден/),
    ).toBeVisible();
    await expect(details.getByText("<img src='/sample'>")).toBeVisible();
    await expect(details.locator("img")).toHaveCount(0);
    await checkLayout(page);
    await checkContrast(page);
    await details.screenshot({
      path: info.outputPath("sparse-evidence.png"),
    });
  });
}
for (const kind of ["partial", "baseline", "stopped", "expired"] as const) {
  test(`overview ${kind}`, async ({ page, hosted }, info) => {
    const { calls, report } = await open(hosted, kind);
    const main = page.getByRole("main");
    if (kind === "partial") {
      await expect(main.getByText("CANCELLED").first()).toBeVisible();
      await page.reload();
      await expect(main.getByText("CANCELLED").first()).toBeVisible();
      await expect(
        main.getByRole("table", { name: "Scenario × Gate" }).getByRole("cell"),
      ).toHaveText(["CANCELLED", "Verdict unavailable"]);
      await expect(main.getByText("N/A")).toHaveCount(4);
      await expect(main.getByText("0%")).toBeVisible();
      await expect(main.getByText("Completeness unknown")).toBeVisible();
      await page.getByRole("button", { name: /Details #1/ }).click();
      expect(await saveJSON(page)).toEqual(reportExample("partial"));
    } else {
      await expect(
        main.getByText(kind === "expired" ? "Access ended" : "BASELINE_FAILED"),
      ).toBeVisible();
      await expect(main.getByText("Effectiveness")).toHaveCount(0);
      await expect(main.getByRole("table")).toHaveCount(0);
      if (kind !== "expired")
        await expect(main.getByText("Failed", { exact: true })).toBeVisible();
      if (kind === "stopped") {
        expect(await saveJSON(page)).toEqual(report);
        expect(calls).toHaveLength(4);
      } else {
        await expect(main.getByRole("button", { name: /JSON/ })).toHaveCount(0);
        expect(calls).toHaveLength(kind === "baseline" ? 2 : 1);
      }
    }
    await checkLayout(page);
    await page.screenshot({
      path: info.outputPath(`${kind}.png`),
      fullPage: true,
    });
  });
}

test("production never grants a sample link access from storage or query parameters", async ({
  page,
}) => {
  const reads: string[] = [];
  await page.addInitScript(() => {
    localStorage.setItem("gateproof.preview", "true");
    sessionStorage.setItem("case", "mixed");
  });
  page.on("request", (request) => {
    const path = new URL(request.url()).pathname;
    if (path.startsWith("/api/")) reads.push(path);
  });
  await page.route("/api/v1/session", (route) =>
    reply(route, "ApiError", { code: "SESSION_UNAVAILABLE" }, 401),
  );
  await page.goto(
    "/?preview=true#/assessment/face0001-4123-4fdb-8f6e-0123456789ab/report?case=mixed",
  );
  await expect(page.getByText("Access ended")).toBeVisible();
  await expect(page.getByRole("combobox")).toHaveCount(0);
  await expect(page.getByText("REL-001")).toHaveCount(0);
  await expect(page.getByRole("heading", { name: "Demo Report" })).toHaveCount(
    0,
  );
  await expect(page.getByRole("button", { name: /JSON/ })).toHaveCount(0);
  expect(reads).toEqual(["/api/v1/session"]);
});

test("a conflicting filter leaves the exact long gate name readable on mobile", async ({
  page,
  hosted,
}, info) => {
  await page.setViewportSize({ width: 320, height: 800 });
  await open(hosted, "long");
  const view = reportPage(page);
  await expect(view.filters.Gate).toHaveAccessibleName("Gate");
  await view.filters.Gate.selectOption(longName);
  await expect(view.filters.Status).toHaveAccessibleName("Status");
  await view.filters.Status.selectOption("MISSED");
  const feedback = page.getByRole("status");
  await expect(feedback).toContainText("0 of 2");
  await expect(feedback).toContainText(longName);
  await expect(feedback).not.toContainText("west");
  await checkLayout(page);
  await page
    .getByRole("region", { name: "Scenario analysis" })
    .screenshot({ path: info.outputPath("long.png") });
});

test("keyboard filter recovery, preference changes and new report lifetime", async ({
  page,
  hosted,
}, info) => {
  await open(hosted, "long");
  const view = reportPage(page);
  const { Status: status, Category: category } = view.filters;
  await expect(status).toHaveAccessibleName("Status");
  await expect(category).toHaveAccessibleName("Category");
  const feedback = page.getByRole("status");
  await status.press("d");
  await expect(status).toHaveValue("DETECTED");
  await expect(status).toBeFocused();
  await expect(status).toHaveCSS("outline-style", "solid");
  await page.keyboard.press("Tab");
  await expect(category).toBeFocused();
  await category.press("q");
  await expect(feedback).toContainText("0 of 2");
  await expect(page.getByRole("table")).toHaveCount(0);
  await page
    .getByRole("region", { name: "Scenario analysis" })
    .screenshot({ path: info.outputPath("zero.png") });
  for (let i = 0; i < 3; i++) await page.keyboard.press("Tab");
  const { reset } = view;
  await expect(reset).toHaveAccessibleName("Reset filters");
  await expect(reset).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(reset).toBeFocused();
  await expect(feedback).toContainText("2 of 2");
  await status.selectOption("DETECTED");
  await expect(view.filters.Gate).toHaveAccessibleName("Gate");
  await view.filters.Gate.selectOption("unit");
  await page.getByRole("button", { name: /Russian/ }).click();
  await page.getByRole("button", { name: "Тёмная тема" }).click();
  await expect(feedback).toContainText("1 из 2");
  const { matrix } = view;
  await expect(matrix).toHaveAccessibleName("Сценарий × Проверка");
  await expect(matrix.getByRole("cell")).toHaveText([
    "DETECTEDНеполное покрытие",
    "TIMEOUT",
  ]);
  await page
    .getByRole("region", { name: "Анализ сценариев" })
    .screenshot({ path: info.outputPath("filtered.png") });
  const { assessment_id } = await open(hosted, "completed");
  const translated = reportPage(page, "ru").filters.Status;
  await expect(translated).toHaveAccessibleName("Статус");
  await expect(page.getByText(assessment_id)).toBeVisible();
  await expect(translated).toHaveValue("");
  await translated.selectOption("DETECTED");
  await page.reload();
  await expect(translated).toHaveValue("");
  const link = page.url();
  await page.getByRole("link", { name: "Главная" }).click();
  await page.goBack();
  await expect(page).toHaveURL(link);
  await expect(page.getByText(assessment_id)).toBeVisible();
  await page.goForward();
  await expect(page.getByRole("heading", { name: "GateProof" })).toBeVisible();
  await page.goto(`${link}/`);
  await expect(page.getByText(assessment_id)).toBeVisible();
});

for (const [failure, message] of [
  ["denied", "Access ended"],
  ["changed", "Could not load report"],
  ["retry", "Could not download the report. Try again."],
] as const) {
  test(`download ${failure} never saves the failed response`, async ({
    page,
    hosted,
  }, info) => {
    const { report, root, calls } = await open(hosted, "long");
    const button = page.getByRole("button", { name: "Download JSON" });
    await expect(button).toBeVisible();
    const downloads: string[] = [];
    page.on("download", (file) => downloads.push(file.suggestedFilename()));
    await page.route(
      `${root}/report`,
      (route) => {
        if (failure === "denied")
          return reply(route, "ApiError", { code: "SESSION_UNAVAILABLE" }, 401);
        if (failure === "retry")
          return reply(route, "ApiError", { code: "SERVICE_UNAVAILABLE" }, 503);
        const changed = structuredClone(report);
        const finding = changed.scenarios[0]?.evidence[0];
        if (!finding) throw Error("Missing evidence");
        finding.message = "Updated after display";
        return reply(route, "Report", changed);
      },
      { times: 1 },
    );
    await button.press("Enter");
    await expect(page.getByText(message, { exact: true })).toBeVisible();
    await page.screenshot({ path: info.outputPath(`download-${failure}.png`) });
    expect(downloads).toEqual([]);
    expect(calls.slice(3)).toEqual([`GET ${root}/report`]);
    if (failure === "retry") {
      await expect(page.getByText(report.assessment_id)).toBeVisible();
      expect(await saveJSON(page)).toEqual(report);
      expect(calls.slice(3)).toEqual([
        `GET ${root}/report`,
        `GET ${root}/report`,
      ]);
      await expect(page.getByText(message)).toHaveCount(0);
    } else {
      await expect(page.getByText(report.assessment_id)).toHaveCount(0);
      await expect(button).toHaveCount(0);
      await expect(page.getByRole("table")).toHaveCount(0);
    }
  });
}

test("leaving a pending download for demo cancels access until a new authorized read", async ({
  page,
  pause,
  hosted,
}, info) => {
  const { root, report } = await open(hosted, "long");
  const button = page.getByRole("button", { name: "Download JSON" });
  await expect(button).toBeVisible();
  const downloads: string[] = [];
  page.on("download", (file) => downloads.push(file.suggestedFilename()));
  let pending: Request | undefined;
  let delivered = false;
  await pause.route(
    `${root}/report`,
    async (route) => {
      pending = route.request();
      await pause.pending;
      await reply(route, "Report", report);
      delivered = true;
    },
    { times: 1 },
  );
  await button.press("Enter");
  await expect.poll(() => pending).toBeDefined();
  await expect(button).toBeDisabled();
  await expect(page.locator('[aria-live="polite"]')).toContainText(
    "Preparing download…",
  );
  await page.screenshot({ path: info.outputPath("download-wait.png") });
  const aborted = page.waitForEvent("requestfailed", (req) => req === pending);
  await page.goto("/#/assessment/demo");
  await aborted;
  pause.release();
  await expect.poll(() => delivered).toBe(true);
  const heading = page.getByRole("heading", { level: 1, name: "Demo Report" });
  await expect(heading).toBeVisible();
  await expect(button).toHaveCount(0);
  await expect(page.getByText("Preparing download…")).toHaveCount(0);
  const next = await open(hosted, "completed");
  await expect(page.getByText(next.assessment_id)).toBeVisible();
  expect(next.calls).toEqual([
    "GET /api/v1/session",
    `GET ${next.root}`,
    `GET ${next.root}/report`,
  ]);
  await expect(heading).toHaveCount(0);
  await expect(button).toBeEnabled();
  expect(downloads).toEqual([]);
});

test("schema 2 preserves a partial blocked verdict and timeout through export", async ({
  page,
  hosted,
}, info) => {
  const source = reportExample("v2");
  if (source.schema_version !== 2) throw Error("Missing schema 2");
  const [gate] = source.selection.gates;
  const [baseline] = source.baseline;
  const [category] = source.categories;
  const [scenario] = source.scenarios;
  const run = scenario?.gates[0];
  if (!gate || !baseline || !category || !scenario || !run)
    throw Error("Missing report data");
  source.incomplete = true;

  scenario.incomplete = true;
  source.selection.gates.push({ ...gate, name: "second" });
  source.baseline.push({ ...baseline, name: "second" });
  scenario.gates.push({
    ...run,
    name: "second",
    verdict: "TIMEOUT",
    timed_out: true,
    exit_code: -1,
    blocking: false,
    findings: 0,
  });
  for (const metrics of [source.metrics, category.metrics]) {
    for (const bad of [-1, 0.5, Number.MAX_SAFE_INTEGER + 1]) {
      metrics.partial = bad;
      expect(matches("Report", source)).toBe(false);
    }
    metrics.partial = 1;
    expect(matches("Report", source)).toBe(true);
  }
  const document: unknown = source;
  if (!matches("ReportV2", document)) throw Error("Invalid mixed report");
  await hosted(document);
  await expect(
    page.getByText("Incomplete report", { exact: true }),
  ).toBeVisible();
  const { matrix } = reportPage(page);
  await expect(matrix).toHaveAccessibleName("Scenario × Gate");
  await expect(matrix.locator('td[data-label="lint"]')).toContainText(
    "BLOCKED",
  );
  await expect(matrix.locator('td[data-label="second"]')).toContainText(
    "TIMEOUT",
  );
  expect(await saveJSON(page)).toEqual(document);
  await checkLayout(page);
  await page.screenshot({ path: info.outputPath("mixed.png"), fullPage: true });
});
