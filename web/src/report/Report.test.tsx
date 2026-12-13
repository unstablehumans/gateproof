import { readFileSync } from "node:fs";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { App } from "../app/App";
import { matches, type Wire } from "../shared/api/validate";

function example(index = 0) {
  const report: unknown = JSON.parse(
    readFileSync("../api/examples/reports.json", "utf8"),
  )[index].response;
  if (!matches("Report", report)) throw new Error("Invalid example");
  return report;
}
const id = example().assessment_id;
const other = id.replace("0001", "0002");
const path = (key: string) => `#/assessment/${key}/report`;
const session = { expires_at: "2099-01-02T03:04:05Z" };
const snapshot: Wire["Snapshot"] = {
  ...session,
  assessment_id: id,
  state: "COMPLETED",
  baseline: [],
  completed: 1,
  total: 1,
  logs: [],
  truncated: false,
  sequence: 10,
  report: "available",
};

function open(...responses: unknown[]) {
  const requests: string[] = [];
  vi.stubGlobal("fetch", async (request: Request) => {
    requests.push(`${request.method} ${new URL(request.url).pathname}`);
    const item = await responses.shift();
    if (item instanceof Error) throw item;
    return item instanceof Response ? item : Response.json(item);
  });
  history.replaceState(null, "", path(id));
  render(<App />);
  return requests;
}
async function show(report: Wire["Report"]) {
  const requests = open(
    session,
    { ...snapshot, state: report.state, baseline: report.baseline },
    report,
  );
  await screen.findByText(id);
  return requests;
}
function region(name: string) {
  return within(screen.getByRole("region", { name }));
}
function value(label: string, scope: ReturnType<typeof within> = screen) {
  return scope.getByText(
    (_: string, el: Element | null) => el?.textContent === label,
    {
      selector: "dt",
    },
  ).nextElementSibling?.textContent;
}
afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
  localStorage.clear();
  history.replaceState(null, "", "/");
});

test("only reads the selected report and keeps its identity and focus across preferences", async () => {
  const report = example();
  const requests = await show(report);
  expect(screen.getByRole("link", { current: "page" }).textContent).toBe(
    "Online Assessment",
  );
  expect(screen.getAllByRole("heading", { level: 1 })).toHaveLength(1);
  expect(screen.getByText(/03:04:05 UTC/)).toBeTruthy();
  for (const [label, text] of Object.entries({
    Revision: report.project.revision,
    Target: "api",
    Language: "go",
    Path: "services/api",
    go: "1.24",
    toolchain: "go1.24.2",
    Profile: "custom",
    Scenarios: "1",
    Schema: "1",
    Engine: "0.1.0",
    Catalog: "sample-1",
    Duration: "4.5 sec",
  }))
    expect(value(label)).toBe(text);
  const user = userEvent.setup();
  const russian = screen.getByRole("button", { name: /Russian/ });
  russian.focus();
  await user.keyboard("{Enter}");
  expect(document.activeElement).toBe(russian);
  expect(value("Длительность")).toBe("4,5 с");
  expect(screen.getByText(report.project.revision)).toBeTruthy();
  await user.click(screen.getByRole("button", { name: "Тёмная тема" }));
  expect(screen.getByText(id)).toBeTruthy();
  expect(requests).toEqual([
    "GET /api/v1/session",
    `GET /api/v1/assessments/${id}`,
    `GET /api/v1/assessments/${id}/report`,
  ]);
});

