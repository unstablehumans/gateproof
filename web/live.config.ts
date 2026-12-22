import { defineConfig } from "@playwright/test";

const baseURL = process.env.GATEPROOF_LIVE_ORIGIN;
if (!baseURL || !/^http:\/\/127\.0\.0\.1:\d+$/.test(baseURL))
  throw Error("Run TestLiveWeb");
export default defineConfig({
  testDir: "./live",
  outputDir: "./test-results/live",
  forbidOnly: true,
  workers: 1,
  timeout: 210000,
  expect: { timeout: 20000 },
  use: { baseURL },
  webServer: {
    command: "pnpm dev:mock --port 4175 --strictPort",
    url: "http://127.0.0.1:4175",
    env: { GATEPROOF_MOCK_CASE: "success" },
  },
  projects: [
    { name: "chromium", use: { browserName: "chromium" } },
    {
      name: "webkit",
      testMatch: "**/github.spec.ts",
      use: { browserName: "webkit" },
    },
  ],
});
