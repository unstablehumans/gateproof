import { readFileSync } from "node:fs";
import { expect, type Page, type Route, test } from "@playwright/test";
import { reportFor } from "../mock/fixtures";
import { matches, type Wire } from "../src/shared/api/validate";
import { inspectDetails, reply, saveJSON } from "./evidence";
import { checkContrast, checkLayout } from "./layout";

const reports = JSON.parse(
  readFileSync("../api/examples/reports.json", "utf8"),
);
const expires_at = "2038-01-02T03:04:05Z";
const longName = "integration-check-with-a-long-technical-name-east";

// Exercise both the wide layout and the distinction between absent,
// ambiguous and incomplete gate results in the same report.
function wideReport(base: Wire["Report"]) {
  const review: Wire["Review"] = {
    targets: [base.target],
    target_id: base.target.id,
    selection: { profile: "standard" },
    scenario_ids: ["REL-001", "REL-002"],
    limits: {
      timeout_ns: base.selection.timeout,
      output_bytes: base.selection.output_bytes,
      scenario_concurrency: 4,
    },
    gate_names: ["vet", "unit"],
    catalog_version: base.catalog_version,
  };
  const id = "deca0002-4123-4fdb-8f6e-0123456789ab";
  const report = reportFor(id, review);
  const [first, second] = report.scenarios;
  const vet = first?.gates[0];
  const unit = second?.gates[1];
  const finding = first?.evidence[0];
  if (!first || !second || !vet || !unit || !finding)
    throw Error("Missing report facts");
  report.target.metadata = { component: "<em>worker</em>" };
  first.gates.push({ ...vet }, { ...vet, name: longName });
  first.evidence.push(
    {
      source: "synthetic",
      file: "",
      line: 0,
      rule: "",
      severity: "unknown",
      message: "<img src='/sample'>",
    },
    {
      ...finding,
      gate_name: "Vet",
      file: "services/api/generated/long-component-name-for-layout-verification/integration/sample.go",
    },
  );
  second.id = "QLT-001";
  second.category = "QLT";
  second.description = { en: "Unreachable code", ru: "Недостижимый код" };
  second.recommendations = {
    en: "Remove unreachable code.",
    ru: "Удалите недостижимый код.",
  };
  second.gates = [
    unit,
    { ...unit, name: "lint" },
    { ...unit, name: "integration-check-with-a-long-technical-name-west" },
  ];
  delete unit.verdict;
  report.categories = [
    { category: "REL", metrics: base.metrics },
    {
      category: "QLT",
      metrics: reportFor(id, { ...review, scenario_ids: ["REL-002"] }).metrics,
    },
  ];
  if (!report.high_critical) throw Error("Missing escapes");
  report.high_critical.scenario_ids = ["QLT-001", "REL-099"];
  return report;
}

async function open(
  page: Page,
  kind: "completed" | "partial" | "baseline" | "stopped" | "expired" | "long",
) {
  const failed = kind === "baseline" || kind === "stopped";
  const sample: unknown = structuredClone(
    reports[kind === "partial" || failed ? 1 : 0].response,
  );
  if (!matches("Report", sample)) throw new Error("Missing report");
  const report = kind === "long" ? wideReport(sample) : sample;
  const { assessment_id, baseline } = report;
  if (failed) {
    const first = baseline[0];
    if (!first) throw new Error("Missing baseline");
    Object.assign(first, { successful: false, blocking: true, exit_code: 1 });
    report.state = "BASELINE_FAILED";
    report.error = "baseline";
    report.scenarios = [];
    report.metrics.cancelled = 0;
    report.metrics.applicable = 0;
    report.metrics.coverage_rate.available = false;
  }
  const status: Wire["Snapshot"] = {
    expires_at,
    assessment_id,
    baseline,
    logs: [],
    truncated: false,
    total: report.selection.scenarios,
    sequence: 11,
    completed: report.scenarios.length,
    state: report.state,
    report: kind === "baseline" ? "unavailable" : "available",
  };
  const root = `/api/v1/assessments/${assessment_id}`;
  const calls: string[] = [];
  page.on("request", (request) => {
    const { pathname, search } = new URL(request.url());
    if (pathname.startsWith("/api/"))
      calls.push(`${request.method()} ${pathname}${search}`);
  });
  await page.route("/api/v1/session", (route) =>
    kind === "expired"
      ? reply(route, "ApiError", { code: "SESSION_UNAVAILABLE" }, 401)
      : reply(route, "Session", { expires_at }),
  );
  await page.route(root, (route) => reply(route, "Snapshot", status));
  await page.route(`${root}/report`, (route) => reply(route, "Report", report));
  await page.goto(`/#/assessment/${assessment_id}/report`);
  return { calls, root, assessment_id, report };
}

