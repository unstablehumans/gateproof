import { useState } from "react";
import { useTranslation } from "react-i18next";
import type { Wire } from "../api/validate";

const categories = [
  ["acquisition_bytes", "diskAcquisition"],
  ["snapshot_bytes", "diskSnapshot"],
  ["workspace_bytes", "diskWorkspace"],
  ["dependency_cache_bytes", "diskDependency"],
  ["build_cache_bytes", "diskBuild"],
  ["temporary_bytes", "diskTemporary"],
  ["other_bytes", "diskOther"],
] as const;
export function ResourceUsage({
  usage,
  live = false,
}: {
  usage: Wire["UsagePeaks"] | Wire["UsageSnapshot"] | undefined;
  live?: boolean;
}) {
  const { t, i18n } = useTranslation();
  const format = new Intl.NumberFormat(i18n.language, {
    maximumFractionDigits: 2,
  });
  const [expanded, setExpanded] = useState(false);
  const details =
    usage &&
    ("revision" in usage
      ? usage.disk.current_breakdown
      : usage.disk.peak_breakdown);
  function bytes(value?: number) {
    if (value === undefined) return t("usageMissing");
    const [divisor, unit] =
      value >= 2 ** 30
        ? ([2 ** 30, t("usageGiB")] as const)
        : value >= 2 ** 20
          ? ([2 ** 20, t("usageMiB")] as const)
          : ([1, t("usageB")] as const);
    return (
      <span title={`${value} ${t("usageB")}`}>
        {format.format(value / divisor)} {unit}
      </span>
    );
  }
  return (
    <>
      <h2 className="mb-3">{t(live ? "usageTitle" : "usagePeaks")}</h2>
      <div className="grid gap-3 sm:grid-cols-2 tabular-nums">
        {(["memory", "disk"] as const).map((key) => {
          const metric: Wire["UsageReading"] | undefined = usage?.[key];
          return (
            <div key={key} className="min-w-0">
              <h3 className="font-semibold">
                {t(key === "memory" ? "usageMemory" : "usageDisk")}
              </h3>
              <dl>
                {live && (
                  <div className="flex flex-wrap justify-between gap-x-3">
                    <dt className="text-secondary">{t("usageCurrent")}</dt>
                    <dd>{bytes(metric?.current_bytes)}</dd>
                  </div>
                )}
                <div className="flex flex-wrap justify-between gap-x-3">
                  <dt className={live ? "text-secondary" : "sr-only"}>
                    {t("usagePeak")}
                  </dt>
                  <dd className="font-semibold">{bytes(metric?.peak_bytes)}</dd>
                </div>
              </dl>
              {metric?.coverage === "partial" && (
                <p className="text-xs text-attention">{t("usagePartial")}</p>
              )}
              {key === "disk" && (
                <details
                  className="mt-2 text-sm"
                  onToggle={(event) => setExpanded(event.currentTarget.open)}
                >
                  <summary className="cursor-pointer py-1 font-semibold text-accent">
                    {t(live ? "diskCurrent" : "diskPeak")}
                  </summary>
                  {expanded &&
                    (details ? (
                      <>
                        <dl className="my-2 space-y-1">
                          {categories.map(([field, label]) => (
                            <div
                              key={field}
                              className="grid grid-cols-[minmax(0,1fr)_auto] items-start gap-x-2"
                            >
                              <dt className="wrap-anywhere">{t(label)}</dt>
                              <dd className="whitespace-nowrap tracking-tight">
                                {format.format(details[field])} {t("usageB")}
                              </dd>
                            </div>
                          ))}
                        </dl>
                        <p className="text-secondary">
                          {!live && t("diskFirst")} {t("diskNote")}
                        </p>
                      </>
                    ) : (
                      <p>{t("diskNone")}</p>
                    ))}
                </details>
              )}
            </div>
          );
        })}
      </div>
      <p className="mt-2 text-xs text-secondary">{t("usageNote")}</p>
    </>
  );
}
