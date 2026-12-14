import { readFileSync } from "node:fs";
import { expect, test } from "@playwright/test";
import { checkContrast, checkLayout } from "./layout";

test("offline replacement rejects duplicate keys and invalid bytes, then reopens by keyboard", async ({
  page,
  context,
}, info) => {
  const unexpected: string[] = [];
  const valid = readFileSync(
    "../internal/report/testdata/saved/v2-completed.json",
  );
  const marker = /private-name|private-content/;
  page.on("console", (m) => {
    if (m.type() === "error" || marker.test(m.text()))
      unexpected.push(m.text());
  });
  page.on("pageerror", (e) => unexpected.push(e.message));
  page.on("download", (d) => unexpected.push(d.suggestedFilename()));
  await page.goto("/#/assessment/import");
  const choose = page.getByRole("button", { name: "Choose JSON file" });
  const replace = page.getByRole("button", { name: "Open another file" });
  const result = page.getByText("assessment-1", { exact: true });
  await expect(choose).toBeVisible();
  page.on("request", (r) => {
    if (!r.url().startsWith("blob:")) unexpected.push(r.url());
  });
  await context.setOffline(true);
  async function open() {
    const picker = page.waitForEvent("filechooser");
    await choose.press("Enter");
    await (await picker).setFiles({
      name: "private-name.json",
      mimeType: "application/json",
      buffer: valid,
    });
    await expect(page.locator("h1")).toBeFocused();
    await expect(result).toBeVisible();
    await expect(page.getByRole("alert")).toHaveCount(0);
  }
  await open();
  // Last-key-wins decoding would silently turn this into a valid report.
  const duplicate = valid
    .toString()
    .replace("{", '{"assessment_id":"private-content",');
  for (const [buffer, error] of [
    [Buffer.from(duplicate), /parse JSON/],
    [
      Buffer.concat([Buffer.from("private-content"), Buffer.from([0xff])]),
      /valid UTF-8/,
    ],
  ] as const) {
    const picker = page.waitForEvent("filechooser");
    await replace.press("Enter");
    await (await picker).setFiles({
      name: "private-name.json",
      mimeType: "application/json",
      buffer,
    });
    await expect(page.getByRole("alert")).toContainText(error);
    await expect(result).toHaveCount(0);
    await expect(page.getByRole("table")).toHaveCount(0);
    await expect(page.locator("body")).not.toContainText(marker);
    await checkLayout(page);
    await checkContrast(page);
    await open();
  }
  await page.screenshot({
    path: info.outputPath("reopened.png"),
    fullPage: true,
  });
  expect(
    await page.evaluate(() =>
      JSON.stringify([
        history.state,
        location.href,
        localStorage,
        sessionStorage,
        document.cookie,
        document.title,
      ]),
    ),
  ).not.toMatch(/private-name|private-content|assessment-1/);
  expect(await page.evaluate(() => indexedDB.databases())).toEqual([]);
  expect(unexpected).toEqual([]);
});
