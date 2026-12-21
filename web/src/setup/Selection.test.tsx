import {
  act,
  cleanup,
  fireEvent,
  render,
  renderHook,
  screen,
} from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { App } from "../app/App";
import type { Wire } from "../shared/api/validate";
import { useConfiguration } from "./useConfiguration";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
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
const limits = {
  timeout_ns: 10500000000,
  output_bytes: 4096,
  scenario_concurrency: 4,
};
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
function context(names: string[]) {
  return {
    target,
    project_root: ".",
    manifest: "go.mod",
    gates: names.map((name) => ({ name, directory: target.path })),
  };
}
const review: Wire["Review"] = {
  allow_custom_targets: true,
  targets: [target],
  target_id: "api",
  limits,
  gate_names: ["vet", "unit"],
  target_preview: context(["vet", "unit"]),
  scenario_ids: ["REL-001"],
  catalog_version: "catalog-7",
  selection: { profile: "standard" },
  assessment_id: "deca0001-4123-4fdb-8f6e-0123456789ab",
};
const discovery = {
  ...review,
  target_id: undefined,
  target_preview: undefined,
  assessment_id: undefined,
  gate_names: [],
};
const load = "Load catalog";
const validate = "Validate configuration";
const button = (name: string | RegExp) => screen.getByRole("button", { name });
const click = (name: string | RegExp) => fireEvent.click(button(name));
const service = () =>
  Response.json({ code: "SERVICE_UNAVAILABLE" }, { status: 503 });

async function open() {
  const expires_at = new Date(Date.now() + 60_000).toISOString();
  const replies: unknown[] = [
    { setup_expires_at: expires_at },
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
  return { replies, calls, source, send, expires_at };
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
  await send(validate, discovery);
  expect(await calls.at(-1)?.json()).toEqual({
    target_preview: true,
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
    target_preview: true,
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
    ...discovery,
    selection: { profile: "custom", include: { categories: ["REL"] } },
  });
  expect(screen.getByText("Configuration validated.")).toBeTruthy();
  expect(calls).toHaveLength(7);
});
const summary = () =>
  screen.queryByRole("region", { name: "Effective settings" });
const reload = /Reload catalog/;
test("inherited review preserves service settings, order and units without exposing the binding", async () => {
  const { calls, send } = await open();
  chooseTarget();
  await send(validate, {
    ...review,
    gate_names: ["<img src='/probe'>", "unit"],
    target_preview: context(["<img src='/probe'>", "unit"]),
    selection: {
      profile: "extended",
      include: { categories: ["REL"] },
      exclude: { ids: ["REL-001"] },
    },
    scenario_ids: ["OPT-001", "REL-002"],
  });
  const text = summary()?.textContent;
  for (const part of [
    revision,
    "Repository file",
    "api",
    "go",
    "services/api",
    "catalog-7",
    "extended",
    "REL",
    "REL-001",
    "<img src='/probe'>",
    "unit",
    "10.5 s",
    "10500000000 ns",
    "4096 bytes",
  ])
    expect(text).toContain(part);
  expect(text).toMatch(/Scenarios.*2.*OPT-001.*REL-002/);
  expect(document.querySelector("img")).toBeNull();
  expect(document.body.innerHTML).not.toContain(review.assessment_id);
  expect(calls).toHaveLength(4);
  expect(
    JSON.stringify([
      location.href,
      history.state,
      localStorage,
      sessionStorage,
    ]),
  ).not.toContain("OPT-001");
});
test("discovery cannot confirm a target even with a prospective id", async () => {
  const { send } = await open();
  await send(validate, review);
  expect(summary()).toBeNull();
  await send(validate, discovery);
  expect(summary()?.textContent).toContain("Choose a target");
  chooseTarget();
  expect(summary()).toBeNull();
  await send(validate, { ...review, target_id: "other" });
  expect(summary()).toBeNull();
  expect(screen.getByText(/Target mismatch/)).toBeTruthy();
});
test.each([
  { gate_names: [], target_preview: context([]) },
  { scenario_ids: [] },
  { assessment_id: undefined },
])("incomplete setup %j retains effective settings", async (fields) => {
  const { send } = await open();
  chooseTarget();
  await send(validate, { ...review, ...fields });
  expect(summary()?.textContent).toContain("Review incomplete");
  expect(summary()?.textContent).toContain("4096 bytes");
});
test.each([
  { gate_names: ["same", "same"], target_preview: context(["same", "same"]) },
  { scenario_ids: ["REL-001", "REL-001"] },
  { selection: { profile: "extended" } },
  { selection: { profile: "standard", exclude: { categories: ["REL"] } } },
])(
  "inconsistent validation %j cannot leave a previous result visible",
  async (fields) => {
    const { send } = await open();
    await send(load, catalog);
    select("standard");
    chooseTarget();
    await send(validate, review);
    expect(summary()).toBeTruthy();
    await send(validate, { ...review, ...fields });
    expect(summary()).toBeNull();
    expect(screen.getByText(/Could not validate/)).toBeTruthy();
    expect(profile("standard").checked).toBe(true);
  },
);
test("equivalent filter sets can be reordered without recomputing the effective IDs", async () => {
  const { send } = await open();
  await send(load, catalog);
  select("custom");
  toggle(include);
  toggle("Include scenario REL-001");
  await send(validate, {
    ...discovery,
    selection: {
      profile: "custom",
      include: { ids: ["OPT-001", "REL-001"], categories: [] },
      exclude: {},
    },
  });
  expect(summary()?.textContent).toContain("REL-001");
});
for (const first of ["catalog", "review"])
  test.each([
    { catalog_version: "other" },
    { selection: { profile: "extended" } },
    { selection: { profile: "standard", include: { ids: ["unknown"] } } },
    {
      selection: { profile: "standard", exclude: { categories: ["unknown"] } },
    },
    { scenario_ids: ["unknown"] },
  ])(`conflict when ${first} arrives first %j`, async (fields) => {
    const { send } = await open();
    const limited = { ...catalog, profiles: ["standard"] };
    if (first === "catalog") await send(load, limited);
    await send(validate, { ...discovery, ...fields });
    if (first === "review") await send(load, limited);
    expect(summary()).toBeNull();
    expect(screen.getByText(/Catalog mismatch/)).toBeTruthy();
    await send(reload, catalog);
    expect(summary()).toBeNull();
    await send(validate, discovery);
    expect(summary()).toBeTruthy();
  });
