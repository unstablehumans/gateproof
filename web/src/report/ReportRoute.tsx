import { useLayoutEffect, useState } from "react";
import { flushSync } from "react-dom";
import { useTranslation } from "react-i18next";
import { Link, matchPath, Navigate, parsePath, useParams } from "react-router";
import { paths } from "../app/paths";
import { ApiFailure, createApi } from "../shared/api/client";
import { matches, type Wire } from "../shared/api/validate";
import { Panel } from "../shared/ui/Panel";
import { sameDocument, saveReport } from "./download";
import { saveHTML } from "./html";
import { Overview, type OverviewProps } from "./Overview";

type View =
  | "loading"
  | "pending"
  | "expired"
  | "missing"
  | "failure"
  | "unavailable"
  | OverviewProps;

function load(id: string, publish: (view: View) => void) {
  const controller = new AbortController();
  const { signal } = controller;
  const api = createApi(async (request) => {
    const response = await fetch(request, { signal });
    // Access loss is definitive at headers, even if the body stalls or fails.
    const { status } = response;
    if (status === 401 || status === 404) {
      void response.body?.cancel().catch(() => undefined);
      throw new ApiFailure(
        status === 401 ? "SESSION_UNAVAILABLE" : "NOT_FOUND",
        status,
      );
    }
    return response;
  });
  let timer: number | undefined;
  let deadline = Infinity;

  function stop() {
    controller.abort();
    window.clearTimeout(timer);
  }
  function active() {
    if (signal.aborted) return false;
    if (Date.now() < deadline) return true;
    stop();
    publish("expired");
    return false;
  }
  function arm() {
    if (active())
      timer = window.setTimeout(
        arm,
        Math.min(deadline - Date.now(), 2_147_483_647),
      );
  }

  function fail(error: unknown) {
    if (!currentReport()) return;
    if (error instanceof ApiFailure) {
      if (error.status === 401) {
        stop();
        return publish("expired");
      }
      if (error.status === 404) {
        stop();
        return publish("missing");
      }
      if (error.code === "REPORT_PENDING") return publish("pending");
      if (error.code === "REPORT_UNAVAILABLE") return publish("unavailable");
    }
    stop();
    publish("failure");
  }

  // Hash navigation updates the address before React commits the next page.
  // A skip link only changes the inner fragment and keeps the report active.
  function currentReport() {
    if (!active()) return false;
    const { pathname = "" } = parsePath(location.hash.slice(1));
    try {
      const path = decodeURI(pathname);
      return (
        matchPath(paths.report, path.startsWith("/") ? path : `/${path}`)
          ?.params.id === id
      );
    } catch {
      return false;
    }
  }

  function display(expires: string, result: Wire["Report"]) {
    let busy = false;
    const ready = {
      expires,
      result,
      download: () => download("json"),
      ...(result.schema_version === 2 && {
        downloadHTML: () => download("html"),
      }),
    };
    publish(ready);
    async function download(format: "json" | "html") {
      if (busy || !currentReport()) return;
      busy = true;
      publish({ ...ready, feedback: "preparingDownload" });
      try {
        const current = await api.report(id);
        if (!currentReport()) return;
        if (!sameDocument(result, current))
          return fail(new ApiFailure("INVALID_RESPONSE"));
        if (format === "html") {
          saveHTML(current, currentReport);
        } else saveReport(current, currentReport);
        if (currentReport()) publish(ready);
      } catch (error) {
        if (!currentReport()) return;
        if (
          error instanceof ApiFailure &&
          error.code !== "TRANSPORT_ERROR" &&
          error.code !== "SERVICE_UNAVAILABLE"
        )
          return fail(error);
        publish({ ...ready, feedback: "downloadFailure" });
      } finally {
        busy = false;
      }
    }
  }

  async function read() {
    await api.session();
    if (!currentReport()) return;
    const snapshot = await api.status(id);
    if (!currentReport()) return;
    if (snapshot.report === "pending") return publish("pending");
    const { expires_at: expires, state, baseline } = snapshot;
    if (!expires || !Number.isFinite(Date.parse(expires)))
      throw new ApiFailure("INVALID_RESPONSE");
    deadline = Date.parse(expires);
    arm();
    if (!currentReport()) return;
    if (snapshot.report === "available") {
      try {
        const result = await api.report(id);
        if (result.state !== state) throw new ApiFailure("INVALID_RESPONSE");
        if (currentReport()) display(expires, result);
        return;
      } catch (error) {
        if (
          !(error instanceof ApiFailure && error.code === "REPORT_UNAVAILABLE")
        )
          throw error;
      }
    }
    if (currentReport()) publish({ expires, result: { state, baseline } });
  }

  // Defer the initial read so a discarded StrictMode mount makes no requests.
  queueMicrotask(() => {
    if (!currentReport()) return;
    void read().catch(fail);
  });
  return { stop, active };
}

function ReportPage({ id }: { id: string }) {
  const { t } = useTranslation();
  const [view, setView] = useState<View>("loading");
  useLayoutEffect(() => {
    let current = load(id, setView);
    function hide() {
      current.stop();
      // Discard the DOM before the browser freezes a back/forward cache entry.
      flushSync(() => setView("loading"));
    }
    function restore(event: PageTransitionEvent) {
      if (!event.persisted) return;
      current.stop();
      setView("loading");
      current = load(id, setView);
    }
    function resume() {
      current.active();
    }
    window.addEventListener("pagehide", hide);
    window.addEventListener("pageshow", restore);
    document.addEventListener("visibilitychange", resume);
    return () => {
      current.stop();
      window.removeEventListener("pagehide", hide);
      window.removeEventListener("pageshow", restore);
      document.removeEventListener("visibilitychange", resume);
    };
  }, [id]);

  if (typeof view === "object") return <Overview {...view} />;
  return (
    <>
      <h1>{t("report")}</h1>
      <Panel>
        <p role="status">{t(view)}</p>
        {view === "expired" && (
          <Link
            className="mt-3 inline-block text-accent underline"
            to={paths.assessment}
          >
            {t("backSetup")}
          </Link>
        )}
      </Panel>
    </>
  );
}

export function ReportRoute() {
  const { id } = useParams();
  return matches("Id", id) ? (
    <ReportPage key={id} id={id} />
  ) : (
    <Navigate to="/" replace />
  );
}
