import { text } from "node:stream/consumers";
import { expect, test } from "@playwright/test";

const repository = "https://github.com/unstablehumans/gateproof";

test("inspect the default branch from a page URL and revoke the session", async ({
  page,
}) => {
  await page.goto("/#/assessment");
  await page.getByRole("button", { name: "Set up project" }).click();
  await page.locator("#source-url").fill(repository);
  const inspection = page.waitForResponse("**/api/v1/projects/inspect");
  await page.locator("#source-url").press("Enter");
  expect((await inspection).status()).toBe(200);
  await expect(page.getByRole("radio", { name: /^go:\./ })).toBeVisible();
  await page.reload();
  const statuses = await page.evaluate(async () => {
    const read = () => fetch("/api/v1/capabilities");
    const before = await read();
    const end = await fetch("/api/v1/session", {
      method: "DELETE",
      headers: { "X-GateProof-Request": "1" },
    });
    return [before.status, end.status, (await read()).status];
  });
  expect(statuses).toEqual([200, 204, 401]);
  expect((await page.context().cookies()).map((c) => c.name)).not.toContain(
    "gateproof_session",
  );
});

test("inspect the GitHub page and recover from denied repository gates", async ({
  page,
}) => {
  const button = (name: string) =>
    page.getByRole("button", { name, exact: true });
  const ref = "cb2134ea0089dccdd88d163ea64542b0c284526b";
  await page.goto("/#/assessment");
  await button("Set up project").click();
  await page.locator("#source-url").fill(repository);
  await page.locator("#source-ref").fill(ref);
  await button("Inspect project").click();
  await expect(page.getByText(ref, { exact: true })).toBeVisible();
  await page.getByRole("radio", { name: /^go:\./ }).check();
  await button("Validate configuration").click();
  await button("Load go vet example").click();
  await expect(page.locator("#yaml")).toBeFocused();
  await button("Validate configuration").click();
  await expect(button("Launch assessment")).toBeDisabled();
  await page.getByRole("checkbox").check();
  await button("Launch assessment").click();
  await expect(page.getByRole("link", { name: "Open report" })).toBeVisible({
    timeout: 150000,
  });
  await page.getByRole("link", { name: "Open report" }).click();
  await expect(button("Download JSON")).toBeVisible();
  await page.reload();
  const download = page.waitForEvent("download");
  await button("Download JSON").click();
  const file = await download;
  const stream = await file.createReadStream();
  expect(JSON.parse(await text(stream))).toMatchObject({
    project: { revision: ref },
    state: "COMPLETED",
    incomplete: false,
    scenarios: [
      { id: "QLT-001", verdict: "BLOCKED" },
      { id: "QLT-002", verdict: "MISSED" },
    ],
  });
});
