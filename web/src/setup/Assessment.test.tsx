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
  vi.unstubAllGlobals();
  localStorage.clear();
  history.replaceState(null, "", "/");
});

function open(...responses: unknown[]) {
  const calls: Request[] = [];
  vi.stubGlobal("fetch", async (request: Request) => {
    calls.push(request);
    const result = await responses.shift();
    if (result instanceof Error) throw result;
    return result instanceof Response ? result : Response.json(result);
  });
  history.replaceState(null, "", "#/assessment");
  render(<App />);
  fireEvent.click(screen.getByRole("button", { name: "Set up project" }));
  const url = screen.getByRole<HTMLTextAreaElement>("textbox", {
    name: "Git URL",
  });
  const ref = screen.getByRole<HTMLInputElement>("textbox", {
    name: /Git ref/,
  });
  const submit = screen.getByRole("button", { name: "Inspect project" });
  return { url, ref, submit, calls };
}
function edit(input: HTMLElement, value: string) {
  fireEvent.change(input, { target: { value } });
}

test("opens and edits without any requests, retains literal input and preference focus", async () => {
  const { url, ref, calls } = open();
  expect(document.activeElement).toBe(url);
  expect(screen.getByText(/read-only access/)).toBeTruthy();
  expect(url.name + ref.name).toBe("");
  edit(url, "https://repo.test/source");
  edit(ref, "release/next");
  const ru = screen.getByRole("button", { name: /Russian/ });
  await userEvent.click(ru);
  expect(document.activeElement).toBe(ru);
  expect(screen.getByRole("button", { name: "Проверить проект" })).toBeTruthy();
  expect(url.value).toBe("https://repo.test/source");
  expect(ref.value).toBe("release/next");
  expect(calls).toEqual([]);
});

test("rejects unsafe URLs in the form before bootstrap without echoing them", () => {
  const { url, submit, calls } = open();
  for (const value of [
    "",
    "/tmp/local",
    "ssh://host/path",
    "http://host/path",
    "https://host:99999/path",
    "https://user:synthetic@host/path",
    "https://host/path?synthetic",
    "https://host/path#synthetic",
    "https://host/repo.git ",
  ]) {
    edit(url, value);
    fireEvent.click(submit);
    expect(document.activeElement).toBe(url);
    expect(url.getAttribute("aria-invalid")).toBe("true");
    const error = screen.getByText(/Enter an HTTPS/);
    expect(url.getAttribute("aria-describedby")?.split(" ")).toContain(
      error.id,
    );
    // A textarea's textContent includes the value being corrected.
    expect(
      screen.queryAllByText(/synthetic/).every((node) => node === url),
    ).toBe(true);
    expect(error.textContent).not.toContain("synthetic");
    expect(location.hash).toBe("#/assessment");
  }
  expect(calls).toEqual([]);
});

const session = { setup_expires_at: "2099-01-02T03:04:05Z" };
const cap = {
  languages: ["go", "future"],
  adapters: [],
  limits: { timeout_ns: 10, output_bytes: 10, scenario_concurrency: 2 },
};
const project = "https://repo.test/source";
const revision = "ababababab".repeat(4);
const target = { id: "api", language: "future", path: "services/api" };
const inspection = { revision, targets: [target], has_repository_config: true };

test.each(["", "  ", "fix/typo", "v1.0", revision])(
  "pins the resolved revision separately from ref %s",
  async (ref) => {
    const form = open(session, cap, inspection);
    edit(form.url, project);
    edit(form.ref, ref);
    fireEvent.click(form.submit);
    await screen.findByText(revision);
    expect(screen.getByText(".gateproof.yaml found")).toBeTruthy();
    expect(
      form.calls.map((r) => `${r.method} ${new URL(r.url).pathname}`),
    ).toEqual([
      "POST /api/v1/session",
      "GET /api/v1/capabilities",
      "POST /api/v1/projects/inspect",
    ]);
    expect(await form.calls[2]?.json()).toEqual(
      ref.trim() ? { url: project, ref } : { url: project },
    );
    expect(form.ref.value).toBe(ref);
    const radio = screen.getByRole<HTMLInputElement>("radio", {
      name: /api.*future.*services\/api/,
    });
    expect(radio.checked).toBe(false);
    fireEvent.click(radio);
    expect(radio.checked).toBe(true);
  },
);

