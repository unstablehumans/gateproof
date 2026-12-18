import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { App } from "../app/App";

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  history.replaceState(null, "", "/");
  localStorage.clear();
});
const url = "https://repo.test/source";
const revision = "ab".repeat(20);
const api = { id: "api", language: "future", path: "services/api" };
const worker = { id: "worker", language: "go", path: "cmd/worker" };
const targets = [api, worker];
const limits = { timeout_ns: 100, output_bytes: 100, scenario_concurrency: 2 };
const review = {
  allow_custom_targets: true,
  targets,
  limits,
  gate_names: [],
  scenario_ids: [],
  catalog_version: "v1",
  selection: { profile: "standard" },
};
const validate = "Validate configuration";
const explicit = "Use my YAML";
const repository = "Repository file";
const template = "Load template";
const text = () =>
  screen.getByRole<HTMLTextAreaElement>("textbox", { name: "YAML document" });
const button = (name: string) =>
  screen.getByRole<HTMLButtonElement>("button", { name });
const click = (name: string) => fireEvent.click(button(name));
const radio = (name: RegExp) =>
  screen.getByRole<HTMLInputElement>("radio", { name });
function set(node: HTMLElement, value: string) {
  fireEvent.change(node, { target: { value } });
}
const edit = (value: string) => set(text(), value);
async function open(hasRepository = true, entries = targets) {
  const replies: unknown[] = [
    { setup_expires_at: new Date(Date.now() + 60_000).toISOString() },
    { languages: ["go", "future"], adapters: [], limits },
    { revision, has_repository_config: hasRepository, targets: entries },
  ];
  const calls: Request[] = [];
  vi.stubGlobal("fetch", async (r: Request, init?: RequestInit) => {
    calls.push(new Request(r, init));
    const next = await replies.shift();
    if (next instanceof Error) throw next;
    return next instanceof Response ? next : Response.json(next);
  });
  history.replaceState(null, "", "#/assessment");
  render(<App />);
  click("Set up project");
  const source = screen.getByRole<HTMLTextAreaElement>("textbox", {
    name: "Git URL",
  });
  const ref = screen.getByRole<HTMLInputElement>("textbox", {
    name: /Git ref/,
  });
  set(source, url);
  set(ref, "branch");
  await act(async () => {
    click("Inspect project");
  });
  expect(screen.getByText(revision)).toBeTruthy();
  return { calls, replies, source, ref };
}
test("repository is private, source switching keeps multiline text and performs no requests", async () => {
  const { calls } = await open();
  expect(button(repository).getAttribute("aria-pressed")).toBe("true");
  expect(screen.queryByLabelText("YAML document")).toBeNull();
  click(explicit);
  const editor = text();
  expect(editor.value).toBe("");
  expect(editor.name).toBe("");
  expect(editor.form).toBeNull();
  expect(editor.spellcheck || editor.getAttribute("spellcheck")).toBe("false");
  expect(screen.getByText(/omit secrets/i)).toBeTruthy();
  await userEvent.type(
    editor,
    "version: 1{Enter}  value: <img src='/marker'> ",
  );
  click(repository);
  expect(screen.queryByLabelText("YAML document")).toBeNull();
  click(explicit);
  expect(text().value).toBe("version: 1\n  value: <img src='/marker'> ");
  expect(document.querySelector("img")).toBeNull();
  expect(calls).toHaveLength(3);
});
test("no repository file and no target still allow explicit configuration", async () => {
  const { calls } = await open(false, []);
  expect(button(repository).disabled).toBe(true);
  expect(text().value).toBe("");
  expect(calls).toHaveLength(3);
});

const limit = 1024 * 1024;
const templateText = "version: 1\n";
const fileInput = () =>
  document.querySelector<HTMLInputElement>(
    "input[type=file]",
  ) as HTMLInputElement;
