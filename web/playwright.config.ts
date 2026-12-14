import { availableParallelism } from "node:os";
import { defineConfig } from "@playwright/test";

const port = 4173;
const baseURL = `http://127.0.0.1:${port}`;

export default defineConfig({
  testDir: "./e2e/tests",
  forbidOnly: true,
  fullyParallel: true,
  workers: Math.min(5, Math.max(1, Math.floor(availableParallelism() / 2))),
  use: { browserName: "chromium", baseURL },
  webServer: [
    {
      command: `pnpm preview --port ${port}`,
      url: baseURL,
      reuseExistingServer: false,
    },
    {
      command: "pnpm dev:mock --port 4174 --strictPort",
      env: { GATEPROOF_MOCK_CASE: "success" },
      url: "http://127.0.0.1:4174",
      reuseExistingServer: false,
    },
  ],
});
