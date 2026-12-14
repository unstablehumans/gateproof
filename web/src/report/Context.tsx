import { ChevronDown, Settings2 } from "lucide-react";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import type { Wire } from "../shared/api/validate";
import { secondsFromNanoseconds } from "../shared/i18n/duration";
import { Button } from "../shared/ui/Button";
import { TechnicalLabel } from "../shared/ui/Status";

// Local CLI limits are signed 64-bit integers. Retain their original
// decimal strings when the browser cannot represent them exactly.
export const exactLimits = new WeakMap<
  object,
  Partial<Record<"timeout" | "output_bytes", string>>
>();

function Facts({ items }: { items: [string, string | number][] }) {
  const { t } = useTranslation();
  return (
    <dl className="grid gap-x-5 gap-y-3 sm:grid-cols-3 lg:grid-cols-4">
      {items.map(([label, value]) => (
        <div key={label}>
          <dt>{label}</dt>
          <dd>
            <TechnicalLabel>{String(value) || t("absent")}</TechnicalLabel>
          </dd>
        </div>
      ))}
    </dl>
  );
}

export function Context({ report }: { report: Wire["ReportV2"] }) {
  const { t, i18n } = useTranslation();
  const [expanded, setExpanded] = useState(false);
  const id = useId();
  const { environment, project, selection: s } = report;
  const filters = (f: Wire["ReportFilter"]) =>
    [
      f.ids.length && `ID · ${f.ids.join(", ")}`,
      f.categories.length && `${t("category")} · ${f.categories.join(", ")}`,
    ]
      .filter(Boolean)
      .join(" / ") || t("noFilter");
  const timeout = (settings: { timeout: number }) =>
    `${secondsFromNanoseconds(exactLimits.get(settings)?.timeout ?? settings.timeout, i18n.language)} ${t("reviewSeconds")}`;
  return (
    <section
      aria-label={t("executionContext")}
      className="col-span-full rounded-md border border-line bg-panel p-4"
    >
      <h2>
        <Settings2 aria-hidden />
        {t("executionContext")}
      </h2>
      <Facts
        items={[
          [t("projectName"), project.name],
          [t("reportSource"), project.kind],
          [
            t("runtime"),
            [environment.mode, environment.os, environment.arch].join(" · "),
          ],
          [t("reportLimits"), report.limitations.join(" · ")],
        ]}
      />
      <Button
        aria-expanded={expanded}
        aria-controls={id}
        className="mt-4 h-auto! min-h-8 gap-2 border border-control px-3 py-1"
        onClick={() => setExpanded(!expanded)}
      >
        {t("effectiveSettings")}
        <ChevronDown
          aria-hidden
          size={15}
          className={expanded ? "rotate-180" : ""}
        />
      </Button>
      <section id={id} aria-label={t("effectiveSettings")} hidden={!expanded}>
        {expanded && (
          <div className="mt-4 grid gap-4 border-t border-line pt-4">
            <Facts
              items={[
                [t("reviewTimeout"), timeout(s)],
                [
                  t("outputBytes"),
                  exactLimits.get(s)?.output_bytes ?? s.output_bytes,
                ],
                [t("reportLocale"), s.locale],
                [t("reportFormat"), s.format],
                [t("include"), filters(s.include)],
                [t("exclude"), filters(s.exclude)],
              ]}
            />
            <h3 className="font-semibold">{t("reviewGates")}</h3>
            {s.gates.length ? (
              <ol className="grid gap-3">
                {Array.from(s.gates.entries(), ([position, g]) => (
                  <li key={position} className="rounded-md bg-canvas p-3">
                    <Facts
                      items={[
                        [t("gate"), g.name],
                        [t("reportExecutable"), g.executable],
                        [t("path"), g.scope],
                        [t("gateAdapter"), g.adapter],
                        [t("findingStream"), g.findings],
                        [t("gateTimeout"), timeout(g)],
                        [t("successCodes"), g.success.join(", ")],
                        [t("blockingCodes"), g.blocking.join(", ")],
                      ]}
                    />
                  </li>
                ))}
              </ol>
            ) : (
              <p>{t("absent")}</p>
            )}
            <h3 className="font-semibold">{t("selectedInventory")}</h3>
            {s.inventory.length ? (
              <ol
                aria-label={t("selectedInventory")}
                className="divide-y divide-line"
              >
                {Array.from(s.inventory.entries(), ([position, item]) => (
                  <li
                    key={position}
                    className="flex flex-wrap gap-x-4 gap-y-1 py-2"
                  >
                    <TechnicalLabel>
                      {[item.id, item.version].join(" · ")}
                    </TechnicalLabel>
                    <TechnicalLabel>
                      {[item.category, item.severity].join(" · ")}
                    </TechnicalLabel>
                    <span>
                      {t("applies")}{" "}
                      <TechnicalLabel>{item.applicability}</TechnicalLabel>
                    </span>
                    {item.reason && (
                      <TechnicalLabel>{item.reason}</TechnicalLabel>
                    )}
                  </li>
                ))}
              </ol>
            ) : (
              <p>{t("absent")}</p>
            )}
          </div>
        )}
      </section>
    </section>
  );
}
