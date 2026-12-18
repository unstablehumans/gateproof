import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { matches, type Wire } from "../src/shared/api/validate.ts";

function example<K extends keyof Wire>(
  file: string,
  schema: K,
  index = 0,
): Wire[K] {
  const data = JSON.parse(
    readFileSync(
      new URL(`../../api/examples/${file}.json`, import.meta.url),
      "utf8",
    ),
  )[index]?.response;
  if (!matches(schema, data)) throw new Error(`Invalid ${schema} fixture`);
  return data;
}
export const capabilities = example("capabilities", "Capabilities");
export const catalog = example("setup", "Catalog");
export const template = example("setup", "Template", 5);
const inspection = example("setup", "Inspection", 1);
const explicit = readFileSync(
  new URL("./explicit.yaml", import.meta.url),
  "utf8",
);
const full = example("reports", "ReportV1");
const partial = example("reports", "ReportV1", 1);
const sources = new Set([
  "https://git.example.test/team/sample.git",
  "https://git.example.test/private/sample",
  "https://git.example.test/team/empty.git",
]);
export function inspect(url: string) {
  return sources.has(url)
    ? { ...inspection, has_repository_config: !url.endsWith("/empty.git") }
    : undefined;
}

export function forbidden(input: Wire["Setup"]) {
  const config = input.config;
  return (
    !sources.has(input.url) ||
    (config.source === "explicit" &&
      config.yaml !== explicit &&
      /\bgates\b/.test(config.yaml))
  );
}

export function review(
  input: Wire["Setup"],
  ceiling: Wire["Limits"],
): Wire["Review"] | Wire["ApiError"]["code"] {
  const source = inspect(input.url);
  if (!source || forbidden(input)) return "POLICY_DENIED";
  if (input.revision !== source.revision) return "STALE_SETUP";
  const config = input.config;
  const customFile = config.source === "explicit" && config.yaml === explicit;
  if (config.source === "repository" && !source.has_repository_config)
    return "INVALID_CONFIG";
  if (
    config.source === "explicit" &&
    !customFile &&
    ![template.yaml, "version: 1\nlimits:\n  timeout: 1h\n"].includes(
      config.yaml,
    )
  )
    return "INVALID_CONFIG";
  const targets = customFile
    ? source.targets.filter((t) => t.id === "api")
    : source.targets;
  const path = input.target_path;
  const allow = !customFile;
  const target = path
    ? (targets.find((t) => t.path === path) ??
      (allow && path === "services/api/internal"
        ? { id: "custom:go:services/api/internal", language: "go", path }
        : undefined))
    : (targets.find((t) => t.id === input.target_id) ??
      (!input.target_preview && !input.target_id && targets.length === 1
        ? targets[0]
        : undefined));
  if ((path || input.target_id) && !target) return "AMBIGUOUS_TARGET";
  const names =
    (config.source === "repository" || customFile) &&
    (target || !input.target_preview)
      ? ["vet", "unit"]
      : [];
  const selection = input.selection ?? { profile: "standard" };
  const include = selection.include;
  const exclude = selection.exclude;
  for (const filter of [include, exclude]) {
    if (
      filter?.categories?.some((c) => c !== "REL") ||
      filter?.ids?.some((id) => !["REL-001", "REL-002"].includes(id))
    )
      return "INVALID_SELECTION";
  }
  // The two sample rows are both standard and both in REL.
  const selected = catalog.scenarios.filter(
    (s) =>
      (!include?.ids?.length ||
        include.categories?.length ||
        include.ids.includes(s.id)) &&
      !exclude?.categories?.length &&
      !exclude?.ids?.includes(s.id),
  );
  if (!selected.length) return "INVALID_SELECTION";
  return {
    targets,
    ...(input.target_preview && { allow_custom_targets: allow }),
    ...(target && { target_id: target.id }),
    ...(input.target_preview &&
      target && {
        target_preview: {
          target,
          project_root: ".",
          manifest: "go.mod",
          gates: names.map((name) => ({ name, directory: target.path })),
        },
      }),
    selection,
    scenario_ids: selected.map((s) => s.id),
    gate_names: names,
    limits: customFile
      ? {
          timeout_ns: Math.min(10500000000, ceiling.timeout_ns),
          output_bytes: Math.min(4096, ceiling.output_bytes),
          // Scenario concurrency is a host policy decision: the reviewed
          // configuration cannot change it.
          scenario_concurrency: ceiling.scenario_concurrency,
        }
      : ceiling,
    catalog_version: catalog.catalog_version,
  };
}

