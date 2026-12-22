import { randomUUID } from "node:crypto";
import type { IncomingMessage, ServerResponse } from "node:http";
import { matches, type Wire } from "../src/shared/api/validate.ts";
import {
  capabilities,
  catalog,
  fingerprint,
  forbidden,
  inspect,
  review,
  template,
} from "./fixtures.ts";
import { plainLog, Run } from "./run.ts";

const cookiePrefix = "gateproof_mock_session=";

function sessionCookie(value: string, secure: boolean) {
  return `${cookiePrefix}${value}; Path=/api/v1; HttpOnly; SameSite=Strict${secure ? "; Secure" : ""}${value ? "" : "; Max-Age=0"}`;
}

export type Clock = {
  now: () => number;
  schedule: (ms: number, fn: () => void) => () => void;
};
const realtime: Clock = {
  now: Date.now,
  schedule(ms, fn) {
    const timer = setTimeout(fn, ms);
    return () => clearTimeout(timer);
  },
};
type Session = {
  bindings: Map<
    string,
    { expires: number; digest: string; review: Wire["Review"]; run?: Run }
  >;
  expires: number;
  limits: Wire["Limits"];
  stop: () => void;
};
function send(res: ServerResponse, status: number, body?: unknown) {
  if (body !== undefined) res.setHeader("Content-Type", "application/json");
  res.writeHead(status);
  res.end(JSON.stringify(body));
}
function reject(
  res: ServerResponse,
  status: number,
  code: Wire["ApiError"]["code"],
  diagnostic?: Wire["Diagnostic"],
) {
  send(res, status, { code, ...(diagnostic && { diagnostics: [diagnostic] }) });
}

async function readBody(req: IncomingMessage) {
  const chunks: Buffer[] = [];
  let size = 0;
  for await (const chunk of req) {
    size += chunk.length;
    if (size <= 1048576) chunks.push(chunk);
  }
  if (size > 1048576) throw new Error("Request too large");
  return size
    ? (JSON.parse(Buffer.concat(chunks).toString()) as unknown)
    : undefined;
}

function stream(req: IncomingMessage, res: ServerResponse, url: URL, run: Run) {
  const cursors = url.searchParams.getAll("after");
  const query = cursors[0] ?? "";
  const last = req.headers["last-event-id"];
  if (
    cursors.length !== 1 ||
    !/^\d+$/.test(query) ||
    !Number.isSafeInteger(Number(query)) ||
    (last !== undefined &&
      (typeof last !== "string" || !/^(0|[1-9]\d*)$/.test(last)))
  )
    return reject(res, 400, "BAD_REQUEST");
  if (run.busy) return reject(res, 503, "SERVICE_UNAVAILABLE");
  res.writeHead(200, { "Content-Type": "text/event-stream" });
  let started = false;
  const heartbeat = () => {
    if (!started) {
      res.write(": heartbeat\n\n");
      started = true;
    }
  };
  const unsubscribe = run.subscribe(Number(last ?? query), (event) => {
    heartbeat();
    if (!event) {
      res.end();
      return;
    }
    if (event.kind === "log" && url.searchParams.get("activity") !== "1")
      event = { ...event, payload: plainLog(event.payload) };
    res.write(`id: ${event.sequence}\ndata: ${JSON.stringify(event)}\n\n`);
  });
  if (!unsubscribe) {
    res.end('data: {"kind":"reset"}\n\n');
    return;
  }
  heartbeat();
  res.once("close", unsubscribe);
}

