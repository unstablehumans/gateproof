import { expect, test } from "@playwright/test";
import { checkContrast, checkLayout } from "./layout";

const mock = "http://127.0.0.1:4174/#/assessment";
const preview =
  "http://127.0.0.1:4175/gateproof/#/assessment?case=project-mixed";
const sample = "https://git.example.test/team/sample.git";
const sha = "a1b2c3d4".repeat(5);
const inspectName = /Inspect project|Проверить проект/;

test("static production ignores setup case links and keeps local validation private", async ({
  page,
}) => {
  const requests: string[] = [];
  page.on("request", (r) => requests.push(r.url()));
  const link = "/#/assessment?case=project";
  await page.goto(link);
  await page.getByRole("button", { name: "Set up project" }).click();
  const url = page.getByRole("textbox", { name: "Git URL" });
  await expect(url).toBeEditable();
  await expect(url).toHaveValue("");
  await url.fill("https://synthetic@repo.test/path");
  await url.press("Enter");
  await expect(page.getByRole("alert")).toBeVisible();
  await expect(url).toBeFocused();
  await expect(page).toHaveURL(link);
  await expect(page.getByText("Synthetic data")).toHaveCount(0);
  expect(
    requests.filter((s) => s.includes("synthetic") || s.includes("/api/")),
  ).toEqual([]);
  await page.getByRole("link", { name: "Online Assessment" }).click();
  await expect(page.getByRole("textbox")).toHaveCount(0);
  await page.getByRole("button", { name: "Set up project" }).click();
  await url.fill(sample);
  await expect(url).toHaveValue(sample);
  await page.reload();
  await expect(page.getByRole("textbox")).toHaveCount(0);
});

test("W04 accepts approved sources and refs, rejects unsupported or denied input and clears the draft", async ({
  page,
}) => {
  const requests: string[] = [];
  const logs: string[] = [];
  page.on("request", (req) => requests.push(req.url()));
  page.on("console", (msg) => logs.push(msg.text()));
  await page.goto(mock);
  await page.getByRole("button", { name: "Set up project" }).click();
  const url = page.getByRole("textbox", { name: "Git URL" });
  const ref = page.getByRole("textbox", { name: /Git ref/ });
  for (const [source, gitRef, status] of [
    [sample, "", "found"],
    ["https://git.example.test/private/sample", "v1.0", "found"],
    ["https://git.example.test/team/empty.git", sha, "not found"],
    [sample, "unsupported", "Unsupported language"],
    [sample, "synthetic-private", "Access denied"],
  ] as const) {
    await url.fill(source);
    await ref.fill(gitRef);
    await expect(page.getByText(sha)).toHaveCount(0);
    await ref.press("Enter");
    if (status.endsWith("found")) {
      await expect(page.getByText(sha)).toBeVisible();
      await expect(page.getByText(`.gateproof.yaml ${status}`)).toBeVisible();
      await page.getByRole("radio", { name: /worker/ }).check();
    } else {
      await expect(page.getByRole("status")).toContainText(status);
      await expect(page.getByRole("radio")).toHaveCount(0);
    }
  }
  const calls = requests
    .filter((u) => u.includes("/api/v1/"))
    .map((u) => new URL(u).pathname);
  expect(calls).toEqual([
    "/api/v1/session",
    ...Array(5)
      .fill(["/api/v1/capabilities", "/api/v1/projects/inspect"])
      .flat(),
  ]);
  const state = await page.evaluate(() =>
    JSON.stringify([
      history.state,
      localStorage,
      sessionStorage,
      location.href,
    ]),
  );
  expect([...requests, ...logs, state].join(" ")).not.toMatch(
    /synthetic-private|git\.example\.test/,
  );
  await page.getByRole("link", { name: "Home" }).click();
  await page.goBack();
  await expect(page.getByRole("textbox")).toHaveCount(0);
});

for (const width of [320, 1280])
  for (const locale of ["en", "ru"])
    for (const theme of ["dark", "light"])
      for (const surface of ["app", "preview"]) {
        test(`setup ${surface} ${width} ${locale} ${theme}`, async ({
          page,
        }, info) => {
          await page.setViewportSize({ width, height: 800 });
          const app = surface === "app";
          await page.goto(app ? mock : preview);
          if (locale === "ru")
            await page.getByRole("button", { name: /Russian/ }).click();
          if (theme === "light")
            await page
              .getByRole("button", { name: /Dark theme|Тёмная тема/ })
              .click();
          const url = page.getByRole("textbox").first();
          const ref = page.getByRole("textbox").last();
          const inspect = page.getByRole("button", { name: inspectName });
          if (app) {
            await page
              .getByRole("button", { name: /Set up project|Настроить проект/ })
              .press("Enter");
            await expect(url).toBeFocused();
            await url.press("Enter");
            await expect(page.getByRole("alert")).toBeVisible();
            await page.screenshot({ path: info.outputPath("invalid.png") });
            await url.fill(sample);
            await url.press("Tab");
            await expect(ref).toBeFocused();
            await ref.fill("main");
          } else {
            await expect(url).not.toBeEditable();
            await expect(
              page.getByText(/Read-only examples|Примеры только для чтения/),
            ).toBeVisible();
          }
          expect(
            await url.evaluate(
              (el) =>
                el.scrollWidth <= el.clientWidth &&
                el.scrollHeight <= el.clientHeight,
            ),
          ).toBe(true);
          await ref.press("Tab");
          await expect(inspect).toBeFocused();
          await checkContrast(page);
          await page.screenshot({ path: info.outputPath("form.png") });
          await inspect.press("Enter");
          await expect(page.getByText(sha)).toBeVisible();
          const worker = page.getByRole("radio", { name: /^worker/ });
          await page.keyboard.press("Tab");
          if (app) {
            const api = page.getByRole("radio", { name: /^api/ });
            await expect(api).toBeFocused();
            await api.press("Space");
            await expect(api).toBeChecked();
            await api.press("ArrowDown");
          } else {
            await expect(worker).toBeFocused();
            await worker.press("Space");
          }
          await expect(worker).toBeChecked();
          await expect(worker).toHaveCSS("outline-style", "solid");
          await checkLayout(page);
          await checkContrast(page);
          await page.screenshot({
            path: info.outputPath("result.png"),
            fullPage: true,
          });
          if (app) {
            await ref.click();
            await ref.press("End");
            await ref.pressSequentially("-next");
            await expect(ref).toHaveValue("main-next");
            await expect(worker).toHaveCount(0);
          }
        });
      }
