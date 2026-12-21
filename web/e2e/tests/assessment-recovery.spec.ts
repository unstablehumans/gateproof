import { readFileSync } from "node:fs";
import { expect } from "@playwright/test";
import { checkContrast } from "../assertions/accessibility";
import { checkLayout } from "../assertions/layout";
import { mockOrigin, sample } from "../fixtures/mock-session";
import { checked, reply } from "../fixtures/responses";
import {
  type MockProject,
  test,
  validationURL as validation,
} from "../fixtures/test";

const runs = `${mockOrigin}/api/v1/assessments`;
const launches = `${runs}?activity=1`;
const file = "mock/explicit.yaml";
const yaml = readFileSync(file, "utf8");

async function validate(project: MockProject) {
  const response = await project.requestReview();
  expect(response.status()).toBe(200);
  const review = checked("Review", await response.json());
  if (!review.assessment_id) throw Error("Expected a launchable review");
  return { ...review, assessment_id: review.assessment_id };
}

test("an interrupted cancellation checks status before following completion", async ({
  page,
  inspected: project,
  run,
}, info) => {
  await project.target(/^api/).check();
  const { assessment_id: id } = await validate(project);
  const status = `${runs}/${id}?activity=1&resources=1`;
  const cancel = `${runs}/${id}/cancel?activity=1`;
  const calls: string[] = [];
  page.on("request", (req) => {
    if (req.url() === cancel || req.url() === status)
      calls.push(`${req.method()} ${req.url()}`);
  });
  await page.route(cancel, (route) => route.abort(), { times: 1 });
  await project.consent.press("Space");
  await project.launch.press("Enter");
  await expect(run.state("RUNNING")).toBeVisible();
  await run.cancel.press("Enter");
  await expect(page.getByText(/Cancellation not confirmed/)).toBeVisible();
  await expect(run.cancel).toBeEnabled();
  await expect(run.state("CANCELLED")).toHaveCount(0);
  const attempt = calls.indexOf(`POST ${cancel}`);
  expect(attempt).toBeGreaterThanOrEqual(0);
  expect(calls[attempt + 1]).toBe(`GET ${status}`);
  await page.screenshot({
    path: info.outputPath("cancel-interrupted.png"),
    fullPage: true,
  });
  await expect(run.state("COMPLETED")).toBeVisible({ timeout: 15000 });
  expect(calls.filter((c) => c.endsWith("/cancel?activity=1"))).toEqual([
    `POST ${cancel}`,
  ]);
  await expect(run.cancel).toHaveCount(0);
  await run.report.press("Enter");
  await expect(page).toHaveURL(`${mockOrigin}/#/assessment/${id}/report`);
  await expect(page.getByText(id, { exact: true })).toBeVisible();
});

test("declined and malformed files keep the draft, stale review requires inspection and new consent", async ({
  page,
  project,
}, info) => {
  const editor = project.editor;
  const marker = "synthetic-private";
  const draft = `version: 1\n# ${marker}-draft`;
  const posts: string[] = [];
  const leaks: string[] = [];
  page.on("request", (r) => {
    if (r.method() === "POST") posts.push(r.url());
    if ((r.url() + r.postData()).includes(marker)) leaks.push(r.url());
  });
  page.on("console", (m) => {
    if (m.text().includes(marker)) leaks.push(m.text());
  });
  await page.setViewportSize({ width: 320, height: 850 });
  await project.open(mockOrigin);
  await project.inspectSource(sample, "main");
  await project.target(/^api/).check();
  await editor.explicit.click();
  await editor.yaml.fill(draft);
  const dialogs: string[] = [];
  page.once("dialog", (d) => {
    dialogs.push(d.type());
    return d.dismiss();
  });
  await editor.input.setInputFiles(file);
  await expect(editor.input).toHaveValue("");
  expect(dialogs).toEqual(["confirm"]);
  await expect(editor.yaml).toHaveValue(draft);
  page.once("dialog", (d) => d.accept());
  await editor.input.setInputFiles({
    name: `${marker}.yaml`,
    mimeType: "text/plain",
    buffer: Buffer.from([0xff]),
  });
  await expect(page.getByText(/valid UTF-8 encoding/)).toBeVisible();
  await expect(editor.yaml).toHaveValue(draft);
  await expect(page.locator("main")).not.toContainText(`${marker}.yaml`);
  expect(posts).not.toContain(validation);
  page.once("dialog", (d) => d.accept());
  await editor.input.setInputFiles(file);
  await expect(editor.yaml).toHaveValue(yaml);
  const previous = await validate(project);
  await project.consent.check();
  await expect(project.launch).toBeEnabled();
  await page.route(
    validation,
    (route) =>
      route.fulfill({
        status: 409,
        json: checked("ApiError", { code: "STALE_SETUP" }),
      }),
    { times: 1 },
  );
  await project.validate.press("Enter");
  await expect(page.getByText(/Inspect the project again/)).toBeVisible();
  await expect(project.url).toHaveValue(sample);
  await expect(project.ref).toHaveValue("main");
  for (const control of [project.review, project.consent, project.launch])
    await expect(control).toHaveCount(0);
  await checkLayout(page);
  await checkContrast(page);
  await page.screenshot({ path: info.outputPath("stale.png"), fullPage: true });
  await project.inspect.press("Enter");
  await project.target(/^api/).check();
  const fresh = await validate(project);
  expect(fresh.assessment_id).not.toBe(previous.assessment_id);
  await expect(project.review).toBeVisible();
  await expect(project.consent).not.toBeChecked();
  await expect(project.launch).toBeDisabled();
  expect(posts.filter((url) => url === validation)).toHaveLength(3);
  expect(posts).not.toContain(launches);
  expect(leaks).toEqual([]);
  expect(
    await page.evaluate(() =>
      JSON.stringify([
        location.href,
        history.state,
        localStorage,
        sessionStorage,
      ]),
    ),
  ).not.toContain(marker);
});

