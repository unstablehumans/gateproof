import {
  type Browser,
  type BrowserContext,
  expect,
  type Response,
} from "@playwright/test";

export const mockOrigin = "http://127.0.0.1:4174";
export const mockSetup = `${mockOrigin}/#/assessment`;
export const sample = "https://git.example.test/team/sample.git";
const sessionURL = `${mockOrigin}/api/v1/session`;
const headers = { Origin: mockOrigin, "X-GateProof-Request": "1" };

async function revoke(context: BrowserContext) {
  const result = await context.request.delete(sessionURL, { headers });
  expect(result.status(), "DELETE mock session").toBe(204);
}

// Browser fetches emit response events. The context request client does not.
export function watchSession(context: BrowserContext) {
  let active = false;
  const failures: string[] = [];
  function observe(response: Response) {
    if (response.url() !== sessionURL) return;
    const method = response.request().method();
    const status = response.status();
    if (method === "POST") {
      if (status === 200 || status === 201) active = true;
      else failures.push(`POST mock session returned ${status}`);
    }
    if (method === "DELETE") {
      if (status === 204) active = false;
      else failures.push(`DELETE mock session returned ${status}`);
    }
  }
  context.on("response", observe);
  return {
    async revoke() {
      await revoke(context);
      active = false;
    },
    async dispose() {
      context.off("response", observe);
      if (active) {
        active = false;
        await revoke(context);
      }
      expect(failures).toEqual([]);
    },
  };
}

export async function withForeignSession(
  browser: Browser,
  use: (context: BrowserContext) => Promise<void>,
) {
  const context = await browser.newContext();
  try {
    const result = await context.request.post(sessionURL, { headers });
    expect(result.status(), "POST foreign session").toBe(201);
    try {
      await use(context);
    } finally {
      await revoke(context);
    }
  } finally {
    await context.close();
  }
}
