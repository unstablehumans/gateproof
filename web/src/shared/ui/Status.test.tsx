import { act, cleanup, render, screen } from "@testing-library/react";
import { I18nextProvider } from "react-i18next";
import { afterEach, expect, test } from "vitest";
import { createTranslations } from "../i18n/messages";
import { Status, TechnicalLabel } from "./Status";

afterEach(cleanup);

const statuses = [
  "BLOCKED",
  "DETECTED",
  "MISSED",
  "NOT_APPLICABLE",
  "INVALID",
  "INCONCLUSIVE",
  "ERROR",
  "TIMEOUT",
  "CANCELLED",
  "QUEUED",
  "PREPARING",
  "BASELINE",
  "RUNNING",
  "FINALIZING",
  "COMPLETED",
  "BASELINE_FAILED",
  "FAILED",
];
const severities = ["critical", "high", "medium", "low"];

test.each(["en", "ru"] as const)(
  "keeps technical text and non-color cues in %s",
  (locale) => {
    render(
      <I18nextProvider i18n={createTranslations(locale)}>
        {statuses.map((value) => (
          <Status key={value} value={value} />
        ))}
        {severities.map((severity) => (
          <Status key={severity} value="DETECTED" severity={severity} />
        ))}
      </I18nextProvider>,
    );
    for (const value of [...statuses, ...severities]) {
      const label = screen.getAllByText(value)[0];
      expect(label?.querySelector('svg[aria-hidden="true"]')).toBeTruthy();
    }
    const icons = ["BLOCKED", "DETECTED", "MISSED", "TIMEOUT"].map(
      (value) => screen.getAllByText(value)[0]?.querySelector("svg")?.innerHTML,
    );
    expect(new Set(icons).size).toBe(4);
  },
);

test("incomplete coverage remains separate from severity and verdict", async () => {
  const i18n = createTranslations("en");
  render(
    <I18nextProvider i18n={i18n}>
      <TechnicalLabel>TLS-001</TechnicalLabel>
      <Status value="DETECTED" severity="critical" incomplete />
    </I18nextProvider>,
  );
  expect(screen.getByText("Incomplete coverage")).toBeTruthy();
  await act(async () => {
    await i18n.changeLanguage("ru");
  });
  for (const text of ["TLS-001", "DETECTED", "critical", "Неполное покрытие"]) {
    expect(screen.getByText(text)).toBeTruthy();
  }
});

test("renders markup literally and treats unknown codes as neutral", () => {
  const text = '<img src="https://synthetic.invalid/">';
  const { container } = render(
    <I18nextProvider i18n={createTranslations("en")}>
      <TechnicalLabel>{text}</TechnicalLabel>
      <Status value="constructor" />
    </I18nextProvider>,
  );
  expect(screen.getByText(text)).toBeTruthy();
  expect(container.querySelector("img")).toBeNull();
  expect(screen.getByText("Unknown")).toBeTruthy();
  expect(screen.queryByText("MISSED")).toBeNull();
});
