import { render, screen, within } from "@testing-library/react";
import { expect, test } from "vitest";
import { App } from "./App";

test("identifies GateProof in the main landmark", () => {
  render(<App />);
  const main = within(screen.getByRole("main"));
  const heading = main.getByRole("heading", { level: 1, name: "GateProof" });
  expect(heading.hidden).toBe(false);
});
