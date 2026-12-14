import { reportFor } from "../../mock/fixtures";
import type { Wire } from "../../src/shared/api/validate";
import type { OpenReport } from "./hosted";
import { reportExample } from "./responses";
export const longName = "integration-check-with-a-long-technical-name-east";

// Exercise both the wide layout and the distinction between absent,
// ambiguous and incomplete gate results in the same report.
function wideReport(base: Wire["Report"]) {
  const review: Wire["Review"] = {
    targets: [base.target],
    target_id: base.target.id,
    selection: { profile: "standard" },
    scenario_ids: ["REL-001", "REL-002"],
    limits: {
      timeout_ns: base.selection.timeout,
      output_bytes: base.selection.output_bytes,
      scenario_concurrency: 4,
    },
    gate_names: ["vet", "unit"],
    catalog_version: base.catalog_version,
  };
  const id = "deca0002-4123-4fdb-8f6e-0123456789ab";
  const report = reportFor(id, review);
  const [first, second] = report.scenarios;
  const vet = first?.gates[0];
  const unit = second?.gates[1];
  const finding = first?.evidence[0];
  if (!first || !second || !vet || !unit || !finding)
    throw Error("Missing report facts");
  report.target.metadata = { component: "<em>worker</em>" };
  first.gates.push({ ...vet }, { ...vet, name: longName });
  first.evidence.push(
    {
      source: "synthetic",
      file: "",
      line: 0,
      rule: "",
      severity: "unknown",
      message: "<img src='/sample'>",
    },
    {
      ...finding,
      gate_name: "Vet",
      file: "services/api/generated/long-component-name-for-layout-verification/integration/sample.go",
    },
  );
  second.id = "QLT-001";
  second.category = "QLT";
  second.description = { en: "Unreachable code", ru: "Недостижимый код" };
  second.recommendations = {
    en: "Remove unreachable code.",
    ru: "Удалите недостижимый код.",
  };
  second.gates = [
    unit,
    { ...unit, name: "lint" },
    { ...unit, name: "integration-check-with-a-long-technical-name-west" },
  ];
  delete unit.verdict;
  report.categories = [
    { category: "REL", metrics: base.metrics },
    {
      category: "QLT",
      metrics: reportFor(id, { ...review, scenario_ids: ["REL-002"] }).metrics,
    },
  ];
  if (!report.high_critical) throw Error("Missing escapes");
  report.high_critical.scenario_ids = ["QLT-001", "REL-099"];
  return report;
}

export async function open(
  hosted: OpenReport,
  kind: "completed" | "partial" | "baseline" | "stopped" | "expired" | "long",
) {
  const failed = kind === "baseline" || kind === "stopped";
  const sample = reportExample(
    kind === "partial" || failed ? "partial" : "completed",
  );
  const report = kind === "long" ? wideReport(sample) : sample;
  const { baseline } = report;
  if (failed) {
    const first = baseline[0];
    if (!first) throw new Error("Missing baseline");
    Object.assign(first, { successful: false, blocking: true, exit_code: 1 });
    report.state = "BASELINE_FAILED";
    report.error = "baseline";
    report.scenarios = [];
    report.metrics.cancelled = 0;
    report.metrics.applicable = 0;
    report.metrics.coverage_rate.available = false;
  }
  return hosted(report, {
    expired: kind === "expired",
    unavailable: kind === "baseline",
    total: report.selection.scenarios,
  });
}
