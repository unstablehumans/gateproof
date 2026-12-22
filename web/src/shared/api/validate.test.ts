import { expect, test } from "vitest";
import { matches } from "./validate";

const assessment_id = "deca0002-4123-4fdb-8f6e-0123456789ab";
const gate = { scenario_id: "A", gate_name: "vet" };
const entry = {
  level: "info",
  message: "Gate completed",
  sequence: 4,
  recorded_at: "2026-12-19T13:22:05.088Z",
  code: "gate_completed",
  ...gate,
  successful: false,
  duration_ms: 50,
  exit_code: 1,
};
const status = {
  assessment_id,
  state: "RUNNING",
  baseline: [],
  active_scenarios: ["A", "B", "C"],
  active_gates: [gate, { ...gate, scenario_id: "B" }],
  completed: 0,
  total: 3,
  logs: [entry],
  sequence: 5,
  truncated: false,
  report: "pending",
};
test("extended activity preserves selection order, scope and log sequence", () => {
  expect(matches("Snapshot", status)).toBe(true);
  for (const patch of [
    { active_gates: [gate, gate] },
    { active_gates: [gate, { ...gate, gate_name: "unit" }] },
    { active_gates: [...status.active_gates].reverse() },
    { active_scenarios: ["C"] },
    { current_gate: "vet" },
    { state: "PREPARING" },
    { state: "FAILED", report: "unavailable", expires_at: entry.recorded_at },
    { sequence: 3 },
    { logs: [entry, entry] },
    { logs: [{ level: "info", message: "Legacy" }] },
  ]) {
    expect(matches("Snapshot", { ...status, ...patch })).toBe(false);
  }
  expect(
    matches("Event", {
      assessment_id,
      kind: "log",
      sequence: 5,
      payload: entry,
    }),
  ).toBe(false);
});
test("live resource bounds and terminal consistency", () => {
  const memory = { coverage: "partial", peak_bytes: 60, current_bytes: 45 };
  const usage = { memory, disk: { coverage: "unavailable" }, revision: 2 };
  const good = { ...status, resource_usage: usage };
  expect(matches("Snapshot", good)).toBe(true);
  for (const value of [
    { ...memory, current_bytes: 61 },
    { ...memory, pid: 1 },
    { ...memory, peak_bytes: 2 ** 53 },
    { coverage: "unavailable", peak_bytes: 0 },
  ]) {
    expect(
      matches("Snapshot", {
        ...good,
        resource_usage: { ...usage, memory: value },
      }),
    ).toBe(false);
  }
  const final = {
    ...good,
    state: "FAILED",
    report: "unavailable",
    expires_at: entry.recorded_at,
    active_gates: [],
  };
  Reflect.deleteProperty(final, "active_scenarios");
  expect(matches("Snapshot", final)).toBe(false);
});
test("live disk composition belongs only to its matching current total", () => {
  const current_breakdown = {
    acquisition_bytes: 0,
    snapshot_bytes: 1,
    workspace_bytes: 2,
    dependency_cache_bytes: 0,
    build_cache_bytes: 3,
    temporary_bytes: 0,
    other_bytes: 1,
  };
  const disk = {
    coverage: "sampled",
    peak_bytes: 10,
    current_bytes: 7,
    current_breakdown,
  };
  const valid = (value: unknown) =>
    matches("Snapshot", {
      ...status,
      resource_usage: {
        revision: 1,
        memory: { coverage: "unavailable" },
        disk: value,
      },
    });
  expect(valid(disk)).toBe(true);
  for (const invalid of [
    { ...disk, current_bytes: 8 },
    { coverage: "sampled", peak_bytes: 10, current_breakdown },
    { ...disk, peak_breakdown: current_breakdown },
    { ...disk, current_breakdown: null },
  ])
    expect(valid(invalid)).toBe(false);
});
