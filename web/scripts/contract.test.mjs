import assert from "node:assert/strict";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { parse } from "yaml";
import {
  checkContract,
  checkExchange,
  checkFrames,
  checkValue,
  generate,
  resolve,
  verifyFile,
} from "./contract.mjs";

const document = () => parse(readFileSync("../api/openapi.yaml", "utf8"));
test("capabilities resolve offline and accept new registered languages", async () => {
  const spec = document();
  await checkContract(spec);
  const sample = {
    operation: "capabilities",
    status: 200,
    response: {
      languages: ["test-language"],
      adapters: ["test-adapter"],
      limits: {
        timeout_ns: 60000000000,
        output_bytes: 1024,
        scenario_concurrency: 2,
      },
    },
  };
  checkExchange(spec, sample);
  delete sample.response.limits;
  assert.throws(() => checkExchange(spec, sample), /capabilities/);
});
test("reject remote and broken references before generation", async () => {
  const spec = document();
  for (const ref of [
    "https://example.invalid/api",
    "../elsewhere.yaml",
    "#/components/schemas/Missing",
  ]) {
    spec.components.schemas.Broken = { $ref: ref };
    await assert.rejects(checkContract(spec), /reference/i);
  }
});
test("reject duplicate operation IDs or unversioned paths", async () => {
  const spec = document();
  for (const path of ["/api/v1/duplicate", "/unversioned"]) {
    const copy = structuredClone(spec);
    copy.paths[path] = structuredClone(copy.paths["/api/v1/capabilities"]);
    if (path === "/unversioned")
      copy.paths[path].get.operationId = "unversioned";
    await assert.rejects(checkContract(copy));
  }
});
test("generation is reproducible and stale files are never repaired by checks", async (t) => {
  const spec = document();
  const dir = mkdtempSync(join(tmpdir(), "gateproof-contract-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const file = join(dir, "schema.ts");
  const output = await generate(spec);
  assert.deepEqual(output, await generate(spec));
  writeFileSync(file, "stale");
  assert.throws(() => verifyFile(file, output["schema.ts"]), /stale/i);
  assert.equal(readFileSync(file, "utf8"), "stale");
});

const spec = document();
const examples = (name) =>
  JSON.parse(readFileSync(`../api/examples/${name}.json`, "utf8"));
test("only explicit bootstrap permits missing session and all writes require origin and request header", () => {
  assert.deepEqual(spec.security, [{ session: [] }]);
  assert.equal(spec.components.securitySchemes.session.in, "cookie");
  assert.deepEqual(spec.paths["/api/v1/session"].post.security, [
    {},
    { session: [] },
  ]);
  for (const route of Object.values(spec.paths))
    for (const [method, op] of Object.entries(route)) {
      const responses = op.responses;
      if (op.operationId !== "bootstrap") {
        assert.equal(op.security, undefined);
        assert.ok(responses[401]);
      }
      if (method !== "get") {
        const headers = op.parameters
          .map((p) => resolve(spec, p))
          .filter((p) => p.in === "header" && p.required);
        assert.deepEqual(
          headers.map((h) => h.name),
          ["Origin", "X-GateProof-Request"],
        );
        assert.equal(headers[1].schema.const, "1");
        assert.ok(responses[403]);
      }
      for (const response of Object.values(responses)) {
        const header = resolve(spec, response).headers["Cache-Control"];
        assert.equal(resolve(spec, header).schema.const, "no-store");
      }
    }
  const [created, resumed, current] = examples("session");
  assert.deepEqual(
    [created.status, resumed.status, current.status],
    [201, 200, 200],
  );
  assert.ok(created.response.setup_expires_at);
  assert.notEqual(
    created.response.setup_expires_at,
    resumed.response.setup_expires_at,
  );
  assert.equal(
    current.response.setup_expires_at,
    resumed.response.setup_expires_at,
  );
  assert.throws(() =>
    checkExchange(spec, {
      ...current,
      response: { expires_at: created.response.setup_expires_at },
    }),
  );
});
test("only terminal snapshots carry result expiry", () => {
  const spec = document();
  const runs = examples("runs");
  const active = runs.find((x) => x.response?.state === "QUEUED");
  const done = runs.find((x) => x.response?.state === "COMPLETED");
  assert.throws(() =>
    checkExchange(spec, {
      ...active,
      response: { ...active.response, expires_at: "2099-01-01T00:00:00Z" },
    }),
  );
  delete done.response.expires_at;
  assert.throws(() => checkExchange(spec, done));
});
test("inspection and validation model pinned sources, discovery and exclusive config", () => {
  assert.ok(spec.paths["/api/v1/projects/inspect"]);
  const cases = examples("setup");
  const inspect = cases.find((x) => x.operation === "inspect");
  assert.equal(inspect.response.targets.length, 2);
  for (const url of [
    "https://user:pass@git.example/a",
    "file:///tmp/project",
    "https://git.example/a?token=bogus",
  ]) {
    assert.throws(
      () => checkExchange(spec, { ...inspect, request: { url } }),
      /inspect/,
    );
  }
  const validation = cases.find(
    (x) => x.operation === "validate" && x.response.assessment_id,
  );
  const input = validation.request;
  assert.equal(input.revision, inspect.response.revision);
  assert.deepEqual(validation.response.scenario_ids, ["REL-001"]);
  assert.equal(validation.response.limits.timeout_ns, 900000000000);
  for (const patch of [
    { config: { source: "repository", yaml: "version: 1" } },
    { selection: { profile: "custom" } },
    { revision: "main" },
  ]) {
    assert.throws(
      () =>
        checkExchange(spec, { ...validation, request: { ...input, ...patch } }),
      /validate/,
    );
  }
  const target = { ...inspect.response.targets[0], language: "another-module" };
  checkValue(spec, spec.components.schemas.Target, target, "Target");
  const error = cases.find((x) => x.status === 422);
  assert.throws(
    () =>
      checkExchange(spec, {
        ...error,
        response: { ...error.response, message: "synthetic-private-value" },
      }),
    /validate/,
  );
});
test("creation binds a complete review, retry keeps the original run", () => {
  assert.ok(spec.paths["/api/v1/assessments"]);
  const [created, retry, ...rest] = examples("runs");
  const [review] = examples("setup").filter((e) => e.operation === "validate");
  assert.equal(created.request.assessment_id, review.response.assessment_id);
  assert.deepEqual(created.request.setup, review.request);
  assert.deepEqual(retry.request, created.request);
  assert.equal(retry.response.assessment_id, created.response.assessment_id);
  assert.equal(retry.status, 200);
  for (const patch of [
    { native_acknowledged: false },
    { setup: { ...created.request.setup, target_id: undefined } },
    { assessment_id: "bad" },
  ]) {
    assert.throws(
      () =>
        checkExchange(spec, {
          ...created,
          request: JSON.parse(JSON.stringify({ ...created.request, ...patch })),
        }),
      /launch/,
    );
  }
  assert.deepEqual(
    rest.filter((e) => e.status === 409).map((e) => e.response.code),
    ["STALE_SETUP", "STALE_SETUP"],
  );
  assert.ok(rest.some((e) => e.response.code === "QUEUE_FULL"));
});
test("status, termination, replay and access failures stay distinct", () => {
  assert.ok(spec.paths["/api/v1/assessments/{id}"]);
  const snapshots = examples("runs")
    .filter((e) => e.operation === "status" && e.status === 200)
    .map((e) => e.response);
  assert.deepEqual(
    snapshots.map((x) => x.state),
    "QUEUED PREPARING BASELINE RUNNING FINALIZING COMPLETED BASELINE_FAILED FAILED CANCELLED TIMEOUT".split(
      " ",
    ),
  );
  for (const snap of snapshots.slice(5)) {
    assert.throws(
      () =>
        checkValue(
          spec,
          spec.components.schemas.Snapshot,
          { ...snap, report: "pending" },
          "terminal",
        ),
      /terminal/,
    );
  }
  assert.equal(snapshots[6].completed, 0);
  assert.equal(snapshots[6].baseline[0].successful, false);
  assert.equal(snapshots[7].report, "unavailable");
  assert.equal(snapshots[8].report, "available");
  assert.equal(
    examples("runs").find((x) => x.operation === "cancel" && x.status === 200)
      .response.state,
    "COMPLETED",
  );
  for (const [path, item] of Object.entries(spec.paths)) {
    if (!path.includes("{id}")) continue;
    for (const op of Object.values(item))
      for (const code of [401, 404]) assert.ok(op.responses[code]);
  }
});
test("reports preserve evidence, mixed outcomes and absent summaries", () => {
  assert.ok(spec.paths["/api/v1/assessments/{id}/report"]);
  const [full, partial, pending, unavailable] = examples("reports");
  const scenario = full.response.scenarios[0];
  assert.equal(scenario.verdict, "DETECTED");
  assert.equal(scenario.incomplete, true);
  assert.equal(scenario.gates[1].timed_out, true);
  assert.equal(scenario.evidence[0].gate_name, scenario.gates[0].name);
  assert.equal(full.response.categories[0].category, scenario.category);
  assert.deepEqual(full.response.high_critical.scenario_ids, [scenario.id]);
  assert.ok(scenario.recommendations.ru);
  assert.equal(partial.response.categories, undefined);
  assert.equal(partial.response.metrics.detection_rate.available, false);
  assert.deepEqual(partial.response.metrics.coverage_rate, {
    available: true,
    value: 0,
  });
  assert.equal(partial.response.metrics.evaluated, 0);
  assert.deepEqual(partial.response.scenarios[0].evidence, []);
  assert.equal(partial.response.scenarios[0].verdict, "CANCELLED");
  assert.deepEqual(
    [pending.response.code, unavailable.response.code],
    ["REPORT_PENDING", "REPORT_UNAVAILABLE"],
  );
  for (const name of ["session", "setup", "runs", "reports"])
    for (const { response } of examples(name)) {
      if (response)
        assert.doesNotMatch(
          JSON.stringify(response),
          /synthetic-private-value|"(args|stdout|stderr|credentials|yaml_line)":/,
        );
    }
  for (const field of ["args", "stderr", "stdout"]) {
    const copy = structuredClone(full);
    copy.response.scenarios[0].gates[0][field] = "synthetic-private-value";
    assert.throws(() => checkExchange(spec, copy), /report/);
  }
});
test("framed stream covers every payload and rejects corrupt data", async () => {
  const route = spec.paths["/api/v1/assessments/{id}/events"];
  assert.ok(route?.get.responses[200].content["text/event-stream"]);
  const frames = readFileSync("../api/events.sse", "utf8");
  const kinds = checkFrames(spec, frames);
  assert.deepEqual(kinds, [
    "gate_completed",
    "log",
    "scenario_completed",
    "scenario_started",
    "state_changed",
    "reset",
  ]);
  for (const invalid of [
    frames.replace("gate_completed", "unknown"),
    frames.replace("id: 9", "id: 7"),
    frames.replace('"payload"', '"other"'),
    frames.trimEnd(),
    frames.replace("[masked]", "X".repeat(513)),
  ]) {
    assert.throws(() => checkFrames(spec, invalid));
  }
});
test("only creation issues credentials, unknown finding severity follows Phase 2", () => {
  for (const route of Object.values(spec.paths))
    for (const op of Object.values(route)) {
      for (const [status, response] of Object.entries(op.responses)) {
        const headers = resolve(spec, response).headers;
        assert.equal(
          "Set-Cookie" in headers,
          op.operationId === "bootstrap" && status === "201",
          op.operationId,
        );
      }
    }
  const finding = examples("reports")[0].response.scenarios[0].evidence[0];
  checkValue(
    spec,
    spec.components.schemas.Finding,
    { ...finding, severity: "unknown" },
    "Finding",
  );
});

test("every operation has a checked success case and reconnect resumes after the browser cursor", () => {
  const cases = ["session", "setup", "capabilities", "runs", "reports"].flatMap(
    examples,
  );
  const ids = new Set(
    cases.filter((e) => e.status < 300).map((e) => e.operation),
  );
  const op = spec.paths["/api/v1/assessments/{id}/events"].get;
  const reconnect = op["x-reconnect-example"];
  assert.ok(reconnect);
  for (const param of op.parameters.map((p) => resolve(spec, p))) {
    if (!param.required && !(param.name in reconnect)) continue;
    checkValue(spec, param.schema, reconnect[param.name], param.name);
  }
  const frames = readFileSync("../api/events.sse", "utf8");
  const received = frames
    .split("\n\n")
    .filter((f) => f.startsWith("id: "))
    .map((f) => JSON.parse(f.split("data: ")[1]));
  assert.equal(received[0].assessment_id, reconnect.id);
  assert.equal(received[0].sequence, reconnect.after + 1);
  assert.equal(
    received.find((e) => e.sequence > Number(reconnect["Last-Event-ID"]))
      .sequence,
    reconnect.next_sequence,
  );
  ids.add(op.operationId);
  for (const route of Object.values(spec.paths))
    for (const operation of Object.values(route)) {
      assert.ok(ids.has(operation.operationId), operation.operationId);
    }
});
test("reject invalid OpenAPI structures", async () => {
  const copy = document();
  delete copy.paths["/api/v1/session"].get.responses;
  await assert.rejects(checkContract(copy));
});

test("failed baseline cannot carry mutation progress or results", () => {
  const failed = examples("runs").find(
    (x) => x.response.state === "BASELINE_FAILED",
  );
  for (const changes of [
    { completed: 1 },
    { active_scenarios: ["REL-001"] },
    { baseline: [] },
  ]) {
    assert.throws(
      () =>
        checkExchange(spec, {
          ...failed,
          response: { ...failed.response, ...changes },
        }),
      /status/,
    );
  }
  const full = examples("reports")[0];
  assert.throws(
    () =>
      checkExchange(spec, {
        ...full,
        response: { ...full.response, state: "BASELINE_FAILED" },
      }),
    /report/,
  );
});

test("validation preserves a positive fractional timeout without rounding", () => {
  const review = examples("setup").find((e) => e.operation === "validate");
  review.request.config = {
    source: "explicit",
    yaml: "version: 1\nlimits:\n  timeout: 500ms\n",
  };
  review.response.limits = {
    timeout_ns: 500000000,
    output_bytes: 1024,
    scenario_concurrency: 2,
  };
  checkExchange(spec, review);
  review.response.limits.timeout_ns = 0;
  assert.throws(() => checkExchange(spec, review), /validate/);
});

test("cancellation separates pending and terminal responses", () => {
  for (const sample of examples("runs").filter(
    (x) => x.operation === "cancel" && x.status < 300,
  )) {
    assert.throws(
      () =>
        checkExchange(spec, {
          ...sample,
          status: sample.status === 200 ? 202 : 200,
        }),
      /cancel/,
    );
  }
});

test("replay recovers a two-scenario run through its final REST snapshot", () => {
  const [initial, final] = examples("replay").map((x) => x.response);
  const messages = readFileSync("../api/events.sse", "utf8")
    .split("\n\n")
    .filter((f) => f.startsWith("id: "))
    .map((f) => JSON.parse(f.split("data: ")[1]));
  assert.ok(messages.every((m) => m.assessment_id === initial.assessment_id));
  assert.equal(messages[0].sequence, initial.sequence + 1);
  assert.equal(initial.total, 2);
  assert.equal(initial.active_scenarios[0], messages[0].payload.scenario_id);
  assert.equal(final.assessment_id, initial.assessment_id);
  assert.equal(final.completed, 1);
  assert.equal(final.total, initial.total);
  assert.equal(final.sequence, messages.at(-1).sequence);
  assert.equal(final.state, messages.at(-1).payload.state);
});

test("shared v2 reports preserve complete and partial documents", () => {
  for (const kind of ["completed", "interrupted", "preparation", "baseline"]) {
    const response = JSON.parse(
      readFileSync(`../internal/report/testdata/saved/v2-${kind}.json`, "utf8"),
    );
    response.assessment_id = "deca0002-4123-4fdb-8f6e-0123456789ab";
    response.target.path = "";
    const check = (body) =>
      checkExchange(spec, { operation: "report", status: 200, response: body });
    check(response);
    assert.throws(() => check({ ...response, schema_version: 3 }));
    assert.throws(() => check({ ...response, raw: "synthetic" }));
    delete response.selection.inventory;
    assert.throws(() => check(response));
  }
});

test("strict legacy reviews and opt-in path setups", () => {
  const { request, response } = examples("setup")[6];
  const { target_id, ...base } = request;
  const path = { ...base, target_preview: true, target_path: "services/api" };
  const extended = {
    ...response,
    allow_custom_targets: true,
    target_preview: {
      target: response.targets[0],
      project_root: ".",
      manifest: "go.mod",
      gates: response.gate_names.map((name) => ({
        name,
        directory: path.target_path,
      })),
    },
  };
  const validate = (key, value) =>
    checkValue(spec, spec.components.schemas[key], value, key);
  // Freeze the original v1 Review envelope independently of the current definition.
  const legacy = {
    type: "object",
    additionalProperties: false,
    required: [
      "targets",
      "selection",
      "scenario_ids",
      "gate_names",
      "limits",
      "catalog_version",
    ],
    properties: {
      targets: {
        type: "array",
        items: { $ref: "#/components/schemas/Target" },
      },
      target_id: { type: "string", minLength: 1 },
      selection: { $ref: "#/components/schemas/Selection" },
      scenario_ids: { type: "array", items: { type: "string", minLength: 1 } },
      gate_names: { type: "array", items: { type: "string", minLength: 1 } },
      limits: { $ref: "#/components/schemas/Limits" },
      catalog_version: { type: "string", minLength: 1 },
      assessment_id: { $ref: "#/components/schemas/Id" },
    },
    dependentRequired: { assessment_id: ["target_id"] },
  };
  checkValue(spec, legacy, response, "LegacyReview");
  assert.throws(() => checkValue(spec, legacy, extended, "LegacyReview"));
  validate("Review", response);
  validate("Review", extended);
  validate("Setup", path);
  validate("Launch", { ...examples("runs")[0].request, setup: path });
  for (const bad of [
    { ...path, target_id },
    { ...base, target_path: "." },
    { ...path, target_preview: false },
    { ...path, target_path: "" },
    { ...path, allow_custom_targets: true },
  ])
    assert.throws(() => validate("Setup", bad));
  assert.throws(() =>
    validate("Review", { ...response, allow_custom_targets: true }),
  );
  assert.throws(() =>
    validate("Review", {
      ...response,
      target_preview: extended.target_preview,
    }),
  );
});
test("timed logs are closed, single line, scoped and opt-in", () => {
  const sample = examples("replay")[0];
  const entry = {
    level: "info",
    message: "Gate completed",
    sequence: 1,
    recorded_at: "2026-12-19T13:22:05Z",
    code: "gate_completed",
    gate_name: "vet",
    successful: false,
    duration_ms: 50,
    exit_code: 1,
  };
  const response = { ...sample.response, active_gates: [], logs: [entry] };
  delete response.current_gate;
  checkExchange(spec, { ...sample, response });
  for (const patch of [
    { duration_ms: -1 },
    { message: "a\nb" },
    { recorded_at: "no" },
    { recorded_at: "2026-12-19T13:22:05+03:00" },
    { code: "warning" },
    { gate_name: "" },
    { verdict: "ERROR" },
  ])
    assert.throws(() =>
      checkExchange(spec, {
        ...sample,
        response: { ...response, logs: [{ ...entry, ...patch }] },
      }),
    );
  delete response.active_gates;
  assert.throws(() => checkExchange(spec, { ...sample, response }));
});
test("native safety notices have a dedicated code and no process details", () => {
  const warning = {
    level: "warning",
    message: "Native execution warning",
    sequence: 1,
    recorded_at: "2026-12-19T13:22:05Z",
    code: "native_warning",
  };
  checkValue(spec, spec.components.schemas.TimedLog, warning, "TimedLog");
  assert.throws(() =>
    checkValue(
      spec,
      spec.components.schemas.TimedLog,
      { ...warning, command: "synthetic" },
      "TimedLog",
    ),
  );
});
test("resource snapshots require activity and exclude terminal current values", () => {
  const sample = examples("activity")[0];
  const response = { ...sample.response, logs: [] };
  delete response.active_gates;
  assert.throws(() => checkExchange(spec, { ...sample, response }));
  delete response.active_scenarios;
  Object.assign(response, {
    active_gates: [],
    state: "FAILED",
    report: "unavailable",
    expires_at: "2026-12-19T13:22:05Z",
  });
  assert.throws(() => checkExchange(spec, { ...sample, response }));
  delete response.resource_usage.memory.current_bytes;
  delete response.resource_usage.disk.current_bytes;
  delete response.resource_usage.disk.current_breakdown;
  checkExchange(spec, { ...sample, response });
});
