export function secondsFromNanoseconds(value: number | string, locale: string) {
  // A floating-point division can round away a nanosecond near the v1 limit.
  const digits = String(value).padStart(10, "0");
  const whole = Number(digits.slice(0, -9)).toLocaleString(locale);
  const fraction = digits.slice(-9).replace(/0+$/, "");
  const separator = locale === "ru" ? "," : ".";
  return fraction ? `${whole}${separator}${fraction}` : whole;
}
