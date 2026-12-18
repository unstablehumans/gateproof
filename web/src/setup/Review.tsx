import { ClipboardCheck } from "lucide-react";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import type { Wire } from "../shared/api/validate";
import { secondsFromNanoseconds } from "../shared/i18n/duration";
import { Panel } from "../shared/ui/Panel";
import { TechnicalLabel } from "../shared/ui/Status";
import type { ReviewedSetup } from "./reviewedSetup";

function Fact({
  label,
  children,
  wide = false,
}: {
  label: string;
  children: ReactNode;
  wide?: boolean;
}) {
  return (
    <div className={wide ? "sm:col-span-2" : ""}>
      <dt className="text-xs text-secondary">{label}</dt>
      <dd className="mt-1 wrap-anywhere whitespace-break-spaces">{children}</dd>
    </div>
  );
}

function Values({ items }: { items: string[] }) {
  return (
    <ul className="flex min-w-0 flex-wrap gap-1">
      {Array.from(items.entries(), ([index, item]) => (
        <li
          className="max-w-full rounded bg-selected px-1.5 py-0.5 whitespace-break-spaces"
          key={index}
        >
          <TechnicalLabel>{item}</TechnicalLabel>
        </li>
      ))}
    </ul>
  );
}

function FilterList({ filter }: { filter: Wire["Filters"] | undefined }) {
  const { t } = useTranslation();
  if (!filter?.categories?.length && !filter?.ids?.length)
    return t("reviewNone");
  return (
    <>
      {!!filter.categories?.length && (
        <div className="flex flex-wrap items-center gap-2">
          {t("categories")}
          <Values items={filter.categories} />
        </div>
      )}
      {!!filter.ids?.length && (
        <div className="flex flex-wrap items-center gap-2">
          ID <Values items={filter.ids} />
        </div>
      )}
    </>
  );
}

export function Review({
  review,
  target,
}: {
  review: ReviewedSetup;
  target: Wire["Target"] | undefined;
}) {
  const { t, i18n } = useTranslation();
  const { settings, revision, source, binding } = review;
  const { catalog_version, selection, gate_names, scenario_ids, limits } =
    settings;
  const preview = target && settings.target_preview;
  const seconds = secondsFromNanoseconds(limits.timeout_ns, i18n.language);
  return (
    <Panel label={t("reviewTitle")}>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="flex items-center gap-2">
          <ClipboardCheck size={18} aria-hidden className="text-secondary" />
          {t("reviewTitle")}
        </h2>
        <div
          className={
            binding ? "text-xs font-medium text-accent" : "text-attention"
          }
        >
          {t(
            !target
              ? "reviewDiscovery"
              : binding
                ? "reviewConfirmed"
                : "reviewIncomplete",
          )}
        </div>
      </div>
      <dl className="mt-4 grid min-w-0 gap-4 border-t border-line pt-4 sm:grid-cols-2">
        <Fact label={t("setupCommit")} wide>
          <TechnicalLabel>{revision}</TechnicalLabel>
        </Fact>
        <Fact label={t("configSource")}>
          {t(source === "explicit" ? "reviewExplicit" : "configRepository")}
        </Fact>
        <Fact label={t("target")}>
          {target ? (
            <TechnicalLabel>
              {[target.id, target.language, target.path].join(" · ")}
            </TechnicalLabel>
          ) : (
            t("reviewNone")
          )}
        </Fact>
        {preview && (
          <>
            <Fact label={t("projectRoot")}>
              <TechnicalLabel>{preview.project_root}</TechnicalLabel>
            </Fact>
            {preview.manifest && (
              <Fact label={t("manifest")}>
                <TechnicalLabel>{preview.manifest}</TechnicalLabel>
              </Fact>
            )}
            {!!preview.gates.length && (
              <Fact label={t("gateDirectories")} wide>
                <dl className="grid gap-1">
                  {preview.gates.map((g) => (
                    <div key={g.name} className="grid grid-cols-2 gap-3">
                      <dt>
                        <TechnicalLabel>{g.name}</TechnicalLabel>
                      </dt>
                      <dd>
                        <TechnicalLabel>{g.directory}</TechnicalLabel>
                      </dd>
                    </div>
                  ))}
                </dl>
              </Fact>
            )}
          </>
        )}
        <Fact label={t("catalog")}>
          <TechnicalLabel>{catalog_version}</TechnicalLabel>
        </Fact>
        <Fact label={t("profile")}>
          <TechnicalLabel>{selection.profile}</TechnicalLabel>
        </Fact>
        <Fact label={t("include")}>
          <FilterList filter={selection.include} />
        </Fact>
        <Fact label={t("exclude")}>
          <FilterList filter={selection.exclude} />
        </Fact>
        <Fact label={`${t("scenarios")} · ${scenario_ids.length}`}>
          {scenario_ids.length ? (
            <Values items={scenario_ids} />
          ) : (
            t("reviewEmpty")
          )}
        </Fact>
        <Fact label={t("reviewGates")}>
          {gate_names.length ? (
            <Values items={gate_names} />
          ) : (
            t("reviewNoGates")
          )}
        </Fact>
        <Fact label={t("reviewTimeout")}>
          {seconds} {t("reviewSeconds")}{" "}
          <span className="text-xs text-secondary">
            ({limits.timeout_ns} {t("reviewNs")})
          </span>
        </Fact>
        <Fact label={t("reviewOutput")}>
          {limits.output_bytes} {t("reviewBytes")}
        </Fact>
      </dl>
    </Panel>
  );
}
