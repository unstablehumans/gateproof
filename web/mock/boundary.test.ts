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
test.each(["module", "worker", "asset"])(
  "production guard rejects a contaminated %s even in mock mode",
  async (kind) => {
    const root = mkdtempSync(join(tmpdir(), "gateproof-build-"));
    mkdirSync(join(root, "mock"));
    const input = join(root, kind === "module" ? "mock/entry.js" : "entry.js");
    writeFileSync(
      input,
      kind === "asset"
        ? "console.log('https://git.example.test/team/sample.git')"
        : "console.log('safe')",
    );
    try {
      await expect(
        build({
          mode: "mock",
          logLevel: "silent",
          plugins: [
            {
              name: "contaminate",
              generateBundle() {
                if (kind === "worker")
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
      rmSync(root, { force: true, recursive: true });
    }
  },
);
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
    expect(cookie).toMatch(
      /^gateproof_session=.+; Path=\/api\/v1; HttpOnly; SameSite=Strict$/,
    );
    expect(start.headers.get("cache-control")).toBe("no-store");
    const api = { ...headers, Cookie: cookie.split(";")[0] ?? "" };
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
  "thread",
  "direct",
  "lazy",
  "worker",
  "message",
  "fixture",
  "style",
  "copy",
])(
  "production refuses preview %s even with preview mode selected",
  async (kind) => {
    const root = mkdtempSync(join(tmpdir(), "gateproof-build-"));
    try {
      mkdirSync(join(root, "preview"));
      mkdirSync(join(root, "public"));
      writeFileSync(join(root, "preview/cases.js"), "console.log(42)");
      const entry = join(root, "entry.js");
      writeFileSync(
        entry,
        kind === "direct"
          ? 'import "./preview/cases.js"'
          : kind === "lazy"
            ? 'import("./preview/cases.js")'
            : "console.log(1)",
      );
      if (kind === "thread")
        writeFileSync(
          entry,
          'new Worker(new URL("./preview/cases.js", import.meta.url),{type:"module"})',
        );
      if (kind === "copy")
        writeFileSync(
          join(root, "public/sample.json"),
          '{"assessment_id":"face0001-4123-4fdb-8f6e-0123456789ab"}',
        );
      await expect(
        build({
          mode: "preview",
          publicDir: join(root, "public"),
          logLevel: "silent",
          plugins: [
            {
              name: "contaminate",
              generateBundle() {
                if (["worker", "message", "fixture", "style"].includes(kind))
                  this.emitFile({
                    type: "asset",
                    fileName:
                      kind === "worker" ? "preview-worker.js" : "sample.txt",
                    source:
                      kind === "message"
                        ? "Synthetic data"
                        : kind === "fixture"
                          ? "face0001-4123-4fdb-8f6e-0123456789ab"
                          : kind === "style"
                            ? ".ui-preview{display:grid}"
                            : "worker",
                  });
              },
            },
          ],
          build: {
            outDir: join(root, "out"),
            rolldownOptions: { input: entry },
          },
        }),
      ).rejects.toThrow(/contamination/i);
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  },
);
