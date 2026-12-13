import type { Wire } from "../src/shared/api/validate";
import type { Case } from "./cases";

export function localReads(items: Case[], id: string, signal: AbortSignal) {
  let reportReads = 0;
  function waitForAbort(): Promise<Response> {
    return new Promise((_, reject) =>
      signal.addEventListener("abort", () => reject(signal.reason), {
        once: true,
      }),
    );
  }
  const item = items.find((c) => c.id === id);
  const expires_at = new Date(Date.now() + 86400000).toISOString();
  const root = `/api/v1/assessments/${id}`;
  return async (request: Request): Promise<Response> => {
    signal.throwIfAborted();
    const url = new URL(request.url);
    if (
      request.method !== "GET" ||
      url.origin !== location.origin ||
      url.search ||
      url.hash
    )
      throw new Error("Unsupported read");
    if (url.pathname === "/api/v1/session") {
      if (item?.key === "loading") return waitForAbort();
      if (item?.key === "expired")
        return Response.json({ code: "SESSION_UNAVAILABLE" }, { status: 401 });
      if (item?.key === "failure") throw new Error("Read failed");
      return Response.json({ expires_at });
    }
    if (url.pathname === root) {
      if (!item || item.key === "missing")
        return Response.json({ code: "NOT_FOUND" }, { status: 404 });
      const report = item.report;
      const state = report?.state ?? item.state;
      if (!state) throw new Error("Missing snapshot");
      return Response.json({
        assessment_id: id,
        state,
        expires_at,
        sequence: 11,
        report: report
          ? "available"
          : state === "RUNNING"
            ? "pending"
            : "unavailable",
        baseline: report?.baseline ?? item.baseline ?? [],
        logs: [],
        truncated: false,
        completed: state === "COMPLETED" ? (report?.scenarios.length ?? 0) : 0,
        total: report?.selection.scenarios ?? 2,
      } satisfies Wire["Snapshot"]);
    }
    if (url.pathname === `${root}/report` && item?.report) {
      // The first read renders the report. The next one authorizes download.
      if (++reportReads === 2) {
        switch (item.key) {
          case "download-wait":
            return waitForAbort();
          case "download-changed": {
            const changed = structuredClone(item.report);
            const first = changed.scenarios[0]?.evidence[0];
            if (!first) throw Error("Missing finding");
            first.line = 17;
            return Response.json(changed);
          }
          case "download-denied":
            return Response.json(
              { code: "SESSION_UNAVAILABLE" },
              { status: 401 },
            );
          case "download-retry":
            return Response.json(
              { code: "SERVICE_UNAVAILABLE" },
              { status: 503 },
            );
        }
      }
      return Response.json(item.report);
    }
    throw new Error("Unsupported read");
  };
}
