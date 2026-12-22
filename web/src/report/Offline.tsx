import { Validator } from "@cfworker/json-schema";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Brand } from "../app/Brand";
import { LanguageProvider, Preferences } from "../app/Preferences";
import { decodeDocument } from "../import/document";
import { validPeak, type Wire } from "../shared/api/validate";
import validation from "../shared/api/validation.json" with { type: "json" };
import { saveJSON } from "./download";
import { exactValues } from "./numbers";
import { ReportView } from "./Overview";
import { Threshold } from "./Threshold";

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
    // Generated reports already fit the Go document limit. Keep the extra
    // value count restriction specific to user-selected files.
    const { report, exact } = decodeDocument(data, data.length);
    if (valid(report) && validPeak(report)) {
      // Only CLI limits need exact overrides here. Render durations and
      // rates like the hosted report for the same schema 2 document.
      for (const [object, { timeout, output_bytes }] of exact) {
        if (timeout || output_bytes)
          exactValues.set(object, {
            ...(timeout && { timeout }),
            ...(output_bytes && { output_bytes }),
          });
      }
      return report;
    }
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
              <Threshold
                threshold={report.threshold}
                minimum={/"minimum_percent"\s*:\s*([0-9.]+)/.exec(data)?.[1]}
              />
            )}
          </ReportView>
        ) : (
          <h1>{t("failure")}</h1>
        )}
      </main>
    </>
  );
}
