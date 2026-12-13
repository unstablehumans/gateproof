import type { Wire } from "../shared/api/validate";

// Public product content. Counts, rates and outcomes describe this example only.
const lint = {
  name: "lint",
  executable: "golangci-lint",
  exit_code: 0,
  duration: 670_000_000,
  successful: true,
  blocking: false,
  findings: 0,
};
const tests = {
  name: "tests",
  executable: "go",
  exit_code: 0,
  duration: 1_300_000_000,
  successful: true,
  blocking: false,
  findings: 0,
};
const none = { available: true, value: 0 };
const all = { available: true, value: 1 };
const half = { available: true, value: 0.5 };
const shared = {
  blocked: 0,
  not_applicable: 0,
  invalid: 0,
  inconclusive: 0,
  error: 0,
  timeout: 0,
  cancelled: 0,
  prevention_rate: none,
  escape_rate: all,
  coverage_rate: all,
};

export const demoReport: Wire["Report"] = {
  schema_version: 1,
  assessment_id: "04d83071-c99b-43f4-96df-cfbb1b6c23be",
  engine_version: "0.1.0",
  catalog_version: "demo-v1",
  project: { revision: "6eae15739c66642ebdc10d96b580dbc22b486653" },
  target: { id: "orders-api", language: "go", path: "orders" },
  state: "COMPLETED",
  incomplete: true,
  duration: 11_600_000_000,
  selection: {
    profile: "custom",
    locale: "en",
    format: "json",
    timeout: 5_000_000_000,
    output_bytes: 65536,
    scenarios: 2,
  },
  baseline: [lint, tests],
  scenarios: [
    {
      id: "REL-001",
      version: "1",
      category: "REL",
      severity: "high",
      description: {
        en: "Ignored error while saving an order",
        ru: "Игнорирование ошибки при сохранении заказа",
      },
      recommendations: {
        en: "Handle the write error before confirming the order.",
        ru: "Обработайте ошибку записи до подтверждения заказа.",
      },
      verdict: "DETECTED",
      incomplete: true,
      validation: { defect_present: true },
      gates: [
        { ...lint, duration: 720_000_000, findings: 1, verdict: "DETECTED" },
        {
          ...tests,
          duration: 5_000_000_000,
          exit_code: -1,
          successful: false,
          timed_out: true,
          error: "timeout",
          verdict: "TIMEOUT",
        },
      ],
      evidence: [
        {
          file: "orders/store.go",
          line: 42,
          rule: "errcheck",
          source: "golangci-lint",
          gate_name: "lint",
          severity: "high",
          message: "Return value of store.Put is not checked",
        },
      ],
    },
    {
      id: "QLT-001",
      version: "1",
      category: "QLT",
      severity: "medium",
      description: {
        en: "Unreachable code after a return",
        ru: "Недостижимый код после возврата из функции",
      },
      recommendations: {
        en: "Remove the unreachable branch or move it before the return.",
        ru: "Удалите недостижимую ветку или перенесите её до возврата из функции.",
      },
      verdict: "MISSED",
      incomplete: false,
      validation: { defect_present: true },
      gates: [
        { ...lint, duration: 710_000_000, verdict: "MISSED" },
        { ...tests, duration: 1_400_000_000, verdict: "MISSED" },
      ],
      evidence: [],
    },
  ],
  metrics: {
    ...shared,
    evaluated: 2,
    applicable: 2,
    detected: 1,
    missed: 1,
    detection_rate: half,
    miss_rate: half,
  },
  categories: [
    {
      category: "REL",
      metrics: {
        ...shared,
        evaluated: 1,
        applicable: 1,
        detected: 1,
        missed: 0,
        detection_rate: all,
        miss_rate: none,
      },
    },
    {
      category: "QLT",
      metrics: {
        ...shared,
        evaluated: 1,
        applicable: 1,
        detected: 0,
        missed: 1,
        detection_rate: none,
        miss_rate: all,
      },
    },
  ],
  high_critical: { scenario_ids: ["REL-001"], evaluated: 1, escape_rate: all },
};
