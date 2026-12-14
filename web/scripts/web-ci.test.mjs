import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { parse } from "yaml";

const workflow = parse(
  readFileSync(
    new URL("../../.github/workflows/web-ci.yml", import.meta.url),
    "utf8",
  ),
);
const { web } = workflow.jobs;

test("Web CI is a read-only pull request check", () => {
  assert.deepEqual(workflow.on, {
    pull_request: {
      paths: [
        "api/**",
        "internal/report/testdata/saved/v2-*.json",
        "internal/report/viewer.html",
        "web/**",
        ".github/workflows/web-ci.yml",
      ],
    },
  });
  assert.deepEqual(workflow.permissions, { contents: "read" });
  assert.deepEqual(Object.keys(workflow.jobs), ["web"]);
  assert.equal(web.permissions, undefined);
});

test("all product checks through Playwright are mandatory", () => {
  for (const step of [web, ...web.steps]) {
    assert.equal(step.if, undefined);
    assert.ok(!step["continue-on-error"]);
  }
  for (const command of [
    "pnpm install --frozen-lockfile",
    "pnpm api:check",
    "pnpm check",
    "pnpm typecheck",
    "pnpm test",
    "pnpm viewer:check",
    "pnpm build",
    "pnpm exec playwright install --with-deps --only-shell chromium",
    "pnpm test:e2e",
  ]) {
    assert.ok(
      web.steps.some((step) => step.run === command),
      command,
    );
  }
});