function file(data: BlobPart) {
  return new File([data], "private-file-name.yaml");
}
function upload(data: File) {
  fireEvent.change(fileInput(), { target: { files: [data] } });
}
async function run(name: string, replies: unknown[], result: unknown) {
  replies.push(result);
  await act(async () => {
    click(name);
  });
}
function error(status: number, code: string) {
  return Response.json({ code }, { status });
}
test("a chosen file replaces text only after confirmation and preserves exact bytes until edits", async () => {
  const { calls, replies } = await open(false);
  const raw = "\ufeffversion: 1\r\n  a: b \r\n";
  const input = fileInput();
  expect(input.multiple).toBe(false);
  expect(input.name).toBe("");
  edit("current");
  const confirm = vi
    .spyOn(window, "confirm")
    .mockReturnValueOnce(false)
    .mockReturnValue(true);
  const picked = file(raw);
  upload(picked);
  expect(text().value).toBe("current");
  expect(confirm).toHaveBeenCalled();
  upload(picked);
  await waitFor(() => expect(text().value).toBe(raw.replaceAll("\r", "")));
  expect(screen.getByText("Document loaded.")).toBeTruthy();
  expect(input.value).toBe("");
  expect(document.body.textContent).not.toContain("private-file-name");
  expect(calls).toHaveLength(3);
  await run(validate, replies, review);
  expect(await calls[3]?.json()).toEqual({
    target_preview: true,
    url,
    revision,
    config: { source: "explicit", yaml: raw },
  });
  const changed = `${text().value}# changed  \n`;
  edit(changed);
  await run(validate, replies, review);
  expect(await calls[4]?.json()).toEqual({
    target_preview: true,
    url,
    revision,
    config: { source: "explicit", yaml: changed },
  });
});
test.each([
  ["blank", " \n", /empty/i],
  ["oversized", "д".repeat(limit / 2 + 1), /exceeds/i],
  ["malformed", new Uint8Array([0xc3, 0x28]), /valid UTF-8/],
] as const)("rejects %s files safely", async (_, data, message) => {
  const { calls } = await open(false);
  edit("preserved");
  vi.spyOn(window, "confirm").mockReturnValue(true);
  upload(file(data));
  await screen.findByText(message);
  expect(text().value).toBe("preserved");
  expect(calls).toHaveLength(3);
});
test("file cancellation or read failure does not expose a path or replace the draft", async () => {
  const { calls } = await open(false);
  edit("preserved");
  vi.spyOn(window, "confirm").mockReturnValue(true);
  fireEvent.change(fileInput(), { target: { files: [] } });
  expect(text().value).toBe("preserved");
  vi.spyOn(FileReader.prototype, "readAsArrayBuffer").mockImplementation(() => {
    throw Error("synthetic-secret");
  });
  upload(file("example"));
  expect(await screen.findByText(/Could not read/)).toBeTruthy();
  expect(document.body.textContent).not.toContain("synthetic-secret");
  expect(text().value).toBe("preserved");
  expect(calls).toHaveLength(3);
});
test("checks document size in UTF-8 bytes separately from the request size", async () => {
  const { calls, replies } = await open(false);
  edit("   \n");
  click(validate);
  expect(screen.getByText(/empty/i)).toBeTruthy();
  expect(document.activeElement).toBe(text());
  const exact = "д".repeat(limit / 2);
  edit(`${exact}a`);
  click(validate);
  expect(screen.getByText(/exceeds/i)).toBeTruthy();
  expect(calls).toHaveLength(3);
  for (const yaml of [`${exact.slice(1)}a`, exact]) {
    edit(yaml);
    await run(validate, replies, review);
    const body = await calls.at(-1)?.json();
    expect(body.config.yaml).toBe(yaml);
  }
  expect(calls).toHaveLength(5);
});
test("template loading is explicit, guarded and non-destructive on failure", async () => {
  const { calls, replies } = await open(false);
  const held = deferred();
  edit("my text");
  vi.spyOn(window, "confirm").mockReturnValueOnce(false).mockReturnValue(true);
  click(template);
  expect(calls).toHaveLength(3);
  replies.push(held.promise);
  click(template);
  click(template);
  click(validate);
  expect(screen.getByText("Loading template…")).toBeTruthy();
  expect(calls).toHaveLength(4);
  expect(calls[3]?.method).toBe("GET");
  expect(calls[3]?.url).toMatch(/config\/template$/);
  await act(async () => held.resolve(error(503, "SERVICE_UNAVAILABLE")));
  expect(text().value).toBe("my text");
  expect(screen.getByText(/Service unavailable/)).toBeTruthy();
  await run(template, replies, { wrong: "synthetic-secret" });
  expect(screen.getByText(/Could not load/)).toBeTruthy();
  expect(text().value).toBe("my text");
  await run(template, replies, { yaml: templateText });
  expect(text().value).toBe(templateText);
  expect(screen.getByText("Document loaded.")).toBeTruthy();
  expect(calls).toHaveLength(6);
  edit(`${templateText}limits:\n  timeout: 1h\n`);
  await run(validate, replies, review);
  expect(await calls[6]?.json()).toEqual({
    target_preview: true,
    url,
    revision,
    config: { source: "explicit", yaml: text().value },
  });
  expect(screen.getByText("Configuration validated.")).toBeTruthy();
});
test("sends a repository reference and explicit choice without bootstrap, duplicate requests or launch", async () => {
  const { calls, replies } = await open();
  fireEvent.click(radio(/^worker/));
  const held = deferred();
  replies.push(held.promise);
  click(validate);
  click(validate);
  expect(screen.getByText("Validating configuration…")).toBeTruthy();
  expect(calls).toHaveLength(4);
  expect(calls[3]?.method).toBe("POST");
  expect(calls[3]?.url).toMatch(/config\/validate$/);
  expect(await calls[3]?.json()).toEqual({
    target_preview: true,
    url,
    revision,
    config: { source: "repository" },
    target_id: "worker",
  });
  const id = "deca0001-4123-4fdb-8f6e-0123456789ab";
  await act(async () =>
    held.resolve({
      ...review,
      target_preview: {
        target: worker,
        project_root: ".",
        manifest: "go.mod",
        gates: [],
      },
      target_id: "worker",
      assessment_id: id,
    }),
  );
  expect(screen.getByText("Configuration validated.")).toBeTruthy();
  expect(document.body.textContent).not.toContain(id);
  expect(calls).toHaveLength(4);
  click(explicit);
  expect(screen.queryByText("Configuration validated.")).toBeNull();
});

