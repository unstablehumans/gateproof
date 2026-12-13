import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { parse } from "yaml";

const workflow = (file) =>
  parse(
    readFileSync(
      new URL(`../../.github/workflows/${file}`, import.meta.url),
      "utf8",
    ),
  );
test("Pages runs for every main push including docs, never for PRs", () => {
  const pages = workflow("pages.yml");
  assert.deepEqual(pages.on, { push: { branches: ["main"] } });
  assert.deepEqual(pages.concurrency, {
    group: "gateproof-pages",
    queue: "max",
  });
  assert.equal(pages.jobs.build.uses, "./.github/workflows/web-ci.yml");
  const ci = workflow("web-ci.yml");
  assert.ok(ci.on.pull_request.paths.includes(".github/workflows/pages.yml"));
  assert.ok("workflow_call" in ci.on);
  assert.deepEqual(ci.permissions, { contents: "read" });
  const steps = ci.jobs.web.steps;
  const upload = steps.at(-1);
  assert.match(upload.uses, /^actions\/upload-pages-artifact@/);
  assert.equal(upload.with.path, "web/dist-preview");
  assert.match(upload.if, /github.event_name == 'push'/);
  assert.ok(steps.some((s) => s.run === "pnpm test:e2e"));
  assert.ok(steps.every((s) => !s["continue-on-error"]));
  assert.deepEqual(pages.permissions, { contents: "read" });
  assert.equal(pages.jobs.deploy.needs, "build");
  assert.equal(pages.jobs.deploy.environment.name, "github-pages");
  assert.equal(pages.jobs.deploy.permissions.pages, "write");
  assert.equal(pages.jobs.deploy.permissions["id-token"], "write");
  assert.equal(pages.jobs.verify.needs, "deploy");
  assert.equal(pages.jobs.verify.permissions, undefined);
  assert.equal(pages.jobs.build.permissions, undefined);
});
test("deployment gate checks ancestry and fails closed on stale replay or API error", async () => {
  const deploy = workflow("pages.yml").jobs.deploy;
  const [guard, publish] = deploy.steps;
  assert.match(publish.uses, /^actions\/deploy-pages@/);
  assert.ok(!guard["continue-on-error"]);
  const AsyncFunction = Object.getPrototypeOf(async () => {}).constructor;
  const run = new AsyncFunction("github", "context", guard.with.script);
  function check(previous, status) {
    const repos = {
      listDeploymentStatuses: async ({ deployment_id }) => ({
        data: [{ state: deployment_id === 1 ? "success" : "in_progress" }],
      }),
      compareCommitsWithBasehead: async ({ basehead }) => {
        assert.equal(basehead, "old...current");
        return { data: { status } };
      },
    };
    const github = {
      rest: { repos },
      paginate: {
        async *iterator() {
          if (previous === "error") throw Error("lookup");
          yield { data: [{ id: 2, sha: "current" }] };
          if (previous) yield { data: [{ id: 1, sha: previous }] };
        },
      },
    };
    return run(github, {
      repo: { owner: "org", repo: "repo" },
      sha: "current",
    });
  }
  await check(null);
  await check("current");
  await check("old", "ahead");
  await assert.rejects(check("old", "behind"));
  await assert.rejects(check("old", "diverged"));
  await assert.rejects(check("error"));
});

test("upload refuses stale revision, extra files, maps and links", async (t) => {
  const { mkdtempSync, mkdirSync, writeFileSync, symlinkSync, rmSync } =
    await import("node:fs");
  const { tmpdir } = await import("node:os");
  const { checkArtifact } = await import("./artifact.mjs");
  const dir = mkdtempSync(`${tmpdir()}/gateproof-artifact-`);
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(`${dir}/assets`);
  const sha = "a".repeat(40);
  writeFileSync(
    `${dir}/index.html`,
    `<meta name="revision" content="${sha}" />`,
  );
  for (const f of ["index-123.js", "index-123.css"])
    writeFileSync(`${dir}/assets/${f}`, "test");
  checkArtifact(dir, sha);
  assert.throws(() => checkArtifact(dir, "b".repeat(40)));
  for (const f of [
    "private.json",
    "assets/index.js.map",
    ".env",
    "assets/extra.js",
  ]) {
    writeFileSync(`${dir}/${f}`, "test");
    assert.throws(() => checkArtifact(dir, sha));
    rmSync(`${dir}/${f}`);
  }
  symlinkSync(`${dir}/index.html`, `${dir}/assets/index-link.js`);
  assert.throws(() => checkArtifact(dir, sha));
});
