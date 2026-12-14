import { expect, test } from "vitest";
import { matches } from "../shared/api/validate";
import { selectionFor } from "./selectionDraft";

const catalog = {
  categories: ["B", "A"],
  scenarios: [{ id: "X" }, { id: "Y" }],
};
test("inheritance is distinct from a profile with no active filters", () => {
  expect(selectionFor(undefined, catalog)).toBeUndefined();
  expect(
    selectionFor(
      { profile: "standard", include: { ids: [] }, exclude: {} },
      catalog,
    ),
  ).toEqual({ profile: "standard" });
  expect(selectionFor({ profile: "extended" }, catalog)).toEqual({
    profile: "extended",
  });
});
test("custom cannot submit just exclusions", () => {
  expect(
    selectionFor(
      { profile: "custom", exclude: { categories: ["A"] } },
      catalog,
    ),
  ).toBeNull();
  for (const include of [{ ids: ["X"] }, { categories: ["A"] }])
    expect(
      matches(
        "Selection",
        selectionFor({ profile: "custom", include }, catalog),
      ),
    ).toBe(true);
});
test("each filter keeps catalog order and allows overlap", () => {
  const value = selectionFor(
    {
      profile: "custom",
      include: { ids: ["Y", "X", "X"], categories: ["A", "B"] },
      exclude: { ids: ["X"], categories: ["B"] },
    },
    catalog,
  );
  expect(value).toEqual({
    profile: "custom",
    include: { ids: ["X", "Y"], categories: ["B", "A"] },
    exclude: { ids: ["X"], categories: ["B"] },
  });
  expect(matches("Selection", value)).toBe(true);
});
