import { test as base, type Page, type Route } from "@playwright/test";

type Handler = (route: Route) => Promise<void>;
type Pause = {
  pending: Promise<void>;
  release: () => void;
  route: (
    url: string,
    handler: Handler,
    options?: { times: number },
  ) => Promise<void>;
};

// Playwright removes a one-shot route before calling its handler. Unrouting
// alone cannot guarantee the callback has finished when the page closes.
export async function withPausedRoutes(
  page: Page,
  use: (pause: Pause) => Promise<void>,
) {
  let release!: () => void;
  const pending = new Promise<void>((resolve) => {
    release = resolve;
  });
  const handlers: [string, Handler][] = [];
  const work: Promise<void>[] = [];
  let closing = false;
  async function route(
    url: string,
    handle: Handler,
    options?: { times: number },
  ) {
    const tracked: Handler = (route) => {
      if (closing) return route.fallback();
      const task = handle(route);
      work.push(task);
      return task;
    };
    handlers.push([url, tracked]);
    await page.route(url, tracked, options);
  }
  try {
    await use({ pending, release, route });
  } finally {
    // Stop accepting work first. Removing the route while a callback still
    // owns a request can prevent its final fulfill or abort.
    closing = true;
    release();
    try {
      await settle(work);
    } finally {
      for (const [url, handler] of handlers) await page.unroute(url, handler);
    }
  }
}

async function settle(work: Promise<void>[]) {
  const failures = (await Promise.allSettled(work)).filter(
    (r) => r.status === "rejected",
  );
  if (failures.length)
    throw new AggregateError(
      failures.map((r) => r.reason),
      "Paused request failed",
    );
}

export const test = base.extend<{ pause: Pause }>({
  pause: async ({ page }, use) => withPausedRoutes(page, use),
});
