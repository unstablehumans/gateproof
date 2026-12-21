import {
  Activity,
  CalendarClock,
  CircleCheck,
  CircleX,
  Download,
  GitBranch,
  Layers,
  ListChecks,
  ShieldAlert,
} from "lucide-react";
import { type ReactNode, useLayoutEffect, useRef } from "react";
import { useTranslation } from "react-i18next";
import type { Wire } from "../shared/api/validate";
import { Button } from "../shared/ui/Button";
import { ReportHelp } from "../shared/ui/HelpLink";
import { Panel } from "../shared/ui/Panel";
import { ResourceUsage } from "../shared/ui/ResourceUsage";
import { Status, TechnicalLabel } from "../shared/ui/Status";
import { Analysis } from "./Analysis";
import { Context } from "./Context";
import { Metrics, percentage } from "./Metrics";
import { durationText } from "./numbers";
import "./report.css";

type Report = Wire["Report"];

function Scope({ report: r }: { report: Report }) {
  const { t, i18n } = useTranslation();
  const duration = durationText(r, i18n.language, t("reviewSeconds"));
  const facts = [
    [t("identity"), r.assessment_id],
    [t("revision"), r.project.revision],
    [t("target"), r.target.id],
    [t("targetLanguage"), r.target.language],
    [
      t("path"),
      r.schema_version === 2 && r.target.id && r.target.path === ""
        ? t("rootPath")
        : r.target.path,
    ],
    [t("profile"), r.selection.profile],
    [t("scenarios"), String(r.selection.scenarios)],
    [t("duration"), duration],
    [t("schema"), String(r.schema_version)],
    [t("engine"), r.engine_version],
    [t("catalog"), r.catalog_version],
  ] as const;
  const metadata = Object.entries(r.target.metadata ?? {});
  return (
    <Panel label={t("scope")}>
      <h2>
        <GitBranch />
        {t("scope")}
      </h2>
      <dl className="facts">
        {facts.map(([label, value]) => (
          <div key={label}>
            <dt>{label}</dt>
            <dd>
              <TechnicalLabel>{value || t("absent")}</TechnicalLabel>
            </dd>
          </div>
        ))}
      </dl>
      {metadata.length > 0 && (
        <dl className="metadata">
          {metadata.map(([key, value]) => (
            <div key={key}>
              <dt>
                <TechnicalLabel>{key || t("absent")}</TechnicalLabel>
              </dt>
              <dd>
                <TechnicalLabel>{value || t("absent")}</TechnicalLabel>
              </dd>
            </div>
          ))}
        </dl>
      )}
    </Panel>
  );
}

// Each load replaces the entire document. Positions within its immutable
// lists are stable, while the schema permits repeated names and IDs.
function Baseline({ gates }: { gates: Report["baseline"] }) {
  const { t } = useTranslation();
  return (
    <Panel label={t("baseline")}>
      <h2>
        <ListChecks />
        {t("baseline")}
      </h2>
      {!gates.length && <p>{t("noBaseline")}</p>}
      <ul className="divide-y divide-line">
        {Array.from(gates.entries(), ([position, gate]) => {
          const Icon = gate.successful ? CircleCheck : CircleX;
          return (
            <li key={position} className="py-3 first:pt-0 last:pb-0">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <TechnicalLabel>{gate.name}</TechnicalLabel>
                <span
                  className={gate.successful ? "text-blocked" : "text-missed"}
                >
                  <Icon className="mr-1 inline" aria-hidden="true" size={15} />
                  {t(gate.successful ? "pass" : "fail")}
                </span>
              </div>
              <dl className="metadata">
                <div>
                  <dt>{t("blocking")}</dt>
                  <dd>{t(gate.blocking ? "yes" : "no")}</dd>
                </div>
                <div>
                  <dt>{t("exitCode")}</dt>
                  <dd>{gate.exit_code}</dd>
                </div>
                {gate.timed_out !== undefined && (
                  <div>
                    <dt>{t("timedOut")}</dt>
                    <dd>{t(gate.timed_out ? "yes" : "no")}</dd>
                  </div>
                )}
              </dl>
            </li>
          );
        })}
      </ul>
    </Panel>
  );
}

