import { matches, type Wire } from "../src/shared/api/validate.ts";
import type { Case } from "./cases";

// Editor cases share one inspected project in the static artifact.
export function resolveEditors(items: Case[]) {
  const setup = items.find((c) => c.key === "project")?.setup;
  if (!setup?.inspection) throw Error("Missing shared project");
  return items.map((item) =>
    item.key.startsWith("config-") ? { ...item, setup } : item,
  );
}
export function sampleEdit(key: string) {
  return key === "config-size"
    ? `version: 1\n${"# example\n".repeat(105000)}`
    : "version: 1\nlimits:\n  timeout: 1h\n";
}
const starter = "version: 1\n";
const candidate = { id: "module", language: "go", path: "services/new-module" };
function sample(key: string) {
  if (key === "config-diagnostics")
    return "version: invalid\nlimits:\n  timeout: 0s\n";
  if (key === "config-discovery")
    return "version: 1\ntargets:\n  - id: module\n    language: go\n    path: services/new-module\n";
  return "version: 1\nlimits:\n  timeout: 1h\n";
}
function wait<T>(signal: AbortSignal) {
  signal.throwIfAborted();
  return new Promise<T>((_, reject) =>
    signal.addEventListener("abort", () => reject(signal.reason), {
      once: true,
    }),
  );
}

export async function sampleFile(key: string, signal: AbortSignal) {
  if (key === "config-file-wait") return wait<File>(signal);
  if (key === "config-file-failure") throw Error("Unavailable");
  if (key === "config-file-blank") return new File([], "sample.yaml");
  const data =
    key === "config-file-size"
      ? new Uint8Array(1048577)
      : key === "config-file-encoding"
        ? new Uint8Array([0xff])
        : sample(key);
  return new File([data], "sample.yaml");
}

export async function configurationResponse(
  item: Case,
  request: Request,
  signal: AbortSignal,
) {
  const { key, setup } = item;
  if (!setup?.inspection) throw Error("Missing inspection");
  if (request.method === "GET") {
    if (key === "config-template-wait") return wait<Response>(signal);
    if (key === "config-template-failure") throw Error("Unavailable");
    return Response.json({ yaml: starter });
  }
  const body: unknown = await request.json();
  signal.throwIfAborted();
  if (
    !matches("Setup", body) ||
    body.url !== setup.source.url ||
    body.revision !== setup.inspection.revision ||
    body.selection
  )
    throw Error("Unexpected setup");
  const { config, target_id } = body;
  const supplied = config.source === "explicit" && config.yaml === sample(key);
  if (
    config.source === "repository"
      ? !setup.inspection.has_repository_config
      : !supplied &&
        config.yaml !== starter &&
        config.yaml !== sampleEdit("project")
  )
    throw Error("Unexpected document");
  const targets =
    supplied && key === "config-discovery"
      ? [candidate]
      : setup.inspection.targets;

  const fail = (status: number, code: Wire["ApiError"]["code"]) =>
    Response.json({ code }, { status });
  if (target_id && !targets.some((t) => t.id === target_id)) {
    if (setup.inspection.targets.some((t) => t.id === target_id))
      return fail(422, "AMBIGUOUS_TARGET");
    throw Error("Unexpected target");
  }
  switch (key) {
    case "config-unresolved":
      if (!target_id) return fail(422, "AMBIGUOUS_TARGET");
      break;
    case "config-wait":
      return wait<Response>(signal);
    case "config-diagnostics":
      if (supplied)
        return Response.json(
          {
            code: "INVALID_CONFIG",
            diagnostics: [
              { field: "config", reason: "INVALID", line: 1, column: 10 },
              { field: "limits", reason: "OUT_OF_RANGE", line: 3 },
            ],
          },
          { status: 422 },
        );
      break;
    case "config-ambiguous":
      if (target_id === "worker") return fail(422, "AMBIGUOUS_TARGET");
      break;
    case "config-selection":
      return fail(422, "INVALID_SELECTION");
    case "config-language":
      return fail(422, "UNSUPPORTED_LANGUAGE");
    case "config-policy":
      return fail(403, "POLICY_DENIED");
    case "config-request":
      return fail(400, "BAD_REQUEST");
    case "config-stale":
      return fail(409, "STALE_SETUP");
    case "config-expired":
      return fail(401, "SESSION_UNAVAILABLE");
    case "config-unavailable":
      return fail(503, "SERVICE_UNAVAILABLE");
    case "config-failure":
      throw Error("Unavailable");
  }
  const review: Wire["Review"] = {
    targets:
      key === "config-ambiguous"
        ? targets.filter((t) => t.id !== "worker")
        : targets,
    ...(target_id && {
      target_id:
        key === "config-conflict" && target_id === "worker" ? "api" : target_id,
    }),
    selection: { profile: "standard" },
    scenario_ids: ["REL-001", "REL-002"],
    gate_names: config.source === "repository" ? ["vet", "unit"] : [],
    limits: setup.capabilities.limits,
    catalog_version: "sample-1",
  };
  return Response.json(review);
}

export function editorSteps(key: string, ru: boolean) {
  const steps = [ru ? "Проверить проект" : "Inspect project"];
  if (
    key.startsWith("config-file") ||
    key.startsWith("config-template") ||
    [
      "config-size",
      "config-blank",
      "config-diagnostics",
      "config-discovery",
    ].includes(key)
  ) {
    steps.push(ru ? "Свой YAML" : "Use my YAML");
    if (key.startsWith("config-template"))
      steps.push(ru ? "Загрузить шаблон" : "Load template");
    else if (key === "config-size")
      steps.push(ru ? "Изменить пример" : "Apply sample edit");
    else if (key !== "config-blank")
      steps.push(ru ? "Загрузить файл" : "Load file");
  }
  if (["config-ambiguous", "config-conflict"].includes(key))
    steps.push("worker");
  if (!key.startsWith("config-file") && !key.startsWith("config-template"))
    steps.push(ru ? "Проверить конфигурацию" : "Validate configuration");
  const reset =
    key === "config-expired"
      ? ru
        ? ". Для сброса обновите страницу."
        : ". Reload to reset."
      : "";
  return (
    (ru ? "Только примеры. " : "Samples only. ") + steps.join(" → ") + reset
  );
}
