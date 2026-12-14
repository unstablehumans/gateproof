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
  worker: {
    plugins: () => [productionGuard],
    // The schema validator joins origin and pathname for its base URI.
    // A blob worker's pathname already contains the entire URL. All
    // references in our bundled schemas are local fragments.
    rolldownOptions: {
      transform: { define: { "self.location.pathname": '"/"' } },
    },
  },
  server: {
    host: "127.0.0.1",
    // A cached Vitest importer can lose Vite's permission for the raw
    // template when viewer:refresh changes only the embedded file.
    ...(mode === "test" && {
      fs: { allow: [".", "../internal/report/viewer.html"] },
    }),
  },
  preview: { host: "127.0.0.1", strictPort: true },
  test: {
    environment: "jsdom",
    include: ["src/**/*.test.{ts,tsx}", "mock/*.test.ts"],
  },
}));