function Escapes({
  summary,
  byId,
}: {
  summary: Report["high_critical"];
  byId: ReadonlyMap<string, Wire["ScenarioResult"] | undefined>;
}) {
  const { t, i18n } = useTranslation();
  return (
    <Panel label={t("highCritical")}>
      <h2>
        <ShieldAlert />
        {t("highCritical")}
      </h2>
      {!summary ? (
        <p>{t("absent")}</p>
      ) : (
        <>
          <dl className="rate-grid">
            <div>
              <dt>{t("escape_rate")}</dt>
              <dd>{percentage(summary.escape_rate, i18n.language)}</dd>
            </div>
            <div>
              <dt>{t("evaluated")}</dt>
              <dd>{summary.evaluated}</dd>
            </div>
          </dl>
          {!summary.scenario_ids.length && (
            <p className="mt-4">{t("noEscapes")}</p>
          )}
          <ul>
            {Array.from(summary.scenario_ids.entries(), ([position, id]) => {
              const s = byId.get(id);
              return (
                <li key={position} className="scenario">
                  <TechnicalLabel>{id}</TechnicalLabel>
                  {s ? (
                    <Status
                      value={s.verdict}
                      severity={s.severity}
                      incomplete={s.incomplete === true}
                    />
                  ) : (
                    t("noDetails")
                  )}
                </li>
              );
            })}
          </ul>
        </>
      )}
    </Panel>
  );
}

function Results({
  report,
  demoLabel,
}: {
  report: Report;
  demoLabel?: string | undefined;
}) {
  const { t } = useTranslation();
  // Ambiguous references have no attributable verdict.
  const byId = new Map<string, Wire["ScenarioResult"] | undefined>();
  for (const s of report.scenarios)
    byId.set(s.id, byId.has(s.id) ? undefined : s);
  const listed = new Set(report.high_critical?.scenario_ids);
  const incomplete = report.scenarios.filter(
    (s) => s.incomplete && !(listed.has(s.id) && byId.get(s.id) === s),
  );
  return (
    <>
      <Panel label={t("effectiveness")}>
        <h2>
          <Activity />
          {t("effectiveness")}
        </h2>
        <Metrics metrics={report.metrics} />
      </Panel>
      <Escapes summary={report.high_critical} byId={byId} />
      {incomplete.length > 0 && (
        <div className="col-span-full">
          <Panel label={t("incompleteChecks")}>
            <h2>{t("incompleteChecks")}</h2>
            <ul>
              {Array.from(incomplete.entries(), ([position, s]) => (
                <li key={position} className="scenario">
                  <TechnicalLabel>{s.id}</TechnicalLabel>
                  <Status value={s.verdict} incomplete />
                </li>
              ))}
            </ul>
          </Panel>
        </div>
      )}
      <div className="col-span-full">
        <Panel label={t("categories")}>
          <h2>
            <Layers />
            {t("categories")}
          </h2>
          {!report.categories ? (
            <p>{t("absent")}</p>
          ) : report.categories.length === 0 ? (
            <p>{t("noCategories")}</p>
          ) : (
            Array.from(
              report.categories.entries(),
              ([position, { category, metrics }]) => (
                <section
                  key={position}
                  aria-label={category}
                  className="mt-4 border-t border-line pt-3"
                >
                  <h3 className="mb-2 font-mono font-semibold">{category}</h3>
                  <Metrics metrics={metrics} />
                </section>
              ),
            )
          )}
        </Panel>
      </div>
      <p className="col-span-full text-sm text-secondary">{t("limits")}</p>
      <Analysis scenarios={report.scenarios} demoLabel={demoLabel} />
    </>
  );
}

export type OverviewProps = {
  expires: string;
  download?: () => void;
  downloadHTML?: () => void;
  feedback?: "preparingDownload" | "downloadFailure";
  result: Report | Pick<Wire["Snapshot"], "state" | "baseline">;
};
export function Overview({
  expires,
  result,
  download,
  downloadHTML,
  feedback,
}: OverviewProps) {
  const { t, i18n } = useTranslation();
  const time = new Intl.DateTimeFormat(i18n.language, {
    dateStyle: "medium",
    timeStyle: "medium",
    hourCycle: "h23",
    timeZone: "UTC",
  }).format(new Date(expires));
  return (
    <ReportView
      result={result}
      download={download}
      feedback={feedback}
      help={<ReportHelp />}
    >
      <div className="flex flex-wrap items-center gap-2 text-xs text-secondary sm:ml-auto">
        <CalendarClock size={15} aria-hidden="true" />
        {t("expires")} <time dateTime={expires}>{time} UTC</time>
      </div>
      {download && (
        <p className="order-last basis-full text-xs text-secondary sm:text-right">
          {t("savedCopy")}
        </p>
      )}
      {downloadHTML && (
        <Button
          aria-disabled={feedback === "preparingDownload"}
          className="gap-2 border border-control bg-panel"
          onClick={downloadHTML}
        >
          <Download aria-hidden size={15} />
          {t("downloadHTML")}
        </Button>
      )}
    </ReportView>
  );
}