test.each(["reload", "reset"])(
  "conflict blocks obsolete overrides through failed reload until explicit %s",
  async (action) => {
    const { calls, send } = await open();
    await send(load, catalog);
    select("standard");
    await send(validate, { ...discovery, catalog_version: "later" });
    await send(/Reload catalog and clear/, service());
    click(validate);
    expect(calls).toHaveLength(6);
    if (action === "reload") await send(reload, catalog);
    else click("Use configuration");
    await send(validate, discovery);
    expect(await calls.at(-1)?.json()).not.toHaveProperty("selection");
    expect(summary()).toBeTruthy();
  },
);
test("changes cancel older requests without disturbing current results", async () => {
  const { replies, send, calls } = await open();
  const read = deferred();
  replies.push(read.promise);
  click(load);
  chooseTarget();
  await send(load, catalog);
  await act(async () => read.resolve(new Response(null, { status: 401 })));
  select("standard");
  await send(validate, review);
  expect(summary()).toBeTruthy();
  const pending = deferred();
  replies.push(pending.promise);
  click(validate);
  expect(summary()).toBeNull();
  toggle(include);
  toggle(include);
  await send(validate, review);
  await act(async () => pending.resolve(new Response(null, { status: 401 })));
  expect(summary()).toBeTruthy();
  expect(calls[3]?.signal.aborted).toBe(true);
  select("extended");
  expect(summary()).toBeNull();
});
test("catalog access loss clears a reviewed project before reading a stalled body", async () => {
  const { send, source, calls } = await open();
  chooseTarget();
  await send(validate, review);
  expect(summary()).toBeTruthy();
  const cancel = vi.fn();
  await send(
    load,
    new Response(new ReadableStream({ cancel }), { status: 401 }),
  );
  expect(source.value).toBe("");
  expect(summary()).toBeNull();
  expect(cancel).toHaveBeenCalledOnce();
  expect(calls).toHaveLength(5);
});
test("a hidden tab discards selection and review at the original session deadline", async () => {
  vi.useFakeTimers({ toFake: ["Date"] });
  const { send, source } = await open();
  await send(load, catalog);
  chooseTarget();
  select("standard");
  await send(validate, review);
  expect(summary()).toBeTruthy();
  vi.setSystemTime(Date.now() + 61000);
  fireEvent(document, new Event("visibilitychange"));
  expect(source.value).toBe("");
  expect(summary()).toBeNull();
  expect(screen.queryByText("OPT-001")).toBeNull();
});
test("editing filters cancels pending template replacement and invalidates the effective settings", async () => {
  const { send, replies } = await open();
  await send(load, catalog);
  click("Use my YAML");
  const yaml = screen.getByLabelText<HTMLTextAreaElement>("YAML document");
  fireEvent.change(yaml, { target: { value: "version: 1" } });
  select("standard");
  await send(validate, discovery);
  expect(summary()).toBeTruthy();
  const held = deferred();
  vi.spyOn(window, "confirm").mockReturnValueOnce(true);
  replies.push(held.promise);
  click("Load template");
  toggle(include);
  await act(async () => held.resolve({ yaml: "version: 2" }));
  expect(yaml.value).toBe("version: 1");
  expect(summary()).toBeNull();
});
test("only a confirmed, complete review binds the original setup, version and private id", async () => {
  const replies: unknown[] = [
    review,
    { ...review, gate_names: [], target_preview: context([]) },
    catalog,
    review,
  ];
  vi.stubGlobal("fetch", async () => Response.json(replies.shift()));
  const { result } = renderHook(() =>
    useConfiguration({
      url,
      project: {
        deadline: Date.now() + 60_000,
        active: () => true,
        languages: ["go"],
        inspection: {
          revision,
          targets: [target],
          has_repository_config: true,
        },
      },
      expire: vi.fn(),
      stale: vi.fn(),
    }),
  );
  const validateNow = () => act(async () => result.current.run("validate"));
  await validateNow();
  expect(result.current.review?.binding).toBeUndefined();
  expect(JSON.stringify(result.current)).not.toContain(review.assessment_id);
  act(() => result.current.choose(target));
  await validateNow();
  expect(result.current.review?.binding).toBeUndefined();
  await act(async () => result.current.run("catalog"));
  act(() => result.current.edit({ profile: "standard" }));
  act(() => result.current.change(true, "version: 1\r\n"));
  await validateNow();
  expect(result.current.review?.binding).toEqual({
    setup: {
      target_preview: true,
      url,
      revision,
      config: { source: "explicit", yaml: "version: 1\r\n" },
      target_id: "api",
      selection: { profile: "standard" },
    },
    assessment_id: review.assessment_id,
    catalog_version: "catalog-7",
  });
  act(() => result.current.change(true, "version: 1\n"));
  expect(result.current.review).toBeUndefined();
});
test("the largest v1 limit retains every digit in seconds", async () => {
  const { send } = await open();
  await send(validate, {
    ...discovery,
    limits: { ...limits, timeout_ns: Number.MAX_SAFE_INTEGER },
  });
  expect(summary()?.textContent).toContain("9,007,199.254740991 s");
});
test("a keyboard reset after conflict restores focus and clears obsolete feedback", async () => {
  const { send } = await open();
  await send(load, catalog);
  select("standard");
  await send(validate, { ...discovery, catalog_version: "later" });
  button("Use configuration").focus();
  click("Use configuration");
  expect(document.activeElement).toBe(button(validate));
  await send(validate, discovery);
  expect(summary()).toBeTruthy();
  expect(screen.queryByText(/Catalog mismatch/)).toBeNull();
});
test.each(["stale", "ref", "reinspect", "pagehide", "back"])(
  "discard a reviewed selection on %s",
  async (mode) => {
    const { send, replies, source } = await open();
    await send(load, catalog);
    chooseTarget();
    select("standard");
    await send(validate, review);
    expect(summary()).toBeTruthy();
    if (mode === "stale") {
      await send(
        validate,
        Response.json({ code: "STALE_SETUP" }, { status: 409 }),
      );
      expect(source.value).toBe(url);
    } else if (mode === "ref")
      fireEvent.change(screen.getByRole("textbox", { name: /Git ref/ }), {
        target: { value: "another" },
      });
    else if (mode === "reinspect") {
      replies.push(
        { setup_expires_at: new Date(Date.now() + 60000).toISOString() },
        { languages: ["go"], adapters: [], limits },
        { revision, has_repository_config: true, targets: [target] },
      );
      await send("Inspect project");
    } else
      fireEvent(
        window,
        mode === "back" ? new PopStateEvent("popstate") : new Event("pagehide"),
      );
    expect(summary()).toBeNull();
    expect(screen.queryByText("OPT-001")).toBeNull();
  },
);
test("a comma in a gate, scenario or filter value never introduces an extra item", async () => {
  const { send } = await open();
  chooseTarget();
  await send(validate, {
    ...review,
    gate_names: ["vet, unit", "  spaced  name "],
    target_preview: context(["vet, unit", "  spaced  name "]),
    scenario_ids: ["A, B"],
    selection: {
      profile: "custom",
      include: { categories: ["A, B"], ids: ["C, D"] },
    },
  });
  const values = () =>
    Array.from(summary()?.querySelectorAll("li") ?? [], (li) => li.textContent);
  expect(values()).toEqual([
    "A, B",
    "C, D",
    "A, B",
    "vet, unit",
    "  spaced  name ",
  ]);
  await send(validate, {
    ...review,
    gate_names: ["vet", "unit"],
    target_preview: context(["vet", "unit"]),
  });
  expect(values()).toEqual(["REL-001", "vet", "unit"]);
});

