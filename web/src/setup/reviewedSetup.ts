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
  // Discovery can also return an ID. Keep only a complete explicit binding.
  const binding =
    setup.target_id &&
    assessment_id &&
    settings.gate_names.length &&
    settings.scenario_ids.length
      ? {
          setup: { ...setup, target_id: setup.target_id },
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
