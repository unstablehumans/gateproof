import createClient from "openapi-fetch";
import type { paths } from "./schema";
import { matches, type Wire } from "./validate";
import { responses } from "./validation.json";

type Code =
  | Wire["ApiError"]["code"]
  | "TRANSPORT_ERROR"
  | "INVALID_RESPONSE"
  | "INVALID_REQUEST";
export class ApiFailure extends Error {
  constructor(
    readonly code: Code,
    readonly status?: number,
    readonly diagnostics?: Wire["Diagnostic"][],
  ) {
    super(code);
  }
}

function checked<K extends keyof Wire>(schema: K, value: Wire[K]) {
  if (!matches(schema, value)) throw new ApiFailure("INVALID_REQUEST");
  return value;
}

type Result<T> = { response: Response; data?: T | undefined; error?: unknown };

async function call<T>(
  operation: keyof typeof responses,
  send: () => Promise<Result<T>>,
  id?: string,
): Promise<T> {
  let result: Result<T>;
  try {
    result = await send();
  } catch (error) {
    if (error instanceof ApiFailure) throw error;
    throw new ApiFailure(
      error instanceof SyntaxError ? "INVALID_RESPONSE" : "TRANSPORT_ERROR",
    );
  }
  const { data, error, response } = result;
  const { status } = response;
  const allowed: Record<number, string | string[] | null> =
    responses[operation];
  const expected = allowed[status];
  const invalid = new ApiFailure("INVALID_RESPONSE", status);
  if (response.redirected || expected === undefined) throw invalid;
  if (
    status !== 204 &&
    response.headers.get("content-type")?.split(";")[0]?.trim() !==
      "application/json"
  )
    throw invalid;
  if (Array.isArray(expected)) {
    if (!matches("ApiError", error) || !expected.includes(error.code))
      throw invalid;
    throw new ApiFailure(error.code, status, error.diagnostics);
  }
  if (expected !== null && !matches(expected as keyof Wire, data))
    throw invalid;
  if (
    id &&
    (!data ||
      typeof data !== "object" ||
      !("assessment_id" in data) ||
      data.assessment_id !== id)
  )
    throw invalid;
  return data as T;
}

export function createApi(
  transport: (request: Request) => Promise<Response> = globalThis.fetch,
) {
  const origin = location.origin;
  const client = createClient<paths>({
    baseUrl: origin,
    credentials: "same-origin",
    mode: "same-origin",
    redirect: "error",
    cache: "no-store",
    fetch: transport,
  });
  const header = { Origin: origin, "X-GateProof-Request": "1" } as const;
  const path = (id: string) => ({ id: checked("Id", id) });
  return {
    bootstrap: () =>
      call("bootstrap", () =>
        client.POST("/api/v1/session", { params: { header } }),
      ),
    session: () => call("session", () => client.GET("/api/v1/session")),
    endSession: (): Promise<void> =>
      call("endSession", () =>
        client.DELETE("/api/v1/session", { params: { header } }),
      ),
    capabilities: () =>
      call("capabilities", () => client.GET("/api/v1/capabilities")),
    catalog: () => call("catalog", () => client.GET("/api/v1/scenarios")),
    template: () =>
      call("template", () => client.GET("/api/v1/config/template")),
    inspect: (body: Wire["Source"]) =>
      call("inspect", () =>
        client.POST("/api/v1/projects/inspect", {
          params: { header },
          body: checked("Source", body),
        }),
      ),
    validate: (body: Wire["Setup"]) =>
      call("validate", () =>
        client.POST("/api/v1/config/validate", {
          params: { header },
          body: checked("Setup", body),
        }),
      ),
    launch: (body: Wire["Launch"]) =>
      call(
        "launch",
        () =>
          client.POST("/api/v1/assessments", {
            params: { header, query: { activity: "1" } },
            body: checked("Launch", body),
          }),
        body.assessment_id,
      ),
    status: (id: string, query: { activity?: "1"; resources?: "1" } = {}) =>
      call(
        "status",
        () =>
          client.GET("/api/v1/assessments/{id}", {
            params: { path: path(id), query },
          }),
        id,
      ),
    cancel: (id: string) =>
      call(
        "cancel",
        () =>
          client.POST("/api/v1/assessments/{id}/cancel", {
            params: { path: path(id), header, query: { activity: "1" } },
          }),
        id,
      ),
    report: (id: string): Promise<Wire["Report"]> =>
      call(
        "report",
        () =>
          client.GET("/api/v1/assessments/{id}/report", {
            params: { path: path(id) },
          }),
        id,
      ),
  };
}