const consent = "I trust this project and the execution environment.";
const start = "Launch assessment";
test("native execution requires fresh consent for the exact review and idle setup", async () => {
  const { send, calls, replies } = await open();
  await send(validate, review);
  expect(screen.queryByLabelText(consent)).toBeNull();
  chooseTarget();
  await send(validate, {
    ...review,
    gate_names: [],
    target_preview: context([]),
  });
  expect(screen.queryByLabelText(consent)).toBeNull();
  await send(validate, review);
  expect(screen.getByText(/without container isolation/).textContent).toMatch(
    /host account.*production/,
  );
  expect(check(consent).checked).toBe(false);
  expect(button(start).hasAttribute("disabled")).toBe(true);
  toggle(consent);
  expect(button(start).hasAttribute("disabled")).toBe(false);
  const wait = deferred();
  replies.push(wait.promise);
  click(load);
  expect(button(start).hasAttribute("disabled")).toBe(true);
  await act(async () => wait.resolve(catalog));
  await send(validate, review);
  expect(check(consent).checked).toBe(false);
  toggle(consent);
  select("extended");
  expect(screen.queryByLabelText(consent)).toBeNull();
  expect(calls).toHaveLength(8);
});

async function ready() {
  const mock = await open();
  chooseTarget();
  await mock.send(validate, review);
  toggle(consent);
  return mock;
}
const retry = "Retry launch";
const statusButton = "Check status";
const denied = (status: number, code: string) =>
  Response.json({ code }, { status });
