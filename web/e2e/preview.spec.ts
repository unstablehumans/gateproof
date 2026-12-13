import { execFileSync } from "node:child_process";
import { test as baseTest, expect } from "@playwright/test";
import { inspectDetails, saveJSON } from "./evidence";
import { checkLayout } from "./layout";

const base = "http://127.0.0.1:4175/gateproof/";
const states = {
  "config-file-blank": "The file is empty. The document was not replaced.",
  "config-unresolved":
    "Target is ambiguous. Check the configuration or choose a unique target.",
  "config-size": "The document exceeds 1 MiB. Use a smaller document.",
  "config-checked": "Configuration validated.",
  "config-file": "Document loaded.",
  "config-file-wait": "Reading file…",
  "config-file-size":
    "The replacement exceeds 1 MiB. The document was not replaced.",
  "config-file-encoding": "Choose a file with valid UTF-8 encoding.",
  "config-file-failure": "Could not read the file. Choose a readable file.",
  "config-template": "Document loaded.",
  "config-template-wait": "Loading template…",
  "config-template-failure": "Could not load the template. Try again.",
  "config-blank": "The document is empty. Supply YAML to validate.",
  "config-wait": "Validating configuration…",
  "config-diagnostics":
    "Invalid configuration. Check the document or supply a replacement.",
  "config-discovery": "Configuration validated.",
  "config-conflict": "Target mismatch. Validate again without a target.",
  "config-ambiguous":
    "Clear the target and validate again to find available targets.",
  "config-selection": "Check the scenario selection in the configuration.",
  "config-language": "Unsupported language",
  "config-policy": "Server policy does not allow this configuration.",
  "config-request": "Request rejected. Check the supplied data and its size.",
  "config-stale": "The setup is out of date. Inspect the project again.",
  "config-expired":
    "Session unavailable. Enter the source again to start a new session.",
  "config-unavailable": "Service unavailable. Try again later.",
  "config-failure": "Could not validate the configuration. Try again.",
  project: "Select one target",
  "project-invalid":
    "Enter an HTTPS Git URL without credentials, a query or a fragment.",
  "project-loading": "Inspecting repository…",
  "project-missing": ".gateproof.yaml not found",
  "project-empty": "No targets found.",
  "project-mixed": "Duplicate target ID",
  "project-denied": "Access denied. Choose an approved repository and ref.",
  "project-language": "Unsupported language",
  "project-bad": "Check the repository URL and Git ref and try again.",
  "project-expired":
    "Session unavailable. Enter the source again to start a new session.",
  "project-unavailable": "Service unavailable. Try again later.",
  "project-error": "Could not inspect the repository. Try again.",
  home: "Scenario verdicts",
  assessment: "No active assessment",
  mixed: "Incomplete report",
  complete: "Complete",
  blocked: "No escapes listed.",
  partial: "Completeness unknown",
  empty: "No category entries.",
  categories: "REL-099",
  sparse: "Ambiguous gate",
  wide: "integration-check-with-a-long-technical-name",
  ungated: "No scenario gate runs recorded.",
  unstarted: "No scenarios were reported.",
  baseline: "Report unavailable",
  stopped: "BASELINE_FAILED",
  failed: "FAILED",
  timeout: "TIMEOUT",
  cancelled: "CANCELLED",
  loading: "Loading report…",
  pending: "Report pending",
  expired: "Session unavailable",
  missing: "Report not found",
  failure: "Could not load report",
  unresolved: "Incomplete report",
  "download-wait": "Incomplete report",
  "download-changed": "Incomplete report",
  "download-denied": "Incomplete report",
  "download-retry": "Incomplete report",
  demo: "Demo Report",
};
const test = baseTest.extend({
  page: async ({ page }, use) => {
    const errors: string[] = [];
    page.on("pageerror", (error) => errors.push(error.message));
    page.on("console", (msg) => {
      if (msg.type() === "error" || msg.text().includes("face000"))
        errors.push(msg.text());
    });
    page.on("worker", (worker) => errors.push(worker.url()));
    page.on("request", (r) => {
      if (r.url() !== base && !r.url().startsWith(`${base}assets/`))
        errors.push(r.url());
    });
    page.on("requestfailed", (r) => errors.push(r.url()));
    page.on("response", (r) => {
      if (!r.ok() && r.status() !== 304)
        errors.push(`${r.status()} ${r.url()}`);
    });
    await page.goto(base);
    await expect(
      page.getByText("Synthetic data", { exact: true }),
    ).toBeVisible();
    await use(page);
    expect(await page.context().cookies()).toEqual([]);
    expect(await page.evaluate(() => Object.keys(sessionStorage))).toEqual([]);
    expect(
      await page.evaluate(() =>
        Object.keys(localStorage).filter(
          (key) => !["gateproof.theme", "gateproof.locale"].includes(key),
        ),
      ),
    ).toEqual([]);
    expect(errors).toEqual([]);
  },
});
test("setup selection, history and replacement stay local to the selected example", async ({
  page,
}) => {
  const picker = page.getByRole("combobox", { name: "Screen and state" });
  await picker.selectOption("project");
  const inspect = page.getByRole("button", { name: "Inspect project" });
  await inspect.click();
  const api = page.getByRole("radio", { name: /^api/ });
  await api.check();
  await page.getByRole("link", { name: "Skip to content" }).press("Enter");
  await expect(page).toHaveURL(/assessment\?case=project#main$/);
  await expect(page.getByRole("main")).toBeFocused();
  await expect(picker).toHaveValue("project");
  await expect(api).toBeChecked();
  const link = page.url();
  await picker.selectOption("project-loading");
  await inspect.click();
  await expect(page.getByRole("status")).toContainText("Inspecting");
  await page.goBack();
  await expect(page).toHaveURL(link);
  await page.reload();
  await expect(picker).toHaveValue("project");
  await expect(api).toHaveCount(0);
  await inspect.click();
  await expect(api).not.toBeChecked();
  await page.goForward();
  await expect(picker).toHaveValue("project-loading");
  await picker.selectOption("mixed");
  await expect(page.getByText("50%").first()).toBeVisible();
});

test("review every static case with no backend", async ({ page }, info) => {
  const picker = page.getByRole("combobox", {
    name: /Screen and state|Экран и состояние/,
  });
  expect(
    await picker
      .locator("option")
      .evaluateAll((opts) => opts.map((o) => o.getAttribute("value")).sort()),
  ).toEqual(Object.keys(states).sort());
  const main = page.getByRole("main");
  for (const [key, text] of Object.entries(states)) {
    await picker.selectOption(key);
    await expect(picker).toHaveValue(key);
    if (key.startsWith("project") || key.startsWith("config-")) {
      await expect(main.getByRole("textbox")).toHaveCount(2);
      for (const field of await main.getByRole("textbox").all())
        await expect(field).not.toBeEditable();
      await main.getByRole("button", { name: "Inspect project" }).click();
    }
    if (key.startsWith("config-")) {
      const button = (name: string) => main.getByRole("button", { name });
      const template = key.startsWith("config-template");
      const file = key.startsWith("config-file");
      if (
        file ||
        template ||
        [
          "config-size",
          "config-diagnostics",
          "config-blank",
          "config-discovery",
        ].includes(key)
      ) {
        await button("Use my YAML").click();
        await expect(
          main.getByRole("textbox", { name: "YAML document" }),
        ).not.toBeEditable();
        await expect(main.locator("input[type=file]")).toHaveCount(0);
        if (template) await button("Load template").click();
        else if (key === "config-size")
          await button("Apply sample edit").click();
        else if (key !== "config-blank") {
          await button("Load file").click();
          if (!file)
            await expect(main.getByText("Document loaded.")).toBeVisible();
        }
      }
      if (["config-conflict", "config-ambiguous"].includes(key))
        await main.getByRole("radio", { name: /^worker/ }).check();
      if (!file && !template) await button("Validate configuration").click();
    }
    await expect(main.getByText(text, { exact: true }).first()).toBeVisible();
    if (key === "config-diagnostics") {
      await expect(main.getByText(/INVALID.*Line 1.*Column 10/)).toBeVisible();
      await expect(main.getByText(/OUT_OF_RANGE.*Line 3/)).toBeVisible();
    }
    if (key === "config-discovery") {
      await expect(main.getByRole("radio")).toHaveCount(1);
      await expect(
        main.getByRole("radio", { name: /^module.*services\/new-module/ }),
      ).not.toBeChecked();
    }
    if (key === "mixed") {
      for (const value of ["50%", "100%", "DETECTED", "MISSED"])
        await expect(
          main.getByText(value, { exact: true }).first(),
        ).toBeVisible();
    }
    if (key === "sparse") {
      const matrix = main.getByRole("table", { name: "Scenario × Gate" });
      for (const value of [
        "No run recorded",
        "Ambiguous gate",
        "Verdict unavailable",
      ])
        await expect(matrix.getByText(value, { exact: true })).toBeVisible();
    }
    if (key === "partial")
      await expect(main.getByText("Verdict unavailable")).toBeVisible();
    if (key === "blocked") {
      const section = main.getByRole("region", {
        name: "High and critical escapes",
      });
      await expect(section.getByText("0%")).toBeVisible();
      await expect(section.getByText("1")).toBeVisible();
    }
    if (key === "partial") {
      await expect(main.getByText("N/A")).toHaveCount(4);
      await expect(main.getByText("0%")).toBeVisible();
    }
    if (key === "empty")
      await expect(main.getByText("No escapes listed.")).toBeVisible();
    if (key === "categories") {
      await expect(
        main.getByRole("listitem").filter({ hasText: "REL-099" }),
      ).toContainText("Details unavailable");
      await expect(main.getByText("<em>worker</em>")).toBeVisible();
      await expect(
        main.getByText("Scenarios with incomplete checks"),
      ).toBeVisible();
    }
    if (
      [
        "baseline",
        "stopped",
        "timeout",
        "cancelled",
        "failed",
        "pending",
        "loading",
        "missing",
        "expired",
        "failure",
      ].includes(key)
    ) {
      await expect(main.getByText("Effectiveness")).toHaveCount(0);
      await expect(main.getByRole("table")).toHaveCount(0);
    }
    if (
      key.startsWith("config-") &&
      key !== "config-expired" &&
      key !== "config-stale"
    )
      await main
        .getByRole("region", { name: "Configuration", exact: true })
        .screenshot({ path: info.outputPath(`${key}-panel.png`) });
    await page.screenshot({
      path: info.outputPath(`${key}.png`),
      fullPage: true,
    });
  }
});
test("links, history, keyboard and safe fallbacks", async ({ page }) => {
  await page.keyboard.press("Tab");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("main")).toBeFocused();
  const picker = page.getByRole("combobox", {
    name: /Screen and state|Экран и состояние/,
  });
  await page.getByRole("button", { name: "Next state" }).press("Enter");
  await expect(picker).toHaveValue("assessment");
  await page.getByRole("button", { name: "Previous state" }).press("Space");
  await expect(picker).toHaveValue("home");
  await picker.selectOption("mixed");
  await expect(picker).toHaveValue("mixed");
  const link = page.url();
  await page.reload();
  await expect(picker).toHaveValue("mixed");
  await page.getByRole("link", { name: "Home" }).click();
  await page.goBack();
  await expect(page).toHaveURL(link);
  await expect(picker).toHaveValue("mixed");
  await page.goForward();
  await expect(picker).toHaveValue("home");
  await page.goto(`${link}/`);
  await expect(
    page
      .getByRole("table", { name: /Scenario results|Результаты сценариев/ })
      .getByText("REL-001"),
  ).toBeVisible();
  await expect(picker).toHaveValue("mixed");
  await page.goto(link.replace("face0001", "dead0001"));
  await expect(page.getByText("Report not found")).toBeVisible();
  await page.goto(`${base}#/assessment/invalid/report`);
  await expect(picker).toHaveValue("home");
  await page.goto(`${base}#/invalid`);
  await expect(page.getByText("Scenario verdicts")).toBeVisible();
});
for (const width of [320, 1280])
  for (const locale of ["en", "ru"])
    for (const theme of ["dark", "light"]) {
      test(`layout ${width} ${locale} ${theme}`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 800 });
        const picker = page.getByRole("combobox", {
          name: /Screen and state|Экран и состояние/,
        });
        await picker.selectOption("mixed");
        if (locale === "ru")
          await page.getByRole("button", { name: /Russian/ }).click();
        if (theme === "light")
          await page
            .getByRole("button", { name: /Dark theme|Тёмная тема/ })
            .click();
        await expect(picker).toHaveValue("mixed");
        await expect(page.locator("html")).toHaveAttribute("lang", locale);
        await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
        await expect(
          page.getByText(
            locale === "ru" ? "Синтетические данные" : "Synthetic data",
            { exact: true },
          ),
        ).toBeVisible();
        await expect(
          page
            .getByRole("table", {
              name: /Scenario results|Результаты сценариев/,
            })
            .getByText("REL-002"),
        ).toBeVisible();
        await checkLayout(page);
        await page.screenshot({
          path: info.outputPath(`${width}-${locale}-${theme}.png`),
          fullPage: true,
        });
        await inspectDetails(page, info);
        await picker.selectOption("unresolved");
        await page
          .getByRole("button", { name: /(Details|Подробности) #1/ })
          .click();
        await expect(page.getByText(/Unspecified|Не указана/)).toBeVisible();
        await checkLayout(page);
        await page
          .getByRole("region", { name: /Full scenario|Все данные сценария/ })
          .screenshot({ path: info.outputPath("sparse-evidence.png") });
        await picker.selectOption("wide");
        const matrix = page.getByRole("table", {
          name: /Scenario × Gate|Сценарий × Проверка/,
        });
        await expect(
          matrix.getByRole("columnheader", {
            name: "integration-check-with-a-long-technical-name",
          }),
        ).toHaveCount(1);
        await checkLayout(page);
        await matrix.screenshot({ path: info.outputPath("wide.png") });
        if (width === 320) {
          await picker.selectOption("categories");
          await expect(
            page
              .getByRole("table", {
                name: /Scenario results|Результаты сценариев/,
              })
              .getByText("QLT-001"),
          ).toBeVisible();
          await checkLayout(page);
          const clipped = await picker.evaluate((select: HTMLSelectElement) => {
            const context = document.createElement("canvas").getContext("2d");
            if (!context) throw Error("No canvas");
            context.font = getComputedStyle(select).font;
            return Array.from(select.options)
              .filter(
                (o) =>
                  context.measureText(o.label).width > select.clientWidth - 34,
              )
              .map((o) => o.label);
          });
          expect(clipped).toEqual([]);
        }
      });
    }

