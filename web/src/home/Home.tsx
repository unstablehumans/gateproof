import {
  ArrowRight,
  FileChartColumn,
  FileCheck2,
  FileJson,
  GitBranch,
  Layers,
  ListChecks,
} from "lucide-react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { paths } from "../app/paths";
import { Panel } from "../shared/ui/Panel";
import { Status } from "../shared/ui/Status";

const steps = [
  [ListChecks, "homeBaseline", "homeBaselineText"],
  [GitBranch, "homeInject", "homeInjectText"],
  [FileCheck2, "homeEvidence", "homeEvidenceText"],
] as const;
const action =
  "inline-flex min-h-10 items-center justify-center gap-2 rounded-md px-4 py-2 text-sm font-semibold";

export function Home() {
  const { t } = useTranslation();
  return (
    <div className="grid gap-6">
      <div className="grid gap-6 lg:grid-cols-[1.05fr_1fr] lg:items-center lg:gap-9">
        <div>
          <h1>
            <span className="text-4xl">GateProof</span>
          </h1>
          <p className="text-xl font-medium leading-snug tracking-tight text-balance">
            {t("homeQuestion")}
          </p>
          <p className="mt-3 max-w-prose leading-relaxed text-secondary">
            {t("homePurpose")}
          </p>
          <div className="mt-6 flex flex-col gap-3 sm:flex-row sm:flex-wrap">
            <Link
              to={paths.assessment}
              className={`${action} bg-accent text-canvas hover:underline`}
            >
              {t("homeAssessment")} <ArrowRight size={17} aria-hidden />
            </Link>
            <Link
              to={paths.demo}
              className={`${action} border border-control bg-panel hover:bg-selected`}
            >
              <FileChartColumn size={17} aria-hidden />
              {t("homeDemo")}
            </Link>
            <Link
              to={paths.importReport}
              className={`${action} text-accent hover:bg-selected hover:underline`}
            >
              <FileJson size={17} aria-hidden />
              {t("importTitle")}
            </Link>
          </div>
        </div>
        <Panel>
          <h2 className="flex items-center gap-2 pb-3">
            <Layers aria-hidden size={17} className="text-secondary" />
            {t("verdicts")}
          </h2>
          <dl>
            {(["blocked", "detected", "missed"] as const).map((key) => (
              <div
                key={key}
                className="grid gap-2 border-t border-line py-3 sm:grid-cols-[7.5rem_1fr] sm:items-center"
              >
                <dt>
                  <Status value={key.toUpperCase()} />
                </dt>
                <dd className="text-secondary">{t(key)}</dd>
              </div>
            ))}
          </dl>
          <p className="border-t border-line pt-3 text-sm text-secondary">
            {t("homeFailure")}
          </p>
        </Panel>
      </div>
      <Panel>
        <h2>{t("homeMethod")}</h2>
        <ol className="mt-4 grid gap-5 md:grid-cols-3">
          {steps.map(([Icon, title, body], index) => (
            <li key={title}>
              <div className="flex items-center gap-3" aria-hidden>
                <span className="rounded-md bg-selected p-2 text-accent">
                  <Icon size={20} />
                </span>
                <span className="font-mono text-xs font-medium text-secondary">
                  0{index + 1}
                </span>
                <span className="h-px flex-1 bg-line" />
              </div>
              <h3 className="mt-3 font-semibold">{t(title)}</h3>
              <p className="mt-1 leading-relaxed text-secondary">{t(body)}</p>
            </li>
          ))}
        </ol>
      </Panel>
      <p className="text-sm text-secondary">{t("limits")}</p>
    </div>
  );
}
