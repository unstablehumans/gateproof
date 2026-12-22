// @vitest-environment node
import { once } from "node:events";
import { readFileSync } from "node:fs";
import { createServer } from "node:http";
import { afterEach, expect, test, vi } from "vitest";
import { parse } from "yaml";
import { createApi } from "../src/shared/api/client";
import { decodeEvent, streamUrl } from "../src/shared/api/events";
import { matches, type Wire } from "../src/shared/api/validate";
import { responses } from "../src/shared/api/validation.json";
import { createMock } from "./http";

const operations = parse(readFileSync("../api/openapi.yaml", "utf8")).paths;
const routes = new Map<string, keyof typeof responses>();
for (const [path, methods] of Object.entries(operations) as [
  string,
  Record<string, { operationId: keyof typeof responses }>,
][]) {
  for (const [method, op] of Object.entries(methods))
    routes.set(`${method.toUpperCase()} ${path}`, op.operationId);
}
function verify(op: keyof typeof responses, status: number, value: unknown) {
  const statuses: Record<number, string | string[] | null> = responses[op];
  const expected = statuses[status];
  expect(expected).toBeDefined();
  if (Array.isArray(expected)) {
    expect(matches("ApiError", value)).toBe(true);
    expect(expected).toContain((value as Wire["ApiError"]).code);
  } else if (expected)
    expect(matches(expected as keyof Wire, value)).toBe(true);
  else expect(value).toBeUndefined();
}
test("verification catches wrong schema, status and error code", () => {
  expect(() => verify("session", 200, {})).toThrow();
  expect(() => verify("session", 202, {})).toThrow();
  expect(() => verify("launch", 409, { code: "REPORT_PENDING" })).toThrow();
});
class ManualClock {
  time = 0;
  timers = new Map<() => void, number>();
  now = () => this.time;
  schedule = (ms: number, f: () => void) => {
    this.timers.set(f, this.time + ms);
    return () => this.timers.delete(f);
  };
  advance(ms: number) {
    const end = this.time + ms;
    for (;;) {
      const next = [...this.timers].sort((a, b) => a[1] - b[1])[0];
      if (!next || next[1] > end) break;
      this.time = next[1];
      this.timers.delete(next[0]);
      next[0]();
    }
    this.time = end;
  }
}
const cleanups: (() => void)[] = [];
afterEach(() => {
  for (const cleanup of cleanups.splice(0)) cleanup();
  vi.unstubAllGlobals();
});
const id = "deca0001-4123-4fdb-8f6e-0123456789ab";
const url = "https://git.example.test/team/sample.git";
const revision = "a1b2c3d4".repeat(5);
const setup: Wire["Setup"] = {
  url,
  revision,
  config: { source: "repository" },
  target_id: "api",
};
const launch: Wire["Launch"] = {
  setup: { ...setup, target_id: "api" },
  assessment_id: id,
  catalog_version: "sample-1",
  native_acknowledged: true,
};
async function start(name = "success") {
  const clock = new ManualClock();
  let counter = 0;
  const mock = createMock(name, clock, () =>
    id.replace("0001", String(++counter).padStart(4, "0")),
  );
  const server = createServer(mock.handle).listen(0, "127.0.0.1");
  await once(server, "listening");
  cleanups.push(() => {
    mock.dispose();
    server.closeAllConnections();
    server.close();
  });
  const addr = server.address();
  if (!addr || typeof addr === "string") throw new Error();
  const origin = `http://127.0.0.1:${addr.port}`;
  function client() {
    let cookie = "";
    vi.stubGlobal("location", { origin });
    async function transport(request: Request) {
      if (cookie) request.headers.set("cookie", cookie);
      const response = await fetch(request);
      cookie = response.headers.get("set-cookie")?.split(";")[0] ?? cookie;
      const path = new URL(request.url).pathname.replace(
        /assessments\/[^/]+/,
        "assessments/{id}",
      );
      const op = routes.get(`${request.method} ${path}`);
      if (!op) throw new Error(path);
      expect(response.headers.get("cache-control")).toBe("no-store");
      if (op === "events" && response.ok) {
        expect(response.headers.get("content-type")).toContain(
          "text/event-stream",
        );
      } else {
        const text = await response.clone().text();
        expect(text).not.toMatch(
          /synthetic-private-value|exit_codes|raw-output/,
        );
        if (response.status !== 204)
          expect(response.headers.get("content-type")).toBe("application/json");
        verify(op, response.status, text ? JSON.parse(text) : undefined);
      }
      return response;
    }
    const raw = (
      path: string,
      body?: unknown,
      headers: Record<string, string> = {},
      method = body === undefined ? "GET" : "POST",
    ) =>
      transport(
        new Request(`${origin}/api/v1/${path}`, {
          method,
          headers: {
            origin,
            "X-GateProof-Request": "1",
            "Content-Type": "application/json",
            ...headers,
          },
          ...(body !== undefined && { body: JSON.stringify(body) }),
        }),
      );
    return { ...createApi(transport), raw };
  }
  const api = client();
  await api.bootstrap();
  return { api, client, clock, server, dispose: mock.dispose };
}
test("renewed bootstrap and idle expiry release capacity", async () => {
  const { api, clock, client } = await start();
  const initial = await api.session();
  clock.advance(1000);
  expect(await api.bootstrap()).not.toEqual(initial);
  for (let i = 1; i < 32; i++) await client().bootstrap();
  await expect(client().bootstrap()).rejects.toMatchObject({ status: 503 });
  clock.advance(1800000);
  expect(clock.timers.size).toBe(0);
  await expect(api.session()).rejects.toMatchObject({ status: 401 });
  expect(await api.bootstrap()).not.toEqual(initial);
});
test("registered capabilities, bilingual catalog and approved sources only", async () => {
  const { api } = await start();
  expect((await api.capabilities()).languages).toContain("go");
  expect((await api.catalog()).scenarios[0]?.description.ru).toBeTruthy();
  expect((await api.template()).yaml).toBe("version: 1\n");
  for (const ref of ["main", "v1.0", revision]) {
    expect(await api.inspect({ url, ref })).toMatchObject({
      revision,
      has_repository_config: true,
    });
  }
  expect(
    (await api.inspect({ url: "https://git.example.test/private/sample" }))
      .targets,
  ).toHaveLength(2);
  await expect(api.inspect({ url, ref: "unsupported" })).rejects.toMatchObject({
    code: "UNSUPPORTED_LANGUAGE",
  });
  await expect(
    api.inspect({ url: "https://other.invalid/repo" }),
  ).rejects.toMatchObject({ code: "POLICY_DENIED" });
});
test("review binds only supported launch-ready configurations", async () => {
  const { api } = await start();
  const discovery = await api.validate({ url, revision, config: setup.config });
  expect(discovery.targets).toHaveLength(2);
  expect(discovery.assessment_id).toBeUndefined();
  const sample = JSON.parse(readFileSync("../api/examples/setup.json", "utf8"));
  expect(await api.validate(sample[6].request)).toEqual(sample[6].response);
  expect(await api.validate(sample[7].request)).toEqual(sample[7].response);
  await expect(api.validate(sample[8].request)).rejects.toMatchObject({
    code: "INVALID_CONFIG",
    diagnostics: [{ line: 1, column: 10 }],
  });
  await expect(
    api.validate({
      ...setup,
      selection: { profile: "custom", include: { ids: ["unknown"] } },
    }),
  ).rejects.toMatchObject({ code: "INVALID_SELECTION" });
  await expect(
    api.validate({
      ...setup,
      config: { source: "explicit", yaml: "gates: synthetic-private-value" },
    }),
  ).rejects.toMatchObject({ code: "POLICY_DENIED" });
  const empty = url.replace("sample.git", "empty.git");
  expect((await api.inspect({ url: empty })).has_repository_config).toBe(false);
  await expect(api.validate({ ...setup, url: empty })).rejects.toMatchObject({
    code: "INVALID_CONFIG",
  });
  expect((await api.validate(setup)).assessment_id).not.toBe(id);
  await expect(api.status(id, { activity: "1" })).rejects.toMatchObject({
    code: "NOT_FOUND",
  });
});
test("stale or forbidden inputs, acknowledgment and exactly-once launch", async () => {
  const { api } = await start();
  expect((await api.validate(setup)).assessment_id).toBe(id);
  expect(
    await (
      await api.raw("assessments", { ...launch, native_acknowledged: false })
    ).json(),
  ).toEqual({ code: "ACK_REQUIRED" });
  for (const input of [
    { revision: "b".repeat(40) },
    { target_id: "worker" },
    { selection: { profile: "extended" } as const },
    { config: { source: "explicit", yaml: "version: 1" } as const },
  ]) {
    await expect(
      api.launch({ ...launch, setup: { ...launch.setup, ...input } }),
    ).rejects.toMatchObject({ code: "STALE_SETUP" });
  }
  await expect(
    api.launch({ ...launch, catalog_version: "new" }),
  ).rejects.toMatchObject({ code: "STALE_SETUP" });
  await expect(
    api.launch({
      ...launch,
      setup: { ...launch.setup, url: "https://denied.invalid/other" },
    }),
  ).rejects.toMatchObject({ status: 403 });
  await expect(api.status(id, { activity: "1" })).rejects.toMatchObject({
    status: 404,
  });
  const results = await Promise.all([
    api.raw("assessments", launch),
    api.raw("assessments", launch),
  ]);
  expect(results.map((r) => r.status).sort()).toEqual([200, 202]);
  expect((await api.status(id, { activity: "1" })).state).toBe("QUEUED");
});
test.each([
  ["queue", 429],
  ["unavailable", 503],
  ["stale", 409],
] as const)("refuses %s before acceptance", async (name, status) => {
  const { api } = await start(name);
  await api.validate(setup);
  await expect(api.launch(launch)).rejects.toMatchObject({ status });
  await expect(api.status(id, { activity: "1" })).rejects.toMatchObject({
    status: 404,
  });
});
test("lost response retains the accepted run", async () => {
  const { api } = await start("lost");
  await api.validate(setup);
  await expect(api.launch(launch)).rejects.toMatchObject({
    code: "TRANSPORT_ERROR",
  });
  expect(await api.launch(launch)).toEqual(
    await api.status(id, { activity: "1" }),
  );
  expect((await api.cancel(id)).state).toBe("QUEUED");
});
async function run(name = "success") {
  const ctx = await start(name);
  const review = await ctx.api.validate(setup);
  const initial = await ctx.api.launch(launch);
  expect(initial).toMatchObject({
    state: "QUEUED",
    sequence: 0,
    report: "pending",
    total: review.scenario_ids.length,
  });
  return { ...ctx, review };
}
test.each([true, false])(
  "schema 2 hosted fixture supports partial=%s",
  async (partial) => {
    const { api, clock, review } = await run("v2");
    if (partial) {
      clock.advance(3500);
      await api.cancel(id);
    }
    clock.advance(30000);
    const status = await api.status(id, { activity: "1" });
    const report = await api.report(id);
    expect(report.schema_version).toBe(2);
    const final = await api.status(id, { activity: "1", resources: "1" });
    expect(final.resource_usage?.memory.current_bytes).toBeUndefined();
    expect(report).toMatchObject({
      resource_usage: {
        memory: final.resource_usage?.memory,
        disk: final.resource_usage?.disk,
      },
    });
    for (const row of report.scenarios)
      for (const finding of row.evidence) {
        const gate = row.gates.find((g) => g.name === finding.gate_name);
        expect(finding.message).toBe("matched");
        expect(finding.source).toBe(gate?.executable);
      }
    expect(report.state).toBe(partial ? "CANCELLED" : "COMPLETED");
    checkReport(review, status, report);
  },
);
function checkReport(
  review: Wire["Review"],
  status: Wire["Snapshot"],
  report: Wire["Report"],
) {
  expect(report.assessment_id).toBe(status.assessment_id);
  expect(report.state).toBe(status.state);
  expect(report.baseline).toEqual(status.baseline);
  expect(status.assessment_id).toBe(review.assessment_id);
  expect(report.project.revision).toBe(revision);
  expect(report.target).toEqual(
    review.targets.find((t) => t.id === review.target_id),
  );
  expect(report.catalog_version).toBe(review.catalog_version);
  expect(report.selection).toMatchObject({
    profile: review.selection.profile,
    timeout: review.limits.timeout_ns,
    output_bytes: review.limits.output_bytes,
    scenarios: review.scenario_ids.length,
  });
  expect(status.total).toBe(review.scenario_ids.length);
  expect(report.baseline.map((g) => g.name)).toEqual(review.gate_names);
  const cancelled = report.state === "CANCELLED";
  expect(status.completed).toBe(cancelled ? 0 : status.total);
  expect(report.scenarios.map((s) => s.id)).toEqual(
    cancelled ? ["REL-001"] : review.scenario_ids,
  );
  for (const scenario of report.scenarios)
    expect(scenario.gates.map((g) => g.name)).toEqual(
      cancelled ? ["vet"] : review.gate_names,
    );
}
test("time drives progress even without subscriptions and reports stay consistent", async () => {
  const a = await run();
  const b = await run();
  await expect(a.api.report(id)).rejects.toMatchObject({
    code: "REPORT_PENDING",
  });
  for (const state of [
    "PREPARING",
    "BASELINE",
    "BASELINE",
    "BASELINE",
    "RUNNING",
  ]) {
    a.clock.advance(500);
    expect((await a.api.status(id, { activity: "1" })).state).toBe(state);
  }
  expect((await b.api.status(id, { activity: "1" })).state).toBe("QUEUED");
  for (const ctx of [a, b]) ctx.clock.advance(30000);
  const status = await a.api.status(id, { activity: "1" });
  expect(status).toEqual(await b.api.status(id, { activity: "1" }));
  expect(status).toMatchObject({
    state: "COMPLETED",
    completed: 2,
    total: 2,
    report: "available",
  });
  const report = await a.api.report(id);
  if (report.schema_version !== 1) throw new Error("Expected legacy fixture");
  checkReport(a.review, status, report);
  expect(() =>
    checkReport(a.review, status, { ...report, assessment_id: "other" }),
  ).toThrow();
  expect(() =>
    checkReport({ ...a.review, scenario_ids: ["wrong"] }, status, report),
  ).toThrow();
  for (const bad of [
    { ...report, scenarios: report.scenarios.slice(0, 1) },
    { ...report, project: { revision: "b".repeat(40) } },
  ]) {
    expect(matches("Report", bad)).toBe(true);
    expect(() => checkReport(a.review, status, bad)).toThrow();
  }
  expect(report).toEqual(await a.api.report(id));
  expect(report).toEqual(await b.api.report(id));
  expect(report.scenarios[0]).toMatchObject({
    verdict: "DETECTED",
    incomplete: true,
  });
  expect(report.scenarios[0]?.gates[1]?.timed_out).toBe(true);
  expect(report.categories).toHaveLength(1);
  expect(report.high_critical?.scenario_ids).toContain("REL-002");
  expect(await a.api.cancel(id)).toEqual(status);
  a.dispose();
  expect(await b.api.status(id, { activity: "1" })).toEqual(status);
});
test.each([
  ["baseline", "BASELINE_FAILED"],
  ["failure", "FAILED"],
  ["timeout", "TIMEOUT"],
])("%s prevents any late success", async (name, state) => {
  const { api, clock } = await run(name);
  clock.advance(30000);
  const status = await api.status(id, { activity: "1" });
  expect(status.state).toBe(state);
  if (state === "BASELINE_FAILED") {
    expect(status.baseline.some((g) => !g.successful)).toBe(true);
    expect(status.completed).toBe(0);
  }
  await expect(api.report(id)).rejects.toMatchObject({
    code: "REPORT_UNAVAILABLE",
  });
  clock.advance(30000);
  expect(await api.cancel(id)).toEqual(status);
});
test("active cancellation is confirmed later with partial results", async () => {
  const { api, clock, review } = await run();
  clock.advance(3500);
  for (let i = 0; i < 2; i++) {
    const response = await api.raw(
      `assessments/${id}/cancel`,
      undefined,
      {},
      "POST",
    );
    expect(response.status).toBe(202);
    expect((await response.json()).state).toBe("RUNNING");
  }
  clock.advance(30000);
  const snapshot = await api.status(id, { activity: "1" });
  expect(snapshot.state).toBe("CANCELLED");
  const report = await api.report(id);
  checkReport(review, snapshot, report);
  expect(report.state).toBe("CANCELLED");
  expect(report.metrics.detection_rate.available).toBe(false);
  expect(report.metrics.coverage_rate).toEqual({ available: true, value: 0 });
  expect(report.categories).toBeUndefined();
  expect(await api.cancel(id)).toEqual(snapshot);
});
test("completion wins when already finalizing", async () => {
  const { api, clock } = await run();
  for (let n = 0; n < 25; n++) {
    clock.advance(500);
    if ((await api.status(id, { activity: "1" })).state === "FINALIZING") break;
  }
  expect((await api.cancel(id)).state).toBe("FINALIZING");
  clock.advance(500);
  expect((await api.cancel(id)).state).toBe("COMPLETED");
});
test("explicit YAML resolves the implicit target, pins a precise timeout and replaces the repository default", async () => {
  const { api, clock } = await start();
  const yaml = readFileSync("mock/explicit.yaml", "utf8");
  const input: Wire["Setup"] = {
    url,
    revision,
    config: { source: "explicit", yaml },
    selection: { profile: "custom", include: { ids: ["REL-001"] } },
  };
  const review = await api.validate(input);
  expect(review.limits.timeout_ns).toBe(10500000000);
  expect(review.scenario_ids).toEqual(["REL-001"]);
  await api.launch({ ...launch, setup: { ...input, target_id: "api" } });
  clock.advance(20000);
  checkReport(
    review,
    await api.status(id, { activity: "1" }),
    await api.report(id),
  );
});
test("an invalid setup body is rejected without ending the session", async () => {
  const { api } = await start();
  const response = await api.raw("config/validate", "invalid");
  expect(response.status).toBe(400);
  expect(await api.session()).toBeDefined();
});
const eventPath = streamUrl(id, 0).slice("/api/v1/".length);
const events = (after = 0) => eventPath.replace("after=0", `after=${after}`);
function frames(source: string, after: number) {
  const result: Wire["Event"][] = [];
  expect(source).toMatch(/^: heartbeat\n\n/);
  for (const frame of source.trimEnd().split("\n\n")) {
    if (frame === ": heartbeat") continue;
    const match = /^id: (\d+)\ndata: (.+)$/.exec(frame);
    if (!match) throw new Error("bad frame");
    const decoded = decodeEvent(id, after, {
      lastEventId: match[1] ?? "",
      data: match[2] ?? "",
    });
    if (decoded.action === "ignore" || !decoded.event)
      throw new Error("invalid sequence");
    result.push(decoded.event);
    after = decoded.event.sequence;
  }
  return result;
}
test("read-subscribe race, replay into live SSE and terminal report", async () => {
  const { api, clock } = await run();
  clock.advance(4000);
  const cursor = (await api.status(id, { activity: "1" })).sequence;
  clock.advance(500);
  const response = await api.raw(events(cursor));
  expect(response.status).toBe(200);
  clock.advance(10000);
  const source = await response.text();
  const updates = frames(source, cursor);
  expect(() =>
    frames(source.replace(`id: ${cursor + 1}`, `id: ${cursor}`), cursor),
  ).toThrow();
  expect(updates[0]?.sequence).toBe(cursor + 1);
  const terminal = updates.at(-1);
  expect(terminal).toMatchObject({
    kind: "state_changed",
    payload: { state: "COMPLETED" },
  });
  expect((await api.status(id, { activity: "1" })).sequence).toBe(
    terminal?.sequence,
  );
  expect((await api.report(id)).state).toBe("COMPLETED");
  const resumed = await api.raw(events(cursor), undefined, {
    "Last-Event-ID": String(cursor + 3),
  });
  expect(frames(await resumed.text(), cursor + 3)[0]?.sequence).toBe(
    cursor + 4,
  );
  const all = frames(await (await api.raw(events())).text(), 0);
  expect(new Set(all.map((e) => e.kind))).toEqual(
    new Set([
      "log",
      "state_changed",
      "scenario_started",
      "scenario_completed",
      "gate_completed",
    ]),
  );
  expect(all.filter((e) => e.kind === "scenario_completed")).toHaveLength(2);
});
test("cursor validation precedes streaming and valid future positions reset", async () => {
  const { api } = await run();
  for (const path of [
    eventPath.split("?")[0] ?? "",
    events(-1),
    events(0.1),
    events(1e17),
    `${events()}&after=1`,
  ]) {
    expect((await api.raw(path)).status).toBe(400);
  }
  for (const value of ["broken", "01", "-1"]) {
    expect(
      (await api.raw(events(), undefined, { "Last-Event-ID": value })).status,
    ).toBe(400);
  }
  const reset = await api.raw(events(), undefined, {
    "Last-Event-ID": "999999999999999999999",
  });
  expect(await reset.text()).toBe('data: {"kind":"reset"}\n\n');
});
test("logs truncate independently of replay, recovery continues after disconnect", async () => {
  const { api, clock } = await run("logs");
  const initial = await api.raw(events());
  await initial.body?.cancel();
  clock.advance(68000);
  const status = await api.status(id, { activity: "1" });
  expect(status.truncated).toBe(true);
  expect(status.logs).toHaveLength(100);
  expect(status.logs[99]?.message).toContain("[masked] 130");
  expect(await (await api.raw(events())).text()).toBe(
    'data: {"kind":"reset"}\n\n',
  );
  const stream = await api.raw(events(status.sequence));
  clock.advance(30000);
  expect(frames(await stream.text(), status.sequence).at(-1)?.payload).toEqual({
    state: "COMPLETED",
  });
});
test("work and results survive setup expiry until their own cutoff", async () => {
  const { api, clock } = await run("expiry");
  clock.advance(2000);
  expect((await api.status(id, { activity: "1" })).expires_at).toBeUndefined();
  await expect(api.capabilities()).rejects.toMatchObject({
    code: "STALE_SETUP",
  });
  for (
    let step = 0;
    step < 30 && (await api.status(id, { activity: "1" })).report === "pending";
    step++
  )
    clock.advance(500);
  const result = await api.status(id, { activity: "1" });
  expect(Date.parse(result.expires_at ?? "")).toBe(clock.now() + 2000);
  await api.bootstrap();
  clock.advance(1999);
  expect(await api.status(id, { activity: "1" })).toEqual(result);
  clock.advance(1);
  await expect(api.status(id, { activity: "1" })).rejects.toMatchObject({
    status: 401,
  });
});
test.each(["end", "restart"])(
  "session %s cuts off streams and invalidates every owned resource",
  async (mode) => {
    const { api, client, clock, dispose } = await run("success");
    const other = client();
    await other.bootstrap();
    const calls = (a: typeof api) => [
      a.status(id),
      a.report(id),
      a.cancel(id),
      a.launch(launch),
    ];
    const denied = async (a: typeof api, status: number) => {
      await Promise.all(
        calls(a).map((p) => expect(p).rejects.toMatchObject({ status })),
      );
      expect((await a.raw(events())).status).toBe(status);
    };
    await denied(other, 404);
    const stream = await api.raw(events());
    expect(stream.ok).toBe(true);
    if (mode === "restart") dispose();
    else await api.endSession();
    const text = await stream.text();
    expect(text).not.toContain("COMPLETED");
    clock.advance(50000);
    await denied(api, 401);
    await api.bootstrap();
    await denied(api, 404);
  },
);
test("selection of only REL-002 preserves precomputed misses and removes unrelated evidence", async () => {
  const { api, clock } = await start();
  const selection: Wire["Selection"] = {
    profile: "extended",
    exclude: { ids: ["REL-001"] },
  };
  const review = await api.validate({
    ...setup,
    target_id: "worker",
    selection,
  });
  expect(review.scenario_ids).toEqual(["REL-002"]);
  const body = {
    ...launch,
    setup: { ...launch.setup, target_id: "worker", selection },
  };
  await api.launch(body);
  clock.advance(20000);
  const report = await api.report(id);
  checkReport(review, await api.status(id, { activity: "1" }), report);
  expect(report.scenarios).toMatchObject([
    { id: "REL-002", verdict: "MISSED", evidence: [] },
  ]);
  expect(report.incomplete).toBe(false);
  expect(report.metrics).toMatchObject({
    detected: 0,
    missed: 1,
    detection_rate: { value: 0 },
    miss_rate: { value: 1 },
  });
  expect(report.high_critical).toMatchObject({
    evaluated: 1,
    scenario_ids: ["REL-002"],
  });
});
test("missing repository configuration has no fabricated YAML location", async () => {
  const { api } = await start();
  await expect(
    api.validate({ ...setup, url: url.replace("sample.git", "empty.git") }),
  ).rejects.toMatchObject({
    diagnostics: [{ field: "config", reason: "REQUIRED" }],
  });
});
test("bounded bindings and replay subscriptions", async () => {
  const { api, clock, server } = await run();
  for (let n = 1; n < 64; n++) await api.validate(setup);
  await expect(api.validate(setup)).rejects.toMatchObject({ status: 503 });
  const closed = new Promise<void>((resolve) =>
    server.once("request", (_req, res) => res.once("close", () => resolve())),
  );
  const first = await api.raw(events());
  const readers = await Promise.all(
    Array.from({ length: 7 }, () => api.raw(events())),
  );
  expect(readers.every((r) => r.ok)).toBe(true);
  expect((await api.raw(events())).status).toBe(503);
  await first.body?.cancel();
  await closed;
  const replacement = await api.raw(events());
  expect(replacement.status).toBe(200);
  readers.push(replacement);
  await api.endSession();
  expect(clock.timers.size).toBe(0);
  for (const reader of readers) await reader.text();
});
test("restoring a session after deletion grants no access to retained reports or launch bindings", async () => {
  const { api, clock } = await run();
  clock.advance(30000);
  expect((await api.report(id)).state).toBe("COMPLETED");
  await api.endSession();
  await expect(api.report(id)).rejects.toMatchObject({ status: 401 });
  await api.bootstrap();
  await expect(api.launch(launch)).rejects.toMatchObject({ status: 404 });
  await expect(api.report(id)).rejects.toMatchObject({ status: 404 });
});
test("an explicit setup with different fields cannot bypass reviewed policy or binding", async () => {
  const { api } = await start();
  await api.validate(setup);
  const { native_acknowledged: _, ...unacknowledged } = launch;
  const invalid = await api.raw("assessments", unacknowledged);
  expect(await invalid.json()).toEqual({ code: "ACK_REQUIRED" });
  await expect(
    api.launch({
      ...launch,
      setup: {
        ...launch.setup,
        revision: "b".repeat(40),
        config: { source: "explicit", yaml: "gates: synthetic-private-value" },
      },
    }),
  ).rejects.toMatchObject({ code: "POLICY_DENIED" });
  const ordered = await api.launch({
    ...launch,
    setup: {
      target_id: "api",
      config: { source: "repository" },
      revision,
      url,
    },
  });
  expect(ordered.state).toBe("QUEUED");
});
test("unexpected request bodies cannot cancel an active run", async () => {
  const { api, clock } = await run();
  const response = await api.raw(`assessments/${id}/cancel`, {
    command: "synthetic-private-value",
  });
  expect(response.status).toBe(400);
  clock.advance(30000);
  expect((await api.status(id, { activity: "1" })).state).toBe("COMPLETED");
});
test("changed server ceiling leaves a reviewed setup below both limits launchable", async () => {
  const { api } = await start("stale");
  const config = {
    source: "explicit" as const,
    yaml: readFileSync("mock/explicit.yaml", "utf8"),
  };
  const review = await api.validate({ ...setup, config });
  expect(review.limits).toEqual({
    timeout_ns: 10500000000,
    output_bytes: 4096,
    scenario_concurrency: 4,
  });
  const queued = await api.launch({
    ...launch,
    setup: { ...launch.setup, config },
  });
  expect(queued.state).toBe("QUEUED");
});
test("a stale review can be repeated under the new ceiling", async () => {
  const { api } = await start("stale");
  await api.validate(setup);
  await expect(api.launch(launch)).rejects.toMatchObject({
    code: "STALE_SETUP",
  });
  const review = await api.validate(setup);
  expect(review.limits.timeout_ns).toBe(60000000000);
  expect(review.limits).toEqual((await api.capabilities()).limits);
  expect(
    (await api.launch({ ...launch, assessment_id: review.assessment_id ?? "" }))
      .state,
  ).toBe("QUEUED");
});

