import { expect, test } from "@playwright/test";
import type { createApi } from "../src/shared/api/client";
import type * as Events from "../src/shared/api/events";

const mockOrigin = "http://127.0.0.1:4174";
test("production preview serves neither mock API nor worker", async ({
  request,
}) => {
  for (const path of ["/api/v1/session", "/mockServiceWorker.js"]) {
    const res = await request.get(path);
    expect(res.headers()["content-type"]).not.toMatch(
      /json|javascript|event-stream/,
    );
    expect(res.headers()["set-cookie"]).toBeUndefined();
  }
});
test("native replay, reload and isolation through the Web client", async ({
  page,
  browser,
}) => {
  const requests: string[] = [];
  page.on("request", (req) => requests.push(req.url()));
  await page.goto(mockOrigin);
  expect(requests.filter((url) => url.includes("/api/v1/"))).toEqual([]);
  expect(await page.context().cookies()).toEqual([]);
  const paths = {
    client: "/src/shared/api/client.ts",
    events: "/src/shared/api/events.ts",
  };
  const id = await page.evaluate(async ({ client }) => {
    const { createApi: factory }: { createApi: typeof createApi } =
      await import(client);
    const api = factory();
    await api.bootstrap();
    const url = "https://git.example.test/team/sample.git";
    const { revision } = await api.inspect({ url });
    const setup = {
      url,
      revision,
      target_id: "api",
      config: { source: "repository" as const },
    };
    const review = await api.validate(setup);
    if (!review.assessment_id) throw new Error("Missing binding");
    const run = await api.launch({
      assessment_id: review.assessment_id,
      setup,
      catalog_version: review.catalog_version,
      native_acknowledged: true,
    });
    return run.assessment_id;
  }, paths);
  expect(await page.evaluate(() => document.cookie)).not.toContain(
    "gateproof_session",
  );
  await page.reload();
  const foreign = await browser.newContext();
  try {
    const api = foreign.request;
    const headers = { Origin: mockOrigin, "X-GateProof-Request": "1" };
    expect(
      (await api.post(`${mockOrigin}/api/v1/session`, { headers })).status(),
    ).toBe(201);
    expect(
      (await api.get(`${mockOrigin}/api/v1/assessments/${id}/report`)).status(),
    ).toBe(404);
  } finally {
    await foreign.close();
  }
  const outcome = await page.evaluate(
    async ({ client, events, id }) => {
      const { createApi: factory }: { createApi: typeof createApi } =
        await import(client);
      const { streamUrl, decodeEvent }: typeof Events = await import(events);
      const api = factory();
      const session = await api.session();
      const status = await api.status(id);
      if (session.expires_at !== status.expires_at)
        throw new Error("Session changed");
      let sequence = 0;
      await new Promise<void>((resolve, reject) => {
        const stream = new EventSource(streamUrl(id, 0));
        stream.onerror = () => {
          stream.close();
          reject(new Error("Stream failed"));
        };
        stream.onmessage = (message) => {
          const update = decodeEvent(id, sequence, message);
          if (update.action === "ignore") return;
          if (!update.event) {
            stream.close();
            reject(new Error("Missing event"));
            return;
          }
          sequence = update.event.sequence;
          if (update.action === "refresh") {
            stream.close();
            resolve();
          }
        };
      });
      const final = await api.status(id);
      const report = await api.report(id);
      await api.endSession();
      return [
        final.sequence === sequence,
        final.state,
        report.assessment_id,
        report.state,
      ];
    },
    { ...paths, id },
  );
  expect(outcome).toEqual([true, "COMPLETED", id, "COMPLETED"]);
  expect(
    (
      await page.request.get(`${mockOrigin}/api/v1/assessments/${id}/report`)
    ).status(),
  ).toBe(401);
  expect(requests.every((url) => url.startsWith(`${mockOrigin}/`))).toBe(true);
});