export function createMock(
  name: string,
  clock = realtime,
  uuid: () => string = randomUUID,
) {
  const sessions = new Map<string, Session>();
  function remove(token: string) {
    const session = sessions.get(token);
    if (!session) return;
    sessions.delete(token);
    session.stop();
    for (const binding of session.bindings.values()) binding.run?.dispose();
  }
  const setupMs = name === "expiry" ? 2000 : 1800000;
  const retentionMs = name === "expiry" ? 2000 : 86400000;

  // One cleanup timer per owner, including abandoned reviews and retained runs.
  function prune(token: string, session: Session) {
    session.stop();
    const now = clock.now();
    let next = session.expires > now ? session.expires : Infinity;
    for (const [id, binding] of session.bindings) {
      if (binding.run?.snapshot.report === "pending") continue;
      if (binding.expires <= now) {
        binding.run?.dispose();
        session.bindings.delete(id);
      } else next = Math.min(next, binding.expires);
    }
    if (Number.isFinite(next))
      session.stop = clock.schedule(next - now, () => prune(token, session));
    else if (!session.bindings.size) remove(token);
  }
  function dispose() {
    for (const token of sessions.keys()) remove(token);
  }
  async function handle(req: IncomingMessage, res: ServerResponse) {
    res.setHeader("Cache-Control", "no-store");
    const secure = "encrypted" in req.socket && req.socket.encrypted;
    const host = `127.0.0.1:${req.socket.localPort}`;
    const origin = (secure ? "https://" : "http://") + host;
    const mutation = req.method !== "GET";
    if (
      req.headers.host !== host ||
      (mutation &&
        (req.headers.origin !== origin ||
          req.headers["x-gateproof-request"] !== "1"))
    ) {
      return reject(res, 403, "POLICY_DENIED");
    }
    const url = new URL(req.url ?? "/", origin);
    if (!url.pathname.startsWith("/api/v1/"))
      return reject(res, 404, "NOT_FOUND");
    const activity = url.searchParams.get("activity") === "1";
    const path = url.pathname.slice("/api/v1".length);
    const route = `${req.method} ${path}`;
    const token =
      req.headers.cookie
        ?.split(/;\s*/)
        .find((part) => part.startsWith(cookiePrefix))
        ?.slice(cookiePrefix.length) ?? "";
    let body: unknown;
    try {
      body = await readBody(req);
    } catch {
      return reject(res, 400, "BAD_REQUEST");
    }
    if (body !== undefined && (path === "/session" || path.endsWith("/cancel")))
      return reject(res, 400, "BAD_REQUEST");
    const now = clock.now();
    const existing = sessions.get(token);
    if (existing) prune(token, existing);
    const session = sessions.get(token);
    if (route === "POST /session" && !session) {
      if (sessions.size >= 32) return reject(res, 503, "SERVICE_UNAVAILABLE");
      const id = randomUUID();
      const expires = now + setupMs;
      sessions.set(id, {
        bindings: new Map(),
        limits: capabilities.limits,
        expires,
        stop: () => {},
      });
      const created = sessions.get(id);
      if (created) prune(id, created);
      res.setHeader("Set-Cookie", sessionCookie(id, Boolean(secure)));
      return send(res, 201, {
        setup_expires_at: new Date(expires).toISOString(),
      });
    }
    if (!session) return reject(res, 401, "SESSION_UNAVAILABLE");
    if (route === "POST /session") {
      session.expires = now + setupMs;
      prune(token, session);
    }
    const setup_expires_at = new Date(session.expires).toISOString();
    if (route === "GET /session" || route === "POST /session")
      return send(res, 200, { setup_expires_at });
    if (route === "DELETE /session") {
      remove(token);
      res.setHeader("Set-Cookie", sessionCookie("", Boolean(secure)));
      return send(res, 204);
    }
    if (!path.startsWith("/assessments") && now >= session.expires)
      return reject(res, 409, "STALE_SETUP");
    if (route === "GET /capabilities")
      return send(res, 200, { ...capabilities, limits: session.limits });
    if (route === "GET /scenarios") return send(res, 200, catalog);
    if (route === "GET /config/template") return send(res, 200, template);
    if (route === "POST /projects/inspect") {
      if (!matches("Source", body)) return reject(res, 400, "BAD_REQUEST");
      const source = inspect(body.url);
      if (source && body.ref === "unsupported")
        return reject(res, 422, "UNSUPPORTED_LANGUAGE");
      if (
        !source ||
        ![undefined, "main", "v1.0", source.revision].includes(body.ref)
      )
        return reject(res, 403, "POLICY_DENIED");
      return send(res, 200, source);
    }
    if (route === "POST /config/validate") {
      if (!matches("Setup", body)) return reject(res, 400, "BAD_REQUEST");
      const result = review(body, session.limits);
      if (typeof result === "string") {
        if (result === "INVALID_CONFIG")
          return reject(res, 422, result, {
            field: "config",
            reason:
              body.config.source === "repository" ? "REQUIRED" : "INVALID",
            ...(body.config.source === "explicit" &&
              body.config.yaml === "version: synthetic-private-value" && {
                line: 1,
                column: 10,
              }),
          });
        return reject(
          res,
          result === "POLICY_DENIED"
            ? 403
            : result === "STALE_SETUP"
              ? 409
              : 422,
          result,
          body.target_path && result === "AMBIGUOUS_TARGET"
            ? {
                field: "target_path",
                reason:
                  body.config.source === "repository" ? "UNKNOWN" : "FORBIDDEN",
              }
            : undefined,
        );
      }
      if (!result.target_id || !result.gate_names.length)
        return send(res, 200, result);
      if (session.bindings.size >= 64)
        return reject(res, 503, "SERVICE_UNAVAILABLE");
      const assessment_id = uuid();
      const digest = fingerprint({
        setup: body.target_preview
          ? body
          : { ...body, target_id: result.target_id },
        catalog_version: result.catalog_version,
      });
      session.bindings.set(assessment_id, {
        digest,
        review: result,
        expires: session.expires,
      });
      return send(res, 200, { ...result, assessment_id });
    }
    if (route === "POST /assessments") {
      if (
        !body ||
        typeof body !== "object" ||
        !("assessment_id" in body) ||
        !matches("Id", body.assessment_id)
      )
        return reject(res, 400, "BAD_REQUEST");
      const binding = session.bindings.get(body.assessment_id);
      if (!binding) return reject(res, 404, "NOT_FOUND");
      if (!("native_acknowledged" in body) || body.native_acknowledged !== true)
        return reject(res, 422, "ACK_REQUIRED");
      if (!matches("Launch", body)) return reject(res, 400, "BAD_REQUEST");
      if (forbidden(body.setup)) return reject(res, 403, "POLICY_DENIED");
      if (
        fingerprint({
          setup: body.setup,
          catalog_version: body.catalog_version,
        }) !== binding.digest
      )
        return reject(res, 409, "STALE_SETUP");
      if (binding.run) return send(res, 200, binding.run.project(activity));
      // This case lowers policy once, between review and first acceptance.
      if (name === "stale")
        session.limits = { ...session.limits, timeout_ns: 60000000000 };
      const current = review(body.setup, session.limits);
      if (
        typeof current === "string" ||
        fingerprint(current) !== fingerprint(binding.review)
      )
        return reject(res, 409, "STALE_SETUP");
      if (name === "queue") return reject(res, 429, "QUEUE_FULL");
      if (name === "unavailable")
        return reject(res, 503, "SERVICE_UNAVAILABLE");
      binding.run = new Run(
        name,
        clock,
        body.assessment_id,
        binding.review,
        () => {
          binding.expires = clock.now() + retentionMs;
          const expiry = new Date(binding.expires).toISOString();
          prune(token, session);
          return expiry;
        },
      );
      if (name === "lost") {
        res.destroy();
        return;
      }
      return send(res, 202, binding.run.project(activity));
    }
    const match = /^\/assessments\/([^/]+)(?:\/(cancel|events|report))?$/.exec(
      path,
    );
    if (match) {
      const [, id, action] = match;
      if (!matches("Id", id)) return reject(res, 400, "BAD_REQUEST");
      const run = session.bindings.get(id)?.run;
      if (!run) return reject(res, 404, "NOT_FOUND");
      if (!action && !mutation)
        return send(
          res,
          200,
          run.project(activity, url.searchParams.get("resources") === "1"),
        );
      if (action === "cancel" && req.method === "POST") {
        if (run.snapshot.report === "pending") {
          run.cancel();
          return send(res, 202, run.project(activity));
        }
        return send(res, 200, run.project(activity));
      }
      if (action === "events" && !mutation) return stream(req, res, url, run);
      if (action === "report" && !mutation) {
        if (run.report) return send(res, 200, run.report);
        return reject(
          res,
          409,
          run.snapshot.report === "pending"
            ? "REPORT_PENDING"
            : "REPORT_UNAVAILABLE",
        );
      }
    }
    return reject(res, 404, "NOT_FOUND");
  }
  return { dispose, handle };
}
