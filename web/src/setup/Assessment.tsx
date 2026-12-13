import { FolderGit2, ScanLine, Search } from "lucide-react";
import { useLayoutEffect, useRef, useState } from "react";
import { flushSync } from "react-dom";
import { useTranslation } from "react-i18next";
import { Button } from "../shared/ui/Button";
import { Panel } from "../shared/ui/Panel";
import { Configuration } from "./Configuration";
import { type ProjectInput, useInspection } from "./useInspection";

const action =
  "gap-2 border border-accent bg-selected px-4 text-accent! hover:underline";
const field =
  "w-full min-w-0 rounded-md border border-control bg-canvas px-3 py-2 font-mono text-xs placeholder:text-secondary aria-invalid:border-missed";

function ProjectForm(props: ProjectInput) {
  const { t } = useTranslation();
  const urlInput = useRef<HTMLTextAreaElement>(null);
  const { url, ref, view, submit, edit, expire, stale } = useInspection(props);
  const invalid = view === "setupInvalid";
  const busy = view === "setupPending";
  useLayoutEffect(() => {
    urlInput.current?.focus();
  }, []);
  useLayoutEffect(() => {
    if (
      (view === "configStale" || view === "setupExpired") &&
      document.activeElement === document.body
    )
      urlInput.current?.focus();
  }, [view]);
  return (
    <div className="grid gap-4">
      <Panel label={t("setupTitle")}>
        <h2 className="flex items-center gap-2">
          <FolderGit2 aria-hidden size={18} className="text-secondary" />
          {t("setupTitle")}
        </h2>
        <p id="source-hint" className="mt-1 text-secondary">
          {t("setupHint")}
        </p>
        <form
          className="mt-5 grid gap-3 sm:grid-cols-[minmax(0,2fr)_minmax(15rem,1fr)]"
          autoComplete="off"
          noValidate
          onSubmit={(event) => {
            event.preventDefault();
            void submit(() => urlInput.current?.focus());
          }}
        >
          <div className="grid min-w-0 content-start gap-1">
            <label htmlFor="source-url" className="font-medium">
              {t("setupUrl")}
            </label>
            <textarea
              id="source-url"
              rows={1}
              onKeyDown={(event) => {
                if (event.key === "Enter" && !event.nativeEvent.isComposing) {
                  event.preventDefault();
                  event.currentTarget.form?.requestSubmit();
                }
              }}
              readOnly={!!props.source}
              ref={urlInput}
              value={url}
              required
              inputMode="url"
              spellCheck={false}
              aria-invalid={invalid}
              aria-describedby={
                invalid ? "source-hint source-error" : "source-hint"
              }
              className={`${field} field-sizing-content max-h-32 resize-none wrap-anywhere`}
              placeholder="https://…"
              onChange={(event) => {
                edit(event.target.value, ref);
              }}
            />
            {invalid && (
              <p id="source-error" role="alert" className="text-missed">
                {t("setupInvalid")}
              </p>
            )}
          </div>
          <div className="grid min-w-0 content-start gap-1">
            <label htmlFor="source-ref" className="font-medium">
              {t("setupRef")}
            </label>
            <input
              id="source-ref"
              readOnly={!!props.source}
              value={ref}
              spellCheck={false}
              className={field}
              placeholder={t("setupRefHint")}
              onChange={(event) => edit(url, event.target.value)}
            />
          </div>
          <Button
            type="submit"
            disabled={busy}
            className={`${action} justify-self-start`}
          >
            <Search aria-hidden size={15} />
            {t("setupInspect")}
          </Button>
        </form>
        <div
          role="status"
          className={
            busy
              ? "text-secondary"
              : view && typeof view === "object"
                ? "sr-only"
                : "text-attention"
          }
        >
          {view && !invalid && (
            <span className="mt-3 block">
              {t(typeof view === "object" ? "setupSuccess" : view)}
            </span>
          )}
        </div>
      </Panel>
      {view && typeof view === "object" && (
        <Configuration
          project={view}
          input={props}
          url={url}
          expire={expire}
          stale={stale}
        />
      )}
    </div>
  );
}

export function Assessment({
  initialOpen = false,
  ...props
}: ProjectInput & { initialOpen?: boolean }) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(initialOpen);
  useLayoutEffect(() => {
    function hide() {
      flushSync(() => setOpen(false));
    }
    window.addEventListener("pagehide", hide);
    // A quick Back can return before the previous route unmounts.
    window.addEventListener("popstate", hide);
    return () => {
      window.removeEventListener("pagehide", hide);
      window.removeEventListener("popstate", hide);
    };
  }, []);
  return (
    <>
      <h1>{t("assessment")}</h1>
      {open ? (
        <ProjectForm {...props} />
      ) : (
        <Panel>
          <div className="grid justify-items-center gap-3 py-10 text-secondary">
            <ScanLine size={30} aria-hidden="true" />
            <p>{t("empty")}</p>
            <Button className={action} onClick={() => setOpen(true)}>
              <FolderGit2 aria-hidden size={16} />
              {t("setupOpen")}
            </Button>
          </div>
        </Panel>
      )}
    </>
  );
}
