import { readFileSync } from "node:fs";
import { expect, test } from "@playwright/test";
import { downloads } from "../e2e/components/ReportDownloads";
import { sample } from "../e2e/fixtures/mock-session";
import { assessmentPage } from "../e2e/pages/AssessmentPage";
import { executionPage } from "../e2e/pages/ExecutionPage";
import { saveAuthorized } from "./report";

const repository = "https://github.com/unstablehumans/gateproof";

test("inspect the default branch from a page URL and revoke the session", async ({
  page,
}) => {
  const project = assessmentPage(page);
  await page.goto("/#/assessment");
  await project.setup.click();
  await project.url.fill(repository);
  const inspection = page.waitForResponse("**/api/v1/projects/inspect");
  await project.url.press("Enter");
  expect((await inspection).status()).toBe(200);
  await expect(project.target(/^go:\./)).toBeVisible();
  await page.reload();
  const statuses = await page.evaluate(async () => {
    const read = () => fetch("/api/v1/capabilities");
    const before = await read();
    const end = await fetch("/api/v1/session", {
      method: "DELETE",
      headers: { "X-GateProof-Request": "1" },
    });
    return [before.status, end.status, (await read()).status];
  });
  expect(statuses).toEqual([200, 204, 401]);
  expect((await page.context().cookies()).map((c) => c.name)).not.toContain(
    "gateproof_session",
  );
});

test("inspect the GitHub page and recover from denied repository gates", async ({
  page,
  baseURL,
}) => {
  const project = assessmentPage(page);
  const run = executionPage(page);
  const ref = "cb2134ea0089dccdd88d163ea64542b0c284526b";
  let launches = 0;
  page.on("request", (request) => {
    if (
      request.method() === "POST" &&
      request.url() === `${baseURL}/api/v1/assessments?activity=1`
    )
      launches++;
  });
  await page.goto("/#/assessment");
  await project.setup.click();
  await project.url.fill(repository);
  await project.ref.fill(ref);
  await project.inspect.click();
  await expect(page.getByText(ref, { exact: true })).toBeVisible();
  await project.target(/^go:\./).check();
  const validation = () =>
    page.waitForResponse(
      (r) =>
        r.request().method() === "POST" &&
        r.url() === `${baseURL}/api/v1/config/validate`,
    );
  const denied = validation();
  await project.validate.click();
  const refusal = await denied;
  expect(refusal.status()).toBe(403);
  expect(await refusal.json()).toMatchObject({ code: "POLICY_DENIED" });
  await project.editor.example.click();
  await expect(project.editor.yaml).toBeFocused();
  await expect(project.editor.yaml).toHaveValue(
    readFileSync("live/vet.yaml", "utf8"),
  );
  const validated = validation();
  await project.validate.click();
  const response = await validated;
  expect(response.status()).toBe(200);
  const { assessment_id: id } = await response.json();
  expect(id).toBeTruthy();
  await expect(project.launch).toBeDisabled();
  await project.consent.check();
  expect(launches).toBe(0);
  await project.launch.click();
  await expect(run.report).toBeVisible({ timeout: 150000 });
  await run.report.click();
  await expect(downloads(page).json).toBeVisible();
  await page.reload();
  await expect(page.getByText(id, { exact: true })).toBeVisible();
  const { report } = await saveAuthorized(
    page,
    `${baseURL}/api/v1/assessments/${id}/report`,
    id,
    "click",
  );
  expect(launches).toBe(1);
  expect(report).toMatchObject({
    project: { revision: ref },
    state: "COMPLETED",
    incomplete: false,
    scenarios: [
      { id: "QLT-001", verdict: "BLOCKED" },
      { id: "QLT-002", verdict: "MISSED" },
    ],
  });
});

for (const revokeMock of [true, false]) {
  test(`switch between mock and gpweb, revoke ${revokeMock ? "mock" : "gpweb"} first`, async ({
    page,
    baseURL,
    context,
  }) => {
    if (!baseURL) throw Error("Missing gpweb origin");
    const mock = "http://127.0.0.1:4175";
    const project = assessmentPage(page);
    await project.open(mock);
    await project.inspectSource(sample);
    await expect(project.target(/^api/)).toBeVisible();

    await project.open(baseURL);
    const capabilities = page.waitForResponse("**/api/v1/capabilities");
    await project.inspectSource(repository);
    expect((await capabilities).status()).toBe(200);
    await expect(project.target(/^go:\./)).toBeVisible();

    await page.goto(mock);
    const read = async (origin: string) =>
      (await context.request.get(`${origin}/api/v1/capabilities`)).status();
    const revoke = async (origin: string) => {
      const response = await context.request.delete(
        `${origin}/api/v1/session`,
        { headers: { Origin: origin, "X-GateProof-Request": "1" } },
      );
      expect(response.status()).toBe(204);
      expect(await read(origin)).toBe(401);
    };
    expect(await read(mock)).toBe(200);
    expect(await read(baseURL)).toBe(200);
    const first = revokeMock ? mock : baseURL;
    const second = revokeMock ? baseURL : mock;
    await revoke(first);
    expect(await read(second)).toBe(200);
    expect((await context.cookies()).map((c) => c.name)).toEqual([
      revokeMock ? "gateproof_session" : "gateproof_mock_session",
    ]);
    if (revokeMock) {
      const start = await context.request.post(`${mock}/api/v1/session`, {
        headers: { Origin: mock, "X-GateProof-Request": "1" },
      });
      expect(start.status()).toBe(201);
      expect(await read(mock)).toBe(200);
      expect(await read(baseURL)).toBe(200);
      await revoke(mock);
    }
    await revoke(second);
    expect((await context.cookies()).length).toBe(0);
  });
}