test("fresh discovery narrows or replaces the list without automatic selection, edits restore inspection", async () => {
  const { replies } = await open(false);
  edit(templateText);
  const extra = { ...api, id: "new" };
  await run(validate, replies, {
    ...review,
    targets: [extra],
  });
  expect(screen.getAllByRole("radio")).toHaveLength(1);
  expect(radio(/new/).checked).toBe(false);
  fireEvent.click(radio(/new/));
  expect(radio(/new/).checked).toBe(true);
  expect(screen.queryByText("Configuration validated.")).toBeNull();
  edit(`${templateText}#`);
  expect(radio(/api/).checked).toBe(false);
  expect(screen.getByText(/Target selection cleared/)).toBeTruthy();
  await run(validate, replies, {
    ...review,
    targets: [
      api,
      { ...api, language: "go" },
      { ...worker, language: "GO" },
      extra,
    ],
  });
  expect(
    screen.getAllByRole<HTMLInputElement>("radio").map((x) => x.disabled),
  ).toEqual([true, true, true, false]);
  await run(validate, replies, { ...review, targets: [] });
  expect(screen.getByText("No targets found.")).toBeTruthy();
});
test.each([
  { target_id: "worker" },
  { target_id: "api", targets: [{ ...api, path: "changed" }] },
  { target_id: "api", targets: [{ ...api, language: "go" }] },
  { target_id: "api", targets: [api, api] },
  { target_id: "api", targets: [] },
  {},
])("rejects a conflicting selected identity %j", async (result) => {
  const { replies } = await open();
  fireEvent.click(radio(/^api/));
  await run(validate, replies, {
    ...review,
    ...result,
    ...(result.target_id && {
      target_preview: { target: api, project_root: ".", gates: [] },
    }),
  });
  expect(screen.getByText(/Target mismatch/)).toBeTruthy();
  expect(radio(/^api/).checked).toBe(false);
});
test("rejects an impossible resolved identity even during discovery", async () => {
  const { replies } = await open();
  await run(validate, replies, {
    ...review,
    target_preview: { target: api, project_root: ".", gates: [] },
    target_id: "unknown",
  });
  expect(screen.getByText(/Target mismatch/)).toBeTruthy();
});
test("target rejection permits deliberate clearing and rediscovery", async () => {
  const { replies, calls } = await open(false);
  edit(templateText);
  fireEvent.click(radio(/worker/));
  await run(validate, replies, error(422, "AMBIGUOUS_TARGET"));
  expect(screen.getByText(/Clear the target/)).toBeTruthy();
  click("Clear target");
  expect(text().value).toBe(templateText);
  await run(validate, replies, {
    ...review,
    targets: [api],
  });
  expect((await calls[4]?.json())?.target_id).toBeUndefined();
  expect(radio(/^api/).checked).toBe(false);
});
test.each([
  [error(400, "BAD_REQUEST"), /Request rejected/],
  [error(403, "POLICY_DENIED"), /Server policy/],
  [error(422, "UNSUPPORTED_LANGUAGE"), /Unsupported language/],
  [error(422, "INVALID_SELECTION"), /scenario selection/],
  [error(422, "INVALID_CONFIG"), /Invalid configuration/],
  [error(503, "SERVICE_UNAVAILABLE"), /Service unavailable/],
  [error(422, "synthetic-secret"), /Could not validate/],
  [{ yaml: "synthetic-secret" }, /Could not validate/],
  [new Error("synthetic-secret"), /Could not validate/],
  [
    Response.json(
      {
        code: "INVALID_CONFIG",
        diagnostics: [{ field: "config", reason: "INVALID", line: 0 }],
      },
      { status: 422 },
    ),
    /Could not validate/,
  ],
] as const)(
  "recoverable request failure %# retains the current inspected draft",
  async (result, message) => {
    const { replies, calls } = await open(false);
    edit(templateText);
    await run(validate, replies, result);
    expect(screen.getByText(message)).toBeTruthy();
    expect(document.body.textContent).not.toContain("synthetic-secret");
    expect(text().value).toBe(templateText);
    expect(calls).toHaveLength(4);
    await run(validate, replies, review);
    expect(screen.getByText("Configuration validated.")).toBeTruthy();
  },
);
test("only safe fields, reasons and available coordinates survive a locale switch", async () => {
  const { replies, calls } = await open(false);
  edit("version: synthetic-secret");
  const diagnostics = [
    { field: "config", reason: "INVALID", line: 1, column: 10 },
    { field: "limits", reason: "OUT_OF_RANGE", column: 3 },
    { field: "gates", reason: "FORBIDDEN", line: 52 },
    { field: "selection", reason: "REQUIRED" },
  ];
  await run(
    validate,
    replies,
    Response.json({ code: "INVALID_CONFIG", diagnostics }, { status: 422 }),
  );
  const errors = screen.getByRole("list");
  expect(errors.textContent).not.toContain("synthetic-secret");
  expect(errors.children).toHaveLength(4);
  expect(errors.children[0]?.textContent).toMatch(
    /config.*INVALID.*Line 1.*Column 10/,
  );
  expect(errors.children[1]?.textContent).not.toContain("Line");
  expect(errors.children[2]?.textContent).not.toContain("Column");
  expect(errors.children[3]?.textContent).toMatch(/selection.*REQUIRED/);
  expect(text().getAttribute("aria-describedby")).toContain("config-status");
  await userEvent.click(screen.getByRole("button", { name: /Russian/ }));
  expect(errors.children[0]?.textContent).toMatch(
    /config.*INVALID.*Строка 1.*Столбец 10/,
  );
  expect(calls).toHaveLength(4);
});
test("stale setup demands reinspection while preserving the original Git inputs", async () => {
  const { source, ref, replies, calls } = await open();
  await run(validate, replies, error(409, "STALE_SETUP"));
  expect(screen.getByText(/Inspect the project again/)).toBeTruthy();
  expect(source.value).toBe(url);
  expect(ref.value).toBe("branch");
  expect(screen.queryByText(revision)).toBeNull();
  expect(calls).toHaveLength(4);
});

