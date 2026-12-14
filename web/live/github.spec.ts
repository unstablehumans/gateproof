import { readFileSync } from "node:fs";
import { expect, test } from "@playwright/test";
import { assessment, execution } from "../e2e/assessment";
import { downloads } from "../e2e/report";
import { saveAuthorized } from "./report";

const repository = "https://github.com/unstablehumans/gateproof";

test("inspect the default branch from a page URL and revoke the session", async ({
  page,
}) => {
  const setup = assessment(page);
  await page.goto("/#/assessment");
  await setup.setup.click();
  await setup.url.fill(repository);
  const inspection = page.waitForResponse("**/api/v1/projects/inspect");
  await setup.url.press("Enter");
  expect((await inspection).status()).toBe(200);
  await expect(setup.target(/^go:\./)).toBeVisible();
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
  const setup = assessment(page);
  const run = execution(page);
  const ref = "cb2134ea0089dccdd88d163ea64542b0c284526b";
  let launches = 0;
  page.on("request", (request) => {
    if (
      request.method() === "POST" &&
      request.url() === `${baseURL}/api/v1/assessments`
    )
      launches++;
  });
  await page.goto("/#/assessment");
  await setup.setup.click();
  await setup.url.fill(repository);
  await setup.ref.fill(ref);
  await setup.inspect.click();
  await expect(page.getByText(ref, { exact: true })).toBeVisible();
  await setup.target(/^go:\./).check();
  const validation = () =>
    page.waitForResponse(
      (r) =>
        r.request().method() === "POST" &&
        r.url() === `${baseURL}/api/v1/config/validate`,
    );
  const denied = validation();
  await setup.validate.click();
  expect((await denied).status()).toBe(403);
  expect(await (await denied).json()).toMatchObject({ code: "POLICY_DENIED" });
  await setup.editor.example.click();
  await expect(setup.editor.yaml).toBeFocused();
  await expect(setup.editor.yaml).toHaveValue(
    readFileSync("live/vet.yaml", "utf8"),
  );
  const validated = validation();
  await setup.validate.click();
  const response = await validated;
  expect(response.status()).toBe(200);
  const { assessment_id: id } = await response.json();
  expect(id).toBeTruthy();
  await expect(setup.launch).toBeDisabled();
  await setup.consent.check();
  expect(launches).toBe(0);
  await setup.launch.click();
  await expect(run.report).toBeVisible({ timeout: 150000 });
  await run.report.click();
  await expect(downloads(page).json).toBeVisible();
  await page.reload();
  await expect(page.getByText(id, { exact: true })).toBeVisible();
  const { report } = await saveAuthorized(
    page,
    `${baseURL}/api/v1/assessments/${id}/report`,
    id,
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
