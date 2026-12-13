import { readdirSync, readFileSync } from "node:fs";
import { join, resolve } from "node:path";
import type { Plugin } from "vite";

// Check both the module graph and files copied verbatim from public/.
export const productionGuard: Plugin = {
  name: "gateproof-production-guard",
  apply: "build",
  generateBundle() {
    for (const id of this.getModuleIds()) {
      if (
        /\/(?:mock\/|api\/(?:examples\/|events\.sse))/.test(
          id.replaceAll("\\", "/"),
        )
      )
        this.error("Mock contamination in module graph");
    }
  },
  writeBundle({ dir }) {
    if (!dir) return;
    for (const file of readdirSync(resolve(dir), {
      recursive: true,
      withFileTypes: true,
    })) {
      if (!file.isFile()) continue;
      const path = join(file.parentPath, file.name);
      if (
        /mock|fixtures|examples|events\.sse/i.test(
          path.slice(resolve(dir).length),
        ) ||
        /git\.example\.test|deca000[12]-4123|GATEPROOF_MOCK_CASE|mockServiceWorker/i.test(
          readFileSync(path, "utf8"),
        )
      )
        this.error("Mock contamination in production output");
    }
  },
};
