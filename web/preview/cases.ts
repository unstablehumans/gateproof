// Build-time only. W04 reads examples from disk, never from the browser.
import { capabilities, catalog, inspect, reportFor } from "../mock/fixtures.ts";
import { paths } from "../src/app/paths.ts";
import { matches, type Wire } from "../src/shared/api/validate.ts";
import { resolveEditors } from "./configuration.ts";

type Report = Wire["Report"];
export type Case = {
  key: string;
  en: string;
  ru: string;
  path: string;
  id?: string;
  report?: Report;
  setup?: {
    source: Wire["Source"];
    capabilities: Wire["Capabilities"];
    inspection?: Wire["Inspection"];
  };
  state?: Wire["State"];
  baseline?: Report["baseline"];
};

function sample(ids: string[], cancelled = false) {
  return reportFor(
    "face0000-4123-4fdb-8f6e-0123456789ab",
    {
      targets: [
        {
          id: "api",
          language: "go",
          path: "services/api",
          metadata: { go: "1.24", toolchain: "go1.24.2" },
        },
      ],
      target_id: "api",
      scenario_ids: ids,
      selection: { profile: "custom", include: { ids } },
      limits: { timeout_ns: 900000000000, output_bytes: 1048576 },
      gate_names: ["vet", "unit"],
      catalog_version: catalog.catalog_version,
    },
    cancelled,
  );
}
const mixed = sample(["REL-001", "REL-002"]);
const complete = sample(["REL-002"]);
// A known, evaluated high-severity scenario with no escape. Keep this
// distinct from the empty group with no evaluated scenarios below.
const blocked = sample(["REL-001"]);
const scenario = blocked.scenarios[0];
const gate = scenario?.gates[0];
const unit = blocked.baseline[1];
if (!scenario || !gate || !unit) throw Error("Missing blocking sample");
scenario.verdict = "BLOCKED";
scenario.incomplete = false;
scenario.gates = [
  {
    ...gate,
    successful: false,
    exit_code: 1,
    blocking: true,
    verdict: "BLOCKED",
  },
  { ...unit, verdict: "MISSED" },
];
blocked.incomplete = false;
blocked.metrics = {
  ...blocked.metrics,
  detected: 0,
  blocked: 1,
  prevention_rate: { available: true, value: 1 },
  escape_rate: { available: true, value: 0 },
};
blocked.categories = [{ category: "REL", metrics: blocked.metrics }];
blocked.high_critical = {
  evaluated: 1,
  scenario_ids: [],
  escape_rate: { available: true, value: 0 },
};

const partial = sample(["REL-001"], true);
const failedBaseline = mixed.baseline.map((g) => ({
  ...g,
  successful: false,
  blocking: true,
  exit_code: 1,
}));
const stopped: Report = {
  ...partial,
  state: "BASELINE_FAILED",
  baseline: failedBaseline,
  scenarios: [],
  error: "baseline",
  metrics: {
    ...partial.metrics,
    cancelled: 0,
    applicable: 0,
    coverage_rate: { available: false, value: 0 },
  },
};
const empty: Report = {
  ...partial,
  categories: [],
  high_critical: {
    evaluated: 0,
    scenario_ids: [],
    escape_rate: { available: false, value: 0 },
  },
};
const split = structuredClone(mixed);
split.target.path =
  "services/integration/long-component-name-for-responsive-layout-verification/worker";
split.target.metadata = { component: "<em>worker</em>" };
const second = split.scenarios[1];
if (!second) throw new Error("Missing second scenario");
second.category = "QLT";
second.severity = "critical";
second.description = { en: "Unreachable code", ru: "Недостижимый код" };
second.recommendations = {
  en: "Remove unreachable code.",
  ru: "Удалите недостижимый код.",
};
second.id = "QLT-001";
split.categories = [
  { category: "REL", metrics: sample(["REL-001"]).metrics },
  { category: "QLT", metrics: complete.metrics },
];
split.high_critical = {
  evaluated: 2,
  scenario_ids: ["QLT-001", "REL-099"],
  escape_rate: { available: true, value: 1 },
};

// Explicit variants of the W04 report. Availability is independent of
// the scenario verdict and the baseline is never a matrix input.
const sparse = structuredClone(mixed);
const [detected, missed] = sparse.scenarios;
const vet = detected?.gates[0];
const check = missed?.gates[1];
if (!detected || !missed || !vet || !check)
  throw Error("Missing sparse sample");
detected.gates.push({ ...vet });
delete check.verdict;
missed.gates = [check];

