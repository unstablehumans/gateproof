import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { App } from "../app/App";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  history.replaceState(null, "", "/");
  localStorage.clear();
});
function visit(hash = "#/") {
  history.replaceState(null, "", hash);
  const api = vi.fn();
  vi.stubGlobal("fetch", api);
  render(<App />);
  return api;
}

test("Home explains the method, verdicts and limits in both languages", async () => {
  const api = visit();
  expect(screen.getByRole("heading", { level: 1 }).textContent).toBe(
    "GateProof",
  );
  expect(screen.getByText(/Which defects/)).toBeTruthy();
  const method = screen.getByRole("list");
  expect(method.textContent).toMatch(
    /baseline.*clean temporary copy.*independent.*matches the injected defect/i,
  );
  expect(screen.getByText(/timeout alone/)).toBeTruthy();
  expect(screen.getByText(/merge or deployment/)).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: /Russian/ }));
  expect(screen.getByText(/Какие дефекты/)).toBeTruthy();
  expect(method.textContent).toMatch(
    /исходн.*чистую временную копию.*независимо.*указывает на внесённый дефект/i,
  );
  for (const verdict of ["BLOCKED", "DETECTED", "MISSED"])
    expect(screen.getByText(verdict)).toBeTruthy();
  expect(screen.getByRole("link", { name: "Открыть демо-отчёт" })).toBeTruthy();
  expect(api).not.toHaveBeenCalled();
});

test("assessment action opens the empty entry, setup waits for explicit input", async () => {
  const api = visit();
  const user = userEvent.setup();
  expect(
    within(screen.getByRole("navigation")).getAllByRole("link"),
  ).toHaveLength(2);
  screen.getByRole("link", { name: "Set up an assessment" }).focus();
  await user.keyboard("{Enter}");
  expect(await screen.findByText("No active assessment")).toBeTruthy();
  expect(document.activeElement).toBe(screen.getByRole("main"));
  await user.click(screen.getByRole("button", { name: "Set up project" }));
  for (const field of screen.getAllByRole("textbox"))
    expect(field).toHaveProperty("value", "");
  expect(api).not.toHaveBeenCalled();
});

test("demo action is an explicit static destination within Online Assessment", async () => {
  const api = visit();
  const user = userEvent.setup();
  screen.getByRole("link", { name: "View demo report" }).focus();
  await user.keyboard("{Enter}");
  expect(
    await screen.findByRole("heading", { level: 1, name: "Demo Report" }),
  ).toBeTruthy();
  expect(location.hash).toBe("#/assessment/demo");
  expect(screen.getByText(/No assessment ran/)).toBeTruthy();
  expect(screen.getByRole("link", { current: "page" }).textContent).toBe(
    "Online Assessment",
  );
  expect(document.activeElement).toBe(screen.getByRole("main"));
  expect(api).not.toHaveBeenCalled();
});

test.each(["#/assessment/demo/report", "#/assessment/demo/bad"])(
  "malformed route %s returns to Home without access",
  async (hash) => {
    const api = visit(hash);
    expect(
      await screen.findByRole("link", { name: "View demo report" }),
    ).toBeTruthy();
    expect(location.hash).toBe("#/");
    expect(api).not.toHaveBeenCalled();
  },
);

test("filtering a demo preserves the example header, summaries and full evidence across preferences", async () => {
  const api = visit("#/assessment/demo");
  const user = userEvent.setup();
  expect(screen.getByText("Incomplete report")).toBeTruthy();
  expect(screen.queryByText("Session expires")).toBeNull();
  expect(screen.queryByRole("button", { name: "Download JSON" })).toBeNull();
  const help = within(screen.getByRole("main")).getAllByRole("link");
  expect(help.map((link) => link.getAttribute("href"))).toEqual([
    "/docs/reports/?interface=web#metrics",
    "/docs/reports/?interface=web#investigate",
  ]);
  const summary = screen.getByRole("region", { name: "Effectiveness" });
  const before = summary.textContent;
  const matrix = within(screen.getByRole("table", { name: "Scenario × Gate" }));
  expect(matrix.getByText("QLT-001")).toBeTruthy();
  await user.selectOptions(
    screen.getByRole("combobox", { name: "Status" }),
    "DETECTED",
  );
  await user.selectOptions(
    screen.getByRole("combobox", { name: "Gate" }),
    "tests",
  );
  await user.selectOptions(
    screen.getByRole("combobox", { name: "Severity" }),
    "high",
  );
  expect(matrix.queryByText("QLT-001")).toBeNull();
  expect(matrix.queryByText("lint")).toBeNull();
  expect(matrix.getByText("TIMEOUT")).toBeTruthy();
  await user.click(screen.getByRole("button", { name: /Details #1/ }));
  const details = screen.getByRole("region", { name: /#1 REL-001/ });
  expect(details.textContent).toContain("Demo Report");
  expect(details.textContent).toContain("lint · Run #1");
  expect(details.textContent).toContain("orders/store.go");
  expect(details.textContent).toContain("TIMEOUT");
  expect(summary.textContent).toBe(before);
  await user.click(screen.getByRole("button", { name: "Dark theme" }));
  const ru = screen.getByRole("button", { name: /Russian/ });
  await user.click(ru);
  expect(document.activeElement).toBe(ru);
  expect(details.textContent).toContain("Демо-отчёт");
  expect(details.textContent).toContain("Обработайте ошибку");
  expect(screen.getByRole("heading", { level: 1 }).textContent).toBe(
    "Демо-отчёт",
  );
  expect(matrix.getByText("TIMEOUT")).toBeTruthy();
  await user.selectOptions(
    screen.getByRole("combobox", { name: "Категория" }),
    "QLT",
  );
  expect(screen.queryByRole("table")).toBeNull();
  expect(details.isConnected).toBe(false);
  await user.click(screen.getByRole("button", { name: "Сбросить фильтры" }));
  expect(screen.getAllByRole("button", { name: /Подробности #/ })).toHaveLength(
    2,
  );
  expect(api).not.toHaveBeenCalled();
});

test("demo ignores injected reports, even with no preference storage", async () => {
  vi.spyOn(window, "localStorage", "get").mockImplementation(() => {
    throw Error("denied");
  });
  const api = visit("#/assessment/demo?report=private-input");
  expect(screen.getByText("orders-api")).toBeTruthy();
  expect(document.body.innerHTML.includes("private-input")).toBe(false);
  await userEvent.click(screen.getByRole("button", { name: /Russian/ }));
  expect(screen.getByRole("heading", { level: 1 }).textContent).toBe(
    "Демо-отчёт",
  );
  expect(api).not.toHaveBeenCalled();
});
