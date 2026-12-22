import { expect, type Page } from "@playwright/test";
import { matches, type Wire } from "../../src/shared/api/validate";
import { checkAccessibility, checkContrast } from "../assertions/accessibility";
import { checkDiskRows, checkLayout } from "../assertions/layout";
import { displays, header } from "../components/Header";
import { mockOrigin as mock, sample } from "../fixtures/mock-session";
import { reply } from "../fixtures/responses";
import { test } from "../fixtures/test";
import type { assessmentPage } from "../pages/AssessmentPage";

async function review(project: ReturnType<typeof assessmentPage>) {
  await project.open(mock);
  await project.inspectSource(sample);
  await project.target(/^api/).press("Space");
  await project.validate.press("Enter");
  await expect(project.consent).toBeVisible();
}
async function launch(page: Page, project: ReturnType<typeof assessmentPage>) {
  await project.consent.press("Space");
  await project.launch.press("Enter");
  await expect(page).toHaveURL(/\/execution$/);
}
test("lost launch response recovers the same live run through reload, report and download", async ({
  page,
  project,
  foreign: other,
  session,
  run,
}, info) => {
  let posts = 0;
  const cursors: string[] = [];
  page.on("request", (r) => {
    if (r.url().endsWith("/assessments?activity=1")) posts++;
    if (r.url().includes("/events?")) cursors.push(r.url());
  });
  await review(project);
  await page.route("**/api/v1/assessments?activity=1", async (route) => {
    expect((await route.fetch()).status()).toBe(202);
    await route.abort();
  });
  await launch(page, project);
  await expect(page.getByText("RUNNING", { exact: true })).toBeVisible({
    timeout: 10000,
  });
  const url = page.url();
  const id = url.split("/").at(-2);
  await page.reload();
  await expect(page.getByText(id ?? "", { exact: true })).toBeVisible();
  await expect.poll(() => cursors.length).toBeGreaterThanOrEqual(2);
  expect(cursors.at(-1)).not.toMatch(/after=0$/);
  const foreign = await other.newPage();
  await foreign.goto(url);
  await expect(foreign.getByText("Assessment not found")).toBeVisible();
  await expect(foreign.locator("main")).not.toContainText("REL-001");
  await expect(page.getByText("COMPLETED", { exact: true })).toBeVisible({
    timeout: 15000,
  });
  expect(posts).toBe(1);
  await run.report.press("Enter");
  await expect(page).toHaveURL(url.replace("/execution", "/report"));
  const download = page.waitForEvent("download");
  await page.getByRole("button", { name: "Download JSON" }).press("Enter");
  expect((await download).suggestedFilename()).toContain(id);
  await page.screenshot({
    path: info.outputPath("report.png"),
    fullPage: true,
  });
  await page.goBack();
  await expect(page.getByText("COMPLETED", { exact: true })).toBeVisible();
  await session.revoke();
  await page.reload();
  await expect(page.getByText("Access ended")).toBeVisible();
  await expect(page.locator("main")).not.toContainText(id ?? "");
  expect(posts).toBe(1);
});

test("refresh during launch only reads the accepted run, cancellation uses native events", async ({
  page,
  project,
  pause,
  run,
}, info) => {
  await review(project);
  let count = 0;
  let accepted!: () => void;
  const wait = new Promise<void>((resolve) => {
    accepted = resolve;
  });
  await pause.route("**/api/v1/assessments?activity=1", async (route) => {
    count++;
    expect((await route.fetch()).status()).toBe(202);
    accepted();
    await pause.pending;
    await route.abort();
  });
  await launch(page, project);
  await wait;
  await page.reload();
  pause.release();
  await run.cancel.press("Enter");
  await expect(page.getByText("CANCELLED", { exact: true })).toBeVisible();
  await page.screenshot({
    path: info.outputPath("cancelled.png"),
    fullPage: true,
  });
  expect(count).toBe(1);
  await expect(run.cancel).toHaveCount(0);
});

