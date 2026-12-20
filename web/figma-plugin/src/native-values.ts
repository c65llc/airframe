// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import type { NativeModeRecord, NativeVariableRecord } from "./native-input.ts";
import { fail, validateName } from "./planning-error.ts";
import type { DesiredVariable } from "./variable-identities.ts";

type VariableType = DesiredVariable["type"];
interface NativeColor { readonly r: number; readonly g: number; readonly b: number; readonly a: number }
interface NativeEasing {
  readonly type: "CUSTOM_CUBIC_BEZIER";
  readonly easingFunctionCubicBezier: { readonly x1: number; readonly y1: number; readonly x2: number; readonly y2: number };
}

type NativeLiteral = number | string | NativeColor | NativeEasing;

/** A typed literal or a source identity to bind after native variables exist. */
export type ProjectedVariableValue =
  | { readonly kind: "literal"; readonly value: NativeLiteral }
  | { readonly kind: "alias"; readonly collection: string; readonly name: string };

/** A validated variable cell, carrying its native metadata for review. */
export interface ProjectedVariable extends Omit<NativeVariableRecord, "type" | "value"> {
  readonly type: VariableType;
  readonly value: ProjectedVariableValue;
}

/** One projected mode, retaining the original collection, mode and file. */
export interface ProjectedNativeMode extends Omit<NativeModeRecord, "variables"> {
  readonly variables: readonly ProjectedVariable[];
}

type JSONObject = Readonly<Record<string, unknown>>;

function invalid(location: string, reason: string): never {
  fail("invalid-source", `${location}: ${reason}`, "Correct the native variables export");
}

function object(value: unknown, location: string, reason: string): JSONObject {
  if (typeof value !== "object" || value === null || Array.isArray(value)) invalid(location, reason);
  return value as JSONObject;
}

const nativeTypes = {
  color: "COLOR", number: "FLOAT", dimension: "FLOAT", fontWeight: "FLOAT",
  fontFamily: "STRING", string: "STRING", duration: "TIMING", cubicBezier: "EASING",
} as const satisfies Record<string, VariableType>;
type NativeSourceType = keyof typeof nativeTypes;

function sourceType(type: string, location: string): NativeSourceType {
  if (!Object.hasOwn(nativeTypes, type)) invalid(location, `unsupported source type ${type}`);
  return type as NativeSourceType;
}

function nativeType(type: string, location: string): VariableType {
  return nativeTypes[sourceType(type, location)];
}

function finite(value: unknown, location: string): number {
  if (typeof value !== "number" || !Number.isFinite(value)) invalid(location, "value must be a finite number");
  return value;
}

function inRange(value: unknown, minimum: number, maximum: number): value is number {
  return typeof value === "number" && Number.isFinite(value) && value >= minimum && value <= maximum;
}

function hslChannel(offset: number, hue: number, saturation: number, lightness: number): number {
  const phase = (offset + hue / 30) % 12;
  const amplitude = saturation * Math.min(lightness, 1 - lightness);
  return lightness - amplitude * Math.max(-1, Math.min(phase - 3, 9 - phase, 1));
}

function color(value: unknown, location: string): NativeColor {
  const source = object(value, location, "color components must be an object");
  const channels = source["components"];
  if (!Array.isArray(channels) || channels.length !== 3) invalid(location, "color components must have three entries");
  const alpha = source["alpha"] === undefined ? 1 : source["alpha"];
  if (!inRange(alpha, 0, 1)) invalid(location, "color alpha must be between zero and one");
  const [first, second, third] = channels as unknown[];
  if (source["colorSpace"] === "srgb") {
    if (!inRange(first, 0, 1) || !inRange(second, 0, 1) || !inRange(third, 0, 1)) invalid(location, "sRGB color channels must be between zero and one");
    return { r: first, g: second, b: third, a: alpha };
  }
  if (source["colorSpace"] !== "hsl") invalid(location, "unsupported native color space; use sRGB or HSL");
  const hue = first === "none" && second === 0 ? 0 : first;
  if (!inRange(hue, 0, 360) || hue === 360 || !inRange(second, 0, 100) || !inRange(third, 0, 100)) invalid(location, "HSL channels require hue below 360, saturation and lightness from zero to 100");
  return { r: hslChannel(0, hue, second / 100, third / 100), g: hslChannel(8, hue, second / 100, third / 100), b: hslChannel(4, hue, second / 100, third / 100), a: alpha };
}

function unit(value: unknown, type: "dimension" | "duration", location: string, remBase: number): number {
  const source = object(value, location, "expected a unit object containing value and unit");
  if (Object.keys(source).length !== 2 || !Object.hasOwn(source, "value") || !Object.hasOwn(source, "unit")) invalid(location, "expected a unit object containing value and unit");
  const number = finite(source["value"], location);
  const name = source["unit"];
  let converted: number;
  if (type === "dimension") {
    if (name !== "px" && name !== "rem") invalid(location, "dimension units must be px or rem");
    converted = name === "rem" ? number * remBase : number;
  } else {
    if (name !== "s" && name !== "ms") invalid(location, "duration units must be s or ms");
    converted = name === "ms" ? number / 1000 : number;
  }
  if (!Number.isFinite(converted) || (number !== 0 && converted === 0)) invalid(location, "converted value exceeds the finite representable range");
  return converted;
}

