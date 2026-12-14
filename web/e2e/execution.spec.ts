import { expect, type Page, test } from "@playwright/test";
import { matches, type Wire } from "../src/shared/api/validate";
import { checkContrast, checkLayout } from "./layout";

const mock = "http://127.0.0.1:4174";
const button = (page: Page, name: string | RegExp) =>
  page.getByRole("button", { name });
const setupUrl = "https://git.example.test/team/sample.git";
const headers = { Origin: mock, "X-GateProof-Request": "1" };
async function review(page: Page) {
  await page.goto(`${mock}/#/assessment`);
  await button(page, "Set up project").press("Enter");
  await page.getByLabel("Git URL", { exact: true }).fill(setupUrl);
  await button(page, "Inspect project").press("Enter");
  await page.getByRole("radio", { name: /^api/ }).press("Space");
  await button(page, "Validate configuration").press("Enter");
  await expect(page.getByRole("checkbox")).toBeVisible();
}
async function launch(page: Page) {
  await page.getByRole("checkbox").press("Space");
  await button(page, "Launch assessment").press("Enter");
  await expect(page).toHaveURL(/\/execution$/);
}

test.afterEach(async ({ page }) => {
  if (page.url().startsWith(mock))
    await page.request.delete(`${mock}/api/v1/session`, { headers });
});

test("lost launch response recovers the same live run through reload, report and download", async ({
  page,
  browser,
}, info) => {
  let posts = 0;
  const cursors: string[] = [];
  page.on("request", (r) => {
    if (r.url().endsWith("/assessments")) posts++;
    if (r.url().includes("/events?")) cursors.push(r.url());
  });
  await review(page);
  await page.route("**/api/v1/assessments", async (route) => {
    expect((await route.fetch()).status()).toBe(202);
    await route.abort();
  });
  await launch(page);
  await expect(page.getByText("RUNNING", { exact: true })).toBeVisible({
    timeout: 10000,
  });
  const url = page.url();
  const id = url.split("/").at(-2);
  await page.reload();
  await expect(page.getByText(id ?? "", { exact: true })).toBeVisible();
  await expect.poll(() => cursors.length).toBeGreaterThanOrEqual(2);
  expect(cursors.at(-1)).not.toMatch(/after=0$/);
  const other = await browser.newContext();
  try {
    expect(
      (
        await other.request.post(`${mock}/api/v1/session`, { headers })
      ).status(),
    ).toBe(201);
    const foreign = await other.newPage();
    await foreign.goto(url);
    await expect(foreign.getByText("Assessment not found")).toBeVisible();
    await expect(foreign.locator("main")).not.toContainText("REL-001");
    await other.request.delete(`${mock}/api/v1/session`, { headers });
  } finally {
    await other.close();
  }
  await expect(page.getByText("COMPLETED", { exact: true })).toBeVisible({
    timeout: 15000,
  });
  expect(posts).toBe(1);
  await page.getByRole("link", { name: "Open report" }).press("Enter");
  await expect(page).toHaveURL(url.replace("/execution", "/report"));
  const download = page.waitForEvent("download");
  await button(page, "Download JSON").press("Enter");
  expect((await download).suggestedFilename()).toContain(id);
  await page.screenshot({
    path: info.outputPath("report.png"),
    fullPage: true,
  });
  await page.goBack();
  await expect(page.getByText("COMPLETED", { exact: true })).toBeVisible();
  await page.request.delete(`${mock}/api/v1/session`, { headers });
  await page.reload();
  await expect(page.getByText("Session unavailable")).toBeVisible();
  await expect(page.locator("main")).not.toContainText(id ?? "");
  expect(posts).toBe(1);
});