const id = "deca0001-4123-4fdb-8f6e-0123456789ab";
const gate = {
  name: "vet",
  exit_code: 1,
  successful: false,
  blocking: true,
  timed_out: false,
  findings: 0,
  duration: 1,
  executable: "checker",
};
test("production build recovers failed baseline with long labels and no retained report", async ({
  page,
  run,
}, info) => {
  await page.setViewportSize({ width: 320, height: 900 });
  const expires_at = new Date(Date.now() + 60000).toISOString();
  const snapshot = {
    assessment_id: id,
    expires_at,
    sequence: 4,
    total: 2,
    completed: 0,
    state: "BASELINE_FAILED",
    report: "unavailable",
    baseline: [{ ...gate, name: `gate-${"Z".repeat(90)}` }],
    logs: [{ level: "warning", message: "X".repeat(512) }],
    truncated: true,
  };
  expect(matches("Snapshot", snapshot)).toBe(true);
  await page.route("**/api/v1/session", (route) =>
    reply(route, "Session", { setup_expires_at: expires_at }),
  );
  await page.route(`**/assessments/${id}?activity=1&resources=1`, (route) =>
    route.fulfill({ json: snapshot }),
  );
  await page.goto(`/#/assessment/${id}/execution`);
  await expect(page.getByText("BASELINE_FAILED")).toBeVisible();
  await expect(run.report).toHaveCount(0);
  await checkLayout(page);
  await checkContrast(page);
  await page.screenshot({
    path: info.outputPath("baseline.png"),
    fullPage: true,
  });
});