const done = (expires_at: string) => ({
  assessment_id: review.assessment_id,
  expires_at,
  state: "COMPLETED",
  completed: 1,
  total: 1,
  sequence: 8,
  logs: [],
  baseline: [],
  truncated: false,
  report: "available",
});

test.each([true, false])(
  "launch preserves the reviewed input exactly once (explicit %s)",
  async (explicit) => {
    const { calls, send, replies, expires_at } = await open();
    const yaml = "version: 1\r\n# private-marker\r\n";
    const selection = { profile: "custom", include: { ids: ["OPT-001"] } };
    if (explicit) {
      click("Use my YAML");
      const input =
        document.querySelector<HTMLInputElement>("input[type=file]");
      if (!input) throw Error("missing picker");
      fireEvent.change(input, {
        target: { files: [new File([yaml], "sample.yaml")] },
      });
      await screen.findByText("Document loaded.");
      await send(load, catalog);
      select("custom");
      toggle(include);
    }
    chooseTarget();
    await send(
      validate,
      explicit ? { ...review, selection, scenario_ids: ["OPT-001"] } : review,
    );
    toggle(consent);
    const hold = deferred();
    replies.push(hold.promise);
    const submit = button(start);
    await act(async () => {
      submit.click();
      submit.click();
    });
    expect(location.hash).toBe(
      `#/assessment/${review.assessment_id}/execution`,
    );
    expect(
      calls.filter((r) => r.url.endsWith("/assessments?activity=1")),
    ).toHaveLength(1);
    expect(await calls.at(-1)?.json()).toEqual({
      assessment_id: review.assessment_id,
      catalog_version: "catalog-7",
      native_acknowledged: true,
      setup: {
        target_preview: true,
        url,
        revision,
        target_id: "api",
        config: explicit
          ? { source: "explicit", yaml }
          : { source: "repository" },
        ...(explicit && { selection }),
      },
    });
    expect(
      JSON.stringify([
        location.href,
        history.state,
        localStorage,
        sessionStorage,
        document.body.innerHTML,
      ]),
    ).not.toContain("private-marker");
    await act(async () =>
      hold.resolve(Response.json(done(expires_at), { status: 202 })),
    );
    expect(screen.getByText("COMPLETED")).toBeTruthy();
    expect(calls).toHaveLength(explicit ? 6 : 5);
  },
);
test.each([
  [400, "BAD_REQUEST", /Request rejected/],
  [403, "POLICY_DENIED", /Server policy/],
  [404, "NOT_FOUND", /not found/i],
  [409, "STALE_SETUP", /out of date/],
  [422, "ACK_REQUIRED", /acknowledgment/i],
  [422, "INVALID_CONFIG", /Invalid configuration/],
  [422, "INVALID_SELECTION", /selection/i],
  [422, "UNSUPPORTED_LANGUAGE", /Unsupported language/],
  [422, "AMBIGUOUS_TARGET", /target/i],
] as const)(
  "launch refusal %s %s requires new setup",
  async (status, code, text) => {
    const { send, calls } = await ready();
    await send(start, denied(status, code));
    expect(screen.getByRole("status").textContent).toMatch(text);
    expect(screen.queryByRole("button", { name: retry })).toBeNull();
    expect(
      screen.getByRole("link", { name: "Back to setup" }).getAttribute("href"),
    ).toBe("#/assessment");
    expect(calls).toHaveLength(5);
  },
);
test.each([
  [429, "QUEUE_FULL", /queue is full/],
  [503, "SERVICE_UNAVAILABLE", /Service unavailable/],
] as const)("explicit replay on %s", async (status, code, text) => {
  const { calls, send, expires_at } = await ready();
  await send(start, denied(status, code));
  expect(screen.getByText(text)).toBeTruthy();
  expect(calls).toHaveLength(5);
  await send(retry, done(expires_at));
  expect(await calls[4]?.text()).toBe(await calls[5]?.text());
  expect(screen.getByText("COMPLETED")).toBeTruthy();
  expect(screen.queryByRole("button", { name: retry })).toBeNull();
});
test.each([404, 503])(
  "lost launch then %i never silently launches a new run",
  async (status) => {
    const { calls, send, replies, expires_at } = await ready();
    replies.push(
      new Error("private-marker"),
      denied(status, status === 404 ? "NOT_FOUND" : "SERVICE_UNAVAILABLE"),
    );
    await send(start);
    expect(calls[5]?.method).toBe("GET");
    expect(calls[5]?.url).toMatch(
      new RegExp(
        `/assessments/${review.assessment_id}[?]activity=1&resources=1$`,
      ),
    );
    expect(screen.getByText(/may still start/)).toBeTruthy();
    expect(document.body.innerHTML).not.toContain("private-marker");
    expect(button(retry)).toBeTruthy();
    await send(status === 404 ? retry : statusButton, done(expires_at));
    expect(screen.getByText("COMPLETED")).toBeTruthy();
    if (status === 404)
      expect(await calls[4]?.text()).toBe(await calls[6]?.text());
    else expect(calls[6]?.method).toBe("GET");
  },
);
test("invalid acceptance checks status first and discards retry after recovery", async () => {
  const { send, calls, replies, expires_at } = await ready();
  replies.push({}, done(expires_at));
  await send(start);
  expect(screen.getByText("COMPLETED")).toBeTruthy();
  expect(calls[5]?.method).toBe("GET");
  expect(screen.queryByRole("button", { name: retry })).toBeNull();
});
test("stalled launch checks status only once even if the late response is unusable", async () => {
  vi.useFakeTimers();
  const { replies, send, expires_at, calls } = await ready();
  const wait = deferred();
  replies.push(wait.promise, done(expires_at));
  await send(start);
  await act(async () => vi.advanceTimersByTimeAsync(16000));
  expect(calls[4]?.signal.aborted).toBe(true);
  expect(screen.getByText("COMPLETED")).toBeTruthy();
  await act(async () => wait.resolve({}));
  expect(calls).toHaveLength(6);
});
test("review cutoff during uncertain launch drops retry but preserves status recovery", async () => {
  vi.useFakeTimers();
  const { send, replies, calls } = await ready();
  const wait = deferred();
  replies.push(wait.promise, denied(404, "NOT_FOUND"));
  await send(start);
  await act(async () => vi.advanceTimersByTimeAsync(60001));
  expect(screen.queryByRole("button", { name: retry })).toBeNull();
  expect(screen.getByRole("button", { name: statusButton })).toBeTruthy();
  expect(document.body.textContent).not.toContain("retry the same launch");
  await send(statusButton, done("2099-01-02T00:00:00Z"));
  expect(screen.getByText("COMPLETED")).toBeTruthy();
  expect(calls[4]?.signal.aborted).toBe(true);
});
test("access loss while launching clears the request without status recovery", async () => {
  const { send, calls } = await ready();
  await send(start, new Response(new ReadableStream(), { status: 401 }));
  expect(screen.getByText("Access ended")).toBeTruthy();
  expect(screen.queryByRole("button", { name: retry })).toBeNull();
  expect(calls).toHaveLength(5);
});