const unresolved = structuredClone(sparse);
const firstRow = unresolved.scenarios[0];
const finding = firstRow?.evidence[0];
if (!firstRow || !finding) throw Error("Missing sample evidence");
const unattributed: Wire["Finding"] = {
  file: "",
  line: 0,
  message: "<img src='/sample'>",
  rule: "",
  severity: "unknown",
  source: "synthetic-inspection",
};
firstRow.evidence.push(unattributed, {
  ...finding,
  file: "services/api/generated/long-component-name-for-layout-verification/integration/sample.go",
  gate_name: "Vet",
});

const wide = structuredClone(complete);
const wideRow = wide.scenarios[0];
if (!wideRow) throw Error("Missing wide sample");
for (const name of [
  "lint",
  "audit",
  "checks",
  "integration-check-with-a-long-technical-name",
]) {
  wide.baseline.push({ ...unit, name });
  wideRow.gates.push({ ...unit, name, verdict: "MISSED" });
}

const ungated = structuredClone(partial);
const cancelled = ungated.scenarios[0];
if (!cancelled) throw Error("Missing cancellation");
cancelled.gates = [];

const unstarted: Report = {
  ...partial,
  scenarios: [],
  metrics: stopped.metrics,
};

function entry(
  n: number,
  key: string,
  en: string,
  ru: string,
  data: Pick<Case, "report" | "state" | "baseline"> = {},
): Case {
  const id = `face${String(n).padStart(4, "0")}-4123-4fdb-8f6e-0123456789ab`;
  const item = {
    key,
    en,
    ru,
    id,
    path: paths.report.replace(":id", id),
    ...data,
  };
  if (item.report) item.report = { ...item.report, assessment_id: id };
  return item;
}
const repository = "https://git.example.test/team/sample.git";
const missingConfig = "https://git.example.test/team/empty.git";
const sampleProject = inspect(repository);
if (!sampleProject) throw Error("Missing sample project");
function project(
  key: string,
  en: string,
  ru: string,
  inspection?: Wire["Inspection"],
  url = repository,
): Case {
  return {
    key,
    en,
    ru,
    path: `${paths.assessment}?case=${key}`,
    setup: {
      source: { url, ref: "main" },
      capabilities,
      ...(inspection && { inspection }),
    },
  };
}
function editor(key: string, en: string, ru: string): Case {
  return { key, en, ru, path: `${paths.assessment}?case=${key}` };
}
export const cases: Case[] = [
  { key: "home", en: "Home", ru: "Главная", path: paths.home },
  {
    key: "assessment",
    en: "No active assessment",
    ru: "Нет активной оценки",
    path: paths.assessment,
  },
  project("project", "Project targets", "Объекты оценки", sampleProject),
  project(
    "project-invalid",
    "Invalid URL",
    "Неверный URL",
    undefined,
    "http://git.example.test/sample",
  ),
  project("project-loading", "Inspecting project", "Проверка проекта"),
  project(
    "project-missing",
    "No configuration",
    "Нет конфигурации",
    inspect(missingConfig),
    missingConfig,
  ),
  project("project-empty", "No targets", "Нет объектов", {
    ...sampleProject,
    targets: [],
  }),
  project("project-mixed", "Ambiguous targets", "Повтор ID", {
    ...sampleProject,
    targets: [
      ...sampleProject.targets,
      { id: "api", language: "go", path: "other/api" },
      {
        id: "external",
        language: "unknown",
        path: "modules/long-component-name-for-responsive-layout-verification/worker",
      },
    ],
  }),
  project("project-bad", "Invalid source", "Ошибка источника"),
  project("project-language", "Unsupported language", "Неизвестный язык"),
  project("project-denied", "Source denied", "Доступ запрещён"),
  project("project-expired", "Setup session lost", "Сессия прервана"),
  project("project-unavailable", "Service unavailable", "Сервис недоступен"),
  project("project-error", "Inspection failed", "Сбой проверки"),
  editor("config-checked", "Validated configuration", "YAML проверен"),
  editor("config-file", "YAML file", "Файл YAML"),
  editor("config-file-wait", "Reading a file", "Чтение файла"),
  editor("config-file-size", "File too large", "Большой файл"),
  editor("config-file-encoding", "File encoding", "Кодировка файла"),
  editor("config-file-failure", "Unreadable file", "Ошибка чтения"),
  editor("config-template", "YAML template", "Шаблон YAML"),
  editor("config-template-wait", "Loading template", "Загрузка шаблона"),
  editor("config-template-failure", "Template error", "Ошибка шаблона"),
  editor("config-blank", "Empty YAML", "Пустой YAML"),
  editor("config-wait", "Validating YAML", "Проверка YAML"),
  editor("config-diagnostics", "YAML diagnostics", "Ошибки YAML"),
  editor("config-discovery", "Configured targets", "Объекты из YAML"),
  editor("config-conflict", "Target mismatch", "Объект изменился"),
  editor("config-ambiguous", "Target excluded", "Объект исключён"),
  editor("config-selection", "Selection error", "Ошибка выбора"),
  editor("config-language", "Target language", "Язык объекта"),
  editor("config-policy", "Configuration denied", "Запрет политики"),
  editor("config-request", "Request rejected", "Запрос отклонён"),
  editor("config-stale", "Stale configuration", "Данные устарели"),
  editor("config-expired", "Configuration session lost", "Сессия истекла"),
  editor("config-unavailable", "Validation unavailable", "Проверка недоступна"),
  editor("config-failure", "Validation failed", "Сбой валидации"),
  editor("config-file-blank", "Empty file", "Пустой файл"),
  editor(
    "config-unresolved",
    "Ambiguous configuration",
    "Неоднозначный объект",
  ),
  editor("config-size", "Long document", "Длинный документ"),
  entry(1, "mixed", "Incomplete report", "Неполный отчёт", { report: mixed }),
  entry(2, "complete", "Complete report", "Полный отчёт", { report: complete }),
  entry(16, "blocked", "No escapes", "Все заблокированы", { report: blocked }),
  entry(3, "partial", "Partial cancellation", "Частичный отчёт", {
    report: partial,
  }),
  entry(4, "empty", "Empty summaries", "Пустые сводки", { report: empty }),
  entry(5, "categories", "Multiple categories", "Несколько категорий", {
    report: split,
  }),
  entry(6, "baseline", "Failed baseline", "Сбой базовой проверки", {
    state: "BASELINE_FAILED",
    baseline: failedBaseline,
  }),
  entry(7, "stopped", "Baseline report", "Отчёт о сбое", { report: stopped }),
  entry(8, "failed", "Failed run", "Ошибка оценки", { state: "FAILED" }),
  entry(9, "timeout", "Timeout", "Таймаут", {
    state: "TIMEOUT",
    baseline: mixed.baseline,
  }),
  entry(10, "cancelled", "Cancelled run", "Оценка отменена", {
    state: "CANCELLED",
  }),
  entry(11, "loading", "Loading", "Загрузка"),
  entry(12, "pending", "Report pending", "Ожидание отчёта", {
    state: "RUNNING",
  }),
  entry(13, "expired", "Expired session", "Сессия истекла"),
  entry(14, "missing", "Missing report", "Отчёт не найден"),
  entry(15, "failure", "Read error", "Ошибка чтения"),
  entry(17, "sparse", "Sparse gates", "Неполная матрица", { report: sparse }),
  entry(18, "wide", "Many gates", "Много проверок", { report: wide }),
  entry(19, "ungated", "No gate runs", "Нет запусков", { report: ungated }),
  entry(20, "unstarted", "No scenarios", "Нет сценариев", {
    report: unstarted,
  }),
  entry(21, "unresolved", "Unresolved evidence", "Неясный источник", {
    report: unresolved,
  }),
  entry(22, "download-wait", "JSON · waiting", "JSON · ожидание", {
    report: mixed,
  }),
  entry(23, "download-changed", "JSON · changed", "JSON · изменён", {
    report: mixed,
  }),
  entry(24, "download-denied", "JSON · access lost", "JSON · нет доступа", {
    report: mixed,
  }),
  entry(25, "download-retry", "JSON · retry", "JSON · повтор", {
    report: mixed,
  }),
  { key: "demo", path: paths.demo, en: "Demo Report", ru: "Демо-отчёт" },
];

