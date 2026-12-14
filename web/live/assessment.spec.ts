import { readFileSync } from "node:fs";
import { expect, type Page, test } from "@playwright/test";
import { checkContrast, checkLayout } from "../e2e/layout";
import { inspectReport } from "./report";

const button = (page: Page, name: string | RegExp) =>
  page.getByRole("button", { name });
const yaml = readFileSync("live/vet.yaml", "utf8");
const privateRef = process.env.GATEPROOF_PRIVATE_REVISION;
if (!privateRef || !/^[a-f0-9]{40}$/.test(privateRef))
  throw Error("Missing fixture");
async function screenshots(page: Page, screen: string) {
  for (const lang of ["ru", "en"]) {
    const language = button(
      page,
      lang === "ru" ? /Russian|Русский/ : /English|Английский/,
    );
    await language.press("Enter");
    await expect(language).toBeFocused();
    await expect(page.locator("html")).toHaveAttribute("lang", lang);
    for (const theme of ["light", "dark"]) {
      const toggle = button(page, /Dark theme|Тёмная тема/);
      await toggle.press("Enter");
      await expect(toggle).toBeFocused();
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
      for (const width of [320, 1280]) {
        await page.setViewportSize({ width, height: 800 });
        await checkLayout(page);
        await checkContrast(page);
        await page.screenshot({
          path: test
            .info()
            .outputPath(`${screen}-${lang}-${theme}-${width}.png`),
          fullPage: true,
        });
      }
    }
  }
}
for (const [kind, url, ref] of [
  ["cancel", "https://example.test/team/private.git", privateRef],
  ["private", "https://example.test/team/private.git", privateRef],
  [
    "public",
    "https://github.com/unstablehumans/gateproof.git",
    "62dbbb25e29088dfcce43f67ab3ce4f762f84b63",
  ],
] as const) {
  test(`trusted ${kind}`, async ({ page, baseURL }) => {
    const origin =
      kind === "private" ? process.env.GATEPROOF_EXPIRING_ORIGIN : baseURL;
    if (!origin || !/^http:\/\/127\.0\.0\.1:\d+$/.test(origin))
      throw Error("Missing trusted origin");
    let replay: (() => void) | undefined;
    let launches = 0,
      streams = 0;
    const errors: string[] = [];
    page.on("pageerror", (e) => errors.push(e.message));
    page.on("request", (r) => {
      if (r.method() === "POST" && r.url().endsWith("/assessments")) launches++;
      if (r.url().includes("/events?")) streams++;
    });
    await page.goto(`${origin}/#/assessment`);
    await button(page, "Set up project").press("Enter");
    const git = page.getByLabel("Git URL", { exact: true });
    if (kind === "private") {
      await git.fill("https://example.test/team/other.git");
      await button(page, "Inspect project").press("Enter");
      await expect(page.getByText(/Access denied/)).toBeVisible();
    }
    await git.fill(url);
    await page.getByRole("textbox", { name: /Git ref/ }).fill(ref);
    await button(page, "Inspect project").press("Enter");
    await expect(page.getByText(ref, { exact: true })).toBeVisible();
    await page.getByRole("radio", { name: /^go:/ }).press("Space");
    await button(page, "Use my YAML").press("Enter");
    const editor = page.getByRole("textbox", { name: /YAML document/ });
    if (kind === "private") {
      await editor.fill("version: invalid");
      const failure = page.waitForResponse((r) =>
        r.url().endsWith("/config/validate"),
      );
      await button(page, "Validate configuration").press("Enter");
      expect((await failure).status()).toBe(422);
      await expect(page.getByRole("checkbox")).toHaveCount(0);
    }
    await editor.fill(yaml);
    await button(page, "Validate configuration").press("Enter");
    await expect(page.locator("main")).toContainText(ref);
    await expect(button(page, "Launch assessment")).toBeDisabled();
    await page.getByRole("checkbox").press("Space");
    expect(launches).toBe(0);
    await button(page, "Launch assessment").press("Enter");
    await expect(page).toHaveURL(/\/execution$/);
    const urlRun = page.url();
    const id = urlRun.split("/").at(-2) ?? "";
    await expect(
      page.getByRole("status").getByText("BASELINE", { exact: true }),
    ).toBeVisible();
    await expect.poll(() => streams).toBeGreaterThan(0);
    await expect(
      page.getByRole("region", { name: "Masked logs" }),
    ).toContainText("BASELINE");
    await page.reload();
    await expect(page.getByText(id, { exact: true })).toBeVisible();
    await expect.poll(() => streams).toBeGreaterThan(1);
    if (kind === "cancel")
      await button(page, "Cancel assessment").press("Enter");
    else
      await expect(
        page.getByRole("status").getByText("RUNNING", { exact: true }),
      ).toBeVisible({
        timeout: 135000,
      });
    await expect(
      page
        .getByRole("status")
        .getByText(kind === "cancel" ? "CANCELLED" : "COMPLETED", {
          exact: true,
        }),
    ).toBeVisible({ timeout: 135000 });
    await expect(page).toHaveURL(urlRun);
    await expect(page.locator("main")).not.toContainText("synthetic-read-only");
    await expect(
      page.getByRole("region", { name: "Masked logs" }),
    ).toContainText(kind === "cancel" ? "CANCELLED" : "COMPLETED");
    await expect(
      page.getByRole("region", { name: "Masked logs" }),
    ).toContainText("without container isolation");
    const response = await page.request.get(
      `${origin}/api/v1/assessments/${id}/report`,
    );
    expect(response.status()).toBe(200);
    const body = await response.text();
    expect(body.includes("synthetic-read-only")).toBe(false);
    if (kind === "cancel") {
      const partial = JSON.parse(body);
      expect(partial).toMatchObject({
        schema_version: 2,
        assessment_id: id,
        project: { revision: ref },
        state: "CANCELLED",
        incomplete: true,
        selection: { inventory: [{ id: "QLT-001" }, { id: "QLT-002" }] },
        metrics: {
          evaluated: 0,
          blocked: 0,
          detected: 0,
          missed: 0,
          prevention_rate: { available: false },
        },
      });
      await page.getByRole("link", { name: "Open report" }).press("Enter");
      await expect(
        page.getByText("Incomplete report", { exact: true }),
      ).toBeVisible();
      await expect(
        page
          .getByRole("region", { name: "Effectiveness" })
          .getByText("Prevention", { exact: true })
          .locator("+ dd"),
      ).toHaveText("N/A");
      await button(page, "Effective configuration").press("Enter");
      const inventory = page.getByRole("list", { name: "Selected scenarios" });
      await expect(inventory).toContainText("QLT-001");
      await expect(inventory).toContainText("QLT-002");
      await expect(
        page
          .getByRole("table", { name: "Scenario results" })
          .getByRole("button"),
      ).toHaveCount(partial.scenarios.length);
    } else {
      expect(JSON.parse(body)).toMatchObject({
        assessment_id: id,
        project: { revision: ref },
        state: "COMPLETED",
        incomplete: false,
        baseline: [{ name: "vet", successful: true, exit_code: 0 }],
        metrics: { evaluated: 2, blocked: 1, missed: 1, error: 0, timeout: 0 },
        scenarios: [
          {
            id: "QLT-001",
            verdict: "BLOCKED",
            incomplete: false,
            gates: [
              { name: "vet", verdict: "BLOCKED", blocking: true, exit_code: 1 },
            ],
          },
          {
            id: "QLT-002",
            verdict: "MISSED",
            incomplete: false,
            gates: [
              {
                name: "vet",
                verdict: "MISSED",
                successful: true,
                exit_code: 0,
              },
            ],
          },
        ],
      });
      await expect(
        page.getByRole("link", { name: "Open report" }),
      ).toBeVisible();
      if (kind === "private") await screenshots(page, "execution");
      replay = await inspectReport(page, origin, id, body);
    }
    const unexpectedDownloads: string[] = [];
    page.on("download", (file) =>
      unexpectedDownloads.push(file.suggestedFilename()),
    );
    if (kind === "private") {
      const session = await page.request.get(`${origin}/api/v1/session`);
      expect(Date.parse((await session.json()).setup_expires_at)).toBeLessThan(
        Date.now(),
      );
      expect(
        (await page.request.get(`${origin}/api/v1/capabilities`)).status(),
      ).toBe(409);
      await screenshots(page, "report");
      await expect(page.getByText("Access ended")).toBeVisible({
        timeout: 65000,
      });
    } else
      expect(
        (
          await page.request.delete(`${origin}/api/v1/session`, {
            headers: { Origin: origin, "X-GateProof-Request": "1" },
          })
        ).status(),
      ).toBe(204);
    await expect
      .poll(async () =>
        (
          await page.request.get(`${origin}/api/v1/assessments/${id}/report`)
        ).status(),
      )
      .toBe(401);
    if (kind !== "private") {
      await button(page, "Download JSON").press("Enter");
      await expect(page.getByText("Access ended")).toBeVisible();
    }
    await expect(
      page.getByRole("button", { name: "Download JSON" }),
    ).toHaveCount(0);
    await expect(page.locator("main")).not.toContainText("QLT-001");
    await page.reload();
    await expect(page.getByText("Access ended")).toBeVisible();
    await expect(page.locator("main")).not.toContainText(id);
    expect(unexpectedDownloads).toEqual([]);
    replay?.();
    expect(launches).toBe(1);
    expect(errors).toEqual([]);
  });
}
