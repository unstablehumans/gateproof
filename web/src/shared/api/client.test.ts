import { readFileSync } from "node:fs";
import { expect, expectTypeOf, test, vi } from "vitest";
import { createApi } from "./client";
import type { components } from "./schema";

type Wire = components["schemas"];
const id = "deca0001-4123-4fdb-8f6e-0123456789ab";
function cases(file: string) {
  return JSON.parse(readFileSync(`../api/examples/${file}.json`, "utf8"));
}
const setup = cases("setup");
const runs = cases("runs");
const reports = cases("reports");
const session = cases("session");

test("setup, execution and report use the exact same-origin protocol", async () => {
  const responses = [
    session[0],
    session[2],
    cases("capabilities")[0],
    setup[0],
    setup[1],
    setup[5],
    setup[6],
    runs[0],
    runs[1],
    runs[16],
    reports[0],
    session[3],
  ];
  const transport = vi.fn(async (_request: Request) => {
    const { status, response } = responses.shift();
    return status === 204
      ? new Response(null, { status })
      : Response.json(response, { status });
  });
  const api = createApi(transport);
  expect(transport).not.toHaveBeenCalled();
  await api.bootstrap();
  await api.session();
  await api.capabilities();
  await api.catalog();
  await api.inspect(setup[1].request);
  await api.template();
  const review = await api.validate(setup[6].request);
  expect(review.assessment_id).toBe(id);
  expect((await api.launch(runs[0].request)).state).toBe("QUEUED");
  expect((await api.status(id, { activity: "1" })).state).toBe("RUNNING");
  expect((await api.cancel(id)).state).toBe("RUNNING");
  expect(await api.report(id)).toEqual(reports[0].response);
  await api.endSession();
  const requests = transport.mock.calls.map(([r]) => r);
  expect(requests.slice(7, 10).map((r) => new URL(r.url).search)).toEqual([
    "?activity=1",
    "?activity=1",
    "?activity=1",
  ]);
  expect(requests.map((r) => `${r.method} ${new URL(r.url).pathname}`)).toEqual(
    [
      "POST /api/v1/session",
      "GET /api/v1/session",
      "GET /api/v1/capabilities",
      "GET /api/v1/scenarios",
      "POST /api/v1/projects/inspect",
      "GET /api/v1/config/template",
      "POST /api/v1/config/validate",
      "POST /api/v1/assessments",
      `GET /api/v1/assessments/${id}`,
      `POST /api/v1/assessments/${id}/cancel`,
      `GET /api/v1/assessments/${id}/report`,
      "DELETE /api/v1/session",
    ],
  );
  for (const r of requests) {
    expect(new URL(r.url).origin).toBe(location.origin);
    expect(r.credentials).toBe("same-origin");
    expect(r.mode).toBe("same-origin");
    expect(r.redirect).toBe("error");
    expect(r.cache).toBe("no-store");
    if (r.method !== "GET")
      expect(r.headers.get("X-GateProof-Request")).toBe("1");
  }
  expect(await requests[7]?.json()).toEqual(runs[0].request);
});
test("localizable failures expose only safe, validated fields", async () => {
  const bad = setup.find((x: { status: number }) => x.status === 422);
  const api = createApi(async () =>
    Response.json(bad.response, { status: 422 }),
  );
  await expect(api.validate(bad.request)).rejects.toMatchObject({
    code: "INVALID_CONFIG",
    status: 422,
    diagnostics: [{ field: "config", reason: "INVALID", line: 1, column: 10 }],
  });
});
test("expired access never creates a replacement session", async () => {
  const transport = vi.fn(async () =>
    Response.json({ code: "SESSION_UNAVAILABLE" }, { status: 401 }),
  );
  await expect(createApi(transport).report(id)).rejects.toMatchObject({
    code: "SESSION_UNAVAILABLE",
  });
  expect(transport).toHaveBeenCalledTimes(1);
});
test("a lost response never retries a launch or leaks the exception", async () => {
  const transport = vi.fn(async () => {
    throw new Error("synthetic-private-value");
  });
  const error = await createApi(transport)
    .launch(runs[0].request)
    .catch((e) => e);
  expect(error.code).toBe("TRANSPORT_ERROR");
  expect(String(error) + JSON.stringify(error)).not.toContain(
    "synthetic-private-value",
  );
  expect(transport).toHaveBeenCalledTimes(1);
});
test.each([
  new Response("<html>synthetic-private-value</html>", { status: 500 }),
  new Response("{private", { headers: { "Content-Type": "application/json" } }),
  Response.json(
    { code: "NOT_FOUND", message: "synthetic-private-value" },
    { status: 404 },
  ),
  Response.json({ code: "NOT_FOUND" }, { status: 401 }),
  Response.json({ assessment_id: id }),
  Response.json({
    ...reports[0].response,
    assessment_id: "deca0002-4123-4fdb-8f6e-0123456789ab",
  }),
])("rejects malformed or misrouted responses %#", async (response) => {
  const error = await createApi(async () => response)
    .report(id)
    .catch((e) => e);
  expect(error.code).toBe("INVALID_RESPONSE");
  expect(String(error) + JSON.stringify(error)).not.toContain(
    "synthetic-private-value",
  );
});
test("unsafe IDs and credential-bearing sources never reach fetch", async () => {
  const transport = vi.fn(async () => Response.json({}));
  const api = createApi(transport);
  await expect(api.status("//elsewhere.invalid")).rejects.toMatchObject({
    code: "INVALID_REQUEST",
  });
  await expect(
    api.inspect({ url: "https://user:pass@git.example/a" }),
  ).rejects.toMatchObject({ code: "INVALID_REQUEST" });
  expect(transport).not.toHaveBeenCalled();
});

test("the compiler rejects incomplete launches and invalid profiles", () => {
  const api = createApi();
  expectTypeOf<{ assessment_id: string }>().not.toExtend<
    Parameters<typeof api.launch>[0]
  >();
  expectTypeOf<{ profile: "magic" }>().not.toExtend<
    NonNullable<Parameters<typeof api.validate>[0]["selection"]>
  >();
  expectTypeOf<{ profile: "custom" }>().not.toExtend<Wire["Selection"]>();
  expectTypeOf<{
    profile: "custom";
    include: Record<string, never>;
  }>().not.toExtend<Wire["Selection"]>();
  expectTypeOf(api.report).returns.resolves.toEqualTypeOf<Wire["Report"]>();
});
test("conflicts and review diagnostics are specific to their operation", async () => {
  const api = createApi(async () =>
    Response.json({ code: "REPORT_PENDING" }, { status: 409 }),
  );
  await expect(api.launch(runs[0].request)).rejects.toMatchObject({
    code: "INVALID_RESPONSE",
  });
  await expect(api.report(id)).rejects.toMatchObject({
    code: "REPORT_PENDING",
  });
});
