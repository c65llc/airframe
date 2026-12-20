// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import type { NativeModeRecord } from "./native-input.ts";
import { projectNativeValues } from "./native-values.ts";
import type { ProjectedVariable, ProjectedVariableValue } from "./native-values.ts";
import { fail } from "./planning-error.ts";

type CodeSyntaxPlatform = "WEB" | "ANDROID" | "iOS";

export interface NativeVariableMetadata {
  readonly description: string;
  /** Absent scopes remain unset; an explicit empty list is kept for supported types. */
  readonly scopes: readonly string[] | null;
  readonly codeSyntax: Readonly<Partial<Record<CodeSyntaxPlatform, string>>>;
  readonly hiddenFromPublishing: boolean;
}

export interface NativeVariablePlan {
  readonly collection: string;
  readonly name: string;
  readonly type: ProjectedVariable["type"];
  readonly metadata: NativeVariableMetadata;
  readonly values: readonly { readonly mode: string; readonly value: ProjectedVariableValue }[];
}

const allowedScopes: Readonly<Record<ProjectedVariable["type"], readonly string[]>> = {
  FLOAT: ["ALL_SCOPES", "TEXT_CONTENT", "CORNER_RADIUS", "WIDTH_HEIGHT", "GAP", "OPACITY", "COLOR_OPACITY", "STROKE_FLOAT", "EFFECT_FLOAT", "FONT_WEIGHT", "FONT_SIZE", "LINE_HEIGHT", "LETTER_SPACING", "PARAGRAPH_SPACING", "PARAGRAPH_INDENT"],
  COLOR: ["ALL_SCOPES", "ALL_FILLS", "FRAME_FILL", "SHAPE_FILL", "TEXT_FILL", "STROKE_COLOR", "EFFECT_COLOR"],
  STRING: ["ALL_SCOPES", "TEXT_CONTENT", "FONT_FAMILY", "FONT_STYLE"],
  EASING: [],
  TIMING: [],
};

function invalid(location: string, reason: string): never {
  fail("invalid-source", `${location}: ${reason}`, "Correct the native variable export");
}

function scopesOf(variable: ProjectedVariable, location: string): string[] | null {
  const raw = variable.metadata["com.figma.scopes"];
  if (raw === undefined) return null;
  if (!Array.isArray(raw)) invalid(location, "scope array must contain Figma scope names");
  const allowed = allowedScopes[variable.type];
  const result: string[] = [];
  for (const item of raw as unknown[]) {
    if (typeof item !== "string") invalid(location, "scope name must be a string");
    // The native export and Plugin API spell stroke and numeric font weight
    // differently. STRING FONT_STYLE remains the native font-style picker.
    const scope = item === "STROKE" ? "STROKE_COLOR"
      : item === "FONT_STYLE" && variable.type === "FLOAT" ? "FONT_WEIGHT" : item;
    if (!allowed.includes(scope)) invalid(location, `scope ${scope} is not supported for Plugin API type ${variable.type}`);
    if (result.includes(scope)) invalid(location, `duplicate scope ${scope}`);
    result.push(scope);
  }
  if (result.includes("ALL_SCOPES") && result.length > 1) invalid(location, "ALL_SCOPES must appear alone");
  if (result.includes("ALL_FILLS") && result.some(scope => ["FRAME_FILL", "SHAPE_FILL", "TEXT_FILL"].includes(scope))) invalid(location, "ALL_FILLS already includes individual fill scopes");
  return allowed.length === 0 ? null : result.sort();
}

function syntaxOf(raw: unknown, location: string): Partial<Record<CodeSyntaxPlatform, string>> {
  if (raw === undefined) return {};
  if (typeof raw !== "object" || raw === null || Array.isArray(raw)) invalid(location, "code syntax must be an object");
  const syntax: Partial<Record<CodeSyntaxPlatform, string>> = {};
  const source = raw as Readonly<Record<string, unknown>>;
  for (const platform of Object.keys(source).sort()) {
    const value = source[platform];
    if (platform !== "WEB" && platform !== "ANDROID" && platform !== "iOS") invalid(location, "unsupported code syntax platform");
    if (typeof value !== "string") invalid(location, "code syntax value must be a string");
    syntax[platform] = value;
  }
  return syntax;
}

function metadataOf(variable: ProjectedVariable, location: string): NativeVariableMetadata {
  const hidden = variable.metadata["com.figma.hiddenFromPublishing"];
  if (hidden !== undefined && typeof hidden !== "boolean") invalid(location, "publishing visibility must be boolean");
  return {
    description: variable.description,
    scopes: scopesOf(variable, location),
    codeSyntax: syntaxOf(variable.metadata["com.figma.codeSyntax"], location),
    hiddenFromPublishing: hidden ?? false,
  };
}

