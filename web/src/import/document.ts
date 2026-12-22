import type { ExactValues } from "../report/numbers";

export const byteLimit = 64 * 1024 * 1024;

// Inspect keys and numbers before ordinary JSON decoding can collapse
// duplicate names or round a token into the permitted range.
export class DocumentError extends Error {
  constructor(
    readonly code: "importSyntax" | "importInvalid" | "importComplex",
  ) {
    super(code);
  }
}

export function requireValid(ok: unknown): asserts ok {
  if (!ok) throw new DocumentError("importInvalid");
}

// Shift the decimal point by the exponent without constructing powers of ten.
function ratePosition(raw: string) {
  const [mantissa = "", exponent = "0"] = raw.split(/[eE]/);
  const digits = mantissa.replace("-", "").replace(".", "");
  const first = digits.search(/[1-9]/);
  if (first < 0) return "zero";
  requireValid(!raw.startsWith("-"));
  const point = mantissa.includes(".") ? mantissa.indexOf(".") : digits.length;
  const places = point + Number(exponent) - first;
  if (places <= 0) return "interior";
  requireValid(
    places === 1 &&
      digits[first] === "1" &&
      !/[1-9]/.test(digits.slice(first + 1)),
  );
  return "one";
}

export function decodeDocument(text: string, maxValues = 250000) {
  const exact = new Map<object, ExactValues>();
  let minimum: string | undefined;
  let nonzeroPlaceholder = false;
  let offset = 0;
  let values = 0;
  const whitespace = /[\t\n\r ]*/y;
  const scalar = /true|false|null|-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?/y;
  const quote = /["\\]/g;

  function syntax(): never {
    throw new DocumentError("importSyntax");
  }
  function space() {
    whitespace.lastIndex = offset;
    whitespace.test(text);
    offset = whitespace.lastIndex;
  }
  function take(char: string) {
    space();
    if (text[offset] !== char) return false;
    offset++;
    return true;
  }
  function string(): string {
    const start = offset;
    if (text[offset++] !== '"') return syntax();
    quote.lastIndex = offset;
    while (quote.test(text)) {
      if (text[quote.lastIndex - 1] === '"') {
        offset = quote.lastIndex;
        return JSON.parse(text.slice(start, offset));
      }
      quote.lastIndex++;
    }
    return syntax();
  }
  function value(depth: number, parent?: object, key?: string): unknown {
    if (depth > 12 || ++values > maxValues)
      throw new DocumentError("importComplex");
    space();
    if (text[offset] === '"') return string();
    if (take("{")) {
      const record: Record<string, unknown> = Object.create(null);
      if (!take("}")) {
        do {
          space();
          const name = string();
          if (Object.hasOwn(record, name) || !take(":")) syntax();
          record[name] = value(depth + 1, record, name);
        } while (take(","));
        if (!take("}")) syntax();
      }
      if (record.available === false && "value" in record)
        nonzeroPlaceholder ||=
          record.value !== 0 || !!exact.get(record)?.interiorRate;
      return record;
    }
    if (take("[")) {
      const array: unknown[] = [];
      if (!take("]")) {
        do {
          array.push(value(depth + 1));
        } while (take(","));
        if (!take("]")) syntax();
      }
      return array;
    }
    scalar.lastIndex = offset;
    const raw = scalar.exec(text)?.[0];
    if (!raw) return syntax();
    offset = scalar.lastIndex;
    if (raw === "true" || raw === "false" || raw === "null")
      return JSON.parse(raw);
    const number = Number(raw);
    if (key === "value" && parent) {
      const position = ratePosition(raw);
      if (position === "interior" && (number === 0 || number === 1))
        exact.set(parent, { interiorRate: true });
    } else if (key === "minimum_percent") {
      requireValid(
        raw.length <= 128 &&
          /^(?:0|[1-9]\d{0,2})(?:\.\d+)?$/.test(raw) &&
          number <= 100 &&
          !/^100\.\d*[1-9]/.test(raw),
      );
      minimum = raw;
    } else {
      requireValid(/^-?\d+$/.test(raw));
      // Even a safe integer can lose a nanosecond during division.
      if (parent && key === "duration")
        exact.set(parent, { duration: number === 0 ? "0" : raw });
      if (!Number.isSafeInteger(number)) {
        requireValid(
          parent &&
            (key === "timeout" ||
              key === "output_bytes" ||
              key === "duration") &&
            number > 0 &&
            raw.length <= 19 &&
            BigInt(raw) <= 9223372036854775807n,
        );
        exact.set(parent, { ...exact.get(parent), [key]: raw });
      }
    }
    return number;
  }
  const report = value(0);
  space();
  if (offset !== text.length) syntax();
  // Web schema 1 permits an ignored placeholder for unavailable rates.
  if (
    nonzeroPlaceholder &&
    report &&
    typeof report === "object" &&
    "schema_version" in report &&
    report.schema_version === 2
  )
    throw new DocumentError("importInvalid");
  return { report, exact, minimum };
}
