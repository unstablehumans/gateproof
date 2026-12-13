import { Lightbulb } from "lucide-react";
import { useTranslation } from "react-i18next";
import type { Wire } from "../shared/api/validate";
import { Status, TechnicalLabel } from "../shared/ui/Status";

type Scenario = Wire["ScenarioResult"];
type Run = Wire["GateRun"];

function Gate({ run, number }: { run: Run; number: number }) {
  const { t, i18n } = useTranslation();
  const elapsed = new Intl.NumberFormat(i18n.language, {
    style: "unit",
    unit: "second",
    maximumFractionDigits: 9,
  }).format(run.duration / 1e9);
  return (
    <li>
      <div className="flex flex-wrap items-center gap-2">
        <span className="text-secondary">
          {t("reportRun")} #{number}
        </span>
        <TechnicalLabel>{run.name}</TechnicalLabel>
        {run.verdict ? (
          <Status value={run.verdict} />
        ) : (
          <span className="text-secondary">{t("noVerdict")}</span>
        )}
      </div>
      <dl className="metadata">
        <div>
          <dt>{t("reportExecutable")}</dt>
          <dd>
            <TechnicalLabel>{run.executable || t("absent")}</TechnicalLabel>
          </dd>
        </div>
        {run.version && (
          <div>
            <dt>{t("scenarioVersion")}</dt>
            <dd>
              <TechnicalLabel>{run.version}</TechnicalLabel>
            </dd>
          </div>
        )}
        <div>
          <dt>{t("exitCode")}</dt>
          <dd>{run.exit_code}</dd>
        </div>
        <div>
          <dt>{t("duration")}</dt>
          <dd>{elapsed}</dd>
        </div>
        <div>
          <dt>{t("reportSuccess")}</dt>
          <dd>{t(run.successful ? "yes" : "no")}</dd>
        </div>
        <div>
          <dt>{t("blocking")}</dt>
          <dd>{t(run.blocking ? "yes" : "no")}</dd>
        </div>
        <div>
          <dt>{t("reportFindings")}</dt>
          <dd>{run.findings}</dd>
        </div>
        {run.timed_out !== undefined && (
          <div>
            <dt>{t("timedOut")}</dt>
            <dd>{t(run.timed_out ? "yes" : "no")}</dd>
          </div>
        )}
        {run.termination && (
          <div>
            <dt>{t("reportTermination")}</dt>
            <dd>
              <TechnicalLabel>{run.termination}</TechnicalLabel>
            </dd>
          </div>
        )}
        <div>
          <dt>{t("reportError")}</dt>
          <dd>{t(run.error ? "yes" : "no")}</dd>
        </div>
      </dl>
    </li>
  );
}

function Attribution({
  name,
  runs,
}: {
  name: string | undefined;
  runs: Run[];
}) {
  const { t } = useTranslation();
  if (name === undefined) return t("unspecifiedGate");
  const index = runs.findIndex((run) => run.name === name);
  const repeated = runs.some((run, i) => i > index && run.name === name);
  return (
    <>
      <TechnicalLabel>{name}</TechnicalLabel>
      {" · "}
      <span>
        {index === -1
          ? t("unmatchedGate")
          : repeated
            ? t("ambiguousGate")
            : `${t("reportRun")} #${index + 1}`}
      </span>
    </>
  );
}

function Evidence({
  finding,
  runs,
}: {
  finding: Wire["Finding"];
  runs: Run[];
}) {
  const { t } = useTranslation();
  return (
    <li>
      <p>{finding.message || t("absent")}</p>
      <dl className="metadata">
        <div>
          <dt>{t("reportFile")}</dt>
          <dd>
            <TechnicalLabel>{finding.file || t("absent")}</TechnicalLabel>
          </dd>
        </div>
        <div>
          <dt>{t("reportLine")}</dt>
          <dd>{finding.line}</dd>
        </div>
        <div>
          <dt>{t("reportRule")}</dt>
          <dd>
            <TechnicalLabel>{finding.rule || t("absent")}</TechnicalLabel>
          </dd>
        </div>
        <div>
          <dt>{t("severity")}</dt>
          <dd>
            <TechnicalLabel>{finding.severity}</TechnicalLabel>
          </dd>
        </div>
        <div>
          <dt>{t("reportSource")}</dt>
          <dd>
            <TechnicalLabel>{finding.source || t("absent")}</TechnicalLabel>
          </dd>
        </div>
        <div>
          <dt>{t("gate")}</dt>
          <dd>
            <Attribution runs={runs} name={finding.gate_name} />
          </dd>
        </div>
      </dl>
    </li>
  );
}

export function Details({
  id,
  scenario,
  number,
  demoLabel,
}: {
  id: string;
  demoLabel?: string | undefined;
  scenario: Scenario;
  number: number;
}) {
  const { t, i18n } = useTranslation();
  const title = `${t("fullScenario")} #${number} ${scenario.id}`;
  return (
    <section
      id={id}
      aria-label={demoLabel ? `${demoLabel} · ${title}` : title}
      className="scenario-details"
    >
      <div className="flex flex-wrap items-center gap-3">
        <h3 className="font-semibold">
          {demoLabel && <span className="text-accent">{demoLabel} · </span>}
          {t("fullScenario")} #{number}{" "}
          <TechnicalLabel>{scenario.id}</TechnicalLabel>
        </h3>
        <span>
          {t("scenarioVersion")}{" "}
          <TechnicalLabel>{scenario.version}</TechnicalLabel>
        </span>
        <Status
          value={scenario.verdict}
          incomplete={scenario.incomplete === true}
        />
      </div>
      <div className="my-4 flex gap-2 rounded-md bg-selected p-3">
        <Lightbulb className="shrink-0 text-accent" aria-hidden size={18} />
        <div>
          <h4 className="font-semibold">{t("recommendation")}</h4>
          <p>
            {i18n.language === "ru"
              ? scenario.recommendations.ru
              : scenario.recommendations.en}
          </p>
        </div>
      </div>
      <h4 className="font-semibold">{t("reportEvidence")}</h4>
      {scenario.evidence.length ? (
        <ol aria-label={t("reportEvidence")}>
          {Array.from(scenario.evidence.entries(), ([index, finding]) => (
            <Evidence key={index} finding={finding} runs={scenario.gates} />
          ))}
        </ol>
      ) : (
        <p className="text-secondary">{t("noEvidence")}</p>
      )}
      <h4 className="mt-4 font-semibold">{t("reportRuns")}</h4>
      {scenario.gates.length ? (
        <ol aria-label={t("reportRuns")}>
          {Array.from(scenario.gates.entries(), ([index, run]) => (
            <Gate key={index} run={run} number={index + 1} />
          ))}
        </ol>
      ) : (
        <p className="text-secondary">{t("noGates")}</p>
      )}
    </section>
  );
}