test("refresh during launch only reads the accepted run, cancellation uses native events", async ({
  page,
}, info) => {
  await review(page);
  let count = 0;
  let release!: () => void;
  const held = new Promise<void>((resolve) => {
    release = resolve;
  });
  let accepted!: () => void;
  const wait = new Promise<void>((resolve) => {
    accepted = resolve;
  });
  await page.route("**/api/v1/assessments", async (route) => {
    count++;
    expect((await route.fetch()).status()).toBe(202);
    accepted();
    await held;
    await route.abort();
  });
  await launch(page);
  await wait;
  await page.reload();
  release();
  await button(page, "Cancel assessment").press("Enter");
  await expect(page.getByText("CANCELLED", { exact: true })).toBeVisible();
  await page.screenshot({
    path: info.outputPath("cancelled.png"),
    fullPage: true,
  });
  expect(count).toBe(1);
  await expect(
    page.getByRole("button", { name: "Cancel assessment" }),
  ).toHaveCount(0);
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
    route.fulfill({ json: { expires_at } }),
  );
  await page.route(`**/assessments/${id}`, (route) =>
    route.fulfill({ json: snapshot }),
  );
  await page.goto(`/#/assessment/${id}/execution`);
  await expect(page.getByText("BASELINE_FAILED")).toBeVisible();
  await expect(page.getByRole("link", { name: "Open report" })).toHaveCount(0);
  await checkLayout(page);
  await checkContrast(page);
  await page.screenshot({
    path: info.outputPath("baseline.png"),
    fullPage: true,
  });
});

for (const width of [320, 1280])
  for (const locale of ["en", "ru"])
    for (const theme of ["dark", "light"])
      test(`execution ${width} ${locale} ${theme}`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 900 });
        await review(page);
        const ru = locale === "ru";
        if (ru) await button(page, /Russian/).press("Enter");
        if (theme === "light")
          await button(page, /Dark theme|Тёмная тема/).press("Enter");
        const consent = page.getByRole("checkbox");
        const submit = button(
          page,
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
        let run: Wire["Snapshot"];
        await page.route("**/api/v1/assessments", async (route) => {
          const body = route.request().postDataJSON();
          const session = await (
            await page.request.get(`${mock}/api/v1/session`)
          ).json();
          run = {
            assessment_id: body.assessment_id,
            expires_at: session.expires_at,
            sequence: 11,
            state: "RUNNING",
            completed: 0,
            total: 2,
            current_gate: "vet",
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
              { level: "info", message: "Target [masked] prepared" },
              { level: "info", message: "Checking [masked]" },
            ],
            truncated: false,
          };
          expect(matches("Snapshot", run)).toBe(true);
          await route.fulfill({ status: 202, json: run });
        });
        let release!: () => void;
        const hold = new Promise<void>((r) => {
          release = r;
        });
        let streams = 0;
        await page.route("**/events?*", async (route) => {
          streams++;
          await hold;
          await route.abort();
        });
        await submit.press("Enter");
        const cancel = button(
          page,
          ru ? "Отменить оценку" : "Cancel assessment",
        );
        await expect(cancel).toBeVisible();
        // Every supplied active scenario is presented during RUNNING.
        await expect(page.getByText("REL-001")).toBeVisible();
        await expect(page.getByText("REL-002")).toBeVisible();
        await expect(page.getByRole("main")).toBeFocused();
        await page.keyboard.press("Tab");
        await expect(cancel).toBeFocused();
        await checkLayout(page);
        await checkContrast(page);
        await page.screenshot({
          path: info.outputPath("progress.png"),
          fullPage: true,
        });
        await expect.poll(() => streams).toBe(1);
        for (const control of [
          button(page, /English|Английский/),
          button(page, /Russian|Русский/),
          button(page, /Dark theme|Тёмная тема/),
          button(page, /Dark theme|Тёмная тема/),
        ]) {
          await control.press("Enter");
          await expect(control).toBeFocused();
        }
        if (!ru) await button(page, /English|Английский/).press("Enter");
        await expect(cancel).toBeVisible();
        await cancel.focus();
        expect(streams).toBe(1);
        let reads = 0;
        await page.route("**/assessments/*", async (route) => {
          reads++;
          if (reads === 1)
            await route.fulfill({
              status: 503,
              json: { code: "SERVICE_UNAVAILABLE" },
            });
          else if (reads === 2)
            await route.fulfill({
              json: {
                ...run,
                state: "TIMEOUT",
                sequence: 12,
                active_scenarios: undefined,
                current_gate: undefined,
                report: "unavailable",
              },
            });
          else
            await route.fulfill({
              status: 401,
              body: "synthetic-private-marker",
            });
        });
        release();
        const check = button(page, ru ? "Проверить состояние" : "Check status");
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
          page.getByText(ru ? "Сессия недоступна" : "Session unavailable"),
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
