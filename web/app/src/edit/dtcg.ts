// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Reading and writing a value field's text (DTCG JSON) as its parts, for
// the typed controls. The text stays the one draft: a control that cannot
// read it says so and leaves it alone, and one that writes it keeps every
// key it does not know.

/** decode is text as JSON, undefined when it is empty or not JSON yet. */
export function decode(text: string): unknown {
  try {
    return JSON.parse(text) as unknown;
  } catch {
    return undefined;
  }
}

/** aliasOf is the path text aliases ("gray.500" for "\"{gray.500}\""), or undefined. */
export function aliasOf(text: string): string | undefined {
  const value = decode(text);
  return typeof value === "string" ? /^\{([^{}]+)\}$/.exec(value)?.[1] : undefined;
}

/** aliasText is the text of an alias of path. */
export function aliasText(path: string): string {
  return JSON.stringify(`{${path}}`);
}

/** Measure is a number with its unit, as a dimension or a duration is. */
export interface Measure {
  value: number;
  unit: string;
}

/** The units each measured type takes, the usual one first. */
export const UNITS: Readonly<Record<string, readonly string[]>> = {
  dimension: ["px", "rem"],
  duration: ["ms", "s"],
};

const isRecord = (value: unknown): value is Record<string, unknown> => typeof value === "object" && value !== null && !Array.isArray(value);

/** measureOf is text as a number and unit, or undefined for anything else, such as a calculation. */
export function measureOf(text: string): Measure | undefined {
  const value = decode(text);
  return isRecord(value) && Object.keys(value).length === 2 && typeof value["value"] === "number" && typeof value["unit"] === "string"
    ? { value: value["value"], unit: value["unit"] }
    : undefined;
}

/** cssMeasure is a resolved value such as "16px" or "0.2s" as a number and unit. */
export function cssMeasure(css: string | undefined): Measure | undefined {
  const match = /^(-?\d*\.?\d+)(px|rem|ms|s)$/.exec(css ?? "");
  return match?.[1] !== undefined && match[2] !== undefined ? { value: Number(match[1]), unit: match[2] } : undefined;
}

/** Curve is a cubic Bézier's two control points: x1, y1, x2, y2. */
export type Curve = readonly [number, number, number, number];

function asCurve(value: unknown): Curve | undefined {
  return Array.isArray(value) && value.length === 4 && value.every((n) => typeof n === "number" && Number.isFinite(n))
    ? (value as unknown as Curve)
    : undefined;
}

/** curveOf is text as a curve, or undefined. */
export function curveOf(text: string): Curve | undefined {
  return asCurve(decode(text));
}

/** cssCurve is a resolved "cubic-bezier(…)" as a curve, wherever it stands in css (a transition's value holds one too). */
export function cssCurve(css: string | undefined): Curve | undefined {
  const match = /cubic-bezier\(([^)]*)\)/.exec(css ?? "");
  return match?.[1] === undefined ? undefined : asCurve(match[1].split(",").map((part) => Number(part)));
}

/** milliseconds is a duration in ms, 0 for one it cannot read. */
export function milliseconds(measure: Measure | undefined): number {
  if (!measure) return 0;
  return measure.unit === "s" ? measure.value * 1000 : measure.value;
}

/** The parts of a transition, each with the type of its value. */
export const TRANSITION_PARTS = [
  { key: "duration", label: "Duration", type: "duration" },
  { key: "delay", label: "Delay", type: "duration" },
  { key: "timingFunction", label: "Easing", type: "cubicBezier" },
] as const;

/** partsOf is a transition's text as each part's own text, or undefined for text that is not one. */
export function partsOf(text: string): Record<string, string> | undefined {
  const value = decode(text);
  if (!isRecord(value)) return undefined;
  return Object.fromEntries(TRANSITION_PARTS.map(({ key }) => [key, value[key] === undefined ? "" : JSON.stringify(value[key])]));
}

/** withPart is a transition's text with one part replaced by the value part writes. */
export function withPart(text: string, key: string, part: string): string {
  const value = decode(text);
  return JSON.stringify({ ...(isRecord(value) ? value : {}), [key]: decode(part) });
}

/** familiesOf is a font family's text as one comma-separated line, or undefined. */
export function familiesOf(text: string): string | undefined {
  const value = decode(text);
  if (typeof value === "string") return value;
  return Array.isArray(value) && value.every((name) => typeof name === "string") ? value.join(", ") : undefined;
}

/** familiesText is a comma-separated line as a font family's text: one name alone, or a list. */
export function familiesText(line: string): string {
  const names = line.split(",").map((name) => name.trim()).filter((name) => name !== "");
  return JSON.stringify(names.length === 1 ? names[0] : names);
}
