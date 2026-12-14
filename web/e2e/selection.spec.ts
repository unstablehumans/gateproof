import { expect, type Page, test } from "@playwright/test";

const base = "http://127.0.0.1:4174";
const sample = "https://git.example.test/team/sample.git";
const load = "Load catalog";
const button = (page: Page, name: string | RegExp) =>
  page.getByRole("button", { name });
async function open(page: Page) {
  await page.goto(`${base}/#/assessment`);
  await button(page, "Set up project").click();
  await page.getByLabel("Git URL", { exact: true }).fill(sample);
  await button(page, "Inspect project").press("Enter");
  await expect(button(page, load)).toBeVisible({ timeout: 3000 });
}
test("a failed catalog request can be retried by keyboard without restarting inspection", async ({
  page,
}, info) => {
  const paths: string[] = [];
  page.on("request", (r) => {
    const path = new URL(r.url()).pathname;
    if (path.startsWith("/api/v1/")) paths.push(path.slice(8));
  });
  await open(page);
  let release!: () => void;
  const held = new Promise<void>((done) => {
    release = done;
  });
  await page.route(
    "**/api/v1/scenarios",
    async (route) => {
      await held;
      await route.fulfill({
        status: 503,
        json: { code: "SERVICE_UNAVAILABLE" },
      });
    },
    { times: 1 },
  );
  const read = button(page, load);
  await read.press("Enter");
  await expect(page.getByText("Loading catalog…")).toBeVisible();
  await read.press("Space");
  await page.screenshot({
    path: info.outputPath("pending.png"),
    fullPage: true,
  });
  release();
  await expect(page.getByText(/Service unavailable/)).toBeVisible();
  await expect(read).toBeFocused();
  await read.press("Enter");
  await expect(page.getByText("REL-001", { exact: true })).toBeVisible();
  expect(paths).toEqual([
    "session",
    "capabilities",
    "projects/inspect",
    "scenarios",
    "scenarios",
  ]);
});
const validate = "Validate configuration";
const profile = (page: Page, name: string) =>
  page.getByRole("radio", { name, exact: true });
const toggle = (page: Page, name: string) =>
  page.getByRole("checkbox", { name, exact: true }).press("Space");
async function submit(page: Page) {
  const pending = page.waitForResponse(
    (r) => r.url() === `${base}/api/v1/config/validate`,
  );
  await button(page, validate).press("Enter");
  const response = await pending;
  return {
    request: response.request().postDataJSON(),
    result: await response.json(),
  };
}
test("combine filters, recover from an empty set and restore inherited settings", async ({
  page,
}, info) => {
  await open(page);
  await button(page, load).press("Enter");
  await expect(profile(page, "Use configuration")).toBeChecked();
  await page.keyboard.press("Tab");
  await expect(profile(page, "Use configuration")).toBeFocused();
  await page.keyboard.press("ArrowLeft");
  await expect(profile(page, "custom")).toBeChecked();
  await button(page, validate).press("Enter");
  await expect(page.getByText(/Include at least one/)).toBeVisible();
  await toggle(page, "Include category REL");
  await toggle(page, "Include scenario REL-001");
  await toggle(page, "Exclude scenario REL-002");
  const { request, result } = await submit(page);
  expect(request.selection).toEqual({
    profile: "custom",
    include: { categories: ["REL"], ids: ["REL-001"] },
    exclude: { ids: ["REL-002"] },
  });
  expect(result.scenario_ids).toEqual(["REL-001"]);
  await toggle(page, "Exclude category REL");
  expect((await submit(page)).result.code).toBe("INVALID_SELECTION");
  await expect(page.getByText(/Adjust the filters/)).toBeVisible();
  await page.screenshot({
    path: info.outputPath("rejected.png"),
    fullPage: true,
  });
  await toggle(page, "Exclude category REL");
  expect((await submit(page)).result.scenario_ids).toEqual(["REL-001"]);
  await profile(page, "Use configuration").check();
  const reset = await submit(page);
  expect(reset.request).not.toHaveProperty("selection");
  expect(reset.result.scenario_ids).toEqual(["REL-001", "REL-002"]);
});
