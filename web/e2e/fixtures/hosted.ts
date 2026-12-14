import type { Page, Request, Route } from "@playwright/test";
import type { Wire } from "../../src/shared/api/validate";
import { reportPage } from "../pages/ReportPage";
import { test as base } from "./pause";
import { reply } from "./responses";

type Options = { expired?: boolean; unavailable?: boolean; total?: number };

function hostedReports(page: Page) {
  let clear: (() => Promise<void>) | undefined;
  async function open(report: Wire["Report"], options: Options = {}) {
    await clear?.();
    const { assessment_id, baseline, state } = report;
    const expires_at = "2038-01-02T03:04:05Z";
    const status: Wire["Snapshot"] = {
      expires_at,
      assessment_id,
      baseline,
      logs: [],
      truncated: false,
      total: options.total ?? report.scenarios.length,
      sequence: 11,
      completed: report.scenarios.length,
      state,
      report: options.unavailable ? "unavailable" : "available",
    };
    const root = `/api/v1/assessments/${assessment_id}`;
    const calls: string[] = [];
    function record(request: Request) {
      const { pathname, search } = new URL(request.url());
      if (pathname.startsWith("/api/"))
        calls.push(`${request.method()} ${pathname}${search}`);
    }
    const routes: [string, (route: Route) => Promise<void>][] = [
      [
        "/api/v1/session",
        (route) =>
          options.expired
            ? reply(route, "ApiError", { code: "SESSION_UNAVAILABLE" }, 401)
            : reply(route, "Session", { setup_expires_at: expires_at }),
      ],
      [root, (route) => reply(route, "Snapshot", status)],
      [`${root}/report`, (route) => reply(route, "Report", report)],
    ];
    clear = async () => {
      page.off("request", record);
      if (!page.isClosed())
        for (const [url, handler] of routes) await page.unroute(url, handler);
    };
    page.on("request", record);
    for (const [url, handler] of routes) await page.route(url, handler);
    const url = await reportPage(page).open(assessment_id);
    return { calls, root, assessment_id, report, url };
  }
  return { open, dispose: () => clear?.() };
}

export type OpenReport = ReturnType<typeof hostedReports>["open"];
export const test = base.extend<{ hosted: OpenReport; local: Page }>({
  hosted: async ({ page }, use) => {
    const reports = hostedReports(page);
    try {
      await use(reports.open);
    } finally {
      await reports.dispose();
    }
  },
  local: async ({ browser }, use) => {
    const context = await browser.newContext({ offline: true });
    try {
      await use(await context.newPage());
    } finally {
      await context.close();
    }
  },
});
