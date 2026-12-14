import { Validator } from "@cfworker/json-schema";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Brand } from "../app/Brand";
import { LanguageProvider, Preferences } from "../app/Preferences";
import type { Wire } from "../shared/api/validate";
import validation from "../shared/api/validation.json" with { type: "json" };
import { exactLimits } from "./Context";
import { saveJSON } from "./download";
import { ReportView } from "./Overview";

// Only CLI settings can exceed the transport limits of the hosted API.
const schemas = structuredClone(validation.schemas);
const settings = schemas.ReportV2.properties.selection.properties;
for (const limit of [
  settings.timeout,
  settings.output_bytes,
  schemas.GateDefinition.properties.timeout,
]) {
  limit.maximum = Number(9223372036854775807n);
}
const validator = new Validator(
  { $defs: schemas, $ref: "#/$defs/ReportV2" },
  "2020-12",
);

function valid(value: unknown): value is Wire["ReportV2"] {
  return validator.validate(value).valid;
}

function parse(data: string) {
  try {
    const report: unknown = JSON.parse(
      data,
      function (
        this: object,
        key: string,
        value: unknown,
        context?: { source?: string },
      ) {
        if (
          (key === "timeout" || key === "output_bytes") &&
          typeof value === "number" &&
          value > Number.MAX_SAFE_INTEGER
        ) {
          const raw = context?.source;
          if (
            !raw ||
            !/^\d{16,19}$/.test(raw) ||
            BigInt(raw) > 9223372036854775807n
          )
            throw Error("Invalid CLI limit");
          exactLimits.set(this, { ...exactLimits.get(this), [key]: raw });
        }
        return value;
      },
    );
    if (valid(report)) return report;
  } catch {
    // A truncated or damaged file must never fall back to a remote read.
  }
}

export function Offline({ data }: { data: string }) {
  const [report] = useState(() => parse(data));
  return (
    <LanguageProvider locale={report?.selection.locale === "ru" ? "ru" : "en"}>
      <LocalPage report={report} data={data} />
    </LanguageProvider>
  );
}

function LocalPage({
  report,
  data,
}: {
  report: Wire["ReportV2"] | undefined;
  data: string;
}) {
  const { t } = useTranslation();
  const [failed, setFailed] = useState(false);
  function download() {
    if (!report) return;
    try {
      saveJSON(report.assessment_id, data, () => true);
      setFailed(false);
    } catch {
      setFailed(true);
    }
  }
  return (
    <>
      <header className="border-b border-line bg-panel">
        <a href="#main" className="skip">
          {t("skip")}
        </a>
        <div className="shell flex flex-wrap items-center justify-between gap-x-3">
          <Brand />
          <Preferences persist={false} />
        </div>
      </header>
      <main id="main" className="shell" tabIndex={-1}>
        {report ? (
          <ReportView
            result={report}
            download={download}
            feedback={failed ? "downloadFailure" : undefined}
          >
            <span className="text-xs text-secondary sm:ml-auto">
              {t("localReport")}
            </span>
            {report.threshold && (
              <Threshold threshold={report.threshold} data={data} />
            )}
          </ReportView>
        ) : (
          <h1>{t("failure")}</h1>
        )}
      </main>
    </>
  );
}

function Threshold({
  threshold,
  data,
}: {
  threshold: NonNullable<Wire["ReportV2"]["threshold"]>;
  data: string;
}) {
  const { t } = useTranslation();
  // The public encoder emits this numeric field once. Preserve all decimal
  // places even when the displayed rate or a JS number would round it.
  const minimum = /"minimum_percent"\s*:\s*([0-9.]+)/.exec(data)?.[1];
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