test("sparse facts and hostile gate labels never invent results or render HTML", async () => {
  const r = example();
  r.project.revision = "";
  r.target = { language: "future-lang", id: "a".repeat(150), path: "." };
  const gate = r.baseline[0];
  if (!gate) throw new Error("Missing baseline");
  gate.name = '<img src="/private">';
  gate.exit_code = 17;
  gate.timed_out = false;
  r.error = "synthetic-private";
  await show(r);
  expect(value("Revision")).toBe("Unavailable");
  expect(value("Language")).toBe("future-lang");
  expect(screen.queryByText("toolchain")).toBeNull();
  const row = screen.getByText(gate.name).closest("li");
  if (!row) throw new Error("Missing gate");
  expect(row.textContent).toContain("Passed");
  expect(row.textContent).toContain("BlockingNo");
  expect(row.textContent).toContain("Exit code17");
  expect(row.textContent).toContain("Timed outNo");
  expect(document.querySelector("img")).toBeNull();
  expect(document.body.textContent).not.toContain("synthetic-private");
  expect(localStorage.length + sessionStorage.length).toBe(0);
});

test("overall and category counts and rates come from the document independently", async () => {
  const r = example();
  const m = r.metrics;
  r.categories = [
    {
      category: "ALPHA",
      metrics: {
        ...m,
        evaluated: 34,
        invalid: 9,
        detection_rate: { value: 0.7777, available: true },
      },
    },
    { category: "BETA", metrics: example(1).metrics },
  ];
  await show(r);
  const overall = region("Effectiveness");
  for (const [label, text] of Object.entries({
    Evaluated: "1",
    Applicable: "1",
    Detection: "100%",
    Prevention: "0%",
    Miss: "0%",
    Escape: "100%",
    Coverage: "100%",
    BLOCKED: "0",
    DETECTED: "1",
    MISSED: "0",
    NOT_APPLICABLE: "0",
    INVALID: "0",
    INCONCLUSIVE: "0",
    ERROR: "0",
    TIMEOUT: "0",
    CANCELLED: "0",
  }))
    expect(value(label, overall)).toBe(text);
  expect(value("Detection", region("ALPHA"))).toBe("77.77%");
  expect(value("Evaluated", region("ALPHA"))).toBe("34");
  expect(value("INVALID", region("ALPHA"))).toBe("9");
  expect(value("Detection", region("BETA"))).toBe("N/A");
  expect(screen.getByText(/merge/)).toBeTruthy();
});

test("partial report keeps cancellation, zero and unavailable separate", async () => {
  const r = example(1);
  r.baseline = [];
  r.selection.scenarios = 2;
  r.metrics.detection_rate.value = 1;
  await show(r);
  const overall = region("Effectiveness");
  expect(value("Detection", overall)).toBe("N/A");
  expect(value("Coverage", overall)).toBe("0%");
  expect(value("Scenarios")).toBe("2");
  expect(screen.getByRole("status").textContent).toContain("1 of 1");
  expect(table("Scenario results").getAllByRole("rowheader")).toHaveLength(1);
  expect(
    table("Scenario × Gate").getByText("Verdict unavailable"),
  ).toBeTruthy();
  expect(value("CANCELLED", overall)).toBe("1");
  expect(screen.getByText("Completeness unknown")).toBeTruthy();
  expect(screen.getByText("No baseline outcomes recorded.")).toBeTruthy();
  expect(region("Categories").getByText("Unavailable")).toBeTruthy();
  expect(
    region("High and critical escapes").getByText("Unavailable"),
  ).toBeTruthy();
});

test.each([0, 2])(
  "explicit empty summaries, evaluated %i",
  async (evaluated) => {
    const r = example();
    r.incomplete = false;
    r.categories = [];
    r.scenarios = [];
    r.high_critical = {
      evaluated,
      scenario_ids: [],
      escape_rate: { value: 0, available: evaluated > 0 },
    };
    await show(r);
    expect(screen.getByText("Complete")).toBeTruthy();
    expect(screen.getByText("No category entries.")).toBeTruthy();
    const high = region("High and critical escapes");
    expect(high.getByText("No escapes listed.")).toBeTruthy();
    expect(value("Escape", high)).toBe(evaluated ? "0%" : "N/A");
    expect(value("Evaluated", high)).toBe(String(evaluated));
  },
);

