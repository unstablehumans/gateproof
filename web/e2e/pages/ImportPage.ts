import type { Page } from "@playwright/test";

type ReportFile = { name: string; mimeType: string; buffer: Buffer };

export function importPage(page: Page) {
  const input = page.locator("input[type=file]");
  const dropZone = page.locator("[data-drop]");
  const picker = page.getByRole("button", {
    name: /^(Choose JSON file|Выбрать JSON-файл)$/,
  });
  const replace = page.getByRole("button", {
    name: "Open another file",
    exact: true,
  });
  const close = page.getByRole("button", {
    name: /^(Close report|Закрыть отчёт)$/,
  });
  function setJSON(data: string) {
    return input.setInputFiles({
      name: "private-marker.json",
      mimeType: "application/json",
      buffer: Buffer.from(data),
    });
  }
  async function chooseByKeyboard(
    action: "open" | "replace",
    file: ReportFile,
  ) {
    const dialog = page.waitForEvent("filechooser");
    await (action === "open" ? picker : replace).press("Enter");
    await (await dialog).setFiles(file);
  }
  async function drop(files: string[], url = false) {
    const dataTransfer = await page.evaluateHandle(
      ({ files, url }) => {
        const data = new DataTransfer();
        for (const text of files)
          data.items.add(new File([text], "private-marker.bin"));
        if (url)
          data.items.add(
            "https://example.invalid/private-marker",
            "text/uri-list",
          );
        return data;
      },
      { files, url },
    );
    try {
      await dropZone.dispatchEvent("drop", { dataTransfer });
    } finally {
      await dataTransfer.dispose();
    }
  }

  return {
    open: () => page.goto("/#/assessment/import"),
    input,
    picker,
    close,
    dropZone,
    error: page.getByRole("alert"),
    setJSON,
    chooseByKeyboard,
    drop,
  };
}
