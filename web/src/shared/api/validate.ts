import { Validator } from "@cfworker/json-schema";
import type { components } from "./schema";
import validation from "./validation.json" with { type: "json" };

export type Wire = components["schemas"];
const validators = new Map<string, Validator>();

export function matches<K extends keyof Wire>(
  schema: K,
  value: unknown,
): value is Wire[K] {
  let validator = validators.get(schema);
  if (!validator) {
    validator = new Validator(
      { $defs: validation.schemas, $ref: `#/$defs/${schema}` },
      "2020-12",
    );
    validators.set(schema, validator);
  }
  if (!validator.validate(value).valid) return false;
  if (schema === "Report" || schema === "ReportV2")
    return validPeak(value as Wire["Report"]);
  if (schema === "Event") {
    const event = value as Wire["Event"];
    return (
      event.kind !== "log" ||
      !("sequence" in event.payload) ||
      event.payload.sequence === event.sequence
    );
  }
  if (
    schema === "Snapshot" ||
    schema === "TerminalSnapshot" ||
    schema === "ActiveSnapshot"
  )
    return consistent(value as Wire["Snapshot"]);
  return true;
}

// All components are nonnegative safe integers after shape validation.
// A sum beyond the safe range cannot equal the bounded total.
function reconciles(
  details: Wire["DiskBreakdown"] | undefined,
  total: number | undefined,
) {
  return (
    !details || Object.values(details).reduce((sum, n) => sum + n, 0) === total
  );
}
export function validPeak(report: Wire["Report"]) {
  const disk =
    report.schema_version === 2 ? report.resource_usage?.disk : undefined;
  return reconciles(disk?.peak_breakdown, disk?.peak_bytes);
}

// JSON Schema cannot express membership or order across separate arrays.
function consistent(snapshot: Wire["Snapshot"]) {
  const usage = snapshot.resource_usage;
  if (!reconciles(usage?.disk.current_breakdown, usage?.disk.current_bytes))
    return false;
  if (usage)
    for (const metric of [usage.memory, usage.disk]) {
      if (
        metric.current_bytes !== undefined &&
        (snapshot.report !== "pending" ||
          metric.peak_bytes === undefined ||
          metric.current_bytes > metric.peak_bytes)
      )
        return false;
    }
  if (!snapshot.active_gates) return true;
  const active = snapshot.active_scenarios ?? [];
  let previous = -1;
  for (const gate of snapshot.active_gates) {
    const position = active.indexOf(gate.scenario_id);
    if (position <= previous) return false;
    previous = position;
  }
  let last = 0;
  for (const log of snapshot.logs) {
    if (
      !("sequence" in log) ||
      log.sequence <= last ||
      log.sequence > snapshot.sequence
    )
      return false;
    last = log.sequence;
  }
  return true;
}
