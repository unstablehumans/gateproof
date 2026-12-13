import { expect, test } from "vitest";
import { matches } from "../shared/api/validate";
import { demoReport } from "./demoReport";

test("the public document follows W03 and preserves the reviewed example", () => {
  expect(matches("Report", demoReport)).toBe(true);
  expect(demoReport.baseline.map((g) => g.successful)).toEqual([true, true]);
  expect(demoReport.scenarios.map((s) => [s.id, s.verdict])).toEqual([
    ["REL-001", "DETECTED"],
    ["QLT-001", "MISSED"],
  ]);
  expect(demoReport.scenarios[0]).toMatchObject({
    incomplete: true,
    gates: [
      { name: "lint", verdict: "DETECTED", blocking: false },
      { name: "tests", verdict: "TIMEOUT", timed_out: true },
    ],
    evidence: [{ gate_name: "lint", file: "orders/store.go", line: 42 }],
  });
  expect(demoReport.scenarios[1]?.evidence).toEqual([]);
  expect(demoReport.metrics).toMatchObject({
    evaluated: 2,
    applicable: 2,
    blocked: 0,
    detected: 1,
    missed: 1,
    detection_rate: { value: 0.5 },
    prevention_rate: { value: 0 },
    miss_rate: { value: 0.5 },
    escape_rate: { value: 1 },
    coverage_rate: { value: 1 },
  });
  expect(demoReport.categories).toMatchObject([
    { category: "REL", metrics: { evaluated: 1, detected: 1, missed: 0 } },
    { category: "QLT", metrics: { evaluated: 1, detected: 0, missed: 1 } },
  ]);
  expect(demoReport.high_critical).toMatchObject({
    scenario_ids: ["REL-001"],
    evaluated: 1,
    escape_rate: { value: 1 },
  });
});