for (const { width, locale, theme } of displays)
  test(`execution ${width} ${locale} ${theme}`, async ({
    page,
    project,
    pause,
    run,
  }, info) => {
    await page.setViewportSize({ width, height: 900 });
    await review(project);
    const ru = locale === "ru";
    if (ru) await header(page).russian.press("Enter");
    if (theme === "light") await header(page).toggle.press("Enter");
    const consent = project.consent;
    const submit = project.launch;
    await expect(submit).toHaveAccessibleName(
      ru ? "Запустить оценку" : "Launch assessment",
    );
    await expect(submit).toBeDisabled();
    await consent.press("Space");
    await expect(consent).toBeFocused();
    await checkLayout(page);
    await checkContrast(page);
    await page
      .getByRole("region", {
        name: ru ? "Запуск на хосте" : "Native execution",
      })
      .screenshot({ path: info.outputPath("warning.png") });
    // Hold the stream at a checked snapshot so layout checks do not race the clock.
    let snapshot: Wire["Snapshot"];
    await page.route("**/api/v1/assessments?activity=1", async (route) => {
      const body = route.request().postDataJSON();
      snapshot = {
        assessment_id: body.assessment_id,

        sequence: 11,
        state: "RUNNING",
        completed: 0,
        total: 2,
        active_gates: ["REL-001", "REL-002"].map((scenario_id) => ({
          scenario_id,
          gate_name: "vet",
        })),
        active_scenarios: ["REL-001", "REL-002"],
        report: "pending",
        baseline: [
          { ...gate, successful: true, blocking: false, exit_code: 0 },
          {
            ...gate,
            name: "unit",
            successful: true,
            blocking: false,
            exit_code: 0,
          },
        ],
        logs: [
          ...["REL-001", "REL-002"].flatMap(
            (scenario_id, i): Wire["TimedLog"][] => {
              const start = {
                level: "info" as const,
                scenario_id,
                recorded_at: "2026-12-19T13:22:05.088Z",
                message: "[masked]",
              };
              return [
                { ...start, sequence: 4 + 3 * i, code: "scenario_started" },
                { ...start, sequence: 5 + 3 * i, code: "mutation_applied" },
                {
                  ...start,
                  sequence: 6 + 3 * i,
                  code: "gate_started",
                  gate_name: "vet",
                },
              ];
            },
          ),
        ],
        truncated: false,
      };
      expect(matches("Snapshot", snapshot)).toBe(true);
      await route.fulfill({ status: 202, json: snapshot });
    });
    // Exercise both measured zero and the longest localized byte count.
    const workspace = theme === "dark" ? Number.MAX_SAFE_INTEGER : 0;
    let revision = 0;
    await page.route("**/assessments/*?activity=1&resources=1", (route) =>
      reply(route, "Snapshot", {
        ...snapshot,
        resource_usage: {
          revision: ++revision,
          memory: {
            coverage: "partial",
            current_bytes: 64 * 2 ** 20,
            peak_bytes: 128 * 2 ** 20,
          },
          disk: {
            coverage: "sampled",
            current_bytes: workspace,
            peak_bytes: Math.max(workspace, 2 ** 30),
            current_breakdown: {
              acquisition_bytes: 0,
              snapshot_bytes: 0,
              workspace_bytes: workspace,
              dependency_cache_bytes: 0,
              build_cache_bytes: 0,
              temporary_bytes: 0,
              other_bytes: 0,
            },
          },
        },
      }),
    );
    let streams = 0;
    await pause.route("**/events?*", async (route) => {
      streams++;
      await pause.pending;
      await route.abort();
    });
    await submit.press("Enter");
    const cancel = run.cancel;
    await expect(cancel).toHaveAccessibleName(
      ru ? "Отменить оценку" : "Cancel assessment",
    );
    await expect(cancel).toBeVisible();
    // Every supplied active scenario is presented during RUNNING.
    await expect(page.getByText("REL-001", { exact: true })).toBeVisible();
    await expect(page.getByText("REL-002", { exact: true })).toBeVisible();
    await expect(page.getByRole("main")).toBeFocused();
    await page.keyboard.press("Tab");
    await expect(page.getByText(ru ? "128 МиБ" : "128 MiB")).toBeVisible();
    await expect(
      page.getByText(ru ? "Неполные данные" : "Partial coverage"),
    ).toBeVisible();
    await expect(cancel).toBeFocused();
    const summary = page.getByText(ru ? "Диск сейчас" : "Current disk usage");
    await summary.press("Enter");
    await expect(summary).toBeFocused();
    await checkDiskRows(summary);
    await expect(summary.locator("..").locator("dd").nth(2)).toHaveText(
      new Intl.NumberFormat(locale).format(workspace) + (ru ? " Б" : " B"),
    );
    await summary
      .locator("..")
      .screenshot({ path: info.outputPath("current.png") });
    const help = page.getByRole("link", {
      name: ru
        ? "Как следить за оценкой и остановить её"
        : "Track or stop an assessment",
    });
    await expect(help).toHaveAttribute(
      "href",
      ru
        ? "/docs/ru/assessment/?interface=web#run"
        : "/docs/assessment/?interface=web#run",
    );
    await checkLayout(page);
    await checkContrast(page);
    await checkAccessibility(page);
    await page.screenshot({
      path: info.outputPath("progress.png"),
      fullPage: true,
    });
    await expect.poll(() => streams).toBe(1);
    for (const control of [
      header(page).english,
      header(page).russian,
      header(page).toggle,
      header(page).toggle,
    ]) {
      await control.press("Enter");
      await expect(control).toBeFocused();
    }
    if (!ru) await header(page).english.press("Enter");
    await expect(cancel).toBeVisible();
    await cancel.focus();
    expect(streams).toBe(1);
    let reads = 0;
    await page.route("**/assessments/*", async (route) => {
      reads++;
      if (reads === 1)
        await reply(route, "ApiError", { code: "SERVICE_UNAVAILABLE" }, 503);
      else if (reads === 2) {
        const terminal: Wire["Snapshot"] = {
          ...snapshot,
          state: "TIMEOUT",
          expires_at: new Date(Date.now() + 60000).toISOString(),
          sequence: 12,
          report: "unavailable",
        };
        delete terminal.active_scenarios;
        terminal.active_gates = [];
        await reply(route, "Snapshot", terminal);
      } else
        await route.fulfill({
          status: 401,
          body: "synthetic-private-marker",
        });
    });
    pause.release();
    const check = run.check;
    await expect(check).toHaveAccessibleName(
      ru ? "Проверить состояние" : "Check status",
    );
    await expect(check).toBeVisible();
    await expect(page.getByRole("status")).toBeFocused();
    await checkLayout(page);
    await page.screenshot({
      path: info.outputPath("recovery.png"),
      fullPage: true,
    });
    await check.focus();
    await checkContrast(page);
    await check.press("Enter");
    await expect(page.getByText("TIMEOUT", { exact: true })).toBeVisible();
    await expect(
      page.getByRole("link", { name: /Open report|Открыть отчёт/ }),
    ).toHaveCount(0);
    await page.reload();
    await expect(
      page.getByText(ru ? "Доступ завершён" : "Access ended"),
    ).toBeVisible();
    await expect(page.locator("main")).not.toContainText(
      "synthetic-private-marker",
    );
    await checkLayout(page);
    await page.screenshot({
      path: info.outputPath("expired.png"),
      fullPage: true,
    });
  });

