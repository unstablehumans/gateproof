import { createContext, useContext } from "react";
import { useTranslation } from "react-i18next";
import type { Wire } from "../shared/api/validate";
import { exactValues } from "./numbers";

const rates = [
  "detection_rate",
  "prevention_rate",
  "miss_rate",
  "escape_rate",
  "coverage_rate",
] as const;
const outcomes = [
  "blocked",
  "detected",
  "missed",
  "not_applicable",
  "invalid",
  "inconclusive",
  "error",
  "timeout",
  "cancelled",
] as const;

export function percentage(rate: Wire["Rate"], locale: string) {
  if (!rate.available) return "N/A";
  const format = new Intl.NumberFormat(locale, {
    style: "percent",
    maximumFractionDigits: 2,
  });
  const interior = exactValues.get(rate)?.interiorRate;
  if ((rate.value > 0 || interior) && rate.value < 0.0001)
    return `<${format.format(0.0001)}`;
  if (rate.value > 0.9999 && (rate.value < 1 || interior))
    return `>${format.format(0.9999)}`;
  return format.format(rate.value);
}

export const ShowPartialCounts = createContext(false);

export function Metrics({ metrics }: { metrics: Wire["Metrics"] }) {
  const { t, i18n } = useTranslation();
  const showPartial = useContext(ShowPartialCounts);
  return (
    <>
      <dl className="rate-grid">
        {rates.map((key) => {
          const rate = metrics[key];
          return (
            <div key={key}>
              <dt>{t(key)}</dt>
              <dd>{percentage(rate, i18n.language)}</dd>
              {rate.available && (
                <div
                  aria-hidden="true"
                  className="mt-1 h-1 overflow-hidden rounded-sm bg-line"
                >
                  <div
                    className="h-full bg-accent"
                    style={{ width: `${rate.value * 100}%` }}
                  />
                </div>
              )}
            </div>
          );
        })}
      </dl>
      <dl className="mt-4 flex flex-wrap gap-x-5 gap-y-1">
        {showPartial &&
          "partial" in metrics &&
          typeof metrics.partial === "number" && (
            <div>
              <dt>{t("partialCount")}</dt>
              <dd>{metrics.partial}</dd>
            </div>
          )}
        {(["evaluated", "applicable"] as const).map((key) => (
          <div key={key} className="flex items-center gap-2">
            <dt className="text-secondary">{t(key)}</dt>
            <dd className="font-semibold">{metrics[key]}</dd>
          </div>
        ))}
      </dl>
      <dl className="outcomes">
        {outcomes.map((key) => (
          <div key={key}>
            <dt>{key.toUpperCase()}</dt>
            <dd>{metrics[key]}</dd>
          </div>
        ))}
      </dl>
    </>
  );
}
