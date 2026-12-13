import { matches } from "../src/shared/api/validate";
import type { Case } from "./cases";
import { configurationResponse } from "./configuration";

export async function localSetup(
  item: Case,
  request: Request,
  signal: AbortSignal,
): Promise<Response> {
  signal.throwIfAborted();
  const url = new URL(request.url);
  const { setup, key } = item;
  if (!setup || url.origin !== location.origin || url.search || url.hash)
    throw Error("Unsupported request");
  const route = `${request.method} ${url.pathname}`;
  if (route === "POST /api/v1/session")
    return Response.json(
      { expires_at: new Date(Date.now() + 86400000).toISOString() },
      { status: 201 },
    );
  if (route === "GET /api/v1/capabilities")
    return Response.json(setup.capabilities);
  if (
    setup.inspection &&
    (route === "GET /api/v1/config/template" ||
      route === "POST /api/v1/config/validate")
  )
    return configurationResponse(item, request, signal);
  if (route !== "POST /api/v1/projects/inspect")
    throw Error("Unsupported request");
  const source: unknown = await request.json();
  signal.throwIfAborted();
  if (
    !matches("Source", source) ||
    source.url !== setup.source.url ||
    source.ref !== setup.source.ref
  )
    throw Error("Unexpected source");
  if (setup.inspection) return Response.json(setup.inspection);
  switch (key) {
    case "project-loading":
      return new Promise((_, reject) =>
        signal.addEventListener("abort", () => reject(signal.reason), {
          once: true,
        }),
      );
    case "project-bad":
      return Response.json({ code: "BAD_REQUEST" }, { status: 400 });
    case "project-denied":
      return Response.json({ code: "POLICY_DENIED" }, { status: 403 });
    case "project-language":
      return Response.json({ code: "UNSUPPORTED_LANGUAGE" }, { status: 422 });
    case "project-unavailable":
      return Response.json({ code: "SERVICE_UNAVAILABLE" }, { status: 503 });
    case "project-expired":
      return Response.json({ code: "SESSION_UNAVAILABLE" }, { status: 401 });
    default:
      throw Error("Inspection unavailable");
  }
}
