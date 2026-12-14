import { type BrowserContext, expect, type Page } from "@playwright/test";
import { assessmentPage } from "../pages/AssessmentPage";
import { executionPage } from "../pages/ExecutionPage";
import {
  mockOrigin,
  mockSetup,
  sample,
  watchSession,
  withForeignSession,
} from "./mock-session";
import { test as base } from "./pause";

export const validationURL = `${mockOrigin}/api/v1/config/validate`;

function mockProject(page: Page) {
  const project = assessmentPage(page);
  async function start() {
    await page.goto(mockSetup);
    await project.setup.click();
  }
  return {
    ...project,
    async openEditor(url = sample) {
      await start();
      await project.url.fill(url);
      await project.inspect.click();
      await expect(project.validate).toBeVisible();
    },
    async openSelection() {
      await start();
      await project.inspectSource(sample);
      await expect(project.catalog).toBeVisible({ timeout: 3000 });
    },
    async requestReview() {
      const response = page.waitForResponse(
        (r) => r.url() === validationURL && r.request().method() === "POST",
      );
      await project.validate.press("Enter");
      return response;
    },
  };
}
export type MockProject = ReturnType<typeof mockProject>;

export const test = base.extend<{
  project: MockProject;
  run: ReturnType<typeof executionPage>;
  inspected: MockProject;
  session: ReturnType<typeof watchSession>;
  foreign: BrowserContext;
}>({
  project: async ({ page }, use) => use(mockProject(page)),
  run: async ({ page }, use) => use(executionPage(page)),
  inspected: async ({ project }, use) => {
    await project.open(mockOrigin);
    await project.inspectSource(sample);
    await expect(project.validate).toBeVisible();
    await use(project);
  },
  session: [
    async ({ context }, use) => {
      const session = watchSession(context);
      try {
        await use(session);
      } finally {
        await session.dispose();
      }
    },
    { auto: true },
  ],
  foreign: async ({ browser }, use) => withForeignSession(browser, use),
});
