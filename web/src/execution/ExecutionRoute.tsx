import { ArrowRight, CircleStop, ListChecks, ScrollText } from "lucide-react";
import { useLayoutEffect, useRef } from "react";
import { useTranslation } from "react-i18next";
import { generatePath, Link, Navigate, useParams } from "react-router";
import { paths } from "../app/paths";
import { matches, type Wire } from "../shared/api/validate";
import { Button } from "../shared/ui/Button";
import { Panel } from "../shared/ui/Panel";
import { Status, TechnicalLabel } from "../shared/ui/Status";
import type { ExecutionView } from "./execution";

type Snapshot = Wire["Snapshot"];
function Progress({ run }: { run: Snapshot }) {
  const { t } = useTranslation();
  return (
    <>
      <dl className="mt-4 grid gap-4 border-t border-line pt-4 sm:grid-cols-2">
        <div>
          <dt className="text-secondary">{t("identity")}</dt>
          <dd>
            <TechnicalLabel>{run.assessment_id}</TechnicalLabel>
          </dd>
        </div>
        <div>
          <dt className="text-secondary">{t("expires")}</dt>
          <dd>
            <time dateTime={run.expires_at}>
              {new Date(run.expires_at)
                .toISOString()
                .replace("T", " ")
                .replace(/\.\d+Z$/, " UTC")}
            </time>
          </dd>
        </div>
      </dl>
      <div className="mt-5 flex items-center justify-between gap-3">
        <span>{t("finishedCount")}</span>
        <strong className="text-lg">
          {run.completed} / {run.total}
        </strong>
      </div>
      {run.total > 0 && (
        <div
          aria-hidden
          className="mt-1 h-1.5 overflow-hidden rounded-full bg-selected"
        >
          <div
            className="h-full bg-accent"
            style={{ width: `${(run.completed / run.total) * 100}%` }}
          />
        </div>
      )}
      {run.report === "pending" && (
        <dl className="mt-4 flex flex-wrap gap-x-8 gap-y-2">
          {run.active_scenarios?.length ? (
            <div className="min-w-0">
              <dt className="text-secondary">{t("activeScenarios")}</dt>
              <dd className="flex flex-wrap gap-2">
                {run.active_scenarios.map((scenario) => (
                  <TechnicalLabel key={scenario}>{scenario}</TechnicalLabel>
                ))}
              </dd>
            </div>
          ) : null}
          {run.current_gate && (
            <div className="min-w-0">
              <dt className="text-secondary">{t("currentGate")}</dt>
              <dd>
                <TechnicalLabel>{run.current_gate}</TechnicalLabel>
              </dd>
            </div>
          )}
        </dl>
      )}
      {run.state === "BASELINE_FAILED" && (
        <p className="mt-3 text-attention">{t("baselineStop")}</p>
      )}
    </>
  );
}

