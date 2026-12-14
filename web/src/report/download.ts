import type { Wire } from "../shared/api/validate";

// Both inputs are validated JSON. Array order matters, object key order does not.
export function sameDocument(left: unknown, right: unknown): boolean {
  if (left === right) return true;
  if (
    !left ||
    !right ||
    typeof left !== "object" ||
    typeof right !== "object" ||
    Array.isArray(left) !== Array.isArray(right)
  )
    return false;
  const entries = Object.entries(left);
  return (
    entries.length === Object.keys(right).length &&
    entries.every(
      ([key, value]) =>
        Object.hasOwn(right, key) &&
        sameDocument(value, Reflect.get(right, key)),
    )
  );
}

export function saveReport(report: Wire["Report"], active: () => boolean) {
  saveJSON(report.assessment_id, JSON.stringify(report), active);
}

export function saveJSON(id: string, data: string, active: () => boolean) {
  saveFile(id, "json", new Blob([data], { type: "application/json" }), active);
}
export function saveFile(
  id: string,
  format: "html" | "json",
  blob: Blob,
  active: () => boolean,
) {
  const link = document.createElement("a");
  const url = URL.createObjectURL(blob);
  try {
    link.download = `gateproof-${id}.${format}`;
    link.href = url;
    document.body.append(link);
    if (active()) link.click();
  } finally {
    link.remove();
    URL.revokeObjectURL(url);
  }
}