test("matches listed escapes by unique ID and retains independent warnings", async () => {
  const r = example();
  const first = r.scenarios[0];
  if (!first || !r.high_critical) throw new Error("Missing scenario");
  r.scenarios.push(
    { ...first, id: "LOW", severity: "low", verdict: "BLOCKED" },
    {
      ...first,
      id: "CRIT",
      severity: "critical",
      verdict: "MISSED",
      incomplete: false,
    },
    ...[1, 2].map(() => ({ ...first, id: "DUP", incomplete: false })),
  );
  r.high_critical.scenario_ids = ["CRIT", first.id, "DUP", "UNKNOWN"];
  await show(r);
  expect(screen.getByText("COMPLETED")).toBeTruthy();
  expect(screen.getByText("Incomplete report")).toBeTruthy();
  expect(
    region("High and critical escapes").getAllByText("REL-001"),
  ).toHaveLength(1);
  const high = region("High and critical escapes");
  const rows = high.getAllByRole("listitem").map((row) => row.textContent);
  expect(rows).toEqual([
    "CRITMISSEDcritical",
    "REL-001DETECTEDhighIncomplete coverage",
    "DUPDetails unavailable",
    "UNKNOWNDetails unavailable",
  ]);
  expect(
    region("Scenarios with incomplete checks").getByText("LOW").closest("li")
      ?.textContent,
  ).toContain("BLOCKED");
});

test("near-boundary percentages and sub-millisecond times retain precision", async () => {
  const r = example();
  r.duration = 1;
  r.metrics.detection_rate.value = 0.999999;
  r.metrics.miss_rate.value = 0.000001;
  await show(r);
  const overall = region("Effectiveness");
  expect(value("Detection", overall)).toBe(">99.99%");
  expect(value("Miss", overall)).toBe("<0.01%");
  expect(value("Duration")).toBe("0.000000001 sec");
  await userEvent.click(screen.getByRole("button", { name: /Russian/ }));
  expect(value("Длительность")).toBe("0,000000001 с");
  expect(screen.getByText(/>99,99/)).toBeTruthy();
});

test.each([true, false])(
  "failed baseline stops before effectiveness, document %s",
  async (available) => {
    const r = example();
    r.state = "BASELINE_FAILED";
    r.scenarios = [];
    r.baseline = r.baseline.map((g) => ({
      ...g,
      successful: false,
      timed_out: true,
    }));
    const requests = open(
      session,
      {
        ...snapshot,
        completed: 0,
        state: r.state,
        baseline: r.baseline,
        report: available ? "available" : "unavailable",
      },
      r,
    );
    await screen.findByText("BASELINE_FAILED");
    expect(screen.getByText(/stopped before/)).toBeTruthy();
    expect(region("Baseline").getAllByText("Failed")).toHaveLength(2);
    expect(
      region("Baseline").getByText("vet").closest("li")?.textContent,
    ).toContain("Timed outYes");
    expect(screen.queryByText("Effectiveness")).toBeNull();
    expect(screen.queryByText("Scenario analysis")).toBeNull();
    expect(screen.queryByText("High and critical escapes")).toBeNull();
    expect(requests).toHaveLength(available ? 3 : 2);
  },
);

test.each(["pending", "unavailable"])(
  "snapshot %s prevents report reads",
  async (report) => {
    const requests = open(session, {
      ...snapshot,
      report,
      state: report === "pending" ? "RUNNING" : "TIMEOUT",
    });
    expect(screen.getByRole("status").textContent).toContain("Loading");
    await screen.findByText(
      report === "pending" ? "Report pending" : "Report unavailable",
    );
    expect(requests).toHaveLength(2);
    expect(screen.queryByText("Effectiveness")).toBeNull();
    expect(screen.queryByText("Scenario analysis")).toBeNull();
  },
);

