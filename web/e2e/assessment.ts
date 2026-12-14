import type { Page } from "@playwright/test";

export function assessment(page: Page) {
  const git = page.getByRole("region", {
    name: /^(Git repository|Git-репозиторий)$/,
  });
  const config = page.getByRole("region", {
    name: /^(Configuration|Конфигурация)$/,
  });
  const selection = page.getByRole("region", {
    name: /Scenario selection|Выбор сценариев/,
  });
  const warning = page.getByRole("region", {
    name: /^(Native execution|Запуск на хосте)$/,
  });
  const setup = page.getByRole("button", {
    name: /^(Set up project|Настроить проект)$/,
  });
  const url = git.getByRole("textbox", {
    name: /^(Git URL|URL Git-репозитория)$/,
  });
  const ref = git.getByRole("textbox", { name: /^Git ref/ });
  const inspect = git.getByRole("button", {
    name: /^(Inspect project|Проверить проект)$/,
  });
  return {
    setup,
    url,
    ref,
    inspect,
    async open(origin: string) {
      await page.goto(`${origin}/#/assessment`);
      await setup.press("Enter");
    },
    async inspectSource(source: string, revision?: string) {
      await url.fill(source);
      if (revision !== undefined) await ref.fill(revision);
      await inspect.press("Enter");
    },
    target: (name: RegExp) => page.getByRole("radio", { name }),
    editor: {
      panel: config,
      explicit: config.getByRole("button", {
        name: /^(Use my YAML|Свой YAML)$/,
      }),
      yaml: config.getByRole("textbox", {
        name: /^(YAML document|Документ YAML)$/,
      }),
      file: config.getByRole("button", {
        name: /^(Load file|Загрузить файл)$/,
      }),
      input: config.locator("input[type=file]"),
      template: config.getByRole("button", {
        name: /^(Load template|Загрузить шаблон)$/,
      }),
      example: config.getByRole("button", {
        name: /^(Load go vet example|Загрузить пример go vet)$/,
      }),
    },
    validate: config.getByRole("button", {
      name: /^(Validate configuration|Проверить конфигурацию)$/,
    }),
    catalog: config.getByRole("button", {
      name: /^(Load catalog|Загрузить каталог)$/,
    }),
    selection: {
      panel: selection,
      profile: (name: string) =>
        selection.getByRole("radio", { name, exact: true }),
      option: (name: string) =>
        selection.getByRole("checkbox", { name, exact: true }),
    },
    review: page.getByRole("region", {
      name: /^(Effective settings|Итоговые настройки)$/,
    }),
    warning,
    consent: warning.getByRole("checkbox"),
    launch: warning.getByRole("button", {
      name: /^(Launch assessment|Запустить оценку)$/,
    }),
  };
}

export function execution(page: Page) {
  return {
    cancel: page.getByRole("button", {
      name: /^(Cancel assessment|Отменить оценку)$/,
    }),
    check: page.getByRole("button", {
      name: /^(Check status|Проверить состояние)$/,
    }),
    retry: page.getByRole("button", { name: "Retry launch", exact: true }),
    report: page.getByRole("link", { name: /^(Open report|Открыть отчёт)$/ }),
    state: (state: string) =>
      page.getByRole("status").getByText(state, { exact: true }),
  };
}
