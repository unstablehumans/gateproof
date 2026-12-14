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