test("keyboard reader retains an entry across rollover and resumes following", async ({
  page,
  pause,
}) => {
  const logs: Wire["TimedLog"][] = Array.from({ length: 101 }, (_, index) => ({
    sequence: index + 1,
    recorded_at: "2026-12-19T13:22:05.088Z",
    level: "info",
    code: "scenario_started",
    scenario_id: `REL-extended-label-${index}`,
    message: "Masked",
  }));
  const snapshot: Wire["Snapshot"] = {
    assessment_id: id,
    sequence: 100,
    total: 200,
    completed: 0,
    state: "RUNNING",
    report: "pending",
    active_gates: [],
    baseline: [],
    logs: logs.slice(0, 100),
    truncated: false,
  };
  await page.route("**/api/v1/session", (route) =>
    reply(route, "Session", { setup_expires_at: "2090-01-02T03:04:05Z" }),
  );
  let reads = 0;
  await page.route(`**/assessments/${id}?activity=1&resources=1`, (route) =>
    reply(
      route,
      "Snapshot",
      reads++
        ? { ...snapshot, sequence: 101, truncated: true, logs: logs.slice(1) }
        : snapshot,
    ),
  );
  await pause.route("**/events?*", async (route) => {
    await pause.pending;
    await route.abort();
  });
  await page.goto(`/#/assessment/${id}/execution`);
  const history = page.getByRole("list", { name: "Execution history" });
  const toggle = page.getByRole("button", {
    name: /Pause scrolling|Follow latest/,
  });
  const distance = () =>
    history.evaluate(
      (node) => node.scrollHeight - node.clientHeight - node.scrollTop,
    );
  await expect.poll(distance).toBeLessThan(2);
  await toggle.press("Enter");
  await expect(toggle).toHaveText("Follow latest");
  await toggle.press("Enter");
  await expect(toggle).toHaveText("Pause scrolling");
  await page.keyboard.press("Tab");
  await expect(history).toBeFocused();
  await history.evaluate((node) => node.setAttribute("data-scrolling", "true"));
  await history.evaluate((node) =>
    node.addEventListener(
      "scrollend",
      () => node.removeAttribute("data-scrolling"),
      { once: true },
    ),
  );
  await history.press("PageUp");
  await expect(history).not.toHaveAttribute("data-scrolling", "true");
  await expect(toggle).toHaveText("Follow latest");
  await expect.poll(distance).toBeGreaterThan(240);
  const anchor = history.getByText("REL-extended-label-92 · Scenario started", {
    exact: true,
  });
  const relative = () =>
    anchor.evaluate(
      (node) =>
        node.getBoundingClientRect().top -
        (node.closest("ol")?.getBoundingClientRect().top ?? 0),
    );
  const before = await relative();
  pause.release();
  await expect(page.getByText(/Earlier log/)).toBeVisible();
  await expect.poll(relative).toBeCloseTo(before);
  await expect(history).toBeFocused();
  await page.keyboard.press("Shift+Tab");
  await expect(toggle).toBeFocused();
  await toggle.press("Enter");
  await expect.poll(distance).toBeLessThan(2);
  await page.setViewportSize({ width: 320, height: 900 });
  await history.scrollIntoViewIfNeeded();
  await expect(history.getByRole("listitem").last()).toBeInViewport();
  await expect.poll(distance).toBeLessThan(2);
  await expect(toggle).toBeFocused();
});