baseTest(
  "smoke check accepts only the expected working deployment",
  async ({ page }) => {
    const { verifySite } = await import("./verify.ts");
    await page.goto(base);
    const revision = execFileSync("git", ["rev-parse", "HEAD"], {
      encoding: "utf8",
    }).trim();
    const destinations: string[] = [];
    page.on("framenavigated", (frame) => {
      if (frame === page.mainFrame()) destinations.push(frame.url());
    });
    await verifySite(page, base, revision);
    expect(destinations).toContain(`${base}#/assessment/demo`);
    await expect(verifySite(page, base, "old")).rejects.toThrow(/revision/);
    await expect(verifySite(page, `${base}absent/`, revision)).rejects.toThrow(
      /HTTP/,
    );
  },
);

test("keyboard filter recovery, preference changes and new report lifetime", async ({
  page,
}, info) => {
  const picker = page.getByRole("combobox", {
    name: /Screen and state|Экран и состояние/,
  });
  await picker.selectOption("categories");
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
  await picker.selectOption("mixed");
  await expect(feedback).toContainText("2 из 2");
  await page.getByRole("combobox", { name: "Статус" }).selectOption("MISSED");
  await page.reload();
  await expect(feedback).toContainText("2 из 2");
  await expect(picker).toHaveValue("mixed");
});

