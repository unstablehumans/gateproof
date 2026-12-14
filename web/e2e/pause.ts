import { test as base } from "@playwright/test";

// The page belongs to this test. Always settle the suspended handler before
// disposing its page, even when a check fails before the explicit release.
export const test = base.extend<{
  pause: { pending: Promise<void>; release: () => void };
}>({
  pause: async ({ page }, use) => {
    let resolve!: () => void;
    const promise = new Promise<void>((r) => {
      resolve = r;
    });
    try {
      await use({ pending: promise, release: resolve });
    } finally {
      resolve();
      await page.unrouteAll({ behavior: "wait" });
    }
  },
});
