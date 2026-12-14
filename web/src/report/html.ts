import template from "../../../internal/report/viewer.html?raw";
import type { Wire } from "../shared/api/validate";
import { saveFile } from "./download";

export function saveHTML(report: Wire["Report"], active: () => boolean) {
  const parts = template.split("{{REPORT}}");
  if (parts.length !== 2 || report.schema_version !== 2)
    throw Error("Invalid report template");
  // Keep data inert in the viewer's application/json script, even for </script>.
  const json = JSON.stringify(report).replaceAll("<", "\\u003c");
  const blob = new Blob([parts[0] ?? "", json, parts[1] ?? ""], {
    type: "text/html;charset=utf-8",
  });
  saveFile(report.assessment_id, "html", blob, active);
}
