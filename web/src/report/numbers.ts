import { secondsFromNanoseconds } from "../shared/i18n/duration";

// Structured cloning preserves the link between each record and its
// numeric annotations. Weak keys release them with the report.
export type ExactValues = Partial<
  Record<"timeout" | "output_bytes" | "duration", string>
> & { interiorRate?: boolean };
export const exactValues = new WeakMap<object, ExactValues>();

export function durationText(
  value: { duration: number },
  locale: string,
  unit: string,
) {
  const raw = exactValues.get(value)?.duration;
  if (raw) return `${secondsFromNanoseconds(raw, locale)} ${unit}`;
  return new Intl.NumberFormat(locale, {
    style: "unit",
    unit: "second",
    maximumFractionDigits: 9,
  }).format(value.duration / 1e9);
}
