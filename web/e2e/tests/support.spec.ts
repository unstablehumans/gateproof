import { expect, type Page } from "@playwright/test";
import { mockOrigin, withForeignSession } from "../fixtures/mock-session";
import { withPausedRoutes } from "../fixtures/pause";
import { checked, reportExample } from "../fixtures/responses";
import { test } from "../fixtures/test";

function bootstrap(page: Page) {
  return page.evaluate(
    async () =>
      (
        await fetch("/api/v1/session", {
          method: "POST",
          headers: { "X-GateProof-Request": "1" },
        })
      ).status,
  );
}

test("mock ownership survives navigation, explicit revocation and reacquisition", async ({
  page,
  session,
}) => {
  await page.goto(mockOrigin);
  expect(await bootstrap(page)).toBe(201);
  await session.revoke();
  expect(await bootstrap(page)).toBe(201);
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

test("unexpected mock cleanup failure is visible", async ({
  page,
  session,
}) => {
  await page.goto(mockOrigin);
  expect(await bootstrap(page)).toBe(201);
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

test("an interrupted one-shot route finishes before teardown returns", async ({
  page,
}) => {
  await page.goto("/");
  let entered = false;
  let finished = false;
  let lateStatus = 0;
  await expect(
    withPausedRoutes(page, async (pause) => {
      await pause.route("/", (route) => route.fulfill({ status: 409 }));
      await pause.route(
        "/held",
        async (route) => {
          entered = true;
          await pause.pending;
          lateStatus = await page.evaluate(
            async () => (await fetch("/")).status,
          );
          const response = await page.request.get("/");
          await route.fulfill({ response });
          finished = true;
        },
        { times: 1 },
      );
      await page.evaluate(() => {
        void fetch("/held");
      });
      await expect.poll(() => entered).toBe(true);
      throw Error("interrupted");
    }),
  ).rejects.toThrow("interrupted");
  expect(finished).toBe(true);
  expect(lateStatus).toBe(200);
});
