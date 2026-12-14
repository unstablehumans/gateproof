import { defineConfig } from '@playwright/test';

const baseURL = 'http://127.0.0.1:4178';
export default defineConfig({
  testDir: './e2e',
  fullyParallel: true,
  workers: 3,
  use: { baseURL, screenshot: 'only-on-failure' },
  webServer: {
    command: 'pnpm preview',
    url: baseURL,
    reuseExistingServer: !process.env.CI,
  },
});