test("download simulation resets with the active report and retries only on request", async ({
  page,
}, info) => {
  const picker = page.getByRole("combobox", { name: "Screen and state" });
  const downloads: string[] = [];
  page.on("download", (d) => downloads.push(d.suggestedFilename()));
  for (const [key, text] of [
    ["download-wait", "Preparing download…"],
    ["download-denied", "Session unavailable"],
    ["download-changed", "Could not load report"],
    ["download-retry", "Could not download the report. Try again."],
  ] as const) {
    await picker.selectOption(key);
    await page.getByRole("button", { name: "Download JSON" }).click();
    await expect(page.getByText(text, { exact: true })).toBeVisible();
    await page.screenshot({ path: info.outputPath(`${key}.png`) });
  }
  expect(downloads).toEqual([]);
  const report = await saveJSON(page);
  expect(report.scenarios.map((s) => s.id)).toEqual(["REL-001", "REL-002"]);
  await picker.selectOption("stopped");
  expect((await saveJSON(page)).state).toBe("BASELINE_FAILED");
  await picker.selectOption("partial");
  await page.reload();
  const partial = await saveJSON(page);
  expect(partial.scenarios[0]?.gates[0]).not.toHaveProperty("verdict");
  expect(partial.state).toBe("CANCELLED");
  expect(downloads).toHaveLength(3);
});

test("demo stays distinct from a simulated assessment even during a download", async ({
  page,
}) => {
  const picker = page.getByRole("combobox", { name: "Screen and state" });
  await picker.selectOption("download-wait");
  await page.getByRole("button", { name: "Download JSON" }).click();
  await expect(page.getByText("Preparing download…")).toBeVisible();
  await picker.selectOption("demo");
  await expect(page).toHaveURL(`${base}#/assessment/demo`);
  await expect(
    page.getByRole("heading", { level: 1, name: "Demo Report" }),
  ).toBeVisible();
  await expect(page.getByText("Preparing download…")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Download JSON" })).toHaveCount(
    0,
  );
  await picker.selectOption("mixed");
  await expect(
    page.getByRole("button", { name: "Download JSON" }),
  ).toBeVisible();
  await expect(page.getByRole("heading", { name: "Demo Report" })).toHaveCount(
    0,
  );
});