function deferred() {
  let resolve!: (value: unknown) => void;
  const promise = new Promise<unknown>((complete) => {
    resolve = complete;
  });
  return { promise, resolve };
}
for (const action of [template, validate]) {
  test.each(["401", "json", "type", "shape"])(
    `current ${action} expires drafts on %s`,
    async (mode) => {
      const { source, replies, calls, ref } = await open(false);
      edit(templateText);
      vi.spyOn(window, "confirm").mockReturnValue(true);
      const response =
        mode === "401"
          ? error(401, "SESSION_UNAVAILABLE")
          : mode === "shape"
            ? Response.json({ bad: "marker" }, { status: 401 })
            : new Response("marker", {
                status: 401,
                headers: {
                  "Content-Type":
                    mode === "json" ? "application/json" : "text/plain",
                },
              });
      await run(action, replies, response);
      expect(source.value + ref.value).toBe("");
      expect(screen.getByText(/Access ended/)).toBeTruthy();
      expect(screen.queryByText(revision)).toBeNull();
      expect(calls).toHaveLength(4);
    },
  );
  test.each(["text", "target", "source"])(
    `supersedes ${action} on %s change including late denial`,
    async (mode) => {
      const { replies, calls } = await open();
      click(explicit);
      edit(templateText);
      vi.spyOn(window, "confirm").mockReturnValue(true);
      const held = deferred();
      replies.push(held.promise);
      click(action);
      await waitFor(() => expect(calls).toHaveLength(4));
      if (mode === "text") {
        edit("different");
        edit(templateText);
      }
      if (mode === "source") {
        click(repository);
        click(explicit);
      }
      if (mode === "target") fireEvent.click(radio(/^worker/));
      expect(calls[3]?.signal.aborted).toBe(true);
      await run(
        validate,
        replies,
        mode === "target"
          ? {
              ...review,
              target_preview: {
                target: worker,
                project_root: ".",
                manifest: "go.mod",
                gates: [],
              },
              target_id: "worker",
            }
          : review,
      );
      await act(async () => held.resolve(error(401, "SESSION_UNAVAILABLE")));
      expect(screen.getByText("Configuration validated.")).toBeTruthy();
      expect(text().value).toBe(templateText);
    },
  );
}
test.each(["source", "target", "text"])(
  "a delayed file cannot replace the draft on %s change",
  async (mode) => {
    await open();
    click(explicit);
    edit(templateText);
    vi.spyOn(window, "confirm").mockReturnValue(true);
    const read = vi
      .spyOn(FileReader.prototype, "readAsArrayBuffer")
      .mockImplementation(() => {});
    upload(file("late"));
    expect(screen.getByText("Reading file…")).toBeTruthy();
    const reader = read.mock.instances[0] as unknown as FileReader;
    expect(button(validate).getAttribute("aria-disabled")).toBe("true");
    if (mode === "target") fireEvent.click(radio(/^api/));
    if (mode === "source") {
      click(repository);
      click(explicit);
    }
    if (mode === "text") edit("current");
    Object.defineProperty(reader, "result", {
      value: new TextEncoder().encode("late").buffer,
    });
    await act(async () => {
      reader.dispatchEvent(new ProgressEvent("load"));
    });
    expect(text().value).toBe(mode === "text" ? "current" : templateText);
  },
);
test.each([
  "Git URL",
  "Git ref",
  "inspect",
  "hidden",
  "deadline",
  "pagehide",
  "back",
  "Home",
])("pending validation cannot restore data after %s", async (mode) => {
  vi.useFakeTimers();
  const { calls, source, ref, replies } = await open(false);
  edit(templateText);
  const held = deferred();
  replies.push(held.promise);
  click(validate);
  await act(async () => {});
  if (mode === "Git URL") set(source, `${url}2`);
  if (mode === "Git ref") set(ref, "new");
  if (mode === "inspect") {
    replies.push(deferred().promise);
    click("Inspect project");
  }
  if (mode === "hidden") {
    vi.setSystemTime(Date.now() + 65000);
    fireEvent(document, new Event("visibilitychange"));
  }
  if (mode === "deadline") act(() => vi.advanceTimersByTime(60001));
  if (mode === "back") fireEvent(window, new PopStateEvent("popstate"));
  if (mode === "pagehide") fireEvent(window, new Event("pagehide"));
  await act(async () => {
    if (mode === "Home") screen.getByRole("link", { name: "Home" }).click();
    held.resolve(review);
  });
  expect(calls[3]?.signal.aborted).toBe(true);
  expect(screen.queryByText(revision)).toBeNull();
  expect(screen.queryByLabelText("YAML document")).toBeNull();
  expect(screen.queryByText("Configuration validated.")).toBeNull();
});

