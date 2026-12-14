import { Moon, Sun } from "lucide-react";
import { type ReactNode, useLayoutEffect, useState } from "react";
import { I18nextProvider, useTranslation } from "react-i18next";
import { createTranslations, type Locale } from "../shared/i18n/messages";
import { Button } from "../shared/ui/Button";

const themeKey = "gateproof.theme";
const localeKey = "gateproof.locale";

function read(key: string) {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function save(key: string, value: string) {
  try {
    localStorage.setItem(key, value);
  } catch {
    // The current page still uses the in-memory choice.
  }
}

export function LanguageProvider({
  children,
  locale,
}: {
  children: ReactNode;
  locale?: Locale;
}) {
  const [i18n] = useState(() =>
    createTranslations(locale ?? (read(localeKey) === "ru" ? "ru" : "en")),
  );
  return <I18nextProvider i18n={i18n}>{children}</I18nextProvider>;
}

export function Preferences({ persist = true }: { persist?: boolean }) {
  const { t, i18n } = useTranslation();
  const [dark, setDark] = useState(
    () => !persist || read(themeKey) !== "light",
  );
  const ThemeIcon = dark ? Sun : Moon;

  useLayoutEffect(() => {
    document.documentElement.dataset.theme = dark ? "dark" : "light";
    document.documentElement.lang = i18n.language;
  }, [dark, i18n.language]);

  function chooseLocale(locale: Locale) {
    void i18n.changeLanguage(locale);
    if (persist) save(localeKey, locale);
  }

  return (
    <div className="flex items-center gap-3">
      <fieldset
        aria-label={t("language")}
        className="flex rounded-md border border-control"
      >
        {(["en", "ru"] as const).map((locale) => (
          <Button
            key={locale}
            aria-label={t(locale)}
            aria-pressed={i18n.language === locale}
            onClick={() => chooseLocale(locale)}
          >
            {locale.toUpperCase()}
          </Button>
        ))}
      </fieldset>
      <Button
        variant="icon"
        aria-label={t("darkTheme")}
        aria-pressed={dark}
        onClick={() => {
          setDark(!dark);
          if (persist) save(themeKey, dark ? "light" : "dark");
        }}
      >
        <ThemeIcon size={16} aria-hidden="true" />
      </Button>
    </div>
  );
}