test("the first outcome expires while a second remains readable", async () => {
  const { api, clock } = await run("expiry");
  clock.advance(1000);
  const second = (await api.validate(setup)).assessment_id;
  if (!second) throw Error("No second review");
  await api.launch({ ...launch, assessment_id: second });
  for (
    let i = 0;
    i < 30 && (await api.status(id, { activity: "1" })).report === "pending";
    i++
  )
    clock.advance(500);
  const first = await api.status(id, { activity: "1" });
  clock.advance(1000);
  const last = await api.status(second);
  expect(
    Date.parse(last.expires_at ?? "") - Date.parse(first.expires_at ?? ""),
  ).toBe(1000);
  clock.advance(1000);
  await expect(api.status(id, { activity: "1" })).rejects.toMatchObject({
    status: 404,
  });
  await expect(api.launch(launch)).rejects.toMatchObject({ status: 404 });
  expect(await api.status(second)).toEqual(last);
  clock.advance(1000);
  expect(clock.timers.size).toBe(0);
  await expect(api.status(second)).rejects.toMatchObject({ status: 401 });
});

test("path opt-in binds the original selector and replacement policy", async () => {
  const { api } = await start();
  const base = {
    url,
    revision,
    config: setup.config,
    target_preview: true,
  } as const;
  const discovery = await api.validate(base);
  expect(discovery.allow_custom_targets).toBe(true);
  expect(discovery.target_id).toBeUndefined();
  const path = { ...base, target_path: "services/api/internal" };
  const result = await api.validate(path);
  expect(result.target_preview?.target.id).toBe(
    "custom:go:services/api/internal",
  );
  expect(result.targets).toEqual(discovery.targets);
  const config = {
    source: "explicit",
    yaml: readFileSync("mock/explicit.yaml", "utf8"),
  } as const;
  await expect(api.validate({ ...path, config })).rejects.toMatchObject({
    code: "AMBIGUOUS_TARGET",
  });
  expect(
    (await api.validate({ ...path, config, target_path: "services/api" }))
      .target_id,
  ).toBe("api");
  await expect(
    api.launch({
      ...launch,
      setup: { ...base, target_id: "custom:go:services/api/internal" },
    }),
  ).rejects.toMatchObject({ code: "STALE_SETUP" });
  await api.launch({ ...launch, setup: path });
});

