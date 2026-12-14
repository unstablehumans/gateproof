import { expect, test } from "@playwright/test";
import { mockOrigin, watchSession, withForeignSession } from "./mock-session";
import { checked, reportExample } from "./responses";

test("mock ownership survives navigation, explicit revocation and reacquisition", async ({
  page,
}) => {
  const session = watchSession(page.context());
  await page.goto(mockOrigin);
  const bootstrap = () =>
    page.evaluate(
      async () =>
        (
          await fetch("/api/v1/session", {
            method: "POST",
            headers: { "X-GateProof-Request": "1" },
          })
        ).status,
    );
  expect(await bootstrap()).toBe(201);
  await session.revoke();
  expect(await bootstrap()).toBe(201);
  await page.goto("about:blank");
  await session.dispose();
  expect(
    (await page.request.get(`${mockOrigin}/api/v1/session`)).status(),
  ).toBe(401);
});

test("a foreign browser releases access and closes on interruption", async ({
  browser,
  context,
}) => {
  const before = browser.contexts().length;
  await expect(
    withForeignSession(browser, async (foreign) => {
      await context.addCookies(await foreign.cookies());
      expect(
        (await context.request.get(`${mockOrigin}/api/v1/session`)).status(),
      ).toBe(200);
      throw new Error("interrupted");
    }),
  ).rejects.toThrow("interrupted");
  expect(browser.contexts()).toHaveLength(before);
  expect(
    (await context.request.get(`${mockOrigin}/api/v1/session`)).status(),
  ).toBe(401);
});

test("unexpected mock cleanup failure is visible", async ({ page }) => {
  const session = watchSession(page.context());
  await page.goto(mockOrigin);
  await page.evaluate(() =>
    fetch("/api/v1/session", {
      method: "POST",
      headers: { "X-GateProof-Request": "1" },
    }).then((r) => r.status),
  );
  const end = await page.request.delete(`${mockOrigin}/api/v1/session`, {
    headers: { Origin: mockOrigin, "X-GateProof-Request": "1" },
  });
  expect(end.status()).toBe(204);
  await expect(session.dispose()).rejects.toThrow(/401/);
});

test("contract examples are independent and reject invalid replies", () => {
  const a = reportExample("v2");
  const b = reportExample("v2");
  a.baseline.length = 0;
  expect(b.baseline.length).toBeGreaterThan(0);
  expect(checked("Report", b)).toBe(b);
  expect(() => checked("Report", { ...b, state: "RUNNING" })).toThrow(/Report/);
});