export function ReportView({
  result,
  download,
  feedback,
  children,
  help,
  focusHeading,
}: {
  result: OverviewProps["result"];
  download: OverviewProps["download"];
  feedback: OverviewProps["feedback"];
  children: ReactNode;
  help?: ReactNode;
  focusHeading?: boolean;
}) {
  const heading = useRef<HTMLHeadingElement>(null);
  useLayoutEffect(() => {
    if (focusHeading) heading.current?.focus();
  }, [focusHeading]);
  const { t } = useTranslation();
  return (
    <div className="report">
      <div className="col-span-full flex flex-wrap items-center gap-3">
        <h1 ref={heading} tabIndex={focusHeading ? -1 : undefined}>
          {t("report")}
        </h1>
        <ReportStatus result={result} />
        {children}
        {download && (
          <Button
            aria-disabled={feedback === "preparingDownload"}
            className="gap-2 border border-control bg-panel"
            onClick={download}
          >
            <Download aria-hidden size={15} />
            {t("downloadJSON")}
          </Button>
        )}
      </div>
      {download && (
        <div
          aria-live="polite"
          aria-atomic="true"
          className={
            feedback ? "col-span-full text-attention sm:text-right" : "sr-only"
          }
        >
          {feedback && t(feedback)}
        </div>
      )}
      <ReportBody result={result} help={help} />
    </div>
  );
}

export function DemoOverview({ report }: { report: Report }) {
  const { t } = useTranslation();
  return (
    <div className="report">
      <div className="col-span-full flex flex-wrap items-center gap-3">
        <h1 className="text-accent">{t("demoTitle")}</h1>
        <ReportStatus result={report} />
        <p className="basis-full text-secondary">{t("demoExplanation")}</p>
      </div>
      <ReportBody
        result={report}
        demoLabel={t("demoTitle")}
        help={<ReportHelp />}
      />
    </div>
  );
}

function ReportStatus({ result }: { result: OverviewProps["result"] }) {
  const { t } = useTranslation();
  return (
    <>
      <Status value={result.state} />
      {"metrics" in result && (
        <span
          className={result.incomplete ? "text-attention" : "text-secondary"}
        >
          {t(
            result.incomplete === undefined
              ? "unspecified"
              : result.incomplete
                ? "partial"
                : "complete",
          )}
        </span>
      )}
    </>
  );
}

function ReportBody({
  result,
  help,
  demoLabel,
}: {
  result: OverviewProps["result"];
  help: ReactNode;
  demoLabel?: string;
}) {
  const { t } = useTranslation();
  const report = "metrics" in result ? result : undefined;
  const failed = result.state === "BASELINE_FAILED";
  return (
    <>
      {report?.schema_version === 2 && report.cleanup_failed && (
        <p className="col-span-full text-attention">{t("cleanupError")}</p>
      )}
      {failed && (
        <p className="col-span-full text-attention">{t("baselineStop")}</p>
      )}
      {!report && (
        <p className="col-span-full" role="status">
          {t("unavailable")}
        </p>
      )}
      {report && <Scope report={report} />}
      <Baseline gates={result.baseline} />
      {report?.schema_version === 2 && <Context report={report} />}
      {report && (
        <div className="col-span-full">
          <Panel label={t("usagePeaks")}>
            <ResourceUsage
              usage={
                report.schema_version === 2 ? report.resource_usage : undefined
              }
            />
          </Panel>
        </div>
      )}
      {report && !failed && (
        <>
          {help}
          <Results report={report} demoLabel={demoLabel} />
        </>
      )}
    </>
  );
}
