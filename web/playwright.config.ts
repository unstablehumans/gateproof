import { defineConfig } from "@playwright/test";

const port = 4173;
const baseURL = `http://127.0.0.1:${port}`;

export default defineConfig({
  testDir: "./e2e",
  forbidOnly: true,
  use: { browserName: "chromium", baseURL },
  webServer: [
    {
      command: "pnpm serve:preview",
      url: "http://127.0.0.1:4175/gateproof/",
      reuseExistingServer: false,
    },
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
