import { useLayoutEffect, useState } from "react";
import { flushSync } from "react-dom";
import { useTranslation } from "react-i18next";
import { matchPath, Navigate, parsePath, useParams } from "react-router";
import { paths } from "../app/paths";
import { ApiFailure, createApi } from "../shared/api/client";
import { matches, type Wire } from "../shared/api/validate";
import { Panel } from "../shared/ui/Panel";
import { sameDocument, saveReport } from "./download";
import { Overview, type OverviewProps } from "./Overview";

type View =
  | "loading"
  | "pending"
  | "expired"
  | "missing"
  | "failure"
  | "unavailable"
  | OverviewProps;

export type ReportTransport = (
  id: string,
  signal: AbortSignal,
) => (request: Request) => Promise<Response>;
const network: ReportTransport = (_, signal) => (request) =>
  fetch(request, { signal });

function load(
  id: string,
  publish: (view: View) => void,
  transport: ReportTransport,
) {
  const controller = new AbortController();
  const { signal } = controller;
  const api = createApi(transport(id, signal));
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
    if (!active()) return;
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
  function downloadActive() {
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
    const ready = { expires, result, download };
    publish(ready);
    async function download() {
      if (busy || !downloadActive()) return;
      busy = true;
      publish({ ...ready, feedback: "preparingDownload" });
      try {
        const current = await api.report(id);
        if (!downloadActive()) return;
        if (!sameDocument(result, current))
          return fail(new ApiFailure("INVALID_RESPONSE"));
        saveReport(current, downloadActive);
        if (downloadActive()) publish(ready);
      } catch (error) {
        if (!downloadActive()) return;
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
    const session = await api.session();
    deadline = Date.parse(session.expires_at);
    if (!Number.isFinite(deadline)) throw new ApiFailure("INVALID_RESPONSE");
    if (!active()) return;
    arm();
    const snapshot = await api.status(id);
    if (!active()) return;
    const { expires_at: expires, state, baseline } = snapshot;
    if (Date.parse(expires) !== deadline)
      throw new ApiFailure("INVALID_RESPONSE");
    if (snapshot.report === "pending") return publish("pending");
    if (snapshot.report === "available") {
      try {
        const result = await api.report(id);
        if (result.state !== state) throw new ApiFailure("INVALID_RESPONSE");
        if (active()) display(expires, result);
        return;
      } catch (error) {
        if (
          !(error instanceof ApiFailure && error.code === "REPORT_UNAVAILABLE")
        )
          throw error;
      }
    }
    if (active()) publish({ expires, result: { state, baseline } });
  }

  // Defer the initial read so a discarded StrictMode mount makes no requests.
  queueMicrotask(() => {
    if (signal.aborted) return;
    void read().catch(fail);
  });
  return { stop, active };
}

function ReportPage({
  id,
  transport,
}: {
  id: string;
  transport: ReportTransport;
}) {
  const { t } = useTranslation();
  const [view, setView] = useState<View>("loading");
  useLayoutEffect(() => {
    let current = load(id, setView, transport);
    function hide() {
      current.stop();
      // Discard the DOM before the browser freezes a back/forward cache entry.
      flushSync(() => setView("loading"));
    }
    function restore(event: PageTransitionEvent) {
      if (!event.persisted) return;
      current.stop();
      setView("loading");
      current = load(id, setView, transport);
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
  }, [id, transport]);

  if (typeof view === "object") return <Overview {...view} />;
  return (
    <>
      <h1>{t("report")}</h1>
      <Panel>
        <p role="status">{t(view)}</p>
      </Panel>
    </>
  );
}

export function ReportRoute({
  transport = network,
}: {
  transport?: ReportTransport | undefined;
}) {
  const { id } = useParams();
  return matches("Id", id) ? (
    <ReportPage key={id} id={id} transport={transport} />
  ) : (
    <Navigate to="/" replace />
  );
}
