import { expect, type Route, test } from "@playwright/test";
import { matches } from "../src/shared/api/validate";
import { checkContrast, checkLayout } from "./layout";

const mock = "http://127.0.0.1:4174/#/assessment";
const sample = "https://git.example.test/team/sample.git";
const inspectionURL = "http://127.0.0.1:4174/api/v1/projects/inspect";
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
    ...Array(5)
      .fill([
        "/api/v1/session",
        "/api/v1/capabilities",
        "/api/v1/projects/inspect",
      ])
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
      test(`setup ${width} ${locale} ${theme}`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 800 });
        await page.goto(mock);
        if (locale === "ru")
          await page.getByRole("button", { name: /Russian/ }).click();
        if (theme === "light")
          await page
            .getByRole("button", { name: /Dark theme|Тёмная тема/ })
            .click();
        const url = page.getByRole("textbox").first();
        const ref = page.getByRole("textbox").last();
        const inspect = page.getByRole("button", { name: inspectName });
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
        await expect(
          page.getByRole("group", {
            name: /Select one target|Выберите один объект оценки/,
          }),
        ).toBeVisible();
        await page.keyboard.press("Tab");
        const api = page.getByRole("radio", { name: /^api/ });
        await expect(api).toBeFocused();
        await api.press("Space");
        await expect(api).toBeChecked();
        await api.press("ArrowDown");
        await expect(worker).toBeChecked();
        await expect(worker).toHaveCSS("outline-style", "solid");
        await checkLayout(page);
        await checkContrast(page);
        await page.screenshot({
          path: info.outputPath("result.png"),
          fullPage: true,
        });
        await ref.click();
        await ref.press("End");
        await ref.pressSequentially("-next");
        await expect(ref).toHaveValue("main-next");
        await expect(worker).toHaveCount(0);

        const longPath =
          "modules/long-component-name-for-responsive-layout-verification/worker";
        // W04 supplies the project. Extend its next response with ambiguous and unsupported candidates.
        await page.route(inspectionURL, async (route) => {
          const response = await route.fetch();
          const json: unknown = await response.json();
          if (!matches("Inspection", json))
            throw Error("Missing W04 inspection");
          json.targets.push(
            { id: "api", language: "go", path: "other/api" },
            { id: "external", language: "unknown", path: longPath },
          );
          expect(matches("Inspection", json)).toBe(true);
          await route.fulfill({ json });
        });

        await ref.fill("main");
        await inspect.press("Enter");
        await expect(page.getByText(sha)).toBeVisible();
        await page.keyboard.press("Tab");
        const duplicate = page.getByRole("radio", {
          name: /^api.*(Duplicate target ID|ID объекта повторяется)/,
        });
        await expect(duplicate).toHaveCount(2);
        for (const target of await duplicate.all())
          await expect(target).toBeDisabled();
        await expect(page.getByText(longPath)).toBeVisible();
        await expect(
          page.getByRole("radio", {
            name: /^external.*(Unsupported language|Язык не поддерживается)/,
          }),
        ).toBeDisabled();
        await expect(worker).toBeFocused();
        await worker.press("Space");

        await expect(worker).toBeChecked();
        await expect(worker).toHaveCSS("outline-style", "solid");
        await checkLayout(page);
        await checkContrast(page);
        await page.screenshot({
          path: info.outputPath("mixed.png"),
          fullPage: true,
        });
      });

test("skip keeps the inspected source, selection and editor until access ends", async ({
  page,
}) => {
  const link = `${mock}?case=project`;
  await page.goto(link);
  await page.getByRole("button", { name: "Set up project" }).click();
  const url = page.getByRole("textbox", { name: "Git URL" });
  await expect(url).toHaveValue("");
  await url.fill(sample);
  await url.press("Enter");
  const target = page.getByRole("radio", { name: /^api/ });
  await target.check();
  await page.getByRole("button", { name: "Use my YAML" }).click();
  const yaml = page.getByRole("textbox", { name: "YAML document" });
  await yaml.fill("version: 1\n");
  await page.getByRole("link", { name: "Skip to content" }).press("Enter");
  await expect(page.getByRole("main")).toBeFocused();
  await expect(page).toHaveURL(`${link}#main`);
  await expect(url).toHaveValue(sample);
  await expect(target).toBeChecked();
  await expect(yaml).toHaveValue("version: 1\n");
  const origin = new URL(mock).origin;
  const revoked = await page.request.delete(`${origin}/api/v1/session`, {
    headers: { Origin: origin, "X-GateProof-Request": "1" },
  });
  expect(revoked.status()).toBe(204);
  await page
    .getByRole("button", { name: "Validate configuration" })
    .press("Enter");
  await expect(
    page.getByRole("region", { name: "Git repository" }).getByRole("status"),
  ).toContainText("Access ended");
  await expect(url).toHaveValue("");
  await expect(target).toHaveCount(0);
  await expect(yaml).toHaveCount(0);
});

test("leaving during inspection prevents a late result after returning", async ({
  page,
}) => {
  let hold!: (route: Route) => void;
  const pending = new Promise<Route>((resolve) => {
    hold = resolve;
  });
  await page.route(inspectionURL, hold, { times: 1 });
  await page.goto(mock);
  const open = page.getByRole("button", { name: "Set up project" });
  await open.click();
  const url = page.getByRole("textbox", { name: "Git URL" });
  await url.fill(sample);
  await url.press("Enter");
  const route = await pending;
  const response = await route.fetch();
  expect(matches("Inspection", await response.json())).toBe(true);
  await expect(page.getByRole("status")).toContainText("Inspecting repository");
  await page.getByRole("link", { name: "Home" }).click();
  await page.goBack();
  await open.click();
  await route.fulfill({ response });
  await expect(url).toHaveValue("");
  await expect(page.getByRole("radio")).toHaveCount(0);
  await page.reload();
  await expect(open).toBeVisible();
});
