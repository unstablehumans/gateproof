import { expect } from "@playwright/test";
import { matches } from "../../src/shared/api/validate";
import { checkContrast } from "../assertions/accessibility";
import { checkLayout } from "../assertions/layout";
import { displays, header } from "../components/Header";
import {
  mockSetup as mock,
  mockOrigin,
  sample,
} from "../fixtures/mock-session";
import { test } from "../fixtures/test";

const inspectionURL = `${mockOrigin}/api/v1/projects/inspect`;
const sha = "a1b2c3d4".repeat(5);

test("static production ignores setup case links and keeps local validation private", async ({
  page,
  project,
}) => {
  const requests: string[] = [];
  page.on("request", (r) => requests.push(r.url()));
  const link = "/#/assessment?case=project";
  await page.goto(link);
  await project.setup.click();
  const url = project.url;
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
  await project.setup.click();
  await url.fill(sample);
  await expect(url).toHaveValue(sample);
  await page.reload();
  await expect(page.getByRole("textbox")).toHaveCount(0);
});

test("W04 accepts approved sources and refs, rejects unsupported or denied input and clears the draft", async ({
  page,
  project,
}) => {
  const requests: string[] = [];
  const logs: string[] = [];
  page.on("request", (req) => requests.push(req.url()));
  page.on("console", (msg) => logs.push(msg.text()));
  await page.goto(mock);
  await project.setup.click();
  const url = project.url;
  const ref = project.ref;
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

for (const { width, locale, theme } of displays)
  test(`setup ${width} ${locale} ${theme}`, async ({ page, project }, info) => {
    await page.setViewportSize({ width, height: 800 });
    await page.goto(mock);
    await header(page).apply(locale, theme);
    const url = project.url;
    const ref = project.ref;
    const inspect = project.inspect;
    await project.setup.press("Enter");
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
    const worker = project.target(/^worker/);
    await expect(
      page.getByRole("group", {
        name: /Select one target|Выберите один объект оценки/,
      }),
    ).toBeVisible();
    await page.keyboard.press("Tab");
    const api = project.target(/^api/);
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
      if (!matches("Inspection", json)) throw Error("Missing W04 inspection");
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
  project,
  session,
}) => {
  const link = `${mock}?case=project`;
  await page.goto(link);
  await project.setup.click();
  const url = project.url;
  await expect(url).toHaveValue("");
  await url.fill(sample);
  await url.press("Enter");
  const target = project.target(/^api/);
  await target.check();
  await project.editor.explicit.click();
  const yaml = project.editor.yaml;
  await yaml.fill("version: 1\n");
  await page.getByRole("link", { name: "Skip to content" }).press("Enter");
  await expect(page.getByRole("main")).toBeFocused();
  await expect(page).toHaveURL(`${link}#main`);
  await expect(url).toHaveValue(sample);
  await expect(target).toBeChecked();
  await expect(yaml).toHaveValue("version: 1\n");
  await session.revoke();
  await project.validate.press("Enter");
  await expect(
    page.getByRole("region", { name: "Git repository" }).getByRole("status"),
  ).toContainText("Access ended");
  await expect(url).toHaveValue("");
  await expect(target).toHaveCount(0);
  await expect(yaml).toHaveCount(0);
});

test("leaving during inspection prevents a late result after returning", async ({
  page,
  project,
  pause,
}) => {
  let ready = false;
  let delivered = false;
  await pause.route(
    inspectionURL,
    async (route) => {
      const response = await route.fetch();
      expect(matches("Inspection", await response.json())).toBe(true);
      ready = true;
      await pause.pending;
      await route.fulfill({ response });
      delivered = true;
    },
    { times: 1 },
  );
  await page.goto(mock);
  const open = project.setup;
  await open.click();
  const url = project.url;
  await url.fill(sample);
  await url.press("Enter");
  await expect.poll(() => ready).toBe(true);
  await expect(page.getByRole("status")).toContainText("Inspecting repository");
  await page.getByRole("link", { name: "Home" }).click();
  await page.goBack();
  await open.click();
  pause.release();
  await expect.poll(() => delivered).toBe(true);
  await expect(url).toHaveValue("");
  await expect(page.getByRole("radio")).toHaveCount(0);
  await page.reload();
  await expect(open).toBeVisible();
});

for (const { width, locale, theme } of displays)
  test(`access recovery ${width} ${locale} ${theme}`, async ({
    page,
    project,
  }, info) => {
    await page.setViewportSize({ width, height: 800 });
    await page.goto(mock);
    await header(page).apply(locale, theme);
    await page.route(inspectionURL, (route) =>
      route.fulfill({ status: 401, json: { code: "SESSION_UNAVAILABLE" } }),
    );
    await project.setup.press("Enter");
    await project.url.fill(sample);
    await project.url.press("Enter");
    await expect(page.getByRole("status")).toContainText(
      locale === "ru" ? "в другом профиле браузера" : "another browser profile",
    );
    await expect(project.url).toHaveValue("");
    await expect(project.url).toBeFocused();
    await checkLayout(page);
    await checkContrast(page);
    await page.screenshot({
      path: info.outputPath("recovery.png"),
      fullPage: true,
    });
  });