// Preserve array order and exact YAML bytes while ignoring object key order.
export function fingerprint(value: unknown) {
  return createHash("sha256")
    .update(
      JSON.stringify(value, (_key, v) =>
        v && typeof v === "object" && !Array.isArray(v)
          ? Object.fromEntries(
              Object.entries(v).sort(([a], [b]) =>
                a < b ? -1 : a > b ? 1 : 0,
              ),
            )
          : v,
      ),
    )
    .digest("hex");
}

const twoResults: Wire["Metrics"] = {
  ...full.metrics,
  evaluated: 2,
  applicable: 2,
  missed: 1,
  detection_rate: { available: true, value: 0.5 },
  miss_rate: { available: true, value: 0.5 },
};
const onlyMissed: Wire["Metrics"] = {
  ...full.metrics,
  detected: 0,
  missed: 1,
  detection_rate: { available: true, value: 0 },
  miss_rate: { available: true, value: 1 },
};
export function reportFor(
  id: string,
  review: Wire["Review"],
  cancelled = false,
  portable = false,
): Wire["Report"] {
  const base = cancelled ? partial : full;
  const report = structuredClone(base);
  const target =
    review.target_preview?.target ??
    review.targets.find((t) => t.id === review.target_id);
  if (!target) throw new Error("Missing fixture target");
  report.assessment_id = id;
  report.target = target;
  report.selection = {
    ...report.selection,
    profile: review.selection.profile,
    timeout: review.limits.timeout_ns,
    output_bytes: review.limits.output_bytes,
    scenarios: review.scenario_ids.length,
  };
  for (const finding of report.scenarios[0]?.evidence ?? [])
    finding.file = `${target.path}/sample.go`;
  if (review.scenario_ids.includes("REL-002") && !cancelled) {
    const single = review.scenario_ids.length === 1;
    if (single) {
      report.scenarios = [];
      report.incomplete = false;
    }
    const second = catalog.scenarios[1];
    if (!second) throw new Error("Missing second scenario");
    const { id, version, category, severity, description, recommendations } =
      second;
    report.scenarios.push({
      id,
      version,
      category,
      severity,
      description,
      recommendations,
      verdict: "MISSED",
      validation: { defect_present: true },
      gates: report.baseline.map((g) => ({ ...g, verdict: "MISSED" })),
      evidence: [],
    });
    report.metrics = single ? onlyMissed : twoResults;
    report.categories = [{ category: "REL", metrics: report.metrics }];
    report.high_critical = {
      scenario_ids: review.scenario_ids,
      evaluated: single ? 1 : 2,
      escape_rate: { available: true, value: 1 },
    };
  }
  if (!portable) return report;
  const selected = review.scenario_ids.length;
  const metrics = {
    ...report.metrics,
    selected,
    applicable: selected,
    unknown_applicability: 0,
    unstarted: selected - report.scenarios.length,
  };
  const empty = { ids: [], categories: [] };
  const v2 = {
    ...report,
    schema_version: 2,
    environment: { os: "linux", arch: "amd64", mode: "native" },
    project: { ...report.project, kind: "git", name: "sample" },
    limitations: ["command_only", "catalog_only"],
    metrics,
    categories: [{ category: "REL", metrics }],
    incomplete: !!report.incomplete || cancelled,
    high_critical: report.high_critical ?? {
      scenario_ids: [],
      evaluated: 0,
      escape_rate: metrics.escape_rate,
    },
    scenarios: report.scenarios.map((s) => ({
      ...s,
      evidence: s.evidence.map((f) => ({
        ...f,
        message: "matched",
        source: s.gates.find((g) => g.name === f.gate_name)?.executable,
      })),
      gates: s.gates.map((g) => ({ ...g, verdict: g.verdict ?? "CANCELLED" })),
      incomplete: !!s.incomplete || cancelled,
    })),
    selection: {
      ...report.selection,
      include: { ...empty, ...review.selection.include },
      exclude: { ...empty, ...review.selection.exclude },
      inventory: catalog.scenarios
        .filter((s) => review.scenario_ids.includes(s.id))
        .map(({ id, version, category, severity }) => ({
          id,
          version,
          category,
          severity,
          applicability: "yes",
        })),
      gates: report.baseline.map(({ name, executable }) => ({
        name,
        executable,
        scope:
          review.target_preview?.gates.find((g) => g.name === name)
            ?.directory ?? ".",
        adapter: "text",
        findings: "stdout",
        timeout: review.limits.timeout_ns,
        success: [0],
        blocking: [1],
      })),
    },
  };
  if (!matches("ReportV2", v2)) throw Error("Invalid portable report");
  return v2;
}
