import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test } from "vitest";
import { App } from "./App";

afterEach(() => {
  cleanup();
  history.replaceState(null, "", "/");
});

test("identifies GateProof in the main landmark", () => {
  render(<App />);
  const main = within(screen.getByRole("main"));
  const heading = main.getByRole("heading", { level: 1, name: "GateProof" });
  expect(heading.hidden).toBe(false);
});

test("navigates between two sections and restores focus to main", async () => {
  render(<App />);
  const nav = within(
    screen.getByRole("navigation", { name: "Main navigation" }),
  );
  expect(nav.getAllByRole("link")).toHaveLength(2);
  expect(nav.getByRole("link", { current: "page" }).textContent).toBe("Home");
  for (const value of ["BLOCKED", "DETECTED", "MISSED"]) {
    expect(screen.getByText(value)).toBeTruthy();
  }
  await userEvent.click(nav.getByRole("link", { name: "Online Assessment" }));
  expect(await screen.findByText("No active assessment")).toBeTruthy();
  expect(document.activeElement).toBe(screen.getByRole("main"));
  expect(nav.getByRole("link", { current: "page" }).textContent).toBe(
    "Online Assessment",
  );
  expect(screen.queryByRole("textbox")).toBeNull();
  const guide = screen.getByRole("link", { name: "Web quick start" });
  expect(guide.getAttribute("href")).toBe("/docs/web-start/");
});

test("replaces unknown locations without echoing them", async () => {
  history.replaceState(null, "", "#/unrecognized-input");
  render(<App />);
  await screen.findByText("Scenario verdicts");
  expect(location.hash).toBe("#/");
  expect(screen.queryByText(/unrecognized-input/)).toBeNull();
});
