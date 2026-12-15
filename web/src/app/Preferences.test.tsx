import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import { App } from "./App";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  localStorage.clear();
});

test("starts in dark English and supports independent keyboard choices", async () => {
  const user = userEvent.setup();
  render(<App />);
  const root = document.documentElement;
  expect(root.dataset.theme).toBe("dark");
  expect(root.lang).toBe("en");
  const theme = screen.getByRole("button", {
    name: "Dark theme",
    pressed: true,
  });
  theme.focus();
  await user.keyboard(" ");
  expect(root.dataset.theme).toBe("light");
  expect(theme.getAttribute("aria-pressed")).toBe("false");
  expect(document.activeElement).toBe(theme);

  const russian = screen.getByRole("button", {
    name: /Russian/,
    pressed: false,
  });
  russian.focus();
  await user.keyboard("{Enter}");
  expect(document.activeElement).toBe(russian);
  expect(root.lang).toBe("ru");
  expect(root.dataset.theme).toBe("light");
  expect(screen.getByRole("button", { name: /Русский/, pressed: true })).toBe(
    russian,
  );
  expect(screen.getByRole("button", { name: "Тёмная тема" })).toBe(theme);
  expect({ ...localStorage }).toEqual({
    "gateproof.theme": "light",
    "gateproof.locale": "ru",
  });

  cleanup();
  render(<App />);
  expect(root.lang).toBe("ru");
  expect(root.dataset.theme).toBe("light");
  await user.click(screen.getByRole("button", { name: "Тёмная тема" }));
  expect(root.dataset.theme).toBe("dark");
  expect(root.lang).toBe("ru");
});

test("ignores unsupported values and survives rejected writes", async () => {
  localStorage.setItem("gateproof.theme", "auto");
  localStorage.setItem("gateproof.locale", "zz");
  vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
    throw new DOMException("Quota exceeded");
  });
  render(<App />);
  expect(document.documentElement.lang).toBe("en");
  await userEvent.click(
    screen.getByRole("button", { name: "Dark theme", pressed: true }),
  );
  await userEvent.click(screen.getByRole("button", { name: /Russian/ }));
  expect(document.documentElement.dataset.theme).toBe("light");
  expect(document.documentElement.lang).toBe("ru");
});

test("storage access can be blocked entirely", async () => {
  vi.spyOn(window, "localStorage", "get").mockImplementation(() => {
    throw new DOMException("Access denied");
  });
  render(<App />);
  await userEvent.click(screen.getByRole("button", { name: /Russian/ }));
  await userEvent.click(
    screen.getByRole("button", { name: "Тёмная тема", pressed: true }),
  );
  expect(document.documentElement.dataset.theme).toBe("light");
  expect(document.documentElement.lang).toBe("ru");
});

test("Help follows the selected language outside primary navigation", async () => {
  render(<App />);
  const help = screen.getByRole("link", { name: "Help" });
  expect(help.closest("header")).toBeTruthy();
  expect(help.closest("nav")).toBeNull();
  expect(help.getAttribute("href")).toBe("/docs/");
  expect(help.getAttribute("target")).toBe("_blank");
  expect(help.getAttribute("rel")).toBe("noopener noreferrer");
  await userEvent.click(screen.getByRole("button", { name: /Russian/ }));
  expect(screen.getByRole("link", { name: "Справка" })).toBe(help);
  expect(help.getAttribute("href")).toBe("/docs/ru/");
});
