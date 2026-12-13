import { ChevronDown, Grid2X2, RotateCcw } from "lucide-react";
import { Fragment, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import type { Wire } from "../shared/api/validate";
import { Button } from "../shared/ui/Button";
import { Panel } from "../shared/ui/Panel";
import { Status, TechnicalLabel } from "../shared/ui/Status";
import { Details } from "./Details";
import "./analysis.css";

type Scenario = Wire["ScenarioResult"];
type Run = Wire["GateRun"];

// A duplicate name is ambiguous even when the recorded verdicts agree.
function indexRow(scenario: Scenario, index: number) {
  const runs = new Map<string, Run | null>();
  for (const run of scenario.gates) {
    runs.set(run.name, runs.has(run.name) ? null : run);
  }
  return { scenario, number: index + 1, runs };
}
type Row = ReturnType<typeof indexRow>;

function Identity({ row }: { row: Row }) {
  return (
    <th scope="row">
      <span className="row-index">#{row.number}</span>{" "}
      <TechnicalLabel>{row.scenario.id}</TechnicalLabel>
    </th>
  );
}

function GateOutcome({ run }: { run: Run | null | undefined }) {
  const { t } = useTranslation();
  if (run?.verdict) return <Status value={run.verdict} />;
  return (
    <span className="text-secondary">
      {t(run === null ? "ambiguousGate" : run ? "noVerdict" : "noRun")}
    </span>
  );
}

function Matrix({ rows, names }: { rows: Row[]; names: string[] }) {
  const { t } = useTranslation();
  if (!names.length) return <p className="text-secondary">{t("noGates")}</p>;
  return (
    <table className={names.length > 4 ? "many-gates" : undefined}>
      <caption>{t("matrix")}</caption>
      <thead>
        <tr>
          <th scope="col">{t("scenario")}</th>
          <th scope="col">{t("scenarioVerdict")}</th>
          {names.map((name) => (
            <th key={name} scope="col">
              <TechnicalLabel>{name}</TechnicalLabel>
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {rows.map((row) => (
          <tr key={row.number}>
            <Identity row={row} />
            <td data-label={t("scenarioVerdict")}>
              <Status
                value={row.scenario.verdict}
                incomplete={row.scenario.incomplete === true}
              />
            </td>
            {names.map((name) => (
              <td key={name} data-label={name}>
                <GateOutcome run={row.runs.get(name)} />
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function Scenarios({
  rows,
  demoLabel,
}: {
  rows: Row[];
  demoLabel?: string | undefined;
}) {
  const { t, i18n } = useTranslation();
  const [selected, setSelected] = useState<number>();
  const detailID = useId();
  if (selected !== undefined && !rows.some((row) => row.number === selected))
    setSelected(undefined);
  return (
    <table className="scenario-results">
      <caption>{t("scenarioTable")}</caption>
      <thead>
        <tr>
          <th scope="col">{t("scenario")}</th>
          <th scope="col">{t("scenarioVersion")}</th>
          <th scope="col">{t("description")}</th>
          <th scope="col">{t("category")}</th>
          <th scope="col">{t("outcome")}</th>
        </tr>
      </thead>
      <tbody>
        {rows.map((row) => {
          const s = row.scenario;
          const expanded = selected === row.number;
          return (
            <Fragment key={row.number}>
              <tr>
                <Identity row={row} />
                <td data-label={t("scenarioVersion")}>
                  <TechnicalLabel>{s.version}</TechnicalLabel>
                </td>
                <td data-label={t("description")}>
                  {i18n.language === "ru" ? s.description.ru : s.description.en}
                </td>
                <td data-label={t("category")}>
                  <TechnicalLabel>{s.category}</TechnicalLabel>
                </td>
                <td data-label={t("outcome")}>
                  <div className="flex flex-wrap items-center gap-3">
                    <Status
                      value={s.verdict}
                      severity={s.severity}
                      incomplete={s.incomplete === true}
                    />
                    <Button
                      className="gap-1 text-accent"
                      aria-label={`${t("reportDetails")} #${row.number} ${s.id}`}
                      aria-expanded={expanded}
                      aria-controls={expanded ? detailID : undefined}
                      onClick={() =>
                        setSelected(expanded ? undefined : row.number)
                      }
                    >
                      {t("reportDetails")}
                      <ChevronDown
                        size={16}
                        aria-hidden
                        className={expanded ? "rotate-180" : undefined}
                      />
                    </Button>
                  </div>
                </td>
              </tr>
              {expanded && (
                <tr>
                  <td className="col-span-full" colSpan={5}>
                    <Details
                      demoLabel={demoLabel}
                      id={detailID}
                      scenario={s}
                      number={row.number}
                    />
                  </td>
                </tr>
              )}
            </Fragment>
          );
        })}
      </tbody>
    </table>
  );
}

const initial = { status: "", category: "", severity: "", gate: "" };

function Filter({
  label,
  options,
  value,
  onChange,
}: {
  label: string;
  options: string[];
  value: string;
  onChange: (value: string) => void;
}) {
  const { t } = useTranslation();
  // Gate and category names can themselves be the localized word for "All".
  let all = t("allValues");
  while (options.includes(all)) all = `↺ ${all}`;
  return (
    <label>
      {label}
      <select
        value={value}
        onChange={(event) => onChange(event.currentTarget.value)}
        disabled={!options.length}
      >
        <option value="">{all}</option>
        {options.map((option) => (
          <option key={option} value={option}>
            {option}
          </option>
        ))}
      </select>
    </label>
  );
}

export function Analysis({
  scenarios,
  demoLabel,
}: {
  scenarios: Scenario[];
  demoLabel?: string | undefined;
}) {
  const { t } = useTranslation();
  const [filters, setFilters] = useState(initial);
  const rows = scenarios.map(indexRow);
  const options = {
    status: [...new Set(scenarios.map((s) => s.verdict))],
    category: [...new Set(scenarios.map((s) => s.category))],
    severity: [...new Set(scenarios.map((s) => s.severity))],
    gate: [...new Set(rows.flatMap((row) => [...row.runs.keys()]))],
  };
  const visible = rows.filter(
    ({ scenario, runs }) =>
      (!filters.status || filters.status === scenario.verdict) &&
      (!filters.category || filters.category === scenario.category) &&
      (!filters.severity || filters.severity === scenario.severity) &&
      (!filters.gate || runs.has(filters.gate)),
  );
  return (
    <div className="analysis col-span-full">
      <Panel label={t("analysis")}>
        <h2>
          <Grid2X2 />
          {t("analysis")}
        </h2>
        {rows.length ? (
          <>
            <div className="analysis-filters">
              {(["status", "category", "severity", "gate"] as const).map(
                (key) => (
                  <Filter
                    key={key}
                    label={t(key)}
                    options={options[key]}
                    value={filters[key]}
                    onChange={(value) =>
                      setFilters({ ...filters, [key]: value })
                    }
                  />
                ),
              )}
              <Button
                className="gap-2 border border-control"
                onClick={() => setFilters(initial)}
              >
                <RotateCcw aria-hidden size={14} />
                {t("resetFilters")}
              </Button>
            </div>
            <p role="status" className="my-3 text-secondary">
              {t("matchingRows", { shown: visible.length, total: rows.length })}
              {!visible.length && (
                <>
                  {" · "}
                  {t("noMatches")}
                  {(["category", "gate"] as const).map(
                    (key) =>
                      filters[key] && (
                        <span key={key} className="mt-1 block">
                          {t(key)} ·{" "}
                          <TechnicalLabel>{filters[key]}</TechnicalLabel>
                        </span>
                      ),
                  )}
                </>
              )}
            </p>
            {visible.length > 0 && (
              <>
                <Matrix
                  rows={visible}
                  names={filters.gate ? [filters.gate] : options.gate}
                />
                <Scenarios rows={visible} demoLabel={demoLabel} />
              </>
            )}
          </>
        ) : (
          <p>{t("noScenarios")}</p>
        )}
      </Panel>
    </div>
  );
}