test("a stale catalog invalidates an earlier ready review", async () => {
  const { send } = await open();
  chooseTarget();
  await send(validate, review);
  expect(summary()).toBeTruthy();
  await send(load, denied(409, "STALE_SETUP"));
  expect(summary()).toBeNull();
  expect(screen.getByText(/out of date/)).toBeTruthy();
});
test.each([
  { target_preview: undefined },
  { target_preview: { ...context(["vet", "unit"]), manifest: undefined } },
  { target_preview: { ...context(["vet", "unit"]), manifest: "package.json" } },
  { target_preview: context(["unit", "vet"]) },
  {
    target_preview: { ...context(["vet", "unit"]), project_root: "../escape" },
  },
  { target_preview: { ...context(["vet", "unit"]), manifest: "/host/go.mod" } },
  {
    target_preview: {
      ...context(["vet", "unit"]),
      target: { ...target, id: "different" },
    },
  },
])("preview disagreement %j prevents confirmation", async (fields) => {
  const { send } = await open();
  chooseTarget();
  await send(validate, { ...review, ...fields });
  expect(summary()).toBeNull();
  expect(screen.queryByRole("checkbox")).toBeNull();
});

test("discovery cannot grant manual permission from an unsolicited preview", async () => {
  const { send } = await open();
  await send(validate, review);
  expect(
    screen.queryByRole("textbox", { name: "Target directory" }),
  ).toBeNull();
  expect(screen.getByText(/Target mismatch/)).toBeTruthy();
  expect(screen.queryByLabelText(consent)).toBeNull();
});

