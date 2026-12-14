import { readFileSync } from "node:fs";
import { expect, type Route } from "@playwright/test";
import { matches, type Wire } from "../../src/shared/api/validate";

export function checked<K extends keyof Wire>(
  schema: K,
  value: unknown,
): Wire[K] {
  if (!matches(schema, value)) throw Error(`Invalid ${schema} fixture`);
  return value;
}

export function reportExample(kind: "v2" | "completed" | "partial") {
  const name = kind === "v2" ? "report-v2" : "reports";
  const entries = JSON.parse(
    readFileSync(`../api/examples/${name}.json`, "utf8"),
  );
  return checked("Report", entries[kind === "partial" ? 1 : 0].response);
}

export function reply<K extends "Report" | "Session" | "Snapshot" | "ApiError">(
  route: Route,
  schema: K,
  json: Wire[K],
  status = 200,
) {
  expect(route.request().method()).toBe("GET");
  return route.fulfill({ status, json: checked(schema, json) });
}