test.each(["file", "template"])(
  "a rejected %s is distinguished from the editor text",
  async (method) => {
    const { replies } = await open(false);
    edit(templateText);
    vi.spyOn(window, "confirm").mockReturnValue(true);
    if (method === "file") upload(file("  "));
    else await run(template, replies, { yaml: "a".repeat(limit + 1) });
    await screen.findByText(/document was not replaced/);
    expect(text().value).toBe(templateText);
    expect(text().getAttribute("aria-invalid")).toBe("false");
  },
);
test("target ambiguity during discovery does not suggest clearing a nonexistent choice", async () => {
  const { replies } = await open();
  await run(validate, replies, error(422, "AMBIGUOUS_TARGET"));
  expect(screen.getByText(/Target is ambiguous/)).toBeTruthy();
  expect(screen.queryByText(/Clear the target/)).toBeNull();
});

for (const action of [template, validate]) {
  test.each(["error", "waiting", "late"])(
    `uses ${action} response headers before decoding a %s denial body`,
    async (mode) => {
      const { source, replies } = await open(false);
      edit(templateText);
      vi.spyOn(window, "confirm").mockReturnValue(true);
      const cancel = vi.fn();
      const stream = new ReadableStream({
        start(c) {
          if (mode === "error") c.error(Error("synthetic-secret"));
        },
        cancel,
      });
      const response = new Response(stream, {
        status: 401,
        headers: { "Content-Type": "application/json" },
      });
      if (mode === "late") {
        const held = deferred();
        replies.push(held.promise);
        click(action);
        edit("current");
        await act(async () => held.resolve(response));
        expect(text().value).toBe("current");
      } else {
        await run(action, replies, response);
        expect(source.value).toBe("");
        expect(screen.getByText(/Access ended/)).toBeTruthy();
      }
      if (mode !== "error") expect(cancel).toHaveBeenCalledOnce();
    },
  );
}