test("supports only current, unique candidates, protects hostile labels and clears prior choices", async () => {
  const hostile = "<img src='/private'>";
  const form = open(
    session,
    cap,
    {
      ...inspection,
      has_repository_config: false,
      targets: [
        { ...target, id: "ambiguous" },
        { ...target, id: "ambiguous", language: "GO", path: "." },
        { ...target, id: "other", language: "GO" },
        target,
        { ...target, id: "worker", language: "go", path: hostile },
      ],
    },
    session,
    cap,
    { ...inspection, targets: [] },
  );
  edit(form.url, project);
  fireEvent.click(form.submit);
  await screen.findByText(".gateproof.yaml not found");
  const radios = screen.getAllByRole<HTMLInputElement>("radio");
  expect(radios.map((r) => r.disabled)).toEqual([
    true,
    true,
    true,
    false,
    false,
  ]);
  expect(screen.getAllByText(/Duplicate target ID/)).toHaveLength(2);
  expect(screen.getByText(/Unsupported language/)).toBeTruthy();
  expect(screen.getByText(hostile)).toBeTruthy();
  expect(document.querySelector("img")).toBeNull();
  const worker = screen.getByRole<HTMLInputElement>("radio", {
    name: /worker/,
  });
  const api = screen.getByRole<HTMLInputElement>("radio", { name: /^api/ });
  fireEvent.click(worker);
  expect(worker.checked).toBe(true);
  fireEvent.click(api);
  expect(api.checked).toBe(true);
  expect(worker.checked).toBe(false);
  fireEvent.click(screen.getByRole("button", { name: "Dark theme" }));
  fireEvent.click(screen.getByRole("button", { name: /Russian/ }));
  expect(api.checked).toBe(true);
  expect(screen.getByText(revision)).toBeTruthy();
  expect(form.calls).toHaveLength(3);
  edit(form.ref, "edit");
  edit(form.ref, "");
  expect(screen.queryByText(revision)).toBeNull();
  expect(screen.queryByRole("radio")).toBeNull();
  fireEvent.click(form.submit);
  await screen.findByText("Объекты оценки не найдены.");
  expect(form.calls).toHaveLength(6);
  edit(form.url, `${project}-2`);
  expect(screen.queryByText(revision)).toBeNull();
});

test.each([
  [400, "BAD_REQUEST", /Check the repository URL/],
  [403, "POLICY_DENIED", /Access denied/],
  [422, "UNSUPPORTED_LANGUAGE", /Unsupported language/],
  [503, "SERVICE_UNAVAILABLE", /Service unavailable/],
] as const)(
  "shows safe error %s and permits explicit retry",
  async (status, code, text) => {
    const form = open(
      session,
      cap,
      Response.json({ code }, { status }),
      session,
      cap,
      inspection,
    );
    edit(form.url, project);
    fireEvent.click(form.submit);
    await screen.findByText(text);
    expect(form.calls).toHaveLength(3);
    expect(form.url.value).toBe(project);
    fireEvent.click(form.submit);
    await screen.findByText(revision);
    expect(screen.queryByText(text)).toBeNull();
    expect(form.calls).toHaveLength(6);
  },
);

test.each([
  [{ setup_expires_at: "invalidZ" }],
  [session, new Error("synthetic")],
  [session, cap, new Response("<html>synthetic</html>")],
  [session, cap, { ...inspection, revision: "synthetic" }],
])(
  "stops and conceals malformed responses and transport errors",
  async (...responses) => {
    const form = open(...responses);
    edit(form.url, project);
    fireEvent.click(form.submit);
    await screen.findByText(/Could not inspect/);
    expect(form.calls).toHaveLength(responses.length);
    expect(document.body.textContent).not.toContain("synthetic");
    expect(form.url.value).toBe(project);
  },
);

for (const stage of ["capabilities", "inspect"]) {
  test.each(["en", "ru"])(
    `guides repeated ${stage} access loss in %s`,
    async (locale) => {
      const attempt = () => [
        session,
        ...(stage === "inspect" ? [cap] : []),
        new Response(null, { status: 401 }),
      ];
      const f = open(...attempt(), ...attempt());
      const ru = locale === "ru";
      if (ru)
        await userEvent.click(screen.getByRole("button", { name: /Russian/ }));
      for (const count of [1, 2]) {
        edit(f.url, project);
        fireEvent.click(f.submit);
        const message = await screen.findByText(
          ru ? /Доступ завершён/ : /Access ended/,
        );
        expect(message.textContent).toMatch(
          ru ? /в другом профиле браузера/ : /another browser profile/,
        );
        expect(message.textContent).not.toMatch(/сесси|session|cookie/i);
        expect(f.url.value).toBe("");
        expect(f.calls).toHaveLength(count * (stage === "inspect" ? 3 : 2));
      }
    },
  );
  test.each([
    Response.json({ code: "SESSION_UNAVAILABLE" }, { status: 401 }),
    new Response("{bad", {
      status: 401,
      headers: { "Content-Type": "application/json" },
    }),
    new Response("synthetic", { status: 401 }),
    Response.json({ bad: "synthetic" }, { status: 401 }),
  ])(`prioritizes 401 over ${stage} response errors`, async (failure) => {
    const f = open(
      session,
      ...(stage === "inspect" ? [cap] : []),
      failure.clone(),
    );
    edit(f.url, project);
    edit(f.ref, "v1");
    fireEvent.click(f.submit);
    await screen.findByText(/Access ended/);
    expect(f.url.value + f.ref.value).toBe("");
    expect(f.calls).toHaveLength(stage === "inspect" ? 3 : 2);
    expect(document.body.textContent).not.toContain("synthetic");
  });
}

