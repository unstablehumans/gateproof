// @vitest-environment node

import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { request } from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { inspect } from "node:util";
import { build, createServer } from "vite";
import { afterEach, expect, test, vi } from "vitest";

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllEnvs();
});
test("case selection is explicit and invalid names fail closed", async () => {
  vi.stubEnv("GATEPROOF_MOCK_CASE", "unknown");
  const server = await createServer({
    mode: "development",
    server: { port: 0 },
    logLevel: "silent",
  });
  try {
    await server.listen();
    const response = await fetch(
      new URL("/api/v1/session", server.resolvedUrls?.local[0]),
    );
    expect(response.status).not.toBe(401);
  } finally {
    await server.close();
  }
  await expect(
    createServer({ mode: "mock", logLevel: "silent" }).then((s) => s.close()),
  ).rejects.toThrow(/mock case/i);
});
test("mock development cannot bind on a public interface", async () => {
  await expect(
    createServer({
      mode: "mock",
      server: { host: "0.0.0.0" },
      logLevel: "silent",
    }).then((s) => s.close()),
  ).rejects.toThrow(/loopback/i);
});
test("only trusted local mutations can start a session, with no CORS or forwarding", async () => {
  const server = await createServer({
    mode: "mock",
    server: { port: 0 },
    logLevel: "silent",
  });
  try {
    await server.listen();
    const origin = new URL(server.resolvedUrls?.local[0] ?? "").origin;
    const url = `${origin}/api/v1/session`;
    const headers = { Origin: origin, "X-GateProof-Request": "1" };
    const wrongHost = await new Promise<number | undefined>(
      (resolve, reject) => {
        request(
          url,
          { method: "POST", headers: { ...headers, Host: "localhost" } },
          (response) => {
            response.resume();
            resolve(response.statusCode);
          },
        )
          .on("error", reject)
          .end();
      },
    );
    expect(wrongHost).toBe(403);
    for (const h of [
      { Origin: origin },
      { "X-GateProof-Request": "1" },
      { ...headers, Origin: "https://other.invalid" },
    ]) {
      const res = await fetch(url, {
        method: "POST",
        headers: new Headers(h as HeadersInit),
      });
      expect(res.status).toBe(403);
      expect(res.headers.has("access-control-allow-origin")).toBe(false);
      expect(res.headers.has("set-cookie")).toBe(false);
    }
    expect((await fetch(url)).status).toBe(401);
    const start = await fetch(url, { method: "POST", headers });
    expect(start.status).toBe(201);
    const cookie = start.headers.get("set-cookie") ?? "";
    expect(
      /^gateproof_mock_session=.+; Path=\/api\/v1; HttpOnly; SameSite=Strict$/.test(
        cookie,
      ),
    ).toBe(true);
    expect(start.headers.get("cache-control")).toBe("no-store");
    const api = { ...headers, Cookie: cookie.split(";")[0] ?? "" };
    const real = api.Cookie.replace(
      "gateproof_mock_session=",
      "gateproof_session=",
    );
    const read = async (Cookie: string) =>
      (await fetch(url, { headers: { Cookie } })).status;
    expect(await read(real)).toBe(401);
    expect(await read(`other_${api.Cookie}`)).toBe(401);
    const unrelated = "gateproof_session=synthetic";
    for (const pair of [
      [unrelated, api.Cookie],
      [api.Cookie, unrelated],
    ]) {
      expect(await read(pair.join("; "))).toBe(200);
    }
    const logs = [
      vi.spyOn(console, "log"),
      vi.spyOn(console, "error"),
      vi.spyOn(console, "warn"),
      vi.spyOn(server.config.logger, "error"),
      vi.spyOn(server.config.logger, "warn"),
      vi.spyOn(server.config.logger, "info"),
    ];
    const denied = await fetch(`${origin}/api/v1/config/validate`, {
      method: "POST",
      headers: api,
      body: JSON.stringify({
        url: "https://git.example.test/team/sample.git",
        revision: "a1b2c3d4".repeat(5),
        config: { source: "explicit", yaml: "gates: synthetic-private-value" },
      }),
    });
    expect(await denied.json()).toEqual({ code: "POLICY_DENIED" });
    for (const log of logs)
      expect(inspect(log.mock.calls, { depth: null })).not.toContain(
        "synthetic-private-value",
      );
    const response = await fetch(`${origin}/api/v1/unknown`, { headers: api });
    expect(response.status).toBe(404);
    expect(response.redirected).toBe(false);
    const large = await fetch(`${origin}/api/v1/config/validate`, {
      method: "POST",
      headers: api,
      body: "x".repeat(2 ** 21),
    });
    expect(large.status).toBe(400);
    const end = await fetch(url, { method: "DELETE", headers: api });
    expect(end.status).toBe(204);
    expect(end.headers.getSetCookie()).toEqual([
      "gateproof_mock_session=; Path=/api/v1; HttpOnly; SameSite=Strict; Max-Age=0",
    ]);
    expect(await end.text()).toBe("");
    expect((await fetch(url, { headers: api })).status).toBe(401);
  } finally {
    await server.close();
  }
});
test("bootstrap refuses unexpected content and does not issue a cookie", async () => {
  const server = await createServer({
    mode: "mock",
    server: { port: 0 },
    logLevel: "silent",
  });
  try {
    await server.listen();
    const origin = new URL(server.resolvedUrls?.local[0] ?? "").origin;
    for (const body of ["{", "{}", '{"args":"synthetic-private-value"}']) {
      const response = await fetch(`${origin}/api/v1/session`, {
        method: "POST",
        headers: { Origin: origin, "X-GateProof-Request": "1" },
        body,
      });
      expect(response.status).toBe(400);
      expect(response.headers.has("set-cookie")).toBe(false);
      expect(await response.json()).toEqual({ code: "BAD_REQUEST" });
    }
  } finally {
    await server.close();
  }
});

