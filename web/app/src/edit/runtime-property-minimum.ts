// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { jsonLanguage } from "@codemirror/lang-json";
import { runtimeDefaultFields } from "./runtime-property-defaults.ts";

interface Member { name: string; from: number; to: number; valueFrom: number; valueTo: number }

function integerObject(text: string, name: string) {
  if (!runtimeDefaultFields(text).some(field => field.name === name && field.type === "integer")) return;
  const root = jsonLanguage.parser.parse(text).topNode.getChild("Object");
  let owner: typeof root = null;
  for (let entry = root?.firstChild; entry; entry = entry.nextSibling) {
    const key = entry.name === "Property" ? entry.getChild("PropertyName") : null;
    if (key && JSON.parse(text.slice(key.from, key.to)) === name) owner = entry.getChild("Object");
  }
  if (!owner) return;
  const members: Member[] = [];
  for (let member = owner.firstChild; member; member = member.nextSibling) {
    const key = member.name === "Property" ? member.getChild("PropertyName") : null;
    const value = member.lastChild;
    if (key && value) members.push({ name: JSON.parse(text.slice(key.from, key.to)) as string,
      from: member.from, to: member.to, valueFrom: value.from, valueTo: value.to });
  }
  return members;
}

/** Read optional integer constraints without rounding their numeric source literals.
 * @param text The current runtime-properties JSON draft.
 * @returns Integer property names and native-input text; absent minimum is empty.
 */
export function runtimeMinimumFields(text: string): { name: string; text: string }[] {
  return runtimeDefaultFields(text).filter(field => field.type === "integer").map(field => {
    const member = integerObject(text, field.name)?.findLast(member => member.name === "minimum");
    const raw = member ? text.slice(member.valueFrom, member.valueTo) : "";
    return { name: field.name, text: raw.startsWith('"') ? JSON.parse(raw) as string : raw };
  });
}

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

/** Change one minimum while retaining unrelated draft bytes and unfinished input.
 * Empty removes the optional member. Finite JSON numbers keep their exact source
 * spelling, including fractions/exponents; incomplete/nonfinite/rounded inputs stay strings
 * so canonical Preview refuses them before any source write.
 * @param text Current runtime-properties JSON draft.
 * @param name Declared integer property identity.
 * @param input Native input text; empty removes every duplicate minimum member.
 * @returns Updated draft, or undefined for incomplete JSON/unsupported properties.
 */
export function setRuntimeMinimum(text: string, name: string, input: string): string | undefined {
  const members = integerObject(text, name);
  if (!members) return;
  if (input === "") {
    const spans: { from: number; to: number }[] = [];
    let previous: Member | undefined;
    let group: { from: number; to: number; previousEnd: number | undefined } | undefined;
    for (const member of members) {
      if (member.name === "minimum") {
        if (group) group.to = member.to;
        else group = { from: member.from, to: member.to, previousEnd: previous?.to };
      } else if (group) {
        spans.push({ from: group.from, to: member.from });
        group = undefined;
      }
      previous = member;
    }
    if (group) spans.push({ from: group.previousEnd ?? group.from, to: group.to });
    for (const span of spans.reverse()) text = text.slice(0, span.from) + text.slice(span.to);
    return text;
  }
  const isNumber = /^-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?$/.test(input) && Number.isFinite(Number(input));
  const canRoundTrip = isNumber && decimalKey(input) === decimalKey(Number(input).toString());
  const literal = canRoundTrip ? input : JSON.stringify(input);
  const member = members.findLast(member => member.name === "minimum");
  if (member) return text.slice(0, member.valueFrom) + literal + text.slice(member.valueTo);
  const last = members.at(-1);
  if (!last) return;
  return text.slice(0, last.to) + `, "minimum": ${literal}` + text.slice(last.to);
}
