import type { Plugin } from "vite";
import { createMock } from "./http.ts";

export function mockPlugin(): Plugin {
  const name = process.env.GATEPROOF_MOCK_CASE ?? "success";
  if (
    ![
      "success",
      "v2",
      "baseline",
      "launch-failure",
      "slow",
      "failure",
      "timeout",
      "queue",
      "unavailable",
      "stale",
      "lost",
      "logs",
      "expiry",
    ].includes(name)
  )
    throw new Error("Unknown mock case");
  return {
    name: "gateproof-mock",
    config() {
      return { server: { cors: false } };
    },
    configResolved(config) {
      if (config.server.host !== "127.0.0.1")
        throw new Error("Mock requires loopback");
    },
    configureServer(server) {
      const mock = createMock(name);
      server.httpServer?.once("close", mock.dispose);
      server.middlewares.use((req, res, next) => {
        if (!/^\/api(?:\/|\?|$)/.test(req.url ?? "")) return next();
        void mock.handle(req, res).catch(() => res.destroy());
      });
    },
  };
}