type VariableCells = NativeVariablePlan & { values: { mode: string; value: ProjectedVariableValue }[] };

function variableKey(collection: string, name: string): string {
  return JSON.stringify([collection, name]);
}

const maxAliasContexts = 4096;
const maxAliasEvaluations = 8_000_000;

// Iterative DFS prevents an imported alias chain from exhausting the call stack.
// Gray vertices are on the current path; revisiting one identifies a cycle.
function cycleIn(edges: readonly (readonly number[])[]): number | null {
  const marks = new Uint8Array(edges.length);
  for (let start = 0; start < edges.length; start++) {
    if (marks[start] !== 0) continue;
    marks[start] = 1;
    const stack = [{ node: start, next: 0 }];
    while (stack.length > 0) {
      const frame = stack.at(-1)!;
      const targets = edges[frame.node]!;
      if (frame.next === targets.length) {
        marks[frame.node] = 2;
        stack.pop();
        continue;
      }
      const target = targets[frame.next++]!;
      if (marks[target] === 1) return target;
      if (marks[target] === 0) {
        marks[target] = 1;
        stack.push({ node: target, next: 0 });
      }
    }
  }
  return null;
}

function proveAliasGraph(variables: readonly VariableCells[]): void {
  const indices = new Map(variables.map((variable, index) => [variableKey(variable.collection, variable.name), index]));
  const targets = variables.map(variable => new Map(variable.values.map(cell => [
    cell.mode,
    cell.value.kind === "alias" ? indices.get(variableKey(cell.value.collection, cell.value.name))! : null,
  ])));
  const union = targets.map(modes => [...new Set([...modes.values()].filter((index): index is number => index !== null))]);
  if (cycleIn(union) === null) return;

  // A union cycle may mix modes that cannot be selected together. Check
  // only concrete contexts, with one independent choice per collection.
  const groups = new Map<string, readonly string[]>();
  for (const variable of variables) {
    if (!groups.has(variable.collection)) groups.set(variable.collection, variable.values.map(cell => cell.mode));
  }
  let count = 1;
  for (const modes of groups.values()) {
    count *= modes.length;
    if (count > maxAliasContexts) invalid("Native input", "alias cycle analysis exceeds 4,096 independent mode combinations");
  }
  if (count * variables.length > maxAliasEvaluations) invalid("Native input", "alias cycle analysis exceeds 8 million variable-context evaluations");
  let contexts: Map<string, string>[] = [new Map()];
  for (const [collection, modes] of groups) {
    contexts = contexts.flatMap(context => modes.map(mode => new Map(context).set(collection, mode)));
  }
  for (const context of contexts) {
    const edges = targets.map((modes, index) => {
      const target = modes.get(context.get(variables[index]!.collection)!)!;
      return target === null ? [] : [target];
    });
    const cycle = cycleIn(edges);
    if (cycle !== null) {
      const variable = variables[cycle]!;
      invalid(`${variable.collection}/${variable.name}`, "alias cycle in a selectable mode combination");
    }
  }
}

/**
 * Plan one native variable per collection and source name without editing
 * the source or accessing Figma. Project scalar and alias cells, validate
 * global metadata across modes, then prove the selectable alias graph.
 * @param modes Native source documents returned by readNativeModes.
 * @param remBase Pixels per rem used during scalar projection.
 * @returns A deterministic, complete variable inventory with per-mode cells.
 * @throws {FigmaPlanningError} Invalid or inconsistent source metadata or alias cycles.
 */
export function planNativeVariables(modes: readonly NativeModeRecord[], remBase = 16): readonly NativeVariablePlan[] {
  const inventory = new Map<string, VariableCells>();
  for (const mode of projectNativeValues(modes, remBase)) {
    for (const variable of mode.variables) {
      const location = `${mode.path}:${variable.name}`;
      const metadata = metadataOf(variable, location);
      const key = variableKey(mode.collection, variable.name);
      const cell = { mode: mode.mode, value: variable.value };
      const previous = inventory.get(key);
      if (!previous) {
        inventory.set(key, { collection: mode.collection, name: variable.name, type: variable.type, metadata, values: [cell] });
      } else {
        if (JSON.stringify(previous.metadata) !== JSON.stringify(metadata)) invalid(location, "variable metadata differs across modes");
        previous.values.push(cell);
      }
    }
  }
  const variables = [...inventory.values()];
  proveAliasGraph(variables);
  return variables;
}