test("a custom directory requires its canonical identity and preserves filters", async () => {
  const { send, calls } = await open();
  await send(load, catalog);
  select("custom");
  toggle("Include category REL");
  const selection = { profile: "custom", include: { categories: ["REL"] } };
  const resolved = { ...review, selection };
  const directory = "services/api/auth";
  for (const id of ["unrelated", "custom:go:services/api/auth"]) {
    await send(validate, {
      ...resolved,
      target_id: undefined,
      target_preview: undefined,
      assessment_id: undefined,
      gate_names: [],
    });
    fireEvent.change(
      screen.getByRole("textbox", { name: "Target directory" }),
      { target: { value: directory } },
    );
    const context = {
      ...review.target_preview,
      target: { id, path: directory, language: "go" },
      gates: review.gate_names.map((name) => ({ name, directory })),
      manifest: "go.mod",
      project_root: ".",
    };
    await send(validate, {
      ...resolved,
      target_id: id,
      target_preview: context,
    });
    expect(await calls.at(-1)?.json()).toMatchObject({
      selection,
      target_path: directory,
    });
    if (id === "unrelated") expect(screen.queryByLabelText(consent)).toBeNull();
  }
  expect(check(consent).checked).toBe(false);
  toggle(consent);
  select("standard");
  expect(screen.queryByLabelText(consent)).toBeNull();
  expect(
    screen.getByRole<HTMLInputElement>("textbox", { name: "Target directory" })
      .value,
  ).toBe(directory);
});