function deferred() {
  let resolve!: (value: unknown) => void;
  const promise = new Promise<unknown>((complete) => {
    resolve = complete;
  });
  return { promise, resolve };
}

test("edits cancel pending work, stale 401 cannot erase newer setup", async () => {
  const delayed = deferred();
  const f = open(
    session,
    cap,
    delayed.promise,
    session,
    cap,
    inspection,
    session,
    cap,
    inspection,
  );
  edit(f.url, project);
  fireEvent.click(f.submit);
  await waitFor(() => expect(f.calls).toHaveLength(3));
  expect(screen.getByRole("status").textContent).toContain("Inspecting");
  fireEvent.click(f.submit);
  edit(f.ref, "main");
  fireEvent.click(f.submit);
  await screen.findByText(revision);
  const radio = screen.getByRole<HTMLInputElement>("radio");
  fireEvent.click(radio);
  await act(async () => delayed.resolve(new Response("bad", { status: 401 })));
  expect(f.calls).toHaveLength(6);
  expect(screen.queryByText(/Access ended/)).toBeNull();
  expect(f.url.value).toBe(project);
  expect(radio.checked).toBe(true);
  fireEvent.click(f.submit);
  expect(screen.queryByRole("radio")).toBeNull();
  await screen.findByText(revision);
  expect(screen.getByRole<HTMLInputElement>("radio").checked).toBe(false);
});

test("leaving during capabilities prevents subsequent inspection", async () => {
  const delayed = deferred();
  const f = open(session, delayed.promise);
  edit(f.url, project);
  fireEvent.click(f.submit);
  await waitFor(() => expect(f.calls).toHaveLength(2));
  await act(async () => {
    screen.getByRole("link", { name: "Home" }).click();
    delayed.resolve(cap);
    await new Promise((resolve) => setTimeout(resolve, 0));
  });
  expect(f.calls).toHaveLength(2);
  await userEvent.click(
    screen.getByRole("link", { name: "Online Assessment" }),
  );
  expect(screen.queryByRole("textbox")).toBeNull();
});

test.each([
  "pending",
  "complete",
  "hidden",
  "editing",
  "already expired",
  "pagehide",
])("clears drafts and ignores late responses on %s", async (phase) => {
  vi.useFakeTimers();
  const expires_at = new Date(
    Date.now() + (phase === "already expired" ? -1 : 2000),
  ).toISOString();
  const delayed = deferred();
  const f = open(
    { setup_expires_at: expires_at },
    cap,
    phase === "pending" ? delayed.promise : inspection,
  );
  edit(f.url, project);
  await act(async () => {
    fireEvent.click(f.submit);
  });
  if (phase === "already expired") expect(f.calls).toHaveLength(1);
  else expect(f.calls).toHaveLength(3);
  if (!["pending", "already expired"].includes(phase)) {
    const radio = screen.getByRole("radio");
    fireEvent.click(radio);
  }
  if (phase === "editing") edit(f.ref, "edit");
  if (phase === "pagehide") {
    fireEvent(window, new Event("pagehide"));
    fireEvent(window, new PageTransitionEvent("pageshow", { persisted: true }));
    expect(screen.queryByRole("textbox")).toBeNull();
  } else {
    if (phase === "hidden") {
      vi.setSystemTime(Date.now() + 3000);
      fireEvent(document, new Event("visibilitychange"));
    } else act(() => vi.advanceTimersByTime(2001));
    expect(f.url.value + f.ref.value).toBe("");
    expect(screen.getByText(/Access ended/)).toBeTruthy();
  }
  await act(async () => delayed.resolve(inspection));
  expect(screen.queryByText(revision)).toBeNull();
  expect(screen.queryByRole("radio")).toBeNull();
});

test("editing the ref after results keeps focus there, invalid resubmission returns to the URL", async () => {
  const f = open(session, cap, inspection);
  edit(f.url, project);
  fireEvent.click(f.submit);
  await screen.findByText(revision);
  await userEvent.type(f.ref, "v1");
  expect(f.ref.value).toBe("v1");
  expect(document.activeElement).toBe(f.ref);
  edit(f.url, "");
  await userEvent.click(f.submit);
  await userEvent.click(f.submit);
  expect(document.activeElement).toBe(f.url);
});
