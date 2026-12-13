import { useCallback, useLayoutEffect, useRef, useState } from "react";
import { ApiFailure } from "../shared/api/client";
import type { Wire } from "../shared/api/validate";
import { problem, readDocument } from "./document";
import {
  type InspectedProject,
  type ProjectInput,
  setupApi,
} from "./useInspection";

type Target = Wire["Target"];
export type ConfigurationProps = {
  project: InspectedProject;
  url: string;
  input: ProjectInput;
  expire: () => void;
  stale: () => void;
};
type Operation = "file" | "template" | "validate";
const pending = {
  file: "configReading",
  template: "configLoading",
  validate: "configChecking",
};
const failures = {
  file: "configReadError",
  template: "configTemplateError",
  validate: "configError",
};
const explanations: Partial<Record<ApiFailure["code"], string>> = {
  BAD_REQUEST: "configRejected",
  POLICY_DENIED: "configDenied",
  INVALID_CONFIG: "configInvalid",
  INVALID_SELECTION: "configSelection",
  AMBIGUOUS_TARGET: "configAmbiguous",
  UNSUPPORTED_LANGUAGE: "setupUnsupported",
  SERVICE_UNAVAILABLE: "setupUnavailable",
};

function eligible(
  targets: Target[],
  languages: string[],
  id: string,
  chosen?: Target,
) {
  const matches = targets.filter((t) => t.id === id);
  const candidate = matches[0];
  return (
    matches.length === 1 &&
    candidate &&
    languages.includes(candidate.language) &&
    (!chosen ||
      (id === chosen.id &&
        candidate.language === chosen.language &&
        candidate.path === chosen.path))
  );
}

export function useConfiguration({
  project,
  url,
  input,
  expire,
  stale,
}: ConfigurationProps) {
  const { inspection, languages, active } = project;
  const [chosen, setChosen] = useState<Target>();
  const [targets, setTargets] = useState(inspection.targets);
  const [explicit, setExplicit] = useState(!inspection.has_repository_config);
  const [yaml, setYaml] = useState("");
  const [status, setStatus] = useState("");
  const [diagnostics, setDiagnostics] = useState<Wire["Diagnostic"][]>([]);
  const task = useRef<AbortController | null>(null);
  const cancel = useCallback(() => {
    task.current?.abort();
    task.current = null;
  }, []);
  useLayoutEffect(() => cancel, [cancel]);

  function choose(target?: Target) {
    if (!active()) return;
    cancel();
    setStatus("");
    setDiagnostics([]);
    setChosen(target);
  }
  function change(nextSource: boolean, text = yaml, message = "") {
    if (!active()) return;
    cancel();
    setDiagnostics([]);
    setTargets(inspection.targets);
    setYaml(text);
    setExplicit(nextSource);
    if (chosen && !eligible(inspection.targets, languages, chosen.id, chosen)) {
      setChosen(undefined);
      setStatus("configReset");
    } else setStatus(message);
  }
  function accept({ targets, target_id }: Wire["Review"]) {
    if (target_id ? !eligible(targets, languages, target_id, chosen) : chosen) {
      setChosen(undefined);
      setStatus("configMismatch");
      return;
    }
    setTargets(targets);
    setStatus("configOK");
  }

  async function run(operation: Operation, file?: File) {
    if (task.current || !active()) return;
    const controller = new AbortController();
    task.current = controller;
    const { signal } = controller;
    const current = () => !signal.aborted && active();
    const client = setupApi(input.transport, signal);
    setStatus(pending[operation]);
    setDiagnostics([]);
    try {
      if (operation === "validate") {
        const issue = explicit && problem(yaml);
        if (issue) {
          setStatus(issue);
          return;
        }
        const result = await client.validate({
          url,
          revision: inspection.revision,
          config: explicit
            ? { source: "explicit", yaml }
            : { source: "repository" },
          ...(chosen && { target_id: chosen.id }),
        });
        if (current()) accept(result);
      } else {
        if (operation === "file" && !file) {
          file = await input.documentInput?.read(signal);
          if (!current()) return;
          if (!file) throw Error("Missing file");
        }
        const result = file
          ? await readDocument(file, signal)
          : await client.template();
        if (!current()) return;
        if ("error" in result) {
          setStatus(result.error);
          return;
        }
        const issue = problem(result.yaml);
        if (issue)
          setStatus(
            issue === "configSize" ? "configImportSize" : "configImportBlank",
          );
        else change(true, result.yaml, "configLoaded");
      }
    } catch (error) {
      if (!current()) return;
      if (error instanceof ApiFailure) {
        if (error.status === 401) {
          expire();
          return;
        }
        if (error.code === "STALE_SETUP") {
          stale();
          return;
        }
        setDiagnostics(error.diagnostics ?? []);
        setStatus(
          error.code === "AMBIGUOUS_TARGET" && !chosen
            ? "configUnresolved"
            : (explanations[error.code] ?? failures[operation]),
        );
      } else setStatus(failures[operation]);
    } finally {
      if (task.current === controller) task.current = null;
    }
  }
  return {
    yaml,
    explicit,
    chosen,
    targets,
    status,
    diagnostics,
    choose,
    change,
    run,
    busy: Object.values(pending).includes(status),
  };
}