function easing(value: unknown, location: string): NativeEasing {
  if (!Array.isArray(value) || value.length !== 4) invalid(location, "cubicBezier needs four coordinates");
  const [x1, y1, x2, y2] = (value as unknown[]).map(coordinate => finite(coordinate, location)) as [number, number, number, number];
  if (!inRange(x1, 0, 1) || !inRange(x2, 0, 1)) invalid(location, "cubicBezier x coordinates must be between zero and one");
  return { type: "CUSTOM_CUBIC_BEZIER", easingFunctionCubicBezier: { x1, y1, x2, y2 } };
}

function literal(record: NativeVariableRecord, location: string, remBase: number): NativeLiteral {
  const value = record.value;
  const type = sourceType(record.type, location);
  switch (type) {
    case "color": return color(value, location);
    case "dimension": case "duration": return unit(value, type, location, remBase);
    case "number": return finite(value, location);
    case "fontWeight": {
      const weight = finite(value, location);
      if (!inRange(weight, 1, 1000)) invalid(location, "fontWeight must be between one and 1000");
      return weight;
    }
    case "fontFamily":
      if (typeof value !== "string" || value.trim() === "") invalid(location, "fontFamily requires a single nonempty name");
      return value;
    case "string":
      if (typeof value !== "string") invalid(location, "native string requires a string value");
      return value;
    case "cubicBezier": return easing(value, location);
  }
}

interface CollectionIndex {
  readonly modes: Set<string>;
  readonly variables: Map<string, VariableType>;
  readonly paths: Map<string, string[]>;
}

function inventory(modes: readonly NativeModeRecord[]): Map<string, CollectionIndex> {
  const collections = new Map<string, CollectionIndex>();
  for (const mode of modes) {
    const variables = new Map<string, VariableType>();
    const paths = new Map<string, string[]>();
    for (const variable of mode.variables) {
      const location = `${mode.path}:${variable.name}`;
      if (variables.has(variable.name)) invalid(location, "repeated variable");
      variables.set(variable.name, nativeType(variable.type, location));
      const dotted = variable.name.replaceAll("/", ".");
      const names = paths.get(dotted);
      if (names) names.push(variable.name);
      else paths.set(dotted, [variable.name]);
    }
    const existing = collections.get(mode.collection);
    if (!existing) {
      collections.set(mode.collection, { modes: new Set([mode.mode]), variables, paths });
      continue;
    }
    if (existing.modes.has(mode.mode)) invalid(mode.path, "repeated mode");
    if (existing.variables.size !== variables.size) invalid(mode.path, "mode inventory differs from the collection's other modes");
    for (const [name, type] of variables) {
      const previous = existing.variables.get(name);
      if (!previous) invalid(mode.path, `mode inventory differs at ${name}`);
      if (previous !== type) invalid(mode.path, `variable type changes across modes at ${name}`);
    }
    existing.modes.add(mode.mode);
  }
  return collections;
}

function alias(record: NativeVariableRecord, location: string, collection: string, collections: Map<string, CollectionIndex>, remBase: number): ProjectedVariableValue {
  const aliasData = record.metadata["com.figma.aliasData"];
  const value = record.value;
  const reference = typeof value === "string" && value.startsWith("{") && value.endsWith("}");
  let targetCollection = collection;
  let targetName: string;
  if (aliasData !== undefined) {
    if (reference) invalid(location, "two alias representations; preserve the explicit target and a literal fallback");
    const target = object(aliasData, location, "alias data must be an object naming its target");
    const name = target["targetVariableName"];
    const owner = target["targetVariableSetName"];
    if (typeof name !== "string" || typeof owner !== "string" || !name.trim() || !owner.trim()) invalid(location, "alias data must name the target variable and collection");
    validateName(name, `${location} alias target`);
    validateName(owner, `${location} alias collection`);
    // The resolved fallback is not an identity. Validate its shape, then
    // preserve only the explicit target to be resolved against local IDs.
    literal(record, location, remBase);
    targetCollection = owner;
    targetName = name;
  } else if (reference) {
    const path = value.slice(1, -1);
    if (path.split(".").some(segment => !segment.trim() || /[{}/]/.test(segment))) invalid(location, "invalid alias path");
    const matches = collections.get(collection)?.paths.get(path);
    if (!matches) invalid(location, "alias target is missing");
    if (matches.length !== 1) invalid(location, "ambiguous alias path; use distinct variable names");
    [targetName] = matches as [string];
  } else {
    return { kind: "literal", value: literal(record, location, remBase) };
  }
  const targetType = collections.get(targetCollection)?.variables.get(targetName);
  if (!targetType) invalid(location, "alias target is missing from the source collections");
  if (targetType !== nativeType(record.type, location)) invalid(location, "alias type differs from its target's Figma type");
  return { kind: "alias", collection: targetCollection, name: targetName };
}

/**
 * Project native mode-file values without using the Figma API or editing inputs.
 * Resolve aliases by collection and name, and preserve metadata for the next
 * identity, metadata and operation planning steps. Mode inventories must agree.
 * @param modes Flattened native mode documents returned by readNativeModes.
 * @param remBase Positive pixels per rem (defaults to 16).
 * @returns Typed variable cells in original file and variable order.
 * @throws {FigmaPlanningError} Invalid value, inconsistent mode, or missing or ambiguous alias.
 */
export function projectNativeValues(modes: readonly NativeModeRecord[], remBase = 16): readonly ProjectedNativeMode[] {
  if (!Number.isFinite(remBase) || remBase <= 0) invalid("Native input", "rem base must be finite and positive");
  const collections = inventory(modes);
  return modes.map(mode => ({
    ...mode,
    variables: mode.variables.map(record => {
      const location = `${mode.path}:${record.name}`;
      return { ...record, type: nativeType(record.type, location), value: alias(record, location, mode.collection, collections, remBase) };
    }),
  }));
}
