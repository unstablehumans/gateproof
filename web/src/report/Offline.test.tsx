import { readFileSync } from "node:fs";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { Offline } from "./Offline";

function fixture(name: string) {
  return readFileSync(
    `../internal/report/testdata/saved/v2-${name}.json`,
    "utf8",
  )
    .replace("assessment-1", "deca0002-4123-4fdb-8f6e-0123456789ab")
    .replace(/"format": ".*?"/, '"format": "html"')
    .replace("79.95", "79.95000000000000001");
}

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

test("uses scan preferences, measured outcomes and the original minimum without storage", () => {
  const read = vi.spyOn(Storage.prototype, "getItem");
  const save = vi.spyOn(Storage.prototype, "setItem");
  render(<Offline data={fixture("completed")} />);
  expect(screen.getByRole("heading", { name: "Отчёт об оценке" })).toBeTruthy();
  expect(screen.getByText(/79\.95000000000000001/)).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: /^EN/ }));
  fireEvent.click(screen.getByRole("button", { name: "Dark theme" }));
  expect(screen.getByRole("button", { name: "Download JSON" })).toBeTruthy();
  expect(screen.getAllByRole("table")).toHaveLength(2);
  expect(read).not.toHaveBeenCalled();
  expect(save).not.toHaveBeenCalled();
});

test.each(["baseline", "interrupted", "preparation"])(
  "opens partial CLI %s",
  (name) => {
    const data = fixture(name);
    render(<Offline data={data} />);
    expect(screen.getAllByText(JSON.parse(data).state)[0]).toBeTruthy();
    expect(screen.queryAllByRole("table")).toHaveLength(
      name === "interrupted" ? 2 : 0,
    );
    if (name === "preparation")
      expect(document.documentElement.lang).toBe("en");
  },
);

test.each(["", "private-marker", '{"state":"private-marker"}'])(
  "invalid data fails closed",
  (data) => {
    render(<Offline data={data} />);
    expect(screen.getByText("Could not load report")).toBeTruthy();
    expect(document.body.textContent).not.toContain("private-marker");
    expect(screen.queryByRole("button", { name: "Download JSON" })).toBeNull();
  },
);

test("CLI limits may exceed the hosted API's safe integer range", () => {
  const data = fixture("completed")
    .replace(/"timeout": [1-9]\d*/g, '"timeout": 10800000000000001')
    .replace(/"output_bytes": \d+/, '"output_bytes": 9223372036854775807')
    .replace('"locale": "ru"', '"locale": "en"');
  render(<Offline data={data} />);
  fireEvent.click(
    screen.getByRole("button", { name: "Effective configuration" }),
  );
  expect(screen.getByText("9223372036854775807")).toBeTruthy();
  expect(screen.getAllByText(/10,800,000\.000000001/)).toHaveLength(2);
});

test.each([
  '"other_bytes":1,"other_bytes":1',
  '"other_bytes":1.00000000000000001',
])("rejects ambiguous disk tokens before decoding %s", (field) => {
  const data = fixture("completed").replace(
    "{",
    `{"resource_usage":{"memory":{"coverage":"unavailable"},"disk":{
      "coverage":"sampled","peak_bytes":1,"peak_breakdown":{
        "acquisition_bytes":0,"snapshot_bytes":0,"workspace_bytes":0,
        "dependency_cache_bytes":0,"build_cache_bytes":0,"temporary_bytes":0,${field}
      }
    }},`,
  );
  render(<Offline data={data} />);
  expect(screen.getByText("Could not load report")).toBeTruthy();
  expect(screen.queryByRole("button", { name: /JSON/ })).toBeNull();
});