function Details({ run }: { run: Snapshot }) {
  const { t } = useTranslation();
  return (
    <div className="grid min-w-0 items-start gap-4 md:grid-cols-2">
      <Panel label={t("baseline")}>
        <h2 className="mb-3 flex items-center gap-2">
          <ListChecks aria-hidden size={18} />
          {t("baseline")}
        </h2>
        {!run.baseline.length && (
          <p className="text-secondary">{t("noBaseline")}</p>
        )}
        <ul className="divide-y divide-line">
          {Array.from(run.baseline.entries(), ([index, gate]) => (
            <li key={index} className="py-3 first:pt-0 last:pb-0">
              <div className="flex flex-wrap justify-between gap-2">
                <TechnicalLabel>{gate.name}</TechnicalLabel>
                <span
                  className={gate.successful ? "text-blocked" : "text-missed"}
                >
                  {t(gate.successful ? "pass" : "fail")}
                </span>
              </div>
              <dl className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-secondary">
                <div className="flex gap-1">
                  <dt>{t("exitCode")}</dt>
                  <dd>{gate.exit_code}</dd>
                </div>
                <div className="flex gap-1">
                  <dt>{t("blocking")}</dt>
                  <dd>{t(gate.blocking ? "yes" : "no")}</dd>
                </div>
                {gate.timed_out !== undefined && (
                  <div className="flex gap-1">
                    <dt>{t("timedOut")}</dt>
                    <dd>{t(gate.timed_out ? "yes" : "no")}</dd>
                  </div>
                )}
              </dl>
            </li>
          ))}
        </ul>
      </Panel>
      <Panel label={t("runLogs")}>
        <h2 className="mb-3 flex items-center gap-2">
          <ScrollText aria-hidden size={18} />
          {t("runLogs")}
        </h2>
        {run.truncated && (
          <p className="mb-2 text-attention">{t("logsTruncated")}</p>
        )}
        {!run.logs.length ? (
          <p className="text-secondary">{t("logsEmpty")}</p>
        ) : (
          <ol className="grid max-h-80 gap-2 overflow-auto rounded bg-canvas p-3 font-mono text-xs">
            {Array.from(run.logs.entries(), ([index, log]) => (
              <li key={index} className="flex flex-wrap gap-x-3">
                <span
                  className={
                    log.level === "error"
                      ? "text-missed"
                      : log.level === "warning"
                        ? "text-attention"
                        : "text-accent"
                  }
                >
                  {log.level}
                </span>
                <span className="whitespace-pre-wrap">{log.message}</span>
              </li>
            ))}
          </ol>
        )}
      </Panel>
    </div>
  );
}

type Props = {
  view: ExecutionView | undefined;
  retry: () => void;
  check: () => void;
  cancel: () => void;
};
const button = "h-auto! min-h-8 gap-2 border border-control px-3 py-1";

export function ExecutionRoute({ view, check, retry, cancel }: Props) {
  const { t } = useTranslation();
  const { id } = useParams();
  const run = view?.snapshot;
  const status = useRef<HTMLDivElement>(null);
  const message = view ? view.message : "readingStatus";
  useLayoutEffect(() => {
    if ((message || run?.state) && document.activeElement === document.body)
      status.current?.focus();
  }, [message, run?.state]);
  if (!matches("Id", id)) return <Navigate to="/" replace />;
  return (
    <div className="execution mx-auto grid max-w-4xl gap-4 wrap-anywhere">
      <h1 className="mb-0">{t("execution")}</h1>
      <Panel>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div
            className="flex min-w-0 flex-wrap items-center gap-3"
            ref={status}
            role="status"
            tabIndex={-1}
          >
            {run && <Status value={run.state} />}
            {message && <span className="text-attention">{t(message)}</span>}
          </div>
          {view?.cancel && (
            <Button className={button} onClick={cancel}>
              <CircleStop aria-hidden size={16} />
              {t("cancelRun")}
            </Button>
          )}
        </div>
        {run && <Progress run={run} />}
        <div className="mt-4 flex flex-wrap items-center gap-3 border-t border-line pt-4">
          {view?.check && (
            <Button className={button} onClick={check}>
              {t("checkStatus")}
            </Button>
          )}
          {view?.retry && (
            <Button className={button} onClick={retry}>
              {t("retryLaunch")}
            </Button>
          )}
          {run &&
            (run.report === "available" ? (
              <Link
                className="inline-flex items-center gap-2 rounded border border-accent bg-selected px-3 py-2 font-medium text-accent hover:underline"
                to={generatePath(paths.report, { id })}
              >
                {t("openReport")}
                <ArrowRight aria-hidden size={16} />
              </Link>
            ) : (
              <span className="text-secondary">{t(run.report)}</span>
            ))}
          {run?.report !== "pending" && (
            <Link
              className="ml-auto text-accent hover:underline"
              to={paths.assessment}
            >
              {t("backSetup")}
            </Link>
          )}
        </div>
      </Panel>
      {run && <Details run={run} />}
    </div>
  );
}