test("keyboard users retain focus after clearing a choice and losing an obsolete inspection", async () => {
  const { source, replies } = await open();
  const choice = radio(/^worker/);
  fireEvent.click(choice);
  await userEvent.click(button("Clear target"));
  expect(document.activeElement).toBe(choice);
  replies.push(error(409, "STALE_SETUP"));
  await userEvent.click(button(validate));
  expect(document.activeElement).toBe(source);
});
test("moving focus to a preference while awaiting validation preserves it on failure", async () => {
  const { replies } = await open();
  const held = deferred();
  replies.push(held.promise);
  click(validate);
  const theme = button("Dark theme");
  await userEvent.click(theme);
  await act(async () => held.resolve(error(409, "STALE_SETUP")));
  expect(document.activeElement).toBe(theme);
});

test("immediate reinspection of the same commit drops all editor data without replacing the session", async () => {
  const { calls, replies } = await open();
  click(explicit);
  edit("version: 1");
  fireEvent.click(radio(/^worker/));
  await run(validate, replies, {
    ...review,
    target_preview: {
      target: worker,
      project_root: ".",
      manifest: "go.mod",
      gates: [],
    },
    target_id: "worker",
  });
  replies.push(
    { setup_expires_at: new Date(Date.now() + 60000).toISOString() },
    { languages: ["future", "go"], adapters: [], limits },
    { revision, has_repository_config: true, targets },
  );
  await act(async () => {
    click("Inspect project");
  });
  expect(calls).toHaveLength(7);
  expect(radio(/worker/).checked).toBe(false);
  expect(screen.queryByText("Configuration validated.")).toBeNull();
  click(explicit);
  expect(text().value).toBe("");
});
test("switching to repository validation excludes the held draft from the wire", async () => {
  const { calls, replies } = await open();
  click(explicit);
  edit("version: sensitive-marker");
  click(repository);
  await run(validate, replies, review);
  expect(await calls[3]?.json()).toEqual({
    target_preview: true,
    url,
    revision,
    config: { source: "repository" },
  });
  expect(document.body.textContent).not.toContain("sensitive-marker");
  click(explicit);
  expect(text().value).toBe("version: sensitive-marker");
});
async function selectStandard(replies: unknown[]) {
  const text = { en: "Sample", ru: "Пример" };
  await run("Load catalog", replies, {
    catalog_version: "v1",
    categories: ["REL"],
    profiles: ["standard"],
    scenarios: [
      {
        id: "REL-001",
        category: "REL",
        version: "1",
        severity: "high",
        languages: ["go"],
        optional: false,
        description: text,
        recommendations: text,
        applicability: text,
      },
    ],
  });
  expect(screen.queryByRole("radio", { name: "extended" })).toBeNull();
  fireEvent.click(radio(/^standard$/));
}
test("a profile override preserves the exact uploaded document and omits the ref and target", async () => {
  const { replies, calls } = await open();
  click(explicit);
  const raw = "version: 1\r\nselection:\r\n  profile: extended\r\n";
  upload(file(raw));
  await screen.findByText("Document loaded.");
  await selectStandard(replies);
  await run(validate, replies, review);
  expect(calls).toHaveLength(5);
  expect(await calls[4]?.json()).toEqual({
    target_preview: true,
    url,
    revision,
    config: { source: "explicit", yaml: raw },
    selection: { profile: "standard" },
  });
});

