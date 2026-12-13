import { expect, test } from "vitest";
import { createTranslations, messages } from "./messages";

test("bundles complete matching English and Russian strings", () => {
  expect(Object.keys(messages.ru).sort()).toEqual(
    Object.keys(messages.en).sort(),
  );
  for (const bundle of Object.values(messages)) {
    for (const value of Object.values(bundle)) {
      expect(value.trim()).not.toBe("");
    }
  }
});

test("falls back to the English text if a Russian message is missing", () => {
  const i18n = createTranslations("ru");
  i18n.addResource("en", "translation", "testOnly", "English fallback");
  expect(i18n.t("testOnly")).toBe("English fallback");
});