test.each([
  [409, "REPORT_PENDING", "Report pending"],
  [409, "REPORT_UNAVAILABLE", "Report unavailable"],
  [401, "SESSION_UNAVAILABLE", "Session unavailable"],
  [404, "NOT_FOUND", "Report not found"],
] as const)(
  "handles %s %s without disclosure",
  async (status, code, message) => {
    const requests = open(
      session,
      snapshot,
      Response.json({ code }, { status }),
    );
    await screen.findByText(message);
    expect(screen.queryByText("Effectiveness")).toBeNull();
    expect(screen.queryByText("Scenario analysis")).toBeNull();
    expect(requests).toHaveLength(3);
  },
);

test.each([
  ["malformed", snapshot, { bad: "synthetic-private" }],
  ["HTML", snapshot, new Response("synthetic-private", { status: 503 })],
  ["offline", snapshot, new Error("synthetic-private")],
  ["state", snapshot, example(1)],
  ["report ID", snapshot, { ...example(), assessment_id: other }],
  ["status ID", { ...snapshot, assessment_id: other }, example()],
  ["deadline", { ...snapshot, expires_at: "2098-01-02T03:04:05Z" }, example()],
])("fails safely on %s", async (_, status, report) => {
  open(session, status, report);
  await screen.findByText("Could not load report");
  expect(screen.queryByText("Scenario analysis")).toBeNull();
  expect(document.body.textContent).not.toMatch(
    /synthetic-private|REL-001|COMPLETED/,
  );
});

function delayed() {
  let resolve!: (data: unknown) => void;
  const promise = new Promise<unknown>((done) => {
    resolve = done;
  });
  return { promise, resolve };
}
test.each([true, false])(
  "expiry clears data, pending read %s",
  async (pending) => {
    vi.useFakeTimers({ toFake: ["Date", "setTimeout", "clearTimeout"] });
    const expiry = { expires_at: new Date(Date.now() + 3000).toISOString() };
    const late = delayed();
    await act(async () => {
      open(
        expiry,
        { ...snapshot, ...expiry },
        pending ? late.promise : example(),
      );
    });
    expect(screen.queryByText(id) !== null).toBe(!pending);
    if (!pending)
      fireEvent.change(screen.getByRole("combobox", { name: "Gate" }), {
        target: { value: "unit" },
      });
    await act(async () => vi.advanceTimersByTimeAsync(3000));
    expect(screen.queryByRole("table")).toBeNull();
    expect(screen.queryByRole("combobox")).toBeNull();
    await act(async () => late.resolve(example()));
    expect(screen.getByText("Session unavailable")).toBeTruthy();
    expect(screen.queryByText(id)).toBeNull();
  },
);

test("restoring from page cache requires fresh authorization", async () => {
  const requests = open(
    session,
    snapshot,
    example(),
    Response.json({ code: "SESSION_UNAVAILABLE" }, { status: 401 }),
  );
  await screen.findByText(id);
  await userEvent.selectOptions(
    screen.getByRole("combobox", { name: "Gate" }),
    "vet",
  );
  act(() => {
    window.dispatchEvent(
      new PageTransitionEvent("pagehide", { persisted: true }),
    );
  });
  expect(screen.queryByText(id)).toBeNull();
  act(() => {
    window.dispatchEvent(
      new PageTransitionEvent("pageshow", { persisted: true }),
    );
  });
  await screen.findByText("Session unavailable");
  expect(screen.queryByRole("combobox")).toBeNull();
  expect(requests).toHaveLength(4);
});

test.each([example(), new Error("late")])(
  "old response cannot replace current results %#",
  async (response) => {
    const late = delayed();
    let requests: string[] = [];
    await act(async () => {
      requests = open(
        session,
        snapshot,
        late.promise,
        session,
        { ...snapshot, assessment_id: other },
        { ...example(), assessment_id: other },
      );
    });
    expect(requests).toHaveLength(3);
    act(() => {
      history.pushState(null, "", path(other));
      window.dispatchEvent(new PopStateEvent("popstate"));
    });
    await screen.findByText(other);
    await act(async () => late.resolve(response));
    expect(screen.getByText(other)).toBeTruthy();
    expect(screen.queryByText(id)).toBeNull();
    expect(document.activeElement).toBe(screen.getByRole("main"));
  },
);