const vetExample = "Load go vet example";
const rootGo = { id: "go:.", language: "go", path: "." };
test("a scenario override prevents offering the two-scenario example", async () => {
  const { replies } = await open(true, [rootGo]);
  fireEvent.click(radio(/^go:/));
  await selectStandard(replies);
  await run(validate, replies, error(403, "POLICY_DENIED"));
  expect(screen.getByText(/Server policy/)).toBeTruthy();
  expect(screen.queryByText(vetExample)).toBeNull();
  expect(radio(/^standard$/).checked).toBe(true);
});
test("explicit go vet example after policy denial preserves drafts and requires another review", async () => {
  const { calls, replies } = await open(true, [rootGo]);
  fireEvent.click(radio(/^go:/));
  click(explicit);
  edit("draft");
  click(repository);
  const denied = () => run(validate, replies, error(403, "POLICY_DENIED"));
  await denied();
  expect(calls).toHaveLength(4);
  const confirm = vi
    .spyOn(window, "confirm")
    .mockReturnValueOnce(false)
    .mockReturnValueOnce(true);
  click(vetExample);
  expect(button(repository).getAttribute("aria-pressed")).toBe("true");
  click(explicit);
  expect(text().value).toBe("draft");
  click(repository);
  await denied();
  click(vetExample);
  expect(confirm).toHaveBeenCalledTimes(2);
  expect(document.activeElement).toBe(text());
  expect(text().value).toContain("args: [vet, ./...]");
  expect(text().value).toContain("QLT-001, QLT-002");
  expect(calls).toHaveLength(5);
  expect(screen.queryByRole("checkbox")).toBeNull();
  await denied();
  expect(screen.queryByText(vetExample)).toBeNull();
  expect(screen.queryByRole("checkbox")).toBeNull();
  expect(text().value).toContain("go");
  expect(calls).toHaveLength(6);
});
test("policy denial never offers the root go vet example to other targets", async () => {
  const { replies } = await open(true, [worker, { ...api, path: "." }]);
  for (const name of [/^worker/, /^api/]) {
    fireEvent.click(radio(name));
    await run(validate, replies, error(403, "POLICY_DENIED"));
    expect(screen.queryByText(vetExample)).toBeNull();
  }
});

