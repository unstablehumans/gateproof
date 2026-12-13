// @vitest-environment node
import { afterEach, expect, test, vi } from "vitest";
import { createApi } from "../src/shared/api/client";
import { cases, validateCases } from "./cases";
import { localSetup } from "./setup";
import { localReads } from "./transport";

afterEach(() => {
  vi.unstubAllGlobals();
});

test("setup cases validate their source, response, and distinct destinations", () => {
  const setup = cases.find((c) => c.key === "project");
  expect(setup?.path).toBe("/assessment?case=project");
  if (!setup?.setup?.inspection) throw Error("No setup case");
  for (const bad of [
    { ...setup, path: "/assessment?case=bad" },
    {
      ...setup,
      setup: { ...setup.setup, source: { url: "http://example.test/x" } },
    },
    {
      ...setup,
      setup: {
        ...setup.setup,
        inspection: { ...setup.setup.inspection, revision: "bad" },
      },
    },
  ])
    expect(() =>
      validateCases(cases.map((item) => (item === setup ? bad : item))),
    ).toThrow();
});

test("in-memory inspection accepts only the chosen sample and setup calls", async () => {
  vi.stubGlobal("location", new URL("https://pages.example.test/gateproof/"));
  const item = cases.find((c) => c.key === "project");
  if (!item?.setup) throw Error("Missing sample");
  const signal = new AbortController().signal;
  const api = createApi((request) => localSetup(item, request, signal));
  await api.bootstrap();
  expect(await api.capabilities()).toEqual(item.setup.capabilities);
  expect(await api.inspect(item.setup.source)).toEqual(item.setup.inspection);
  await expect(
    api.inspect({ ...item.setup.source, ref: "other" }),
  ).rejects.toMatchObject({ code: "TRANSPORT_ERROR" });
  await expect(api.catalog()).rejects.toMatchObject({
    code: "TRANSPORT_ERROR",
  });
  await expect(
    localSetup(
      item,
      new Request("https://other.example.test/api/v1/capabilities"),
      signal,
    ),
  ).rejects.toThrow();
});

test("fixture coverage rejects missing routes, duplicate keys/IDs, missing translations and malformed reports", () => {
  expect(() => validateCases(cases)).not.toThrow();
  const first = cases.find((c) => c.key === "mixed");
  if (!first?.report) throw new Error("Missing mixed report");
  const report = first.report;
  for (const invalid of [
    cases.filter((c) => c.key !== "assessment"),
    [...cases, first],
    [...cases, { ...first, key: "other" }],
    cases.map((c) => (c === first ? { ...c, ru: "" } : c)),
    cases.map((c) =>
      c === first ? { ...c, report: { ...report, duration: -1 } } : c,
    ),
    cases.map((c) =>
      c === first ? { ...c, report: { ...report, assessment_id: "bad" } } : c,
    ),
  ])
    expect(() => validateCases(invalid)).toThrow();
});
test("typed reads agree for every case and reject other operations", async () => {
  vi.stubGlobal("location", new URL("https://pages.example.test/gateproof/"));
  for (const item of cases) {
    if (!item.id) continue;
    const controller = new AbortController();
    const transport = localReads(cases, item.id, controller.signal);
    const api = createApi(transport);
    await expect(api.bootstrap()).rejects.toMatchObject({
      code: "TRANSPORT_ERROR",
    });
    await expect(
      transport(new Request("https://invalid.test/api/v1/session")),
    ).rejects.toThrow();
    if (item.key === "loading") {
      const read = api.session();
      controller.abort();
      await expect(read).rejects.toMatchObject({ code: "TRANSPORT_ERROR" });
      continue;
    }
    if (item.key === "expired" || item.key === "failure") {
      await expect(api.session()).rejects.toMatchObject({
        code:
          item.key === "expired" ? "SESSION_UNAVAILABLE" : "TRANSPORT_ERROR",
      });
      continue;
    }
    const session = await api.session();
    if (item.key === "missing") {
      await expect(api.status(item.id)).rejects.toMatchObject({
        code: "NOT_FOUND",
      });
      continue;
    }
    const snapshot = await api.status(item.id);
    expect(snapshot.expires_at).toBe(session.expires_at);
    if (item.report) {
      expect(snapshot.state).toBe(item.report.state);
      expect(await api.report(item.id)).toEqual(item.report);
    } else
      await expect(api.report(item.id)).rejects.toMatchObject({
        code: "TRANSPORT_ERROR",
      });
  }
});

test("a new static destination needs only its shared route and a case", () => {
  const routes = [
    "/",
    "/assessment",
    "/assessment/:id/report",
    "/assessment/demo",
    "/extra",
  ];
  expect(() => validateCases(cases, routes)).toThrow();
  const extended = [
    ...cases,
    { path: "/extra", key: "extra", en: "Extra", ru: "Ещё" },
  ];
  expect(() => validateCases(extended, routes)).not.toThrow();
  expect(() => validateCases(extended)).toThrow();
});

test("analysis cases retain published links and cover sparse, wide and empty reports", () => {
  const byKey = (key: string) => cases.find((item) => item.key === key);
  expect(byKey("mixed")?.id).toBe("face0001-4123-4fdb-8f6e-0123456789ab");
  expect(byKey("empty")?.report?.scenarios).toHaveLength(1);
  expect(byKey("unstarted")?.report?.scenarios).toHaveLength(0);
  expect(byKey("ungated")?.report?.scenarios[0]?.gates).toHaveLength(0);
  expect(byKey("wide")?.report?.scenarios[0]?.gates.length).toBeGreaterThan(4);
  expect(byKey("sparse")?.report?.scenarios.length).toBeGreaterThan(1);
});

test("every evidence and download case can be opened with a validated report", async () => {
  vi.stubGlobal("location", new URL("https://pages.example.test/gateproof/"));
  for (const key of [
    "unresolved",
    "download-wait",
    "download-changed",
    "download-denied",
    "download-retry",
  ]) {
    const item = cases.find((c) => c.key === key);
    expect(item?.report).toBeDefined();
    if (!item?.id) throw Error("No case ID");
    const controller = new AbortController();
    const api = createApi(localReads(cases, item.id, controller.signal));
    const first = await api.report(item.id);
    expect(first).toEqual(item.report);
    const second = api.report(item.id);
    switch (key) {
      case "download-wait":
        controller.abort();
        await expect(second).rejects.toMatchObject({ code: "TRANSPORT_ERROR" });
        break;
      case "download-changed":
        expect((await second).scenarios[0]?.evidence).not.toEqual(
          first.scenarios[0]?.evidence,
        );
        break;
      case "download-denied":
        await expect(second).rejects.toMatchObject({ status: 401 });
        break;
      case "download-retry":
        await expect(second).rejects.toMatchObject({ status: 503 });
        expect(await api.report(item.id)).toEqual(first);
        break;
      default:
        expect(await second).toEqual(first);
    }
  }
});

test("the public demo is a direct product route without a simulated document", () => {
  expect(cases.find((c) => c.key === "demo")).toEqual({
    key: "demo",
    path: "/assessment/demo",
    en: "Demo Report",
    ru: "Демо-отчёт",
  });
  expect(() => validateCases(cases.filter((c) => c.key !== "demo"))).toThrow();
});