test("invalid ID never starts access", async () => {
  const fetch = vi.fn();
  vi.stubGlobal("fetch", fetch);
  history.replaceState(null, "", path("sensitive-input"));
  render(<App />);
  await screen.findByText("Scenario verdicts");
  expect(fetch).not.toHaveBeenCalled();
  expect(document.body.textContent).not.toContain("sensitive-input");
});

test("duplicate identifiers preserve every row without logging report data", async () => {
  const r = example();
  const marker = "synthetic-private";
  const scenario = r.scenarios[0];
  if (!scenario || !r.high_critical) throw new Error("Missing summary");
  r.scenarios = [
    { ...scenario, id: marker },
    { ...scenario, id: marker, verdict: "BLOCKED" },
  ];
  r.high_critical.scenario_ids = [marker, marker];
  r.baseline = r.baseline.map((g) => ({ ...g, name: marker }));
  r.categories = [
    { category: marker, metrics: r.metrics },
    { category: marker, metrics: r.metrics },
  ];
  const errors = vi.spyOn(console, "error");
  const warnings = vi.spyOn(console, "warn");
  const logs = vi.spyOn(console, "log");
  try {
    const requests = await show(r);
    expect(
      region("High and critical escapes").getAllByText("Details unavailable"),
    ).toHaveLength(2);
    expect(
      region("Scenarios with incomplete checks").getAllByRole("listitem"),
    ).toHaveLength(2);
    expect(region("Baseline").getAllByText(marker)).toHaveLength(2);
    expect(region("Categories").getAllByText(marker)).toHaveLength(2);
    expect(
      [
        location.href,
        ...requests,
        JSON.stringify(localStorage),
        JSON.stringify(sessionStorage),
      ].join(" "),
    ).not.toContain(marker);
    for (const spy of [errors, warnings, logs])
      expect(JSON.stringify(spy.mock.calls)).not.toContain(marker);
  } finally {
    vi.restoreAllMocks();
  }
});

function table(name: string) {
  return within(screen.getByRole("table", { name }));
}

test("keeps all scenario verdicts, including unassessed rows without gates", async () => {
  const r = example();
  const first = r.scenarios[0];
  if (!first) throw Error("Missing sample");
  delete r.categories;
  delete r.high_critical;
  const verdicts: Wire["Verdict"][] = [
    "BLOCKED",
    "DETECTED",
    "MISSED",
    "NOT_APPLICABLE",
    "INVALID",
    "INCONCLUSIVE",
    "ERROR",
    "TIMEOUT",
    "CANCELLED",
  ];
  r.scenarios = verdicts.map((verdict, i) => {
    const row: Wire["ScenarioResult"] = {
      ...first,
      verdict,
      version: String(i + 1),
      gates: [],
      incomplete: i === 1,
    };
    if (i === 2) delete row.incomplete;
    return row;
  });
  await show(r);
  const rows = table("Scenario results").getAllByRole("row").slice(1);
  expect(rows).toHaveLength(9);
  rows.forEach((row, i) => {
    const fields = within(row);
    expect(fields.getByRole("rowheader").textContent).toContain("REL-001");
    const verdict = verdicts[i];
    if (!verdict) throw Error("Unexpected row");
    expect(fields.getByText(verdict)).toBeTruthy();
    for (const text of [String(i + 1), "Ignored error", "REL", "high"])
      expect(fields.getByText(text)).toBeTruthy();
    expect(!!fields.queryByText("Incomplete coverage")).toBe(i === 1);
  });
  expect(screen.getByText("No scenario gate runs recorded.")).toBeTruthy();
  expect(
    screen.getByRole("combobox", { name: "Gate" }).hasAttribute("disabled"),
  ).toBe(true);
});

