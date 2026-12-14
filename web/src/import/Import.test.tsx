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
import example from "../../../api/examples/report-v2.json" with {
  type: "json",
};
import { App } from "../app/App";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  history.replaceState(null, "", "/");
  localStorage.clear();
});

test("Home opens an empty keyboard-accessible local reader without a session", async () => {
  const api = vi.fn();
  vi.stubGlobal("fetch", api);
  render(<App />);
  screen.getByRole("link", { name: "Open JSON report" }).focus();
  await userEvent.keyboard("{Enter}");
  expect(
    await screen.findByRole("heading", { name: "Open JSON report" }),
  ).toBeTruthy();
  expect(screen.getByRole("link", { current: "page" }).textContent).toBe(
    "Online Assessment",
  );
  expect(document.activeElement).toBe(screen.getByRole("main"));
  expect(
    within(screen.getByRole("navigation")).getAllByRole("link"),
  ).toHaveLength(2);
  expect(api).not.toHaveBeenCalled();
});

test("superseded worker results, errors and page restoration cannot expose a previous file", async () => {
  const jobs: Worker[] = [];
  vi.stubGlobal(
    "Worker",
    class {
      constructor() {
        jobs.push(this as unknown as Worker);
      }
      postMessage() {}
      terminate() {}
    },
  );
  history.replaceState(null, "", "#/assessment/import");
  render(<App />);
  const input = screen.getByLabelText("Choose JSON file");
  const submit = () =>
    fireEvent.change(input, {
      target: { files: [new File(["x"], "private-marker")] },
    });
  const finish = (i: number, id: string) =>
    act(() => {
      jobs[i]?.onmessage?.(
        new MessageEvent("message", {
          data: {
            report: { ...example[0]?.response, assessment_id: id },
            exact: new Map(),
          },
        }),
      );
    });
  submit();
  submit();
  finish(0, "obsolete");
  expect(screen.queryByText("obsolete")).toBeNull();
  act(() => {
    jobs[1]?.onerror?.(new ErrorEvent("error", { message: "private-marker" }));
  });
  expect(screen.getByRole("alert").textContent).toMatch(/could not read/i);
  submit();
  finish(2, "current");
  expect(screen.getByText("current")).toBeTruthy();
  fireEvent.change(input, { target: { files: [] } });
  expect(screen.getByText("current")).toBeTruthy();
  submit();
  expect(screen.queryByText("current")).toBeNull();
  fireEvent(window, new PageTransitionEvent("pagehide", { persisted: true }));
  finish(3, "stale");
  fireEvent(window, new PageTransitionEvent("pageshow", { persisted: true }));
  expect(document.body.textContent).not.toMatch(
    /private-marker|stale|obsolete/,
  );
});

test("a display failure clears results and permits another import", async () => {
  let job: Worker | undefined;
  vi.stubGlobal(
    "Worker",
    class {
      constructor() {
        job = this as unknown as Worker;
      }
      postMessage() {}
      terminate() {}
    },
  );
  history.replaceState(null, "", "#/assessment/import");
  render(<App />, { onCaughtError: () => {} });
  const choose = () =>
    fireEvent.change(screen.getByLabelText("Choose JSON file"), {
      target: { files: [new File(["x"], "test")] },
    });
  function respond(report: unknown) {
    act(() => {
      job?.onmessage?.(
        new MessageEvent("message", { data: { report, exact: new Map() } }),
      );
    });
  }
  choose();
  respond({
    ...example[0]?.response,
    assessment_id: "private-marker",
    target: null,
  });
  expect(screen.getByRole("alert").textContent).toContain("invalid");
  expect(document.body.textContent).not.toContain("private-marker");
  choose();
  respond(example[0]?.response);
  expect(screen.getByText("Saved report")).toBeTruthy();
});
