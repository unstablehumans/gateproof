import { execFileSync } from "node:child_process";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";
import { cases, validateCases } from "./preview/cases.ts";

validateCases(cases);
const revision = execFileSync("git", ["rev-parse", "HEAD"], {
  encoding: "utf8",
}).trim();
export default defineConfig({
  root: "preview",
  base: "./",
  appType: "mpa",
  publicDir: false,
  envDir: false,
  plugins: [
    react(),
    tailwindcss(),
    {
      name: "revision",
      transformIndexHtml(html) {
        return html.replace("__REVISION__", revision);
      },
    },
  ],
  define: { __PREVIEW_CASES__: JSON.stringify(cases) },
  build: { outDir: "../dist-preview", emptyOutDir: true },
  preview: { host: "127.0.0.1", strictPort: true },
});