export function validateCases(
  items: Case[],
  routes: readonly string[] = Object.values(paths),
) {
  const keys = new Set<string>();
  const destinations = new Set<string>();
  for (const { key, path, en, ru, id, report, setup } of resolveEditors(
    items,
  )) {
    if (
      !key ||
      !en.trim() ||
      !ru.trim() ||
      keys.has(key) ||
      destinations.has(path)
    )
      throw new Error("Invalid preview case");
    if (setup) {
      if (
        id ||
        report ||
        path !== `${paths.assessment}?case=${key}` ||
        !/^[a-z-]+$/.test(key) ||
        matches("Source", setup.source) === (key === "project-invalid") ||
        !matches("Capabilities", setup.capabilities) ||
        (setup.inspection && !matches("Inspection", setup.inspection))
      )
        throw Error("Invalid setup fixture");
    } else if (
      id
        ? !matches("Id", id) || path !== paths.report.replace(":id", id)
        : path.includes(":") || !routes.includes(path)
    )
      throw new Error("Invalid destination");
    if (report && (!matches("Report", report) || report.assessment_id !== id))
      throw new Error("Invalid sample report");
    keys.add(key);
    destinations.add(path);
  }
  for (const route of routes) {
    if (!items.some((c) => (c.id ? paths.report : c.path) === route))
      throw new Error("Uncovered route");
  }
}