test("associates gate verdicts by exact name within each row, even for repeated IDs", async () => {
  const r = example();
  const row = r.scenarios[0];
  const vet = row?.gates[0];
  const unit = row?.gates[1];
  if (!row || !vet || !unit) throw Error("Missing gates");
  const missing = {
    ...vet,
    blocking: true,
    successful: false,
    exit_code: 1,
    timed_out: true,
  };
  delete missing.verdict;
  r.baseline.push({ ...vet, name: "setup" });
  r.scenarios = [
    row,
    {
      ...row,
      version: "2",
      gates: [unit, missing, { ...vet, name: "Vet", verdict: "ERROR" }],
    },
    { ...row, version: "3", gates: [vet, { ...vet, verdict: "BLOCKED" }] },
  ];
  await show(r);
  const matrix = table("Scenario × Gate");
  expect(matrix.getAllByRole("columnheader").map((h) => h.textContent)).toEqual(
    ["Scenario", "Scenario verdict", "vet", "unit", "Vet"],
  );
  const rows = matrix.getAllByRole("row").slice(1);
  expect(rows).toHaveLength(3);
  const expected = [
    ["DETECTED", "TIMEOUT", "No run recorded"],
    ["Verdict unavailable", "TIMEOUT", "ERROR"],
    ["Ambiguous gate", "No run recorded", "No run recorded"],
  ];
  rows.forEach((tr, i) => {
    const cells = within(tr).getAllByRole("cell");
    expect(cells[0]?.textContent).toContain("DETECTED");
    expect(cells[0]?.textContent).toContain("Incomplete coverage");
    expect(cells.slice(1).map((cell) => cell.textContent)).toEqual(expected[i]);
  });
});

test.each(["FAILED", "CANCELLED"] as const)(
  "distinguishes no retained scenarios in %s from missing gate verdicts",
  async (state) => {
    const r = example(1);
    r.state = state;
    r.scenarios = [];
    await show(r);
    expect(screen.getByText("No scenarios were reported.")).toBeTruthy();
    expect(screen.queryByRole("combobox")).toBeNull();
    expect(screen.queryByRole("table")).toBeNull();
  },
);

