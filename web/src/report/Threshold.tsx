import { useTranslation } from "react-i18next";
import type { Wire } from "../shared/api/validate";

export function Threshold({
  threshold,
  minimum,
}: {
  threshold: NonNullable<Wire["ReportV2"]["threshold"]>;
  minimum: string | undefined;
}) {
  const { t } = useTranslation();
  const { reason, confirmed } = threshold;
  return (
    <p className="basis-full">
      {t("minimumPrevention")} {minimum}% ·{" "}
      {t(confirmed ? "thresholdYes" : "thresholdNo")}
      {!confirmed && (
        <>
          {" "}
          ·{" "}
          {["state", "no_results", "incomplete", "below"].includes(reason)
            ? t(`threshold_${reason}`)
            : reason}
        </>
      )}
    </p>
  );
}
