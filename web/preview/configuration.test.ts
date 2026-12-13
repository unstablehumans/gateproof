// @vitest-environment node
import { afterEach, expect, test, vi } from "vitest";
import { createApi } from "../src/shared/api/client";
import { cases } from "./cases";
import { localSetup } from "./setup";

afterEach(() => vi.unstubAllGlobals());
test("configuration transport accepts only the current synthetic project, revision, inputs and targets", async () => {
  vi.stubGlobal("location", new URL("https://pages.example.test/gateproof/"));
  const item = cases.find((c) => c.key === "project");
  if (!item?.setup?.inspection) throw Error("Missing sample");
  const api = createApi((r) =>
    localSetup(item, r, new AbortController().signal),
  );
  const { inspection, source } = item.setup;
  const defaults = {
    url: source.url,
    revision: inspection.revision,
    config: { source: "repository" as const },
  };
  const starter = await api.template();
  expect(starter.yaml).toBe("version: 1\n");
  expect(
    (await api.validate({ ...defaults, target_id: "worker" })).target_id,
  ).toBe("worker");
  expect(
    await api.validate({
      ...defaults,
      config: { source: "explicit", yaml: starter.yaml },
    }),
  ).toMatchObject({ gate_names: [] });
  for (const patch of [
    { url: "https://other.example.test/x" },
    { revision: "a".repeat(40) },
    { target_id: "foreign" },
    { selection: { profile: "standard" as const } },
    { config: { source: "explicit" as const, yaml: "version: private" } },
  ]) {
    await expect(api.validate({ ...defaults, ...patch })).rejects.toMatchObject(
      { code: "TRANSPORT_ERROR" },
    );
  }
});
