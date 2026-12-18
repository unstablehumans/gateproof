import { useCallback, useLayoutEffect, useRef, useState } from "react";
import { ApiFailure } from "../shared/api/client";
import type { Wire } from "../shared/api/validate";
import { problem, readDocument } from "./document";
import {
  agreesWithCatalog,
  consistent,
  previewMatches,
  type ReviewedSetup,
  reviewedSetup,
} from "./reviewedSetup";
import { type Draft, selectionFor } from "./selectionDraft";
import { type InspectedProject, setupApi } from "./useInspection";

type Target = Wire["Target"];
export type ConfigurationProps = {
  project: InspectedProject;
  url: string;
  expire: () => void;
  stale: () => void;
};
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

function usable(catalog: Wire["Catalog"]) {
  const { categories, profiles, scenarios } = catalog;
  return (
    [categories, profiles, scenarios.map((s) => s.id)].every(
      (values) =>
        values.length > 0 && new Set<string>(values).size === values.length,
    ) && scenarios.every((s) => categories.includes(s.category))
  );
}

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
  expire,
  stale,
}: ConfigurationProps) {
  const { inspection, languages, active } = project;
  const [review, setReview] = useState<ReviewedSetup>();
  const [obsolete, setObsolete] = useState(false);
  const [draft, setDraft] = useState<Draft>();
  const [catalog, setCatalog] = useState<Wire["Catalog"]>();
  const [catalogStatus, setCatalogStatus] = useState("");
  const [allowed, setAllowed] = useState(false);
  const [path, setPath] = useState("");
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

  function invalidate() {
    cancel();
    setReview(undefined);
    setCatalogStatus("");
    setStatus("");
    setDiagnostics([]);
  }

  function edit(next: Draft | undefined) {
    if (!active()) return;
    invalidate();
    if (!next) setObsolete(false);
    setDraft(next);
  }
  function choose(target?: Target) {
    if (!active()) return;
    invalidate();
    setChosen(target);
    setPath("");
  }
  function enterPath(value: string) {
    if (!active() || !allowed) return;
    invalidate();
    setChosen(undefined);
    setPath(value);
  }
  function change(nextSource: boolean, text = yaml, message = "") {
    if (!active()) return;
    invalidate();
    setAllowed(false);
    setPath("");
    setTargets(inspection.targets);
    setYaml(text);
    setExplicit(nextSource);
    if (chosen && !eligible(inspection.targets, languages, chosen.id, chosen)) {
      setChosen(undefined);
      setStatus("configReset");
    } else setStatus(message);
  }
  function conflict() {
    setCatalog(undefined);
    setCatalogStatus("");
    setObsolete(true);
    setStatus("");
    setReview(undefined);
  }
  function accept(setup: Wire["Setup"], response: Wire["Review"]) {
    const { targets, target_id } = response;
    if (
      !previewMatches(setup, response, languages) ||
      (chosen &&
        (!target_id || !eligible(targets, languages, target_id, chosen)))
    ) {
      setAllowed(false);
      setPath("");
      setChosen(undefined);
      setStatus("configMismatch");
      return;
    }
    if (catalog && !agreesWithCatalog(catalog, response)) {
      conflict();
      return;
    }
    if (!consistent(setup, response)) {
      setStatus("configError");
      return;
    }
    setObsolete(false);
    setReview(reviewedSetup(setup, response));
    setAllowed(response.allow_custom_targets === true);
    setTargets(targets);
    setStatus("configOK");
  }

  async function run(
    ...[operation, file]:
      | ["file", File]
      | ["template"]
      | ["validate"]
      | ["catalog"]
  ) {
    if (task.current || !active()) return;
    const controller = new AbortController();
    task.current = controller;
    const { signal } = controller;
    const current = () => !signal.aborted && active();
    const client = setupApi(signal);
    try {
      if (operation === "catalog") {
        setCatalogStatus("loadingCatalog");
        const result = await client.catalog();
        if (!current()) return;
        if (!usable(result)) {
          setCatalogStatus("catalogError");
          return;
        }
        if (review && !agreesWithCatalog(result, review.settings)) {
          conflict();
          return;
        }
        if (obsolete) {
          setDraft(undefined);
          setReview(undefined);
          setObsolete(false);
          setStatus("");
          setDiagnostics([]);
        }
        setCatalog(result);
        setCatalogStatus("");
        return;
      }
      if (operation === "validate" && obsolete && draft) return;
      setStatus(pending[operation]);
      setDiagnostics([]);
      if (operation === "validate") {
        setReview(undefined);
        const issue = explicit && problem(yaml);
        if (issue) {
          setStatus(issue);
          return;
        }
        const selection = selectionFor(draft, catalog);
        if (selection === null) {
          setStatus("selectionMissing");
          return;
        }
        const setup: Wire["Setup"] = {
          ...(selection && { selection }),
          url,
          revision: inspection.revision,
          config: explicit
            ? { source: "explicit", yaml }
            : { source: "repository" },
          target_preview: true,
          ...(path && { target_path: path }),
          ...(chosen && { target_id: chosen.id }),
        };
        const result = await client.validate(setup);
        if (current()) accept(setup, result);
      } else {
        const result =
          operation === "file"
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
      if (error instanceof ApiFailure && error.status === 401) {
        expire();
        return;
      }
      if (error instanceof ApiFailure && error.code === "STALE_SETUP") {
        stale();
        return;
      }
      if (operation === "catalog") {
        setCatalogStatus(
          error instanceof ApiFailure && error.code === "SERVICE_UNAVAILABLE"
            ? "setupUnavailable"
            : "catalogError",
        );
        return;
      }
      if (error instanceof ApiFailure) {
        setDiagnostics(error.diagnostics ?? []);
        if (error.code === "INVALID_SELECTION" && draft) {
          setStatus("selectionRejected");
          return;
        }
        if (path && error.code === "AMBIGUOUS_TARGET") {
          setStatus("pathInvalid");
          return;
        }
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
    allowed,
    path,
    enterPath,
    targets,
    status,
    diagnostics,
    choose,
    change,
    run,
    catalog,
    catalogStatus,
    obsolete,
    review,
    draft,
    edit,
    busy:
      catalogStatus === "loadingCatalog" ||
      Object.values(pending).includes(status),
  };
}
