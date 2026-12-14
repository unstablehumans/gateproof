import { matches, type Wire } from "../shared/api/validate";
export type Draft = {
  profile: Wire["Profile"];
  include?: Wire["Filters"];
  exclude?: Wire["Filters"];
};
type Options = { categories: string[]; scenarios: { id: string }[] };

export function selectionFor(
  draft: Draft | undefined,
  catalog: Options | undefined,
): Wire["Selection"] | null | undefined {
  if (!draft) return undefined;
  if (!catalog) return null;
  const selection: Draft = { profile: draft.profile };
  for (const action of ["include", "exclude"] as const) {
    const filter = draft[action];
    if (!filter) continue;
    const categories = catalog.categories.filter((c) =>
      filter.categories?.includes(c),
    );
    const ids = catalog.scenarios
      .map((s) => s.id)
      .filter((id) => filter.ids?.includes(id));
    if (categories.length || ids.length)
      selection[action] = {
        ...(categories.length && { categories }),
        ...(ids.length && { ids }),
      };
  }
  // Only the editable draft may be missing custom's required inclusion.
  return matches("Selection", selection) ? selection : null;
}
