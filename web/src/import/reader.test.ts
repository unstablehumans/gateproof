// @vitest-environment node
import { readFileSync } from "node:fs";
import { expect, test } from "vitest";
import { readReport } from "./reader";

const saved = (name: string) =>
  readFileSync(`../internal/report/testdata/saved/${name}.json`, "utf8");
const current = saved("v2-completed");
const legacy = saved("v1");
const read = (text: string) =>
  readReport(new File([text], "synthetic-private.html", { type: "text/html" }));

test.each(["v2-completed", "v2-interrupted", "v2-baseline", "v2-preparation"])(
  "retains %s without UUID substitution",
  async (name) => {
    const raw = saved(name);
    expect(await read(raw)).toMatchObject({ report: JSON.parse(raw) });
  },
);

test("redacts legacy private fields and preserves an exact duration", async () => {
  const result = await read(legacy);
  expect(result).toMatchObject({
    report: {
      schema_version: 1,
      assessment_id: "archived",
      scenarios: [{ verdict: "DETECTED", gates: [{ executable: "check" }] }],
    },
  });
  expect(JSON.stringify(result)).not.toContain("private-marker");
  if ("report" in result)
    expect(result.exact.get(result.report)?.duration).toBe("9007199254740993");
});

test("preserves optional Web legacy data and current downloads", async () => {
  for (const file of ["reports", "report-v2"]) {
    const examples = JSON.parse(
      readFileSync(`../api/examples/${file}.json`, "utf8"),
    );
    for (const { response: r } of examples) {
      if (!r.schema_version) continue;
      const result = await read(JSON.stringify(r));
      expect(result).toMatchObject({
        report: { assessment_id: r.assessment_id, metrics: r.metrics },
      });
      if ("report" in result) {
        const s = result.report.scenarios[0];
        expect(s?.incomplete).toBe(r.scenarios[0]?.incomplete);
        expect(s?.gates[0]?.verdict).toBe(r.scenarios[0]?.gates[0]?.verdict);
        expect(s?.evidence[0]?.gate_name).toBe(
          r.scenarios[0]?.evidence[0]?.gate_name,
        );
      }
    }
  }
});

test("keeps exact numbers at their own paths across worker transfer", async () => {
  const raw = current
    .replace("terminal", "html")
    .replace("79.95", "79.95000000000000001")
    .replaceAll(
      '60000000000,\n        "success',
      '10800000000000001,\n        "success',
    )
    .replace("1048576", "9223372036854775807");
  const data = structuredClone(await read(raw));
  if (!("report" in data) || data.report.schema_version !== 2)
    throw Error("failed import");
  expect(data.minimum).toBe("79.95000000000000001");
  expect(data.exact.get(data.report.selection)?.output_bytes).toBe(
    "9223372036854775807",
  );
  expect(data.exact.get(data.report.selection.gates[0] ?? {})?.timeout).toBe(
    "10800000000000001",
  );
});

test("accepts an interrupted ordered subset with a hole", async () => {
  const r = JSON.parse(saved("v2-interrupted"));
  r.selection.inventory.reverse();
  expect(await read(JSON.stringify(r))).toMatchObject({ report: r });
});

test.each([
  ["", "importSyntax"],
  ["<html>private-marker</html>", "importSyntax"],
  [`${current}{}`, "importSyntax"],
  [current.slice(0, -4), "importSyntax"],
  [current.replace('"line":', '"l\\u0069ne": 0, "line":'), "importSyntax"],
  ["[".repeat(14) + "]".repeat(14), "importComplex"],
  [`[${"0,".repeat(249999)}0]`, "importComplex"],
  ['{"schema_version":3}', "importVersion"],
  ...[
    "[]",
    '{"schema_version":2}',
    legacy.replace('"json"', '"html"'),
    current.replace("terminal", "pdf"),
    current.replace("BLOCKED", "UNKNOWN"),
    current.replace("COMPLETED", "RUNNING"),
    current.replace("1048576", "9223372036854775808"),
    current.replace("79.95", "100.00000000000000001"),
    current.replace("79.95", "7.995e1"),
    current.replace('"value": 1', '"value": 1.00000000000000001'),
    current.replace('"selected": 1', '"selected": 1.00000000000000001'),
    current.replace('"gate_name": "lint"', '"gate_name": "absent"'),
    current.replace(
      '"verdict": "BLOCKED",\n          "name"',
      '"verdict": "TIMEOUT",\n          "name"',
    ),
    current.replace('"module":', '"private-marker":'),
    current.replace("project/internal", "../internal"),
    current.replace('"matched"', '"private-marker"'),
    current.replace('"name": "lint"', '"args": [], "name":"lint"'),
    current.replace('"name": "lint"', '"__proto__": {}, "name":"lint"'),
    current.replace('"version": "1.0.0"', '"version": "unrelated"'),
  ].map((input) => [input, "importInvalid"] as const),
] as const)("rejects invalid input %#", async (input, error) => {
  expect(input).not.toBe(current);
  expect(await read(input)).toEqual({ error });
});

