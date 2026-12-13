import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";
import { productionGuard } from "./scripts/production.ts";

export default defineConfig(async ({ command, mode, isPreview }) => ({
  plugins: [
    react(),
    tailwindcss(),
    productionGuard,
    command === "serve" &&
      !isPreview &&
      mode === "mock" &&
      (await import("./mock/plugin.ts")).mockPlugin(),
  ],
  worker: { plugins: () => [productionGuard] },
  server: { host: "127.0.0.1" },
  preview: { host: "127.0.0.1", strictPort: true },
  test: {
    environment: "jsdom",
    include: ["src/**/*.test.{ts,tsx}", "mock/*.test.ts", "preview/*.test.ts"],
  },
}));
