import { expect, test } from "@playwright/test";
import type { createApi } from "../src/shared/api/client";
import type * as Events from "../src/shared/api/events";
import { saveJSON } from "./evidence";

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
}, info) => {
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
    const foreignPage = await foreign.newPage();
    await foreignPage.goto(`${mockOrigin}/#/assessment/${id}/report`);
    await expect(foreignPage.getByText("Report not found")).toBeVisible();
    await expect(foreignPage.getByText("REL-001")).toHaveCount(0);
    await expect(
      foreignPage.getByRole("button", { name: /Download/ }),
    ).toHaveCount(0);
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
      if (!session.setup_expires_at || status.expires_at !== undefined)
        throw new Error("Unexpected setup or active result deadline");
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
  await page.goto(`${mockOrigin}/#/assessment/${id}/report`);
  await expect(page.getByText(id)).toBeVisible();
  const high = page.getByRole("region", { name: "High and critical escapes" });
  await expect(high.getByRole("listitem")).toHaveText([
    "REL-001DETECTEDhighIncomplete coverage",
    "REL-002MISSEDhigh",
  ]);
  await expect(
    page.getByRole("region", { name: "REL", exact: true }).getByText("50%"),
  ).toHaveCount(2);
  await expect(page.getByText("Incomplete report")).toBeVisible();
  await page.screenshot({ path: info.outputPath("w04.png"), fullPage: true });
  const matrix = page.getByRole("table", { name: "Scenario × Gate" });
  await expect(
    matrix.getByRole("row", { name: /REL-001/ }).getByRole("cell"),
  ).toHaveText(["DETECTEDIncomplete coverage", "DETECTED", "TIMEOUT"]);
  await expect(
    matrix.getByRole("row", { name: /REL-002/ }).getByRole("cell"),
  ).toHaveText(["MISSED", "MISSED", "MISSED"]);
  for (const [name, value] of Object.entries({
    Status: "DETECTED",
    Category: "REL",
    Severity: "high",
    Gate: "unit",
  }))
    await page.getByRole("combobox", { name }).selectOption(value);
  await expect(matrix.getByRole("cell")).toHaveText([
    "DETECTEDIncomplete coverage",
    "TIMEOUT",
  ]);
  await expect(high.getByRole("listitem")).toHaveCount(2);
  await expect(
    page
      .getByRole("table", { name: "Scenario results" })
      .getByRole("rowheader"),
  ).toHaveCount(1);
  await page.getByRole("button", { name: /Details #1/ }).click();
  await expect(page.getByText("services/api/sample.go")).toBeVisible();
  await page.getByRole("button", { name: /Russian/ }).click();
  const original = await page.request.get(
    `${mockOrigin}/api/v1/assessments/${id}/report`,
  );
  expect(await saveJSON(page)).toEqual(await original.json());
  await page.getByRole("button", { name: /English|Английский/ }).click();
  await page.getByRole("button", { name: "Reset filters" }).click();
  await expect(matrix.getByRole("rowheader")).toHaveCount(2);
  await page.evaluate(async ({ client }) => {
    const { createApi: factory }: { createApi: typeof createApi } =
      await import(client);
    await factory().endSession();
  }, paths);
  await page.getByRole("button", { name: "Download JSON" }).click();
  await expect(page.getByText("Access ended")).toBeVisible();
  await expect(page.getByText("REL-001")).toHaveCount(0);
  await page.reload();
  await expect(page.getByText("Access ended")).toBeVisible();
  expect(
    (
      await page.request.get(`${mockOrigin}/api/v1/assessments/${id}/report`)
    ).status(),
  ).toBe(401);
  expect(requests.every((url) => url.startsWith(`${mockOrigin}/`))).toBe(true);
});
