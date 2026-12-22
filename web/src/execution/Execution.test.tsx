import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { StrictMode } from "react";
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
const id = "deca0001-4123-4fdb-8f6e-0123456789ab";
const path = `#/assessment/${id}/execution`;
const foreign = id.replace("0001", "0002");
const session = { setup_expires_at: "2090-01-01T00:00:00Z" };
const marker = "<img src='/probe'>";
const active: Wire["Snapshot"] = {
  assessment_id: id,
  state: "RUNNING",
  completed: 1,
  total: 2,
  current_gate: "vet",
  active_scenarios: ["REL-001", "REL-002"],
  sequence: 8,
  baseline: [
    {
      name: "unit",
      successful: true,
      blocking: false,
      exit_code: 2,
      timed_out: false,
      findings: 0,
      duration: 1,
      executable: "checker",
    },
  ],
  logs: [{ level: "info", message: marker }],
  truncated: false,
  report: "pending",
};
const terminal = {
  expires_at: "2090-01-02T00:00:00Z",
  ...active,
  current_gate: undefined,
  active_scenarios: undefined,
  state: "COMPLETED",
  completed: 2,
  report: "available",
  sequence: 10,
};
const click = (name: string) =>
  fireEvent.click(screen.getByRole("button", { name }));
const cancel = "Cancel assessment";
const retry = "Check status";
class Stream {
  closed = false;
  onmessage?: (m: unknown) => void;
  onerror?: () => void;
  constructor(readonly url: string) {}
  close() {
    this.closed = true;
  }
  emit(
    seq: number,
    data: unknown = {
      kind: "log",
      payload: { level: "info", message: "update" },
    },
  ) {
    this.onmessage?.({
      lastEventId: String(seq),
      data: JSON.stringify({
        assessment_id: id,
        sequence: seq,
        ...(data as object),
      }),
    });
  }
}
function held() {
  let resolve!: (value: unknown) => void;
  const promise = new Promise<unknown>((r) => {
    resolve = r;
  });
  return { promise, resolve };
}
async function open(snapshot: unknown = active, location = path) {
  const streams: Stream[] = [];
  const requests: Request[] = [];
  const replies: unknown[] = [session, snapshot];
  vi.stubGlobal(
    "EventSource",
    class extends Stream {
      constructor(url: string) {
        super(url);
        streams.push(this);
      }
    },
  );
  vi.stubGlobal("fetch", async (r: Request, init?: RequestInit) => {
    requests.push(new Request(r, init));
    const result = await replies.shift();
    if (result instanceof Error) throw result;
    return result instanceof Response ? result : Response.json(result);
  });
  history.replaceState(null, "", location);
  await act(async () => {
    render(
      <StrictMode>
        <App />
      </StrictMode>,
    );
  });
  function stream() {
    const current = streams.at(-1);
    if (!current) throw Error("No execution subscription");
    return current;
  }
  async function step(reply: unknown, run: () => void) {
    replies.push(reply);
    await act(async () => {
      run();
    });
  }
  return { requests, replies, streams, stream, step };
}
test("malformed route never attempts recovery", async () => {
  const { requests } = await open(active, "#/assessment/bad/execution");
  expect(location.hash).toBe("#/");
  expect(requests).toHaveLength(0);
});
test.each(["QUEUED", "PREPARING", "BASELINE", "RUNNING", "FINALIZING"])(
  "authorized %s renders only current data",
  async (state) => {
    const { requests, stream } = await open({ ...active, state });
    expect(requests.map((r) => [r.method, new URL(r.url).pathname])).toEqual([
      ["GET", "/api/v1/session"],
      ["GET", `/api/v1/assessments/${id}`],
    ]);
    expect(stream().url).toBe(
      `/api/v1/assessments/${id}/events?activity=1&after=8`,
    );
    for (const value of [
      id,

      state,
      "1 / 2",
      "REL-001",
      "REL-002",
      "vet",
      "unit",
      "Passed",
      "Exit code",
      "Blocking",
      "Timed out",
      marker,
      "Report pending",
    ])
      expect(document.body.textContent).toContain(value);
    expect(document.querySelector("img")).toBeNull();
    expect(screen.queryByRole("link", { name: "Open report" })).toBeNull();
    click("RU · Russian");
    expect(screen.getByText("Базовая проверка")).toBeTruthy();
    expect(requests).toHaveLength(2);
  },
);
test("zero counts and empty baseline and logs have distinct empty states", async () => {
  await open({ ...active, completed: 0, total: 0, baseline: [], logs: [] });
  expect(document.body.textContent).toContain("0 / 0");
  expect(document.body.textContent).not.toContain("%");
  expect(screen.getByText(/No baseline/)).toBeTruthy();
  expect(screen.getByText(/No log/)).toBeTruthy();
});
test.each(["COMPLETED", "CANCELLED", "TIMEOUT", "FAILED"])(
  "available report for %s never starts stream or downloads by itself",
  async (state) => {
    const { streams, requests } = await open({ ...terminal, state });
    expect(screen.getByText(state)).toBeTruthy();
    expect(
      screen.getByRole("link", { name: "Open report" }).getAttribute("href"),
    ).toBe(`#/assessment/${id}/report`);
    expect(streams).toHaveLength(0);
    expect(requests).toHaveLength(2);
    expect(screen.queryByRole("button", { name: cancel })).toBeNull();
  },
);
test("failed baseline preserves individual gate failure without report", async () => {
  await open({
    ...terminal,
    state: "BASELINE_FAILED",
    completed: 0,
    baseline: [{ ...active.baseline[0], successful: false }],
    report: "unavailable",
  });
  for (const text of [
    "BASELINE_FAILED",
    "Failed",
    "Report unavailable",
    "unit",
  ])
    expect(screen.getByText(text)).toBeTruthy();
  expect(screen.getByText(/before scenarios ran/)).toBeTruthy();
  expect(screen.queryByRole("link", { name: "Open report" })).toBeNull();
});
test.each([
  { assessment_id: foreign },
  { expires_at: "2091-02-01T00:00:00Z" },
  { completed: 3 },
  { report: "available" },
  { logs: [{ level: "info", message: "x\ny" }] },
  { logs: [{ level: "info", message: "x".repeat(513) }] },
])(
  "inconsistent status %j is withheld until manual recovery",
  async (fields) => {
    const { step, streams } = await open({ ...active, ...fields });
    expect(streams).toHaveLength(0);
    expect(document.body.textContent).not.toContain(marker);
    await step(active, () => click(retry));
    expect(streams).toHaveLength(1);
  },
);
test("coalesces updates, ignores duplicates and replaces the tail", async () => {
  const { requests, step, stream, replies } = await open();
  const wait = held();
  await step(wait.promise, () => {
    stream().emit(9);
    stream().emit(9);
    stream().emit(10);
  });
  expect(requests).toHaveLength(3);
  const logs = Array.from({ length: 100 }, (_, i) => ({
    level: "warning",
    message: `masked-${i}`,
  }));
  replies.push({ ...active, sequence: 11, logs, truncated: true });
  await act(async () => wait.resolve({ ...active, sequence: 9 }));
  expect(requests).toHaveLength(4);
  expect(screen.getByText(/Earlier log/)).toBeTruthy();
  expect(screen.getAllByText(/^masked-/)).toHaveLength(100);
  expect(document.body.textContent).not.toContain(marker);
  await act(async () => stream().emit(11));
  expect(requests).toHaveLength(4);
});
test.each(["gap", "disconnect", "reset", "foreign", "frame", "malformed"])(
  "reconnect after %s closes before new status and resumes from returned cursor",
  async (kind) => {
    const { stream, step, requests } = await open();
    const first = stream();
    await step({ ...active, sequence: 12 }, () => {
      if (kind === "gap") first.emit(12);
      else if (kind === "disconnect") first.onerror?.();
      else if (kind === "foreign")
        first.emit(9, {
          assessment_id: foreign,
          kind: "log",
          payload: active.logs[0],
        });
      else if (kind === "frame")
        first.emit(10, { sequence: 9, kind: "log", payload: active.logs[0] });
      else
        first.onmessage?.({
          data: kind === "reset" ? '{"kind":"reset"}' : "{",
        });
      expect(first.closed).toBe(true);
    });
    expect(stream().url).toMatch(/after=12$/);
    first.onerror?.();
    expect(requests).toHaveLength(3);
  },
);
test("stale read stops without looping and manual retry checks the cursor", async () => {
  const { stream, step, requests, streams } = await open();
  await step(active, () => stream().emit(9));
  expect(stream().closed).toBe(true);
  expect(requests).toHaveLength(3);
  await step(active, () => click(retry));
  expect(streams).toHaveLength(1);
  await step({ ...active, sequence: 9 }, () => click(retry));
  expect(streams).toHaveLength(2);
});
test("a terminal event supersedes pending progress, requires status and stops", async () => {
  const { stream, step, requests } = await open();
  const wait = held();
  await step(wait.promise, () => stream().emit(9));
  const final = held();
  await step(final.promise, () =>
    stream().emit(10, {
      kind: "state_changed",
      payload: { state: "COMPLETED" },
    }),
  );
  expect(stream().closed).toBe(true);
  expect(requests[2]?.signal.aborted).toBe(true);
  expect(screen.queryByText("COMPLETED")).toBeNull();
  expect(screen.queryByText(/Connection interrupted/)).toBeNull();
  await act(async () => final.resolve(terminal));
  await act(async () => wait.resolve(new Response(null, { status: 401 })));
  expect(screen.getByText("COMPLETED")).toBeTruthy();
});
test.each([401, 404, 200])(
  "second disconnect checks access even with no resubscription left (%i)",
  async (status) => {
    const { streams, stream, step, requests } = await open();
    await step(active, () => stream().onerror?.());
    await step(
      status === 200 ? active : new Response(new ReadableStream(), { status }),
      () => stream().onerror?.(),
    );
    expect(streams).toHaveLength(2);
    expect(stream().closed).toBe(true);
    expect(requests).toHaveLength(4);
    if (status !== 200) {
      expect(document.body.textContent).not.toContain(marker);
      expect(
        screen.getByText(
          status === 401 ? "Access ended" : "Assessment not found",
        ),
      ).toBeTruthy();
    } else await step(active, () => click(retry));
  },
);
test("pending cancellation wins over a late read, only terminal status confirms", async () => {
  const { requests, stream, step } = await open();
  const read = held();
  await step(read.promise, () => stream().emit(9));
  const response = held();
  await step(response.promise, () => {
    click(cancel);
    click(cancel);
  });
  expect(requests).toHaveLength(4);
  expect(requests[3]?.url).toMatch(/\/cancel[?]activity=1$/);
  expect(requests[3]?.method).toBe("POST");
  await act(async () =>
    response.resolve(
      Response.json({ ...active, sequence: 9 }, { status: 202 }),
    ),
  );
  await act(async () => read.resolve(new Response(null, { status: 401 })));
  expect(screen.getByText("RUNNING")).toBeTruthy();
  expect(screen.getByText(/Cancellation requested/)).toBeTruthy();
  expect(stream().url).toMatch(/after=9$/);
  await step({ ...terminal, state: "CANCELLED" }, () =>
    stream().emit(10, {
      kind: "state_changed",
      payload: { state: "CANCELLED" },
    }),
  );
  expect(screen.getByText("CANCELLED")).toBeTruthy();
});
test("lost cancellation checks status then allows another request, completion can win", async () => {
  const { step, replies, requests } = await open();
  replies.push(new Error("private-error"), {
    ...active,
    state: "FINALIZING",
    sequence: 9,
  });
  await act(async () => {
    click(cancel);
  });
  expect(screen.getByText("FINALIZING")).toBeTruthy();
  expect(document.body.textContent).not.toContain("private-error");
  expect(requests[3]?.method).toBe("GET");
  await step(terminal, () => click(cancel));
  expect(screen.getByText("COMPLETED")).toBeTruthy();
});
test("pagehide discards protected data before a persisted restore", async () => {
  const { requests, stream, replies } = await open();
  await act(async () => {
    window.dispatchEvent(new PageTransitionEvent("pagehide"));
  });
  expect(stream().closed).toBe(true);
  expect(document.body.textContent).not.toContain(marker);
  replies.push(session, terminal);
  await act(async () => {
    window.dispatchEvent(
      new PageTransitionEvent("pageshow", { persisted: true }),
    );
  });
  expect(requests).toHaveLength(4);
  expect(screen.getByText("COMPLETED")).toBeTruthy();
});
test.each(["active", "terminal", "cancel", "status"])(
  "setup cutoff does not interrupt %s and result cutoff clears terminal data",
  async (phase) => {
    vi.useFakeTimers();
    const { stream, step, requests } = await open(
      phase === "terminal" ? terminal : active,
    );
    const wait = held();
    if (phase === "cancel") await step(wait.promise, () => click(cancel));
    if (phase === "status")
      await step(wait.promise, () => stream().onerror?.());
    vi.setSystemTime(
      new Date(
        phase === "terminal" ? terminal.expires_at : session.setup_expires_at,
      ),
    );
    await act(async () => {
      document.dispatchEvent(new Event("visibilitychange"));
      wait.resolve(terminal);
    });
    if (phase === "terminal") {
      expect(screen.getByText("Access ended")).toBeTruthy();
      expect(document.body.textContent).not.toContain(marker);
    } else {
      expect(
        screen.getByText(phase === "active" ? "RUNNING" : "COMPLETED"),
      ).toBeTruthy();
      expect(document.body.textContent).not.toMatch(/session|UTC/i);
    }
    expect(
      requests.every((r) => !r.url.endsWith("/session") || r.method === "GET"),
    ).toBe(true);
  },
);
test("REST cancellation stays available when both live connections fail", async () => {
  const { stream, step, requests } = await open();
  await step(active, () => stream().onerror?.());
  await step(active, () => stream().onerror?.());
  await step({ ...terminal, state: "CANCELLED" }, () => click(cancel));
  expect(requests.at(-1)?.method).toBe("POST");
  expect(screen.getByText("CANCELLED")).toBeTruthy();
});
test("terminal notification cannot restart a subscription with contradictory active status", async () => {
  const { stream, step, streams } = await open();
  await step({ ...active, sequence: 9 }, () =>
    stream().emit(9, {
      kind: "state_changed",
      payload: { state: "COMPLETED" },
    }),
  );
  expect(streams).toHaveLength(1);
  expect(screen.queryByRole("button", { name: cancel })).toBeNull();
  await step(terminal, () => click(retry));
  expect(screen.getByText("COMPLETED")).toBeTruthy();
});
test("a stalled status read stops even if the transport ignores abort", async () => {
  vi.useFakeTimers();
  const wait = held();
  const { stream, step, requests } = await open();
  await step(wait.promise, () => stream().emit(9));
  await act(async () => vi.advanceTimersByTimeAsync(16000));
  expect(requests.at(-1)?.signal.aborted).toBe(true);
  expect(stream().closed).toBe(true);
  await step(terminal, () => click(retry));
  await act(async () => wait.resolve(new Response(null, { status: 401 })));
  expect(screen.getByText("COMPLETED")).toBeTruthy();
});
test("changing run stops the previous subscription and ignores old responses", async () => {
  const { stream, step, requests, replies } = await open();
  const wait = held();
  const previous = stream();
  await step(wait.promise, () => previous.emit(9));
  replies.push(session, { ...terminal, assessment_id: foreign });
  await act(async () => {
    history.pushState(null, "", path.replace(id, foreign));
    window.dispatchEvent(new PopStateEvent("popstate"));
  });
  expect(previous.closed).toBe(true);
  expect(requests[2]?.signal.aborted).toBe(true);
  await act(async () => {
    previous.onerror?.();
    wait.resolve(new Response(null, { status: 401 }));
  });
  expect(screen.getByText(foreign)).toBeTruthy();
  expect(requests).toHaveLength(5);
});
test("fast Back and Forward to the same ID require a fresh authorized read", async () => {
  const { stream, replies, requests } = await open();
  const old = stream();
  replies.push(session, terminal);
  await act(async () => {
    for (const address of ["#/", path]) {
      history.replaceState(null, "", address);
      window.dispatchEvent(new PopStateEvent("popstate"));
    }
  });
  expect(old.closed).toBe(true);
  expect(screen.getByText("COMPLETED")).toBeTruthy();
  expect(requests.map((r) => r.method)).toEqual(["GET", "GET", "GET", "GET"]);
});
test("skip link preserves the subscription, navigation away never cancels the run", async () => {
  const { stream, streams, requests } = await open();
  const first = stream();
  await act(async () => {
    fireEvent.click(screen.getByRole("link", { name: "Skip to content" }));
  });
  expect(streams).toHaveLength(1);
  expect(first.closed).toBe(false);
  expect(document.activeElement).toBe(screen.getByRole("main"));
  await act(async () => {
    fireEvent.click(screen.getByRole("link", { name: "Home" }));
  });
  expect(first.closed).toBe(true);
  expect(requests.map((r) => r.method)).toEqual(["GET", "GET"]);
  expect(document.body.textContent).not.toContain(marker);
});
test("policy refusal during cancellation checks status without retrying the mutation", async () => {
  const { replies, requests } = await open();
  replies.push(
    Response.json({ code: "POLICY_DENIED" }, { status: 403 }),
    active,
  );
  await act(async () => {
    click(cancel);
  });
  expect(screen.getByText(/Cancellation not confirmed/)).toBeTruthy();
  expect(requests.map((r) => r.method)).toEqual(["GET", "GET", "POST", "GET"]);
  expect(screen.getByRole("button", { name: cancel })).toBeTruthy();
});
test("cancellation access loss with an unreadable body clears data at headers", async () => {
  const { step, stream, requests } = await open();
  await step(new Response(new ReadableStream(), { status: 401 }), () =>
    click(cancel),
  );
  expect(screen.getByText("Access ended")).toBeTruthy();
  expect(stream().closed).toBe(true);
  expect(requests).toHaveLength(3);
  expect(document.body.textContent).not.toContain(marker);
});

