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
  use: { browserName: "chromium", baseURL },
});
