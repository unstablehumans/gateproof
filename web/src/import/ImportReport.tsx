import { FileJson, FolderOpen, LockKeyhole, X } from "lucide-react";
import {
  Component,
  type ReactNode,
  useCallback,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { flushSync } from "react-dom";
import { useTranslation } from "react-i18next";
import { matchPath, parsePath } from "react-router";
import { paths } from "../app/paths";
import { ShowPartialCounts } from "../report/Metrics";
import { exactValues } from "../report/numbers";
import { ReportView } from "../report/Overview";
import { Threshold } from "../report/Threshold";
import { Button } from "../shared/ui/Button";
import { ReportHelp } from "../shared/ui/HelpLink";
import { byteLimit } from "./document";
import type { Result } from "./reader";
import Reader from "./worker?worker&inline";

function droppedFile(data: DataTransfer | null) {
  if (data?.items.length !== 1 || data.files.length !== 1) return;
  const item = data.items[0];
  if (item?.kind !== "file" || item.webkitGetAsEntry?.()?.isDirectory) return;
  return data.files[0];
}

function onImportPage() {
  const { pathname = "" } = parsePath(location.hash.slice(1));
  try {
    const path = decodeURI(pathname);
    return !!matchPath(
      paths.importReport,
      path.startsWith("/") ? path : `/${path}`,
    );
  } catch {
    return false;
  }
}

// Keep the picker usable if presentation fails after validation.
class ReportBoundary extends Component<{
  children: ReactNode;
  onFailure: () => void;
}> {
  state = { failed: false };
  static getDerivedStateFromError() {
    return { failed: true };
  }
  componentDidCatch() {
    this.props.onFailure();
  }
  render() {
    return this.state.failed ? null : this.props.children;
  }
}

export function ImportReport() {
  const { t } = useTranslation();
  const [view, setView] = useState<Result | "idle" | "reading">("idle");
  const [dragging, setDragging] = useState(false);
  const picker = useRef<HTMLButtonElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const target = useRef<HTMLDivElement>(null);
  const active = useRef<Worker | null>(null);
  const ready = typeof view === "object" && "report" in view ? view : null;
  const busy = view === "reading";
  const report = ready?.report;

  const stop = useCallback(() => {
    active.current?.terminate();
    active.current = null;
  }, []);
  const submit = useCallback(
    (file: File | undefined) => {
      stop();
      if (!file) return setView({ error: "importOne" });
      if (file.size > byteLimit) return setView({ error: "importSize" });
      setView("reading");
      try {
        const job = new Reader();
        active.current = job;
        function finish(result: Result) {
          if (active.current !== job || !onImportPage()) return;
          stop();
          if ("report" in result)
            for (const [owner, values] of result.exact)
              exactValues.set(owner, values);
          setView(result);
        }
        job.onmessage = (event: MessageEvent<Result>) => finish(event.data);
        job.onmessageerror = () => finish({ error: "importRead" });
        job.onerror = (event) => {
          event.preventDefault();
          finish({ error: "importRead" });
        };
        job.postMessage(file);
      } catch {
        stop();
        setView({ error: "importRead" });
      }
    },
    [stop],
  );
  const clear = useCallback(() => {
    stop();
    setDragging(false);
    setView("idle");
  }, [stop]);
  useLayoutEffect(() => {
    function hide() {
      flushSync(clear);
    }
    function over(event: DragEvent) {
      event.preventDefault();
      const inside = target.current?.contains(event.target as Node) ?? false;
      setDragging(inside);
      if (event.dataTransfer)
        event.dataTransfer.dropEffect = inside ? "copy" : "none";
    }
    function end() {
      setDragging(false);
    }
    function drop(event: DragEvent) {
      event.preventDefault();
      end();
      if (target.current?.contains(event.target as Node))
        submit(droppedFile(event.dataTransfer));
    }
    window.addEventListener("pagehide", hide);
    // Back can return to this path before React commits the departure.
    // The skip link replaces the current entry without traversing history.
    window.addEventListener("popstate", hide);
    window.addEventListener("dragover", over);
    window.addEventListener("dragleave", end);
    window.addEventListener("drop", drop);
    return () => {
      stop();
      window.removeEventListener("pagehide", hide);
      window.removeEventListener("popstate", hide);
      window.removeEventListener("dragover", over);
      window.removeEventListener("dragleave", end);
      window.removeEventListener("drop", drop);
    };
  }, [clear, stop, submit]);

  return (
    <div className={report ? undefined : "mx-auto max-w-2xl"}>
      {!report && (
        <>
          <h1>{t("importTitle")}</h1>
          <p className="mb-5 text-secondary">{t("importSource")}</p>
        </>
      )}
      <div
        data-drop=""
        ref={target}
        className={`mb-5 flex flex-wrap items-center gap-3 rounded-lg border border-dashed p-4 ${dragging ? "border-accent bg-selected" : "border-control bg-panel"} ${report ? "" : "flex-col py-10 text-center"}`}
      >
        <FileJson className="text-accent" size={report ? 20 : 36} aria-hidden />
        <div className={report ? "mr-auto" : "mb-2"}>
          <p className="font-semibold">{t("importDrop")}</p>
          {!report && (
            <p className="mt-1 text-xs text-secondary">{t("importLimit")}</p>
          )}
        </div>
        <input
          ref={input}
          type="file"
          hidden
          accept=".json,application/json"
          aria-label={t("importChoose")}
          onChange={(event) => {
            const files = event.currentTarget.files;
            if (!files?.length) return;
            const file = files.length === 1 ? files[0] : undefined;
            event.currentTarget.value = "";
            submit(file);
          }}
        />
        <button
          type="button"
          ref={picker}
          className={`inline-flex min-h-10 cursor-pointer items-center gap-2 rounded-md px-4 py-2 font-semibold ${report ? "border border-control hover:bg-selected" : "bg-accent text-canvas hover:underline"}`}
          onClick={() => input.current?.click()}
        >
          <FolderOpen size={16} aria-hidden />
          {t(report ? "importReplace" : "importChoose")}
        </button>
        {(report || busy) && (
          <Button
            className="gap-2"
            onClick={() => {
              clear();
              picker.current?.focus();
            }}
          >
            <X size={16} aria-hidden />
            {t("importClose")}
          </Button>
        )}
      </div>
      <div role="status">{busy && t("importReading")}</div>
      {typeof view === "object" && "error" in view && (
        <p
          role="alert"
          className="mb-5 rounded-md border border-attention bg-panel p-3 text-attention"
        >
          {t(view.error)}
        </p>
      )}
      {report ? (
        <ReportBoundary onFailure={() => setView({ error: "importInvalid" })}>
          <ShowPartialCounts value={true}>
            <ReportView
              result={report}
              download={undefined}
              feedback={undefined}
              help={<ReportHelp />}
              focusHeading
            >
              <span className="flex items-center gap-2 text-xs text-secondary sm:ml-auto">
                <LockKeyhole size={14} aria-hidden />
                {t("localReport")}
              </span>
              {report.schema_version === 2 && report.threshold && (
                <Threshold
                  threshold={report.threshold}
                  minimum={ready?.minimum}
                />
              )}
            </ReportView>
          </ShowPartialCounts>
        </ReportBoundary>
      ) : (
        <p className="flex items-start gap-2 text-sm text-secondary">
          <LockKeyhole size={16} aria-hidden className="mt-0.5 shrink-0" />
          {t("importPrivacy")}
        </p>
      )}
    </div>
  );
}
