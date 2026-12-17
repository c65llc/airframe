// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { jsonLanguage } from "@codemirror/lang-json";

/** Runtime kinds mirrored by the canonical component contract schema. */
export const RUNTIME_PROPERTY_TYPES = ["boolean", "string", "integer", "enum"] as const;
type RuntimePropertyType = typeof RUNTIME_PROPERTY_TYPES[number];

/** A control's snapshot; text retains an integer's exact working literal. */
export interface RuntimeDefaultField {
  name: string;
  type: RuntimePropertyType;
  default: unknown;
  text: string;
  values?: string[];
  minimum?: number;
}

function record(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

function supported(value: unknown): value is RuntimePropertyType {
  return RUNTIME_PROPERTY_TYPES.some(type => type === value);
}

function read(text: string) {
  let properties: unknown;
  // The schema editor owns incomplete JSON; controls never replace that draft.
  try { properties = JSON.parse(text); } catch { return; }
  if (!record(properties)) return;
  const ranges = new Map<string, { from: number; to: number }>();
  const object = jsonLanguage.parser.parse(text).topNode.getChild("Object");
  for (let entry = object?.firstChild; entry; entry = entry.nextSibling) {
    const key = entry.name === "Property" ? entry.getChild("PropertyName") : null;
    if (!key) continue;
    const name = JSON.parse(text.slice(key.from, key.to)) as string;
    ranges.delete(name);
    for (let member = entry.getChild("Object")?.firstChild; member; member = member.nextSibling) {
      const key = member.name === "Property" ? member.getChild("PropertyName") : null;
      const value = member.lastChild;
      if (key && value && JSON.parse(text.slice(key.from, key.to)) === "default") {
        ranges.set(name, { from: value.from, to: value.to });
      }
    }
  }
  const fields: RuntimeDefaultField[] = [];
  for (const [name, property] of Object.entries(properties)) {
    const range = ranges.get(name);
    if (!range || !record(property) || !supported(property.type)) continue;
    fields.push({
      name, type: property.type, default: property.default,
      text: typeof property.default === "string" ? property.default : text.slice(range.from, range.to),
      ...(Array.isArray(property.values) && property.values.every(value => typeof value === "string") ? { values: property.values as string[] } : {}),
      ...(typeof property.minimum === "number" ? { minimum: property.minimum } : {}),
    });
  }
  return { fields, ranges };
}

/**
 * Read supported defaults without changing incomplete or unknown schema entries.
 * @param text Runtime properties JSON from the current form draft.
 * @returns Control snapshots; incomplete/nonobject JSON has no controls.
 */
export function runtimeDefaultFields(text: string): RuntimeDefaultField[] {
  return read(text)?.fields ?? [];
}

/**
 * Replace one default literal, retaining every unrelated byte of the draft.
 * Integer text stays a string when incomplete/unsafe; canonical Preview validates
 * it before any source write. This also preserves the user's unfinished input.
 * @param text Current runtime properties JSON.
 * @param name Declared property to edit.
 * @param input Native text/select value or checkbox state.
 * @returns Updated draft, or undefined for an unavailable property/input kind.
 */
export function setRuntimeDefault(text: string, name: string, input: string | boolean): string | undefined {
  const parsed = read(text);
  const field = parsed?.fields.find(field => field.name === name);
  const range = parsed?.ranges.get(name);
  if (!field || !range) return;
  const literal = runtimeInputLiteral(field, input);
  if (literal === undefined) return;
  if (Object.is(JSON.parse(literal), field.default)) return text;
  return text.slice(0, range.from) + literal + text.slice(range.to);
}

/** Convert a native value to an exact draft literal, retaining incomplete integers.
 * @param field Current property descriptor.
 * @param input Native text/select value or checkbox state.
 * @returns JSON literal, or undefined for an incompatible input/enum member.
 */
export function runtimeInputLiteral(field: RuntimeDefaultField, input: string | boolean): string | undefined {
  if (field.type === "boolean" ? typeof input !== "boolean" : typeof input !== "string") return;
  if (field.type === "enum" && (typeof input !== "string" || !field.values?.includes(input))) return;
  let value: string | boolean | number = input;
  if (field.type === "integer" && typeof input === "string" && /^[+-]?\d+$/.test(input) && Number.isSafeInteger(Number(input))) value = Number(input);
  return Object.is(value, -0) ? "-0" : JSON.stringify(value);
}
