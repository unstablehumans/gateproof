import { Validator } from "@cfworker/json-schema";
import type { ExactValues } from "../report/numbers";
import type { Wire } from "../shared/api/validate";
import validation from "../shared/api/validation.json" with { type: "json" };
import {
  byteLimit,
  DocumentError,
  decodeDocument,
  requireValid,
} from "./document";
import { checkReport } from "./saved";

export type Failure =
  | DocumentError["code"]
  | "importSize"
  | "importRead"
  | "importEncoding"
  | "importVersion"
  | "importOne";
export type Result =
  | { error: Failure }
  | {
      report: Wire["Report"];
      exact: Map<object, ExactValues>;
      minimum: string | undefined;
    };

// A local identifier is display text. Only the hosted route needs a UUID.
// Wide integers have already been checked against int64 before conversion.
const schemas = structuredClone(validation.schemas);
const v2 = schemas.ReportV2.properties;
const settings = v2.selection.properties;
for (const field of [
  schemas.ReportV1.properties.duration,
  v2.duration,
  schemas.GateRun.properties.duration,
  settings.timeout,
  settings.output_bytes,
  schemas.ReportSettings.properties.timeout,
  schemas.ReportSettings.properties.output_bytes,
  schemas.GateDefinition.properties.timeout,
]) {
  field.maximum = Number(9223372036854775807n);
}
// Saved CLI reports may include an explicitly empty optional version.
schemas.GateRun.properties.version.minLength = 0;
const defs = {
  ...schemas,
  Id: { type: "string", minLength: 1 },
  Target: v2.target,
  Localized: { ...schemas.Localized, additionalProperties: false },
};
function validator(name: "ReportV1" | "ReportV2") {
  return new Validator({ $defs: defs, $ref: `#/$defs/${name}` }, "2020-12");
}
const versions = [validator("ReportV1"), validator("ReportV2")];
function valid(input: unknown, version: number): input is Wire["Report"] {
  return versions[version - 1]?.validate(input).valid === true;
}

export async function readReport(file: File): Promise<Result> {
  if (file.size > byteLimit) return { error: "importSize" };
  let bytes: ArrayBuffer;
  try {
    bytes = await file.arrayBuffer();
  } catch {
    return { error: "importRead" };
  }
  if (bytes.byteLength > byteLimit) return { error: "importSize" };
  let text: string;
  try {
    text = new TextDecoder("utf-8", { fatal: true }).decode(bytes);
  } catch {
    return { error: "importEncoding" };
  }
  try {
    const { report, exact, minimum } = decodeDocument(text);
    requireValid(
      report &&
        typeof report === "object" &&
        "schema_version" in report &&
        typeof report.schema_version === "number",
    );
    const version = report.schema_version;
    if (version !== 1 && version !== 2) return { error: "importVersion" };
    requireValid(valid(report, version));
    checkReport(report);
    return { report, exact, minimum };
  } catch (e) {
    return {
      error:
        e instanceof DocumentError
          ? e.code
          : e instanceof SyntaxError
            ? "importSyntax"
            : "importInvalid",
    };
  }
}
