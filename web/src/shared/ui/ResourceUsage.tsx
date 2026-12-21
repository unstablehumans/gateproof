import { useTranslation } from "react-i18next";
import type { Wire } from "../api/validate";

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
            </div>
          );
        })}
      </div>
      <p className="mt-2 text-xs text-secondary">{t("usageNote")}</p>
    </>
  );
}
