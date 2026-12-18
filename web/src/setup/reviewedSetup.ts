import type { Wire } from "../shared/api/validate";

type Settings = Omit<Wire["Review"], "assessment_id">;
type Binding = Pick<
  Wire["Launch"],
  "assessment_id" | "setup" | "catalog_version"
>;
export type ReviewedSetup = {
  settings: Settings;
  revision: string;
  source: Wire["Config"]["source"];
  binding: Binding | undefined;
};

function sameMembers(a: string[] = [], b: string[] = []) {
  const expected = new Set(a);
  return (
    expected.size === new Set(b).size && b.every((value) => expected.has(value))
  );
}

export function consistent(request: Wire["Setup"], response: Wire["Review"]) {
  const { scenario_ids, gate_names, selection } = response;
  if (
    new Set(scenario_ids).size !== scenario_ids.length ||
    new Set(gate_names).size !== gate_names.length
  )
    return false;
  const override = request.selection;
  if (!override) return true;
  return (
    override.profile === selection.profile &&
    (["include", "exclude"] as const).every(
      (action) =>
        sameMembers(override[action]?.ids, selection[action]?.ids) &&
        sameMembers(
          override[action]?.categories,
          selection[action]?.categories,
        ),
    )
  );
}

export function agreesWithCatalog(
  catalog: Wire["Catalog"],
  settings: Settings,
) {
  const { selection } = settings;
  const ids = new Set(catalog.scenarios.map((s) => s.id));
  const categories = new Set(catalog.categories);
  return (
    catalog.catalog_version === settings.catalog_version &&
    catalog.profiles.includes(selection.profile) &&
    settings.scenario_ids.every((id) => ids.has(id)) &&
    [selection.include, selection.exclude].every(
      (filter) =>
        !filter?.categories?.some((c) => !categories.has(c)) &&
        !filter?.ids?.some((id) => !ids.has(id)),
    )
  );
}

// Call only after reconciling the user’s explicit target with the service.
export function reviewedSetup(
  setup: Wire["Setup"],
  response: Wire["Review"],
): ReviewedSetup {
  const { assessment_id, ...settings } = response;
  const { catalog_version } = settings;
  // Never synthesize a selector from a response.
  const binding =
    (setup.target_id || setup.target_path) &&
    assessment_id &&
    settings.gate_names.length &&
    settings.scenario_ids.length
      ? {
          setup,
          assessment_id,
          catalog_version,
        }
      : undefined;
  return {
    settings,
    revision: setup.revision,
    source: setup.config.source,
    binding,
  };
}

function relative(path: string) {
  return (
    path === "." ||
    path
      .split("/")
      .every(
        (part) =>
          part.length > 0 &&
          !/[. ]$|[\\:<>"|?*]/.test(part) &&
          !/\p{Cc}/u.test(part),
      )
  );
}

export function previewMatches(
  request: Wire["Setup"],
  response: Wire["Review"],
  languages: string[],
) {
  const {
    target_preview: preview,
    target_id,
    targets,
    allow_custom_targets: allowed,
    gate_names,
  } = response;
  if (allowed === undefined) return false;
  if (!request.target_path && !request.target_id)
    return !target_id && !preview && !response.assessment_id;
  if (
    !preview ||
    preview.target.id !== target_id ||
    !languages.includes(preview.target.language)
  )
    return false;
  const { target, project_root, manifest, gates } = preview;
  if (
    (target.language === "go" &&
      manifest !==
        (project_root === "." ? "go.mod" : `${project_root}/go.mod`)) ||
    !relative(target.path) ||
    !relative(project_root) ||
    (project_root !== "." &&
      target.path !== project_root &&
      !target.path.startsWith(`${project_root}/`)) ||
    (manifest !== undefined &&
      (!relative(manifest) ||
        manifest === "." ||
        (manifest.split("/").slice(0, -1).join("/") || ".") !==
          project_root)) ||
    gates.length !== gate_names.length ||
    gates.some((g, i) => g.name !== gate_names[i] || !relative(g.directory))
  )
    return false;
  const sameID = targets.filter((t) => t.id === target_id);
  const exact = targets.filter((t) => t.path === target.path);
  if (request.target_path) {
    if (request.target_path !== target.path || exact.length > 1) return false;
    if (!exact.length)
      return (
        allowed &&
        !sameID.length &&
        target_id === `custom:${target.language}:${target.path}`
      );
  }
  return (
    sameID.length === 1 &&
    sameID[0]?.path === target.path &&
    sameID[0].language === target.language
  );
}
