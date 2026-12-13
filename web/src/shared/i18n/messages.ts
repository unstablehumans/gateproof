import { createInstance } from "i18next";

const en = {
  skip: "Skip to content",
  navigation: "Main navigation",
  home: "Home",
  assessment: "Online Assessment",
  empty: "No active assessment",
  language: "Interface language",
  en: "EN · English",
  ru: "RU · Russian",
  darkTheme: "Dark theme",
  verdicts: "Scenario verdicts",
  blocked: "A gate found the injected defect and met its blocking criteria.",
  detected: "A gate found the defect, but blocking was unconfirmed.",
  missed: "All relevant gates completed without finding the defect.",
  unknown: "Unknown",
  incomplete: "Incomplete coverage",
};

const ru: typeof en = {
  skip: "К основному содержимому",
  navigation: "Основная навигация",
  home: "Главная",
  assessment: "Онлайн-оценка",
  empty: "Нет активной оценки",
  language: "Язык интерфейса",
  en: "EN · Английский",
  ru: "RU · Русский",
  darkTheme: "Тёмная тема",
  verdicts: "Вердикты сценариев",
  blocked:
    "Проверка обнаружила дефект. Результат соответствует критериям блокировки.",
  detected: "Проверка обнаружила дефект, но блокировка не подтверждена.",
  missed:
    "Все применимые проверки завершились, и ни одна не обнаружила дефект.",
  unknown: "Неизвестно",
  incomplete: "Неполное покрытие",
};

export const messages = { en, ru };
export type Locale = keyof typeof messages;

export function createTranslations(locale: Locale) {
  const instance = createInstance();
  // Bundled messages are available synchronously, including on first render.
  void instance.init({
    resources: {
      en: { translation: { ...en } },
      ru: { translation: { ...ru } },
    },
    lng: locale,
    fallbackLng: "en",
    initAsync: false,
    interpolation: { escapeValue: false },
  });
  return instance;
}