for (const width of [320, 1280]) {
  for (const locale of ["en", "ru"]) {
    for (const theme of ["dark", "light"]) {
      test(`overview ${width} ${locale} ${theme}`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 800 });
        const { calls, root, assessment_id } = await open(page, "completed");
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
        const ru = page.getByRole("button", { name: /Russian|Русский/ });
        await expect(ru).toBeFocused();
        await expect(ru).toHaveCSS("outline-style", "solid");
        await expect(page.locator("html")).toHaveAttribute("lang", locale);
        await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
        await expect(page.locator('nav [aria-current="page"]')).toHaveText(
          locale === "ru" ? "Онлайн-оценка" : "Online Assessment",
        );
        await expect(page.getByText("DETECTED").first()).toBeVisible();
        expect(calls).toEqual([
          "GET /api/v1/session",
          `GET ${root}`,
          `GET ${root}/report`,
        ]);
        if (width === 320)
          await expect(page.getByText("sample-1")).toBeInViewport();
        await checkLayout(page);
        const status = page.getByRole("combobox", {
          name: locale === "ru" ? "Статус" : "Status",
        });
        await status.press("d");
        await expect(status).toBeFocused();
        await expect(status).toHaveValue("DETECTED");
        await expect(status).toHaveCSS("outline-style", "solid");
        await checkContrast(page);
        await page
          .getByRole("button", { name: /Reset filters|Сбросить фильтры/ })
          .press("Enter");
        await expect(status).toHaveValue("");
        await expect(page.getByRole("table")).toHaveCount(2);
        expect(calls).toHaveLength(3);
        await page.screenshot({
          path: info.outputPath(`${width}-${locale}-${theme}.png`),
          fullPage: true,
        });
        await inspectDetails(page, info);

        await open(page, "long");
        const matrix = page.getByRole("table", {
          name: /Scenario × Gate|Сценарий × Проверка/,
        });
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
        await page.getByRole("button", { name: /#1 REL-001/ }).press("Enter");
        const details = page.getByRole("region", { name: /#1 REL-001/ });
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
  }
}
for (const kind of ["partial", "baseline", "stopped", "expired"] as const) {
  test(`overview ${kind}`, async ({ page }, info) => {
    const { calls, report } = await open(page, kind);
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
      expect(await saveJSON(page)).toEqual(reports[1].response);
    } else {
      await expect(
        main.getByText(
          kind === "expired" ? "Session unavailable" : "BASELINE_FAILED",
        ),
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
  await expect(page.getByText("Session unavailable")).toBeVisible();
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
}, info) => {
  await page.setViewportSize({ width: 320, height: 800 });
  await open(page, "long");
  const gate = page.getByRole("combobox", { name: "Gate" });
  await gate.selectOption(longName);
  await page.getByRole("combobox", { name: "Status" }).selectOption("MISSED");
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
}, info) => {
  await open(page, "long");
  const status = page.getByRole("combobox", { name: "Status" });
  const category = page.getByRole("combobox", { name: "Category" });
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
  const reset = page.getByRole("button", { name: "Reset filters" });
  await expect(reset).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(reset).toBeFocused();
  await expect(feedback).toContainText("2 of 2");
  await status.selectOption("DETECTED");
  await page.getByRole("combobox", { name: "Gate" }).selectOption("unit");
  await page.getByRole("button", { name: /Russian/ }).click();
  await page.getByRole("button", { name: "Тёмная тема" }).click();
  await expect(feedback).toContainText("1 из 2");
  const matrix = page.getByRole("table", { name: "Сценарий × Проверка" });
  await expect(matrix.getByRole("cell")).toHaveText([
    "DETECTEDНеполное покрытие",
    "TIMEOUT",
  ]);
  await page
    .getByRole("region", { name: "Анализ сценариев" })
    .screenshot({ path: info.outputPath("filtered.png") });
  const { assessment_id } = await open(page, "completed");
  const translated = page.getByRole("combobox", { name: "Статус" });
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
  ["denied", "Session unavailable"],
  ["changed", "Could not load report"],
  ["retry", "Could not download the report. Try again."],
] as const) {
  test(`download ${failure} never saves the failed response`, async ({
    page,
  }, info) => {
    const { report, root, calls } = await open(page, "long");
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
}, info) => {
  const { root, report } = await open(page, "long");
  const button = page.getByRole("button", { name: "Download JSON" });
  await expect(button).toBeVisible();
  const downloads: string[] = [];
  page.on("download", (file) => downloads.push(file.suggestedFilename()));
  let pending!: Route;
  await page.route(
    `${root}/report`,
    (route) => {
      pending = route;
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
  const aborted = page.waitForEvent(
    "requestfailed",
    (req) => req === pending.request(),
  );
  await page.goto("/#/assessment/demo");
  await aborted;
  await reply(pending, "Report", report);
  const heading = page.getByRole("heading", { level: 1, name: "Demo Report" });
  await expect(heading).toBeVisible();
  await expect(button).toHaveCount(0);
  await expect(page.getByText("Preparing download…")).toHaveCount(0);
  const next = await open(page, "completed");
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
}, info) => {
  const source = JSON.parse(
    readFileSync("../api/examples/report-v2.json", "utf8"),
  )[0].response;
  source.incomplete = true;
  const scenario = source.scenarios[0];
  scenario.incomplete = true;
  source.selection.gates.push({ ...source.selection.gates[0], name: "second" });
  source.baseline.push({ ...source.baseline[0], name: "second" });
  scenario.gates.push({
    ...scenario.gates[0],
    name: "second",
    verdict: "TIMEOUT",
    timed_out: true,
    exit_code: -1,
    blocking: false,
    findings: 0,
  });
  for (const metrics of [source.metrics, source.categories[0].metrics]) {
    for (const bad of [-1, 0.5, Number.MAX_SAFE_INTEGER + 1]) {
      metrics.partial = bad;
      expect(matches("Report", source)).toBe(false);
    }
    metrics.partial = 1;
    expect(matches("Report", source)).toBe(true);
  }
  const document: unknown = source;
  if (!matches("ReportV2", document)) throw Error("Invalid mixed report");
  const { assessment_id, state, baseline } = document;
  const root = `/api/v1/assessments/${assessment_id}`;
  await page.route("/api/v1/session", (route) =>
    reply(route, "Session", { expires_at }),
  );
  await page.route(root, (route) =>
    reply(route, "Snapshot", {
      expires_at,
      assessment_id,
      baseline,
      state,
      completed: 1,
      total: 1,
      sequence: 11,
      logs: [],
      truncated: false,
      report: "available",
    }),
  );
  await page.route(`${root}/report`, (route) =>
    reply(route, "Report", document),
  );
  await page.goto(`/#/assessment/${assessment_id}/report`);
  await expect(
    page.getByText("Incomplete report", { exact: true }),
  ).toBeVisible();
  const matrix = page.getByRole("table", { name: "Scenario × Gate" });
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