test("filters the same rows by exact scenario fields and gate presence, without changing summaries", async () => {
  const r = example();
  const first = r.scenarios[0];
  const vet = first?.gates[0];
  const unit = first?.gates[1];
  if (!first || !vet || !unit) throw Error("Missing sample");
  const noVerdict = { ...vet };
  delete noVerdict.verdict;
  delete r.categories;
  r.scenarios = [
    first,
    {
      ...first,
      version: "2",
      category: "QLT",
      severity: "low",
      verdict: "INVALID",
      gates: [],
    },
    { ...first, id: "THIRD", severity: "critical", gates: [noVerdict] },
    { ...first, id: "FOURTH", gates: [vet, vet] },
    {
      ...first,
      id: "FIFTH",
      verdict: "ERROR",
      gates: [{ ...vet, name: "Vet" }],
    },
  ];
  const requests = await show(r);
  const user = userEvent.setup();
  const select = (name: string, value: string) =>
    user.selectOptions(screen.getByRole("combobox", { name }), value);
  function check(numbers: number[]) {
    for (const name of ["Scenario × Gate", "Scenario results"]) {
      expect(
        table(name)
          .getAllByRole("rowheader")
          .map((h) => h.querySelector("span")?.textContent),
      ).toEqual(numbers.map((n) => `#${n}`));
    }
  }
  check([1, 2, 3, 4, 5]);
  await select("Category", "QLT");
  check([2]);
  expect(table("Scenario × Gate").getAllByText("No run recorded")).toHaveLength(
    3,
  );
  await select("Status", "DETECTED");
  expect(screen.queryByRole("table")).toBeNull();
  expect(screen.getByRole("status").textContent).toMatch(
    /0 of 5.*No matching scenarios/,
  );
  const reset = screen.getByRole("button", { name: "Reset filters" });
  await user.click(reset);
  expect(document.activeElement).toBe(reset);
  check([1, 2, 3, 4, 5]);
  await select("Gate", "vet");
  check([1, 3, 4]);
  const matrix = table("Scenario × Gate");
  expect(matrix.getByText("Verdict unavailable")).toBeTruthy();
  expect(matrix.getByText("Ambiguous gate")).toBeTruthy();
  expect(matrix.getAllByRole("columnheader")).toHaveLength(3);
  await select("Severity", "high");
  check([1, 4]);
  await select("Status", "DETECTED");
  await select("Category", "REL");
  await select("Gate", "unit");
  check([1]);
  expect(matrix.getByText("TIMEOUT")).toBeTruthy();
  expect(screen.getByRole("status").textContent).toContain("1 of 5");
  expect(value("Evaluated", region("Effectiveness"))).toBe("1");
  expect(value("Scenarios")).toBe("1");
  await user.click(screen.getByRole("button", { name: /Russian/ }));
  await user.click(screen.getByRole("button", { name: "Тёмная тема" }));
  expect(
    table("Результаты сценариев").getByText("Игнорирование ошибки"),
  ).toBeTruthy();
  expect(table("Сценарий × Проверка").getByText("TIMEOUT")).toBeTruthy();
  expect(screen.getByRole("combobox", { name: "Проверка" })).toHaveProperty(
    "value",
    "unit",
  );
  expect(requests).toHaveLength(3);
});

test("treats hostile labels as literal data and forgets selections on replacement", async () => {
  const r = example();
  const row = r.scenarios[0];
  const run = row?.gates[0];
  if (!row || !run) throw Error("Missing sample");
  const marker = '<img src="/synthetic-private">';
  row.description.en = marker;
  row.category = "__proto__";
  run.name = marker;
  const requests = open(
    session,
    snapshot,
    r,
    session,
    { ...snapshot, assessment_id: other },
    { ...example(), assessment_id: other },
  );
  await screen.findByText(id);
  await userEvent.selectOptions(
    screen.getByRole("combobox", { name: "Gate" }),
    marker,
  );
  expect(table("Scenario × Gate").getByText(marker)).toBeTruthy();
  expect(table("Scenario results").getByText(marker)).toBeTruthy();
  expect(table("Scenario results").getByText("__proto__")).toBeTruthy();
  expect(document.querySelector("img")).toBeNull();
  expect(location.hash).toBe(path(id));
  expect(requests).toHaveLength(3);
  expect(localStorage.length + sessionStorage.length).toBe(0);
  act(() => {
    history.pushState(null, "", path(other));
    window.dispatchEvent(new PopStateEvent("popstate"));
  });
  await screen.findByText(other);
  expect(document.body.textContent).not.toContain(marker);
  expect(screen.getByRole("combobox", { name: "Gate" })).toHaveProperty(
    "value",
    "",
  );
});

test("keeps literal All and Все distinct from clearing a gate filter", async () => {
  const r = example();
  const row = r.scenarios[0];
  const run = row?.gates[0];
  if (!row || !run) throw Error("Missing sample");
  row.gates = [
    { ...run, name: "All" },
    { ...run, name: "Все" },
  ];
  await show(r);
  const user = userEvent.setup();
  const gate = screen.getByRole("combobox", { name: "Gate" });
  for (const name of ["All", "Все"]) {
    if (name === "Все")
      await user.click(screen.getByRole("button", { name: /Russian/ }));
    const option = within(gate).getByRole("option", { name });
    await user.selectOptions(gate, option);
    expect(gate).toHaveProperty("value", name);
  }
});
