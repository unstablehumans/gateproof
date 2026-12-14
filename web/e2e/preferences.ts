import { expect, type Page } from "@playwright/test";

export const displays = [320, 1280].flatMap((width) =>
  (["en", "ru"] as const).flatMap((locale) =>
    (["dark", "light"] as const).map((theme) => ({ width, locale, theme })),
  ),
);
type Display = (typeof displays)[number];

export function preferences(page: Page) {
  const russian = page.getByRole("button", { name: /Russian|Русский/ });
  const english = page.getByRole("button", { name: /English|Английский/ });
  const toggle = page.getByRole("button", {
    name: /^(Dark theme|Тёмная тема)$/,
  });
  return {
    russian,
    english,
    toggle,
    async apply(locale: Display["locale"], theme: Display["theme"]) {
      if (locale === "ru") await russian.click();
      await expect(toggle).toHaveAccessibleName(
        locale === "ru" ? "Тёмная тема" : "Dark theme",
      );
      if (theme === "light") await toggle.click();
      await expect(page.locator("html")).toHaveAttribute("lang", locale);
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
    },
    async setTheme(theme: Display["theme"]) {
      if (
        (await toggle.getAttribute("aria-pressed")) !== String(theme === "dark")
      )
        await toggle.press("Space");
      await expect(toggle).toHaveAttribute(
        "aria-pressed",
        String(theme === "dark"),
      );
    },
  };
}