test("bounds the actual file bytes before decoding and treats malformed UTF-8 as fatal", async () => {
  const limit = 64 * 1024 * 1024;
  const file = new File(
    [current, " ".repeat(limit - Buffer.byteLength(current))],
    "a",
  );
  expect(await readReport(file)).toHaveProperty("report");
  expect(await readReport(new File([file, " "], "b"))).toEqual({
    error: "importSize",
  });
  expect(await readReport(new File([new Uint8Array([0xff])], "c"))).toEqual({
    error: "importEncoding",
  });
  expect(await readReport(new File([], "d"))).toEqual({
    error: "importSyntax",
  });
});

test("bounds matrix expansion independently of JSON size", async () => {
  const r = JSON.parse(legacy);
  const row = r.scenarios[0];
  r.scenarios = Array.from({ length: 200 }, (_, i) => ({
    ...row,
    id: String(i),
    gates: i < 100 ? [{ ...row.gates[0], name: String(i) }] : [],
  }));
  const check = () => read(JSON.stringify(r));
  expect(await check()).toHaveProperty("report");
  r.scenarios[100].gates = [{ ...row.gates[0], name: "extra" }];
  expect(await check()).toEqual({ error: "importComplex" });
  r.scenarios[100].gates = [];
  r.scenarios[0].gates[0].name = "x".repeat(22000);
  expect(await check()).toEqual({ error: "importComplex" });
});

test("rejects nonzero unavailable rates even when the original value underflows", async () => {
  for (const amount of ["1e-500", "1"]) {
    const data = current.replace(
      /"value": 1,\s+"available": true/,
      `"value":${amount},"available":false`,
    );
    expect(await read(data)).toEqual({ error: "importInvalid" });
  }
});

test("rejects a blocked scenario referenced as an escape", async () => {
  const data = current.replace(
    '"scenario_ids": []',
    '"scenario_ids":["CRYPTO-001"]',
  );
  expect(await read(data)).toEqual({ error: "importInvalid" });
});

test("Web schema 1 preserves the unavailable flag even for a nonzero placeholder", async () => {
  const data = JSON.parse(legacy);
  data.metrics.detection_rate.available = false;
  expect(await read(JSON.stringify(data))).toMatchObject({
    report: { metrics: { detection_rate: { available: false } } },
  });
});

test("signed zero duration displays as zero", async () => {
  const result = await read(
    current.replace('"duration": 60000000000', '"duration": -0'),
  );
  if (!("report" in result)) throw Error("Invalid report");
  expect(result.exact.get(result.report)?.duration).toBe("0");
});

test("the saved CLI projection permits explicit empty optional gate versions", async () => {
  const data = current.replace(
    '"exit_code": 1',
    '"exit_code": 1, "version": ""',
  );
  expect(await read(data)).toHaveProperty("report");
});

test("extra fields inside localized report text cannot hide unapproved data", async () => {
  const data = current.replace(
    '"en": "weak hash"',
    '"en": "weak hash", "stdout":"private-marker"',
  );
  expect(await read(data)).toEqual({ error: "importInvalid" });
});
test("validates optional peaks independently from legacy report data", async () => {
  const memory = { coverage: "partial", peak_bytes: 0 };
  const disk = { coverage: "sampled", peak_bytes: Number.MAX_SAFE_INTEGER };
  const r = { ...JSON.parse(current), resource_usage: { memory, disk } };
  expect(await read(JSON.stringify(r))).toMatchObject({ report: r });
  for (const value of [
    { ...memory, extra: 1 },
    { ...memory, current_bytes: 0 },
    { ...memory, peak_bytes: 2 ** 53 },
    { coverage: "unavailable", peak_bytes: 5 },
    { coverage: "sampled" },
  ]) {
    r.resource_usage.memory = value;
    expect(await read(JSON.stringify(r))).toMatchObject({
      error: "importInvalid",
    });
  }
});
test("requires complete exact disk categories and preserves a partial peak", async () => {
  const peak_breakdown = {
    acquisition_bytes: 0,
    snapshot_bytes: 1,
    workspace_bytes: 2,
    dependency_cache_bytes: 0,
    build_cache_bytes: 3,
    temporary_bytes: 0,
    other_bytes: 1,
  };
  const disk = { coverage: "partial", peak_bytes: 7, peak_breakdown };
  const saved = (value: unknown) =>
    JSON.stringify({
      ...JSON.parse(current),
      resource_usage: { memory: { coverage: "unavailable" }, disk: value },
    });
  for (const bad of [
    null,
    { ...peak_breakdown, path: "bad" },
    ...[-1, 0.5, undefined, 2 ** 53, 2].map((other_bytes) => ({
      ...peak_breakdown,
      other_bytes,
    })),
  ]) {
    expect(await read(saved({ ...disk, peak_breakdown: bad }))).toHaveProperty(
      "error",
    );
  }
  expect(
    await read(
      saved(disk).replace('"other_bytes":1', '"other_bytes":1,"other_bytes":1'),
    ),
  ).toHaveProperty("error");
  expect(await read(saved(disk))).toMatchObject({
    report: { resource_usage: { disk } },
  });
});
