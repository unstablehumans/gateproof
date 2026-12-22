import { validPeak, type Wire } from "../shared/api/validate";
import { DocumentError, requireValid } from "./document";

// Match the portable project paths and public projection in internal/report.
const device = /^(con|prn|aux|nul|conin\$|conout\$|(?:com|lpt)[1-9¹²³])$/i;
function portable(path: string) {
  return (
    path === "." ||
    (!!path &&
      !/[\\:<>"|?*\p{Cc}]/u.test(path) &&
      path
        .split("/")
        .every(
          (part) =>
            part &&
            !/[. ]$/.test(part) &&
            !device.test(part.split(".", 1)[0]?.trim() ?? ""),
        ))
  );
}
const basename = (name: string) =>
  name.slice(Math.max(name.lastIndexOf("/"), name.lastIndexOf("\\")) + 1);
const errors = ["error", "timeout", "cancelled", "cleanup"];
const gateErrors = [
  ...errors,
  "overflow",
  "signal",
  "execution",
  "adapter",
  "findings",
];
function checkError(
  row: { error?: string },
  legacy: boolean,
  allowed = errors,
) {
  if (row.error && !allowed.includes(row.error)) {
    requireValid(legacy);
    row.error = "error";
  }
}
function checkRun(run: Wire["GateRun"], legacy: boolean) {
  checkError(run, legacy, gateErrors);
  if (run.termination && !gateErrors.includes(run.termination)) {
    requireValid(legacy);
    run.termination = "error";
  }
  if (legacy) run.executable = basename(run.executable);
  requireValid(run.executable && run.executable === basename(run.executable));
}

function checkSelection(r: Wire["ReportV2"]) {
  const { selection: s, threshold: t } = r;
  requireValid(
    ["", "local", "git"].includes(r.project.kind) &&
      r.project.name === basename(r.project.name) &&
      r.environment.os &&
      r.environment.arch,
  );
  requireValid(
    r.limitations.length === 2 &&
      r.limitations.includes("command_only") &&
      r.limitations.includes("catalog_only"),
  );
  requireValid(
    ["", "en", "ru"].includes(s.locale) &&
      s.inventory.length === s.scenarios &&
      s.scenarios === r.metrics.selected,
  );
  if (t)
    requireValid(
      ["confirmed", "state", "below", "incomplete", "no_results"].includes(
        t.reason,
      ) && t.confirmed === (t.reason === "confirmed"),
    );
  const ids = new Set<string>();
  const groups = new Set<string>();
  let index = 0;
  for (const item of s.inventory) {
    requireValid(item.id && item.version && item.category && !ids.has(item.id));
    ids.add(item.id);
    groups.add(item.category);
    // Parallel work can leave gaps anywhere in the inventory.
    const row = r.scenarios[index];
    if (row?.id === item.id) {
      requireValid(
        row.version === item.version &&
          row.category === item.category &&
          row.severity === item.severity,
      );
      index++;
    }
  }
  requireValid(index === r.scenarios.length);
  for (const group of r.categories) requireValid(groups.delete(group.category));
  requireValid(!groups.size);
  const rows = new Map(r.scenarios.map((row) => [row.id, row]));
  // Validate only supplied references. Never populate the list from rows.
  for (const id of r.high_critical.scenario_ids) {
    const row = rows.get(id);
    requireValid(
      row &&
        (row.severity === "high" || row.severity === "critical") &&
        (row.verdict === "DETECTED" || row.verdict === "MISSED"),
    );
    rows.delete(id);
  }

  const definitions = new Map<string, string>();
  for (const g of s.gates) {
    requireValid(
      g.name &&
        !definitions.has(g.name) &&
        g.executable &&
        g.executable === basename(g.executable) &&
        (!g.scope || portable(g.scope)) &&
        g.adapter &&
        g.timeout > 0 &&
        ["stdout", "stderr", "both", "file"].includes(g.findings),
    );
    for (const codes of [g.success, g.blocking])
      requireValid(codes.length && codes.every((n) => n >= 0 && n <= 255));
    definitions.set(g.name, g.executable);
  }
  const baseline = new Set<string>();
  for (const gate of r.baseline) {
    requireValid(
      !gate.verdict &&
        !baseline.has(gate.name) &&
        definitions.get(gate.name) === gate.executable,
    );
    baseline.add(gate.name);
  }
  for (const row of r.scenarios) {
    const matches = new Map<string, number>();
    const runs = new Map<string, Wire["GateRun"]>();
    for (const gate of row.gates) {
      requireValid(
        !runs.has(gate.name) &&
          definitions.get(gate.name) === gate.executable &&
          [
            "BLOCKED",
            "DETECTED",
            "MISSED",
            "TIMEOUT",
            "CANCELLED",
            "ERROR",
          ].includes(gate.verdict),
      );
      runs.set(gate.name, gate);
      if (gate.verdict === "BLOCKED" || gate.verdict === "DETECTED")
        matches.set(gate.name, 0);
    }
    for (const f of row.evidence) {
      const gate = runs.get(f.gate_name);
      const count = matches.get(f.gate_name);
      requireValid(
        gate &&
          count !== undefined &&
          count < gate.findings &&
          f.message === "matched" &&
          f.source === gate.executable &&
          (!f.file || portable(f.file)),
      );
      matches.set(f.gate_name, count + 1);
    }
    for (const count of matches.values()) requireValid(count > 0);
  }
}

export function checkReport(r: Wire["Report"]) {
  const legacy = r.schema_version === 1;
  const { target, selection } = r;
  requireValid(
    ["", "standard", "extended", "custom"].includes(selection.profile),
  );
  requireValid(
    ["", "json", "terminal"].includes(selection.format) ||
      (!legacy && selection.format === "html"),
  );
  requireValid(!target.path || portable(target.path));
  requireValid(!target.language || /^[a-z][a-z0-9-]*$/.test(target.language));
  if (target.metadata) {
    const safe = Object.entries(target.metadata).filter(
      ([key, v]) =>
        ["go", "module", "version", "toolchain"].includes(key) && portable(v),
    );
    requireValid(legacy || safe.length === Object.keys(target.metadata).length);
    target.metadata = Object.fromEntries(safe);
  }
  requireValid(validPeak(r));
  if (!legacy) checkSelection(r);
  checkError(r, legacy);
  for (const run of r.baseline) checkRun(run, legacy);
  const names = new Set<string>();
  let labels = 0;
  for (const row of r.scenarios) {
    checkError(row, legacy);
    for (const run of row.gates) {
      checkRun(run, legacy);
      if (!names.has(run.name)) {
        names.add(run.name);
        labels += run.name.length;
      }
    }
    for (const issue of row.validation?.issues ?? []) {
      if (legacy) {
        issue.message = "validation";
        if (issue.file && !portable(issue.file)) delete issue.file;
      } else
        requireValid(
          issue.message === "validation" &&
            (!issue.file || portable(issue.file)),
        );
    }
    if (legacy) {
      for (const f of row.evidence) {
        f.message = "matched";
        f.rule = "";
        f.source = "";
        if (!portable(f.file)) f.file = "";
      }
    }
  }
  if (
    names.size * r.scenarios.length > 20000 ||
    labels * r.scenarios.length > 4194304
  )
    throw new DocumentError("importComplex");
}
