import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { App } from "../app/App";
import type { Wire } from "../shared/api/validate";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.useRealTimers();
  history.replaceState(null, "", "/");
  localStorage.clear();
});
function deferred() {
  let resolve!: (value: unknown) => void;
  const promise = new Promise<unknown>((done) => {
    resolve = done;
  });
  return { promise, resolve };
}
const url = "https://repo.test/source";
const revision = "ab".repeat(20);
const target = { id: "api", language: "go", path: "services/api" };
const limits = { timeout_ns: 10500000000, output_bytes: 4096 };
const localized = { en: "Optional check", ru: "Дополнительная проверка" };
const entry = {
  id: "OPT-001",
  category: "OPT",
  languages: ["future"],
  description: localized,
  version: "2",
  optional: true,
  severity: "critical",
  recommendations: localized,
  applicability: { en: "Needs a module", ru: "Нужен модуль" },
} as const;
const catalog: Wire["Catalog"] = {
  catalog_version: "catalog-7",
  profiles: ["standard", "extended", "custom"],
  categories: ["REL", "OPT"],
  scenarios: [
    {
      ...entry,
      languages: ["go"],
      id: "REL-001",
      category: "REL",
      optional: false,
      description: { en: "<img src='/probe'>", ru: "<br>" },
    },
    { ...entry, languages: ["future"], cwe: "CWE-7" },
  ],
};
const review: Wire["Review"] = {
  targets: [target],
  target_id: "api",
  limits,
  gate_names: ["vet", "unit"],
  scenario_ids: ["REL-001"],
  catalog_version: "catalog-7",
  selection: { profile: "standard" },
  assessment_id: "deca0001-4123-4fdb-8f6e-0123456789ab",
};
const load = "Load catalog";
const validate = "Validate configuration";
const button = (name: string | RegExp) => screen.getByRole("button", { name });
const click = (name: string | RegExp) => fireEvent.click(button(name));
const service = () =>
  Response.json({ code: "SERVICE_UNAVAILABLE" }, { status: 503 });

async function open() {
  const replies: unknown[] = [
    { expires_at: new Date(Date.now() + 60_000).toISOString() },
    { languages: ["go"], adapters: [], limits },
    { revision, has_repository_config: true, targets: [target] },
  ];
  const calls: Request[] = [];
  vi.stubGlobal("fetch", async (r: Request, init?: RequestInit) => {
    calls.push(new Request(r, init));
    const reply = await replies.shift();
    if (reply instanceof Error) throw reply;
    return reply instanceof Response ? reply : Response.json(reply);
  });
  history.replaceState(null, "", "#/assessment");
  render(<App />);
  click("Set up project");
  const source = screen.getByLabelText<HTMLTextAreaElement>("Git URL");
  fireEvent.change(source, { target: { value: url } });
  async function send(name: string | RegExp, reply?: unknown) {
    if (reply !== undefined) replies.push(reply);
    await act(async () => {
      click(name);
    });
  }
  await send("Inspect project");
  return { replies, calls, source, send };
}