const concurrent = {
  ...active,
  completed: 0,
  total: 3,
  current_gate: undefined,
  active_scenarios: ["REL-001", "REL-002", "REL-003"],
  active_gates: ["REL-001", "REL-002"].map((scenario_id) => ({
    scenario_id,
    gate_name: "vet",
  })),
  logs: [
    {
      sequence: 7,
      recorded_at: "2026-01-02T03:04:05Z",
      level: "info",
      message: marker,
      code: "gate_completed",
      scenario_id: "REL-001",
      gate_name: "check",
      successful: false,
      exit_code: 1,
      duration_ms: 123,
    },
  ],
};
test("reload and reconnect replace scoped gates, preserve one localized outcome and clear on access loss", async () => {
  const { step, stream, requests } = await open(concurrent);
  expect(screen.getAllByText("vet")).toHaveLength(2);
  expect(screen.getByText("REL-003").closest("li")?.textContent).toBe(
    "REL-003",
  );
  expect(screen.getByText(/03:04:05/)).toBeTruthy();
  expect(document.body.textContent).toContain("Exit code 1");
  expect(document.body.textContent).toContain("123 ms");
  expect(document.body.textContent).not.toMatch(/DETECTED|ERROR|probe/);
  click("RU · Russian");
  expect(document.body.textContent).toContain("Код выхода 1");
  expect(requests).toHaveLength(2);
  await step(
    {
      ...concurrent,
      sequence: 9,
      active_gates: concurrent.active_gates.slice(1),
    },
    () => stream().onerror?.(),
  );
  expect(screen.getAllByText("vet")).toHaveLength(1);
  expect(screen.getAllByText(/03:04:05/)).toHaveLength(1);
  await step(new Response(null, { status: 401 }), () => stream().onerror?.());
  expect(document.body.textContent).not.toMatch(/vet|REL-|03:04/);
});
test("baseline activity ends on terminal recovery", async () => {
  const { step, stream } = await open({
    ...concurrent,
    state: "BASELINE",
    active_scenarios: undefined,
    active_gates: [],
    current_gate: "slow",
  });
  expect(screen.getByText("slow")).toBeTruthy();
  await step(
    { ...terminal, total: 3, completed: 3, active_gates: [], logs: [] },
    () => stream().onerror?.(),
  );
  expect(screen.getByText("COMPLETED")).toBeTruthy();
  expect(screen.queryByText("slow")).toBeNull();
});
test("failed launch has no exit or duration and the native warning stays readable", async () => {
  const entry = {
    level: "warning",
    recorded_at: "2026-01-02T03:04:05Z",
    message: marker,
  };
  await open({
    ...terminal,
    state: "BASELINE_FAILED",
    report: "unavailable",
    completed: 0,
    active_gates: [],
    baseline: [{ ...active.baseline[0], successful: false, exit_code: -1 }],
    logs: [
      { ...entry, code: "native_warning", sequence: 1 },
      {
        ...entry,
        code: "gate_completed",
        sequence: 2,
        gate_name: "unit",
        successful: false,
        failure: "launch",
      },
    ],
  });
  expect(document.body.textContent).toContain("Command failed to start");
  expect(document.body.textContent).not.toMatch(/Exit code| ms|-1|probe/);
  expect(document.body.textContent).toContain("without container isolation");
  expect(document.body.textContent).toContain("public Go module proxy");
});
test("polls during quiet activity, expires equal revisions and restores current values", async () => {
  vi.useFakeTimers();
  const sample = (revision: number, current_bytes: number) => ({
    ...active,
    active_gates: [],
    current_gate: undefined,
    logs: [],
    resource_usage: {
      revision,
      memory: { coverage: "partial", current_bytes, peak_bytes: 98 },
      disk: {
        coverage: "sampled",
        current_bytes: 100,
        peak_bytes: 120,
        current_breakdown: {
          acquisition_bytes: 0,
          snapshot_bytes: 0,
          workspace_bytes: current_bytes - 1,
          dependency_cache_bytes: 0,
          build_cache_bytes: 0,
          temporary_bytes: 0,
          other_bytes: 101 - current_bytes,
        },
      },
    },
  });
  const { requests, replies } = await open(sample(1, 72));
  expect(requests.at(-1)?.url).toContain("resources=1");
  const summary = screen.getByText("Current disk usage");
  summary.focus();
  fireEvent.click(summary);
  replies.push(sample(2, 70), sample(1, 72), sample(2, 70), sample(3, 68));
  async function tick() {
    await act(async () => {
      await vi.advanceTimersByTimeAsync(1000);
    });
  }
  await tick();
  expect(screen.getByText("70 B")).toBeTruthy();
  expect(screen.getByText("69 B")).toBeTruthy();
  await tick();
  expect(screen.getByText("70 B")).toBeTruthy();
  expect(screen.getByText("69 B")).toBeTruthy();
  await tick();
  expect(screen.queryByText("70 B")).toBeNull();
  expect(screen.queryByText("69 B")).toBeNull();
  expect(screen.getByText("98 B")).toBeTruthy();
  await tick();
  expect(screen.getByText("68 B")).toBeTruthy();
  expect(screen.getByText("67 B")).toBeTruthy();
  expect(document.activeElement).toBe(summary);
  expect(summary.closest("details")?.open).toBe(true);
  cleanup();
  const count = requests.length;
  await tick();
  expect(requests).toHaveLength(count);
});
test("slow restore keeps progress and peaks, and cancellation preempts a quiet poll", async () => {
  vi.useFakeTimers();
  const response = held();
  const { requests, replies, step } = await open(response.promise);
  await act(async () => vi.advanceTimersByTimeAsync(2700));
  await act(async () =>
    response.resolve({
      ...active,
      active_gates: [],
      current_gate: undefined,
      logs: [],
      resource_usage: {
        revision: 1,
        memory: { current_bytes: 70, peak_bytes: 98, coverage: "partial" },
        disk: { coverage: "unavailable" },
      },
    }),
  );
  expect(screen.getByText("RUNNING")).toBeTruthy();
  expect(screen.getByText("98 B")).toBeTruthy();
  expect(screen.queryByText("70 B")).toBeNull();
  expect(requests).toHaveLength(2);
  const poll = held();
  replies.push(poll.promise);
  await act(async () => vi.advanceTimersByTimeAsync(3000));
  expect(requests).toHaveLength(3);
  expect(requests[2]?.signal.aborted).toBe(false);
  await step({ ...terminal, state: "CANCELLED" }, () => click(cancel));
  expect(requests[2]?.signal.aborted).toBe(true);
  await act(async () => poll.resolve(active));
  expect(screen.getByText("CANCELLED")).toBeTruthy();
});