test.each([
  ["direct import", 'import "./mock/data.js"'],
  ["dynamic import", 'import("./mock/data.js")'],
  [
    "worker",
    'new Worker(new URL("./mock/data.js", import.meta.url), {type: "module"})',
  ],
  ["API example", 'import "./api/examples/data.js"'],
  ["event fixture", 'import "./api/events.sse?raw"'],
  ["inline source", 'console.log("https://git.example.test/team/sample.git")'],
  ["copied asset", "console.log(1)"],
  ["emitted worker", "console.log(1)"],
])(
  "production rejects %s contamination even in mock mode",
  async (kind, source) => {
    const root = mkdtempSync(join(tmpdir(), "gateproof-build-"));
    try {
      mkdirSync(join(root, "mock"));
      mkdirSync(join(root, "api/examples"), { recursive: true });
      const publicDir = join(root, "public");
      mkdirSync(publicDir);
      writeFileSync(join(root, "mock/data.js"), "console.log(42)");
      writeFileSync(join(root, "api/examples/data.js"), "console.log(42)");
      writeFileSync(join(root, "api/events.sse"), "data: {}");
      const input = join(root, "entry.js");
      writeFileSync(input, source);
      if (kind === "copied asset")
        writeFileSync(
          join(publicDir, "data.json"),
          '{"assessment_id":"deca0001-4123-4fdb-8f6e-0123456789ab"}',
        );
      await expect(
        build({
          mode: "mock",
          publicDir,
          logLevel: "silent",
          plugins: [
            {
              name: "contaminate",
              generateBundle() {
                if (kind === "emitted worker")
                  this.emitFile({
                    type: "asset",
                    fileName: "mockServiceWorker.js",
                    source: "worker",
                  });
              },
            },
          ],
          build: { outDir: join(root, "out"), rolldownOptions: { input } },
        }),
      ).rejects.toThrow(/mock contamination/i);
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  },
);
