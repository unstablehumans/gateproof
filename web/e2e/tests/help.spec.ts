import { expect } from "@playwright/test";
import { header } from "../components/Header";
import { mockOrigin } from "../fixtures/mock-session";
import { test } from "../fixtures/test";

test("unavailable help opens separately without sharing or losing the setup draft", async ({
  context,
  page,
  inspected,
}) => {
  const marker = "version: synthetic-private-value";
  await inspected.editor.explicit.press("Enter");
  await inspected.editor.yaml.fill(marker);
  await inspected.catalog.press("Enter");
  await expect(inspected.selection.panel).toBeVisible();
  const requests: string[] = [];
  page.on("request", (req) => {
    if (req.url().startsWith(`${mockOrigin}/api/`)) requests.push(req.url());
  });
  await context.route(`${mockOrigin}/docs/**`, (route) =>
    route.fulfill({
      status: 404,
      contentType: "text/plain",
      body: "Missing help",
    }),
  );
  const setup = page.url();
  for (const ru of [false, true]) {
    if (ru) await header(page).russian.press("Enter");
    const base = ru ? "/docs/ru/" : "/docs/";
    const source = page.getByRole("link", {
      name: ru ? "Как указать репозиторий" : "Choose a repository",
    });
    await expect(source).toHaveAttribute(
      "href",
      `${base}assessment/?interface=web#source`,
    );
    const selection = inspected.selection.panel.getByRole("link");
    await expect(selection).toHaveAttribute(
      "href",
      `${base}assessment/?interface=web#selection`,
    );
    const validate = page.getByRole("link", {
      name: ru ? "Как проверить YAML" : "How to validate YAML",
    });
    const target = `${base}configuration/?interface=web#validate`;
    await expect(validate).toHaveAttribute("href", target);
    const popup = page.waitForEvent("popup");
    await validate.press("Enter");
    const tab = await popup;
    try {
      await expect(tab).toHaveURL(mockOrigin + target);
      await expect(tab.getByText("Missing help")).toBeVisible();
      expect(
        await tab.evaluate(() => [window.opener, document.referrer]),
      ).toEqual([null, ""]);
    } finally {
      await tab.close();
    }
    await expect(page).toHaveURL(setup);
    await expect(inspected.editor.yaml).toHaveValue(marker);
    await expect(inspected.editor.yaml).toBeEditable();
  }
  expect(requests).toEqual([]);
});
