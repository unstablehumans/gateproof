import { readFileSync } from "node:fs";
import { expect, test } from "vitest";
import { decodeEvent, streamUrl } from "./events";

const id = "deca0002-4123-4fdb-8f6e-0123456789ab";
const messages = readFileSync("../api/events.sse", "utf8")
  .split("\n\n")
  .filter((f) => !f.startsWith(":"))
  .map((frame) => ({
    lastEventId: frame.match(/^id: (\d+)/)?.[1] ?? "",
    data: frame.split("data: ")[1] ?? "",
  }));
const first = messages[0];
if (!first) throw new Error("Missing stream examples");
test("builds a local credential-free URL and rejects invalid cursors or IDs", () => {
  expect(streamUrl(id, 8)).toBe(
    `/api/v1/assessments/${id}/events?activity=1&after=8`,
  );
  for (const n of [-1, 0.5, Infinity, Number.MAX_SAFE_INTEGER + 1])
    expect(() => streamUrl(id, n)).toThrow();
  expect(() => streamUrl("//elsewhere.invalid/path", 0)).toThrow();
});
test("ordered replay after a snapshot, duplicate delivery, terminal and reset", () => {
  for (const [index, message] of messages.slice(0, 5).entries()) {
    const result = decodeEvent(id, 8 + index, message);
    expect(result).toEqual({
      action: index === 4 ? "refresh" : "apply",
      event: JSON.parse(message.data),
    });
  }
  expect(decodeEvent(id, 9, first)).toEqual({ action: "ignore" });
  expect(decodeEvent(id, 11, first)).toEqual({ action: "ignore" });
  expect(
    decodeEvent(id, 8, { lastEventId: "8", data: '{"kind":"reset"}' }),
  ).toEqual({ action: "refresh" });
});
test("gaps, cross-run messages, wrong IDs or malformed data require status recovery", () => {
  expect(decodeEvent(id, 7, first)).toEqual({ action: "refresh" });
  for (const message of [
    { ...first, lastEventId: "10" },
    ...[
      "{",
      "null",
      first.data.replace("gate_completed", "other"),
      first.data.replace("gate_name", "unknown"),
      first.data.replace("deca", "abcd"),
    ].map((data) => ({ ...first, data })),
  ]) {
    expect(decodeEvent(id, 8, message)).toEqual({ action: "refresh" });
  }
});
