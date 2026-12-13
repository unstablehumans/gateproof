import { expect, test } from "@playwright/test";

test("the built page loads and reloads using only local assets", async ({
  page,
  baseURL,
}) => {
  const failures: string[] = [];
  page.on("pageerror", (error) => failures.push(error.message));
  page.on("requestfailed", (request) => failures.push(request.url()));
  page.on("response", (response) => {
    if (response.status() >= 400) {
      failures.push(`${response.status()} ${response.url()}`);
    }
    // Vite's SPA fallback can serve index.html with HTTP 200 for a missing asset.
    if (
      response.request().resourceType() !== "document" &&
      response.headers()["content-type"]?.startsWith("text/html")
    ) {
      failures.push(`Received HTML instead of an asset: ${response.url()}`);
    }
  });

  await page.route("**/*", (route) => {
    const url = new URL(route.request().url());
    if (
      url.origin === baseURL &&
      (url.pathname === "/" || url.pathname.startsWith("/assets/"))
    ) {
      return route.continue();
    }
    failures.push(`Unexpected request to ${url.origin}`);
    return route.abort();
  });

  async function expectEntryPage() {
    const heading = page
      .getByRole("main")
      .getByRole("heading", { name: "GateProof", level: 1, exact: true });
    await expect(page).toHaveTitle("GateProof");
    await expect(heading).toBeVisible();
    expect(failures).toEqual([]);
  }

  await page.goto("/");
  await expectEntryPage();
  await page.reload();
  await expectEntryPage();
});