test("manual paths require fresh permission, replace list choices and reset on YAML replacement", async () => {
  const { calls, replies } = await open();
  const field = () =>
    screen.queryByRole("textbox", { name: "Target directory" });
  expect(field()).toBeNull();
  await run(validate, replies, { ...review, allow_custom_targets: true });
  fireEvent.click(radio(/worker/));
  set(
    screen.getByRole("textbox", { name: "Target directory" }),
    "cmd/worker/pkg",
  );
  expect(radio(/worker/).checked).toBe(false);
  await run(validate, replies, {
    ...review,
    allow_custom_targets: true,
    target_id: "worker",
    target_preview: {
      target: worker,
      project_root: ".",
      manifest: "go.mod",
      gates: [],
    },
  });
  expect(await calls.at(-1)?.json()).toMatchObject({
    target_preview: true,
    target_path: "cmd/worker/pkg",
  });
  expect(await screen.findByText(/Target mismatch/)).toBeTruthy();
  click(explicit);
  expect(field()).toBeNull();
});

test("late path responses cannot restore a previous document or selector", async () => {
  const { replies } = await open(false);
  edit(templateText);
  const path = () =>
    screen.getByRole<HTMLInputElement>("textbox", { name: "Target directory" });
  await run(validate, replies, review);
  set(path(), worker.path);
  const held = deferred();
  replies.push(held.promise);
  click(validate);
  edit(`${templateText}# new document`);
  expect(
    screen.queryByRole("textbox", { name: "Target directory" }),
  ).toBeNull();
  await act(async () =>
    held.resolve({
      ...review,
      target_id: worker.id,
      target_preview: {
        target: worker,
        project_root: ".",
        manifest: "go.mod",
        gates: [],
      },
    }),
  );
  expect(
    screen.queryByRole("textbox", { name: "Target directory" }),
  ).toBeNull();
  expect(screen.queryByText("Configuration validated.")).toBeNull();
  await run(validate, replies, review);
  expect(path().value).toBe("");
  set(path(), "missing");
  await run(validate, replies, error(422, "AMBIGUOUS_TARGET"));
  expect(screen.getByText(/Check the directory/)).toBeTruthy();
  fireEvent.click(radio(/worker/));
  expect(path().value).toBe("");
  expect(text().value).toBe(`${templateText}# new document`);
  await run(validate, replies, {
    ...review,
    target_id: worker.id,
    allow_custom_targets: false,
    target_preview: {
      target: worker,
      project_root: ".",
      manifest: "go.mod",
      gates: [],
    },
  });
  expect(
    screen.queryByRole("textbox", { name: "Target directory" }),
  ).toBeNull();
});

test("list and preview preserve repeated spaces in technical labels", async () => {
  const item = { id: "two  words", language: "go", path: "two  dirs" };
  const { replies } = await open(true, [item]);
  fireEvent.click(radio(/two/));
  await run(validate, replies, {
    ...review,
    targets: [item],
    target_id: item.id,
    gate_names: ["two  checks"],
    target_preview: {
      target: item,
      project_root: item.path,
      manifest: `${item.path}/go.mod`,
      gates: [{ name: "two  checks", directory: item.path }],
    },
  });
  const labels = Array.from(document.querySelectorAll("code")).filter((label) =>
    label.textContent?.includes("two  "),
  );
  expect(labels.length).toBeGreaterThanOrEqual(7);
  for (const label of labels)
    expect(label.closest(".whitespace-break-spaces")).toBeTruthy();
});