test("projection changes preserve identity, concurrent gates and replay", async () => {
  const { api, clock } = await run();
  clock.advance(2500);
  const after = (await api.status(id, { activity: "1" })).sequence;
  clock.advance(1500);
  const status = await api.status(id, { activity: "1" });
  expect(status.active_gates).toEqual(
    ["REL-001", "REL-002"].map((scenario_id) => ({
      scenario_id,
      gate_name: "vet",
    })),
  );
  const resumed = await api.raw(events(after));
  expect(await api.launch(launch)).toEqual(status);
  const legacy = await (await api.raw("assessments", launch)).json();
  expect(legacy).not.toHaveProperty("active_gates");
  expect(legacy.sequence).toBe(status.sequence);
  expect(legacy.logs).toEqual(
    status.logs.map(({ message, level }) => ({ message, level })),
  );
  clock.advance(30000);
  const plain = frames(
    await (await api.raw(`assessments/${id}/events?after=0`)).text(),
    0,
  );
  const timed = frames(await (await api.raw(events())).text(), 0);
  expect(frames(await resumed.text(), after)).toEqual(
    timed.filter((e) => e.sequence > after),
  );
  expect(timed.map((e) => e.sequence)).toEqual(plain.map((e) => e.sequence));
  const history = timed
    .filter((e) => e.kind === "log" && e.sequence <= status.sequence)
    .map((e) => e.payload);
  expect(history).toEqual(status.logs);
  expect(
    plain
      .filter((e) => e.kind === "log" && e.sequence <= status.sequence)
      .map((e) => e.payload),
  ).toEqual(legacy.logs);
});
test("slow baseline remains visible until cancellation and never claims success", async () => {
  const { api, clock } = await run("slow");
  clock.advance(3000);
  expect((await api.cancel(id)).current_gate).toBe("vet");
  clock.advance(500);
  const status = await api.status(id, { activity: "1" });
  expect(status.state).toBe("CANCELLED");
  expect(status.current_gate).toBeUndefined();
  expect(status.logs).toContainEqual(
    expect.objectContaining({
      code: "baseline_finished",
      outcome: "interrupted",
    }),
  );
});
test("failed launch has no start, exit or duration", async () => {
  const { api, clock } = await run("launch-failure");
  clock.advance(30000);
  const status = await api.status(id, { activity: "1" });
  expect(status.state).toBe("BASELINE_FAILED");
  expect(status.logs).not.toContainEqual(
    expect.objectContaining({ code: "gate_started" }),
  );
  const failed = status.logs.find(
    (log) => "code" in log && log.code === "gate_completed",
  );
  expect(failed).toMatchObject({ failure: "launch", successful: false });
  expect(failed).not.toHaveProperty("duration_ms");
  expect(failed).not.toHaveProperty("exit_code");
});
test("clock retains quiet peaks without advancing logs or changing old projections", async () => {
  const { api, clock } = await run("slow");
  const status = () => api.status(id, { activity: "1", resources: "1" });
  clock.advance(1000);
  const first = await status();
  clock.advance(2000);
  const recovered = await status();
  expect(recovered.sequence).toBe(first.sequence);
  expect(recovered.resource_usage?.memory).toMatchObject({
    peak_bytes: 134217728,
    current_bytes: 67108864,
  });
  expect(
    (await api.status(id, { activity: "1" })).resource_usage,
  ).toBeUndefined();
  expect(
    (await api.status(id, { resources: "1" })).resource_usage,
  ).toBeUndefined();
});
test("disk details change at a tie, disappear independently and recover", async () => {
  const { api, clock } = await run("v2");
  const sample = async (ms: number) => {
    clock.advance(ms);
    return (await api.status(id, { activity: "1", resources: "1" }))
      .resource_usage?.disk;
  };
  const first = await sample(2000);
  expect(first?.current_breakdown?.workspace_bytes).toBe(16 * 2 ** 20);
  expect((await sample(1000))?.current_bytes).toBeUndefined();
  const tie = await sample(1000);
  expect(tie?.current_bytes).toBe(first?.current_bytes);
  expect(tie?.current_breakdown).not.toEqual(first?.current_breakdown);
  const missing = await sample(1000);
  expect(missing?.current_bytes).toBeDefined();
  expect(missing?.current_breakdown).toBeUndefined();
  expect((await sample(1000))?.current_breakdown).toBeDefined();
  clock.advance(30000);
  expect(await api.report(id)).toMatchObject({
    resource_usage: { disk: { peak_breakdown: first?.current_breakdown } },
  });
});