test("catalog loads once on demand and shows every category and unfamiliar implementation literally", async () => {
  const { calls, replies } = await open();
  expect(calls).toHaveLength(3);
  const held = deferred();
  replies.push(held.promise);
  click(load);
  click(load);
  expect(screen.getByText("Loading catalog…")).toBeTruthy();
  expect(calls).toHaveLength(4);
  expect(calls[3]?.url).toBe(`${location.origin}/api/v1/scenarios`);
  expect(calls[3]?.method).toBe("GET");
  expect(calls[3]?.body).toBeNull();
  await act(async () => held.resolve(catalog));
  for (const label of [
    "catalog-7",
    "REL",
    "OPT",
    "OPT-001",
    "REL-001",
    "future",
    "critical",
    "CWE-7",
    "Optional check",
    "Needs a module",
    "<img src='/probe'>",
  ])
    expect(screen.getAllByText(label).length).toBeGreaterThan(0);
  expect(document.querySelector("img")).toBeNull();
  click(/Russian/);
  expect(screen.getByText("Дополнительная проверка")).toBeTruthy();
  expect(screen.getAllByText("Нужен модуль")).toHaveLength(2);
  expect(calls).toHaveLength(4);
});
test.each([
  {},
  { scenarios: [] },
  { profiles: [] },
  { categories: [] },
  { profiles: ["standard", "standard"] },
  { categories: ["REL", "OPT", "REL"] },
  { scenarios: [...catalog.scenarios, catalog.scenarios[0]] },
  { categories: ["REL"] },
])("unusable catalog %j can be retried", async (fields) => {
  const { send } = await open();
  await send(load, Object.keys(fields).length ? { ...catalog, ...fields } : {});
  expect(screen.getByText(/Could not load the catalog/)).toBeTruthy();
  await send(load, catalog);
  expect(screen.getByText("OPT-001")).toBeTruthy();
});
test("service and transport failures leave the editor and inherited validation usable", async () => {
  const { send, calls } = await open();
  click("Use my YAML");
  const yaml = screen.getByLabelText<HTMLTextAreaElement>("YAML document");
  fireEvent.change(yaml, { target: { value: "version: 1" } });
  await send(load, service());
  expect(screen.getByText(/Service unavailable/)).toBeTruthy();
  await send(load, new Error("private-marker"));
  expect(document.body.textContent).not.toContain("private-marker");
  expect(screen.getByText(/Could not load the catalog/)).toBeTruthy();
  expect(yaml.value).toBe("version: 1");
  await send(validate, review);
  expect(await calls.at(-1)?.json()).toEqual({
    url,
    revision,
    config: { source: "explicit", yaml: "version: 1" },
  });
  expect(screen.getByText("Configuration validated.")).toBeTruthy();
});
const profile = (name: string) =>
  screen.getByRole<HTMLInputElement>("radio", { name });
const check = (name: string) =>
  screen.getByRole<HTMLInputElement>("checkbox", { name });
const select = (name: string) => fireEvent.click(profile(name));
const toggle = (name: string) => fireEvent.click(check(name));
const include = "Include scenario OPT-001";
const exclude = "Exclude category REL";
const chooseTarget = () =>
  fireEvent.click(screen.getByRole("radio", { name: /^api/ }));
test("profile changes retain the override while reset returns to inherited validation", async () => {
  const { calls, send } = await open();
  await send(load, catalog);
  expect(profile("Use configuration").checked).toBe(true);
  select("custom");
  toggle(include);
  toggle(exclude);
  select("extended");
  chooseTarget();
  click("Use my YAML");
  click("Repository file");
  expect(profile("extended").checked).toBe(true);
  expect(check(include).checked).toBe(true);
  expect(check(exclude).checked).toBe(true);
  expect(calls).toHaveLength(4);
  const selection = {
    profile: "extended",
    include: { ids: ["OPT-001"] },
    exclude: { categories: ["REL"] },
  };
  await send(validate, { ...review, selection, scenario_ids: ["OPT-001"] });
  expect(await calls[4]?.json()).toEqual({
    url,
    revision,
    config: { source: "repository" },
    target_id: "api",
    selection,
  });
  select("Use configuration");
  await send(validate, review);
  expect(await calls[5]?.json()).not.toHaveProperty("selection");
  select("standard");
  expect(check(include).checked).toBe(false);
  expect(check(exclude).checked).toBe(false);
});
test("custom requires an inclusion and allows correction after service rejection", async () => {
  const { calls, send } = await open();
  await send(load, catalog);
  select("custom");
  toggle(exclude);
  click(validate);
  expect(calls).toHaveLength(4);
  expect(screen.getByText(/Include at least one/)).toBeTruthy();
  toggle("Include category REL");
  for (const diagnostics of [
    undefined,
    [{ field: "selection", reason: "INVALID" }],
  ]) {
    await send(
      validate,
      Response.json(
        { code: "INVALID_SELECTION", diagnostics },
        { status: 422 },
      ),
    );
    expect(screen.getByText(/Adjust the filters/)).toBeTruthy();
    expect(check(exclude).checked).toBe(true);
  }
  toggle(exclude);
  await send(validate, {
    ...review,
    selection: { profile: "custom", include: { categories: ["REL"] } },
  });
  expect(screen.getByText("Configuration validated.")).toBeTruthy();
  expect(calls).toHaveLength(7);
});
