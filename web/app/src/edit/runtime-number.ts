// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Compare decimal values without converting the user's mantissa to binary64.
// Equivalent spelling is fine; a changed coefficient would silently lose digits
// when the shared form serializes its numeric JSON value for Preview.
function decimalKey(value: string): string {
  const [mantissa = "", exponent = "0"] = value.toLowerCase().split("e");
  const isNegative = mantissa.startsWith("-");
  const [whole = "", fraction = ""] = mantissa.replace("-", "").split(".");
  const digits = (whole + fraction).replace(/^0+/, "");
  if (!digits) return "0";
  const coefficient = digits.replace(/0+$/, "");
  return `${isNegative ? "-" : ""}${coefficient}e${Number(exponent) - fraction.length + digits.length - coefficient.length}`;
}

/** Check that a finite JSON number retains its authored decimal value in Preview.
 * @param original Original JSON number literal, before numeric conversion.
 * @returns False for malformed, nonfinite or rounded numbers; equivalent spellings compare by value.
 */
export function runtimeNumberRoundTrips(original: string): boolean {
  if (!/^-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?$/.test(original)) return false;
  const value = Number(original);
  return Number.isFinite(value) && decimalKey(original) === decimalKey(value.toString());
}