test("queue refusal retries the exact reviewed upload and override only on Enter", async ({
  page,
  inspected: project,
  run,
}, info) => {
  await project.target(/^api/).check();
  await project.editor.explicit.click();
  await project.editor.input.setInputFiles(file);
  await expect(project.editor.yaml).toHaveValue(yaml);
  await project.catalog.press("Enter");
  await project.selection.profile("custom").check();
  await project.selection.option("Include scenario REL-001").press("Space");
  const { assessment_id, catalog_version, scenario_ids } =
    await validate(project);
  expect(scenario_ids).toEqual(["REL-001"]);
  await expect(project.review).toContainText("REL-001");
  const expected = {
    assessment_id,
    catalog_version,
    native_acknowledged: true,
    setup: {
      url: sample,
      revision: "a1b2c3d4".repeat(5),
      target_preview: true,
      target_id: "api",
      config: { source: "explicit", yaml },
      selection: { profile: "custom", include: { ids: ["REL-001"] } },
    },
  };
  const posts: unknown[] = [];
  const streams: string[] = [];
  page.on("request", (r) => {
    if (r.url() === launches && r.method() === "POST")
      posts.push(r.postDataJSON());
    if (r.resourceType() === "eventsource") streams.push(r.url());
  });
  await page.route(
    launches,
    (route) =>
      route.fulfill({
        status: 429,
        json: checked("ApiError", { code: "QUEUE_FULL" }),
      }),
    { times: 1 },
  );
  await project.consent.press("Space");
  expect(posts).toEqual([]);
  await project.launch.press("Enter");
  await expect(page.getByText(/queue is full/)).toBeVisible();
  await expect(run.retry).toBeEnabled();
  await run.retry.focus();
  await checkLayout(page);
  await checkContrast(page);
  await page.screenshot({
    path: info.outputPath("queue-full.png"),
    fullPage: true,
  });
  expect(streams).toEqual([]);
  expect(posts).toEqual([expected]);
  const accepted = page.waitForResponse(
    (r) => r.url() === launches && r.request().method() === "POST",
  );
  await run.retry.press("Enter");
  const response = await accepted;
  expect(response.status()).toBe(202);
  const snapshot = checked("Snapshot", await response.json());
  expect(snapshot.assessment_id).toBe(assessment_id);
  await expect(run.state("RUNNING")).toBeVisible();
  await expect(run.retry).toHaveCount(0);
  expect(streams).toEqual([
    `${runs}/${assessment_id}/events?activity=1&after=${snapshot.sequence}`,
  ]);
  expect(posts).toEqual([expected, expected]);
});

test("reload after uncertain delivery reads the original ID and discards the retry", async ({
  page,
  inspected: project,
  run,
}) => {
  await project.target(/^api/).check();
  const { assessment_id: id } = await validate(project);
  const status = `${runs}/${id}?activity=1&resources=1`;
  const calls: string[] = [];
  page.on("request", (r) => {
    if (r.url() === launches || r.url() === status)
      calls.push(`${r.method()} ${r.url()}`);
  });
  await page.route(
    launches,
    async (route) => {
      expect((await route.fetch()).status()).toBe(202);
      await route.abort();
    },
    { times: 1 },
  );
  await page.route(
    status,
    (route) => reply(route, "ApiError", { code: "NOT_FOUND" }, 404),
    { times: 1 },
  );
  await project.consent.press("Space");
  await project.launch.press("Enter");
  await expect(page.getByText(/may still start/)).toBeVisible();
  await expect(run.retry).toBeEnabled();
  await expect(run.check).toBeEnabled();
  expect(calls).toEqual([`POST ${launches}`, `GET ${status}`]);
  expect(
    await page.evaluate(() =>
      JSON.stringify([
        location.href,
        history.state,
        sessionStorage,
        localStorage,
      ]),
    ),
  ).not.toMatch(/native_acknowledged|catalog_version|sample\.git/);
  const recovered = page.waitForResponse(
    (r) => r.url() === status && r.request().method() === "GET",
  );
  await page.reload();
  expect((await recovered).status()).toBe(200);
  await expect(page.getByText(id, { exact: true })).toBeVisible();
  await expect(run.state("RUNNING")).toBeVisible();
  await expect(run.retry).toHaveCount(0);
  expect(calls.filter((c) => c.startsWith("POST"))).toEqual([
    `POST ${launches}`,
  ]);
});
