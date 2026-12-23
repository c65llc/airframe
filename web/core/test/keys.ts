// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Every field of the result types in src/types.ts, as data, for the Go to
// TypeScript drift test in core.test.ts (ported from Starboard's). Each
// list is a Record over the type's keys, so tsc fails when a field is added
// to or removed from a type without this file; the test fails when Go
// marshals a field the type lacks.

import type {
  AdapterOpener,
  BuildResult,
  CanReadResult,
  Completion,
  Component,
  ComponentToken,
  ComponentsResult,
  ConsumerFile,
  ContrastCell,
  Diagnostic,
  DiffChanged,
  DiffRename,
  DiffReport,
  DiffToken,
  DiffValue,
  EditResult,
  FormatResult,
  GamutResult,
  GamutRow,
  Hit,
  LintDelta,
  LintReport,
  Literal,
  Ref,
  Ruling,
  ScopeResult,
  ShownToken,
  ShownValue,
  UsageAlias,
  UsageRef,
  Usages,
  EmitName,
  ValuesAxis,
  ValuesResult,
  ValuesToken,
  ComponentVariant,
  TriggersResult,
  WrapperOpener,
} from "../src/types.ts";

/** fields lists T's keys; `true` marks a field Go always sends, `false` one it may omit (omitempty). */
type Fields<T> = Record<keyof T, boolean>;

export const LINT: Fields<LintReport> = { version: true, errors: true, warnings: true };

export const DIAGNOSTIC: Fields<Diagnostic> = {
  rule: true,
  severity: true,
  file: true,
  path: true,
  line: false,
  col: false,
  message: true,
  fix: false,
  docs: false,
  component: false,
  token: false,
  literal: false,
};

export const FORMAT: Fields<FormatResult> = { files: true, errors: false };

export const BUILD: Fields<BuildResult> = { files: true, diagnostics: true };

/** A shown token, with the recordVersion show adds. */
export const SHOWN_TOKEN: Fields<ShownToken & { recordVersion: string }> = {
  name: true,
  tier: true,
  component: true,
  type: true,
  description: true,
  layer: false,
  values: true,
  recordVersion: true,
};

export const SHOWN_VALUE: Fields<ShownValue> = { key: true, value: true, chain: true, resolved: false, problem: false };

export const COMPONENT: Fields<Component> = {
  file: false,
  inherited: false,
  contractInheritedFrom: false,
  contractIsOverride: false,
  contract: false,
  id: true,
  noun: true,
  description: true,
  figma: false,
  storybook: false,
  ruling: true,
  rulings: true,
  variants: true,
  variantsInheritedFrom: false,
  variantsIsOverride: false,
  variantDefinitions: false,
  shared: true,
  hostedBy: true,
  hosts: true,
  tokens: true,
  owners: true,
  implementations: true,
  consumers: true,
};

export const COMPONENTS: Fields<ComponentsResult> = { platforms: true, components: true };

export const RULING: Fields<Ruling> = { ref: true, status: true, supersededBy: false, noun: false, nearest: false };

export const COMPONENT_TOKEN: Fields<ComponentToken> = { name: true, tier: true };

export const VARIANT: Fields<ComponentVariant> = { id: true, description: true, tokens: true };

export const CONSUMER_FILE: Fields<ConsumerFile> = { file: true, references: true };

export const HIT: Fields<Hit> = {
  name: true,
  tier: true,
  type: true,
  value: true,
  description: true,
  score: true,
  why: false,
};

export const USAGES: Fields<Usages> = { name: true, tier: true, component: true, references: true, aliasedBy: true, impact: false };

export const USAGE_REF: Fields<UsageRef> = {
  platform: true,
  file: true,
  line: true,
  col: true,
  raw: true,
  via: true,
  owner: false,
  shared: false,
};

export const USAGE_ALIAS: Fields<UsageAlias> = { name: true, key: true, part: false, file: true, line: true };

export const CAN_READ: Fields<CanReadResult> = { allowed: true, why: true };

export const CONTRAST_CELL: Fields<ContrastCell> = {
  invariant: true,
  fg: true,
  bg: true,
  stack: false,
  composite: false,
  context: true,
  ratio: true,
  ratioText: true,
  min: true,
  pass: true,
  problem: false,
  reads: false,
  repair: false,
};

export const DIFF: Fields<DiffReport> = {
  version: true,
  from: true,
  to: true,
  added: true,
  removed: true,
  renamed: true,
  changed: true,
};

export const DIFF_TOKEN: Fields<DiffToken> = { name: true, type: true, tier: false, component: false, value: true };

export const DIFF_VALUE: Fields<DiffValue> = { value: false, hex: false, error: false };

export const DIFF_RENAME: Fields<DiffRename> = { from: true, to: true };

export const DIFF_CHANGED: Fields<DiffChanged> = { name: true, changes: true, propagatedFrom: false };

export const SCOPE: Fields<ScopeResult> = { content: true, walk: true, named: true, read: true, present: true, outputs: true };

export const VALUES: Fields<ValuesResult> = { axes: true, sheets: true, tokens: true, usageCounts: false, usageError: false };

export const VALUES_AXIS: Fields<ValuesAxis> = {
  requiresLocalDefinition: false,
  inheritedFrom: false,
  isOverride: false,
  definition: false,
  explicitBase: false,
  name: true,
  values: true,
  base: false,
  binding: true,
  group: false,
  fanOut: false,
};

export const VALUES_TOKEN: Fields<ValuesToken> = {
  name: true,
  path: true,
  tier: true,
  component: true,
  type: true,
  description: true,
  retired: true,
  layer: false,
  file: true,
  line: true,
  set: true,
  varies: true,
  values: true,
  origins: false,
  names: true,
  readable: false,
  springs: false,
};

export const REF: Fields<Ref> = { line: true, col: true, endCol: true, raw: true, token: true, via: true, platform: true };

export const COMPLETION: Fields<Completion> = {
  token: true,
  spelling: true,
  stems: true,
  via: true,
  tier: true,
  type: true,
  description: true,
  value: true,
  hex: false,
};

export const TRIGGERS: Fields<TriggersResult> = { adapters: true, wrapper: true };

export const ADAPTER_OPENER: Fields<AdapterOpener> = { adapter: true, extensions: true, opens: true, triggers: true };

export const WRAPPER_OPENER: Fields<WrapperOpener> = { opens: true, triggers: true };

export const LITERAL: Fields<Literal> = { token: true, spelling: true, tier: true, value: true, hex: false, readable: true };

export const EMIT_NAME: Fields<EmitName> = { platform: true, format: true, key: true, name: true };

export const EDIT: Fields<EditResult> = {
  files: true,
  generated: true,
  diffs: true,
  lint: true,
  lintDelta: true,
  refused: false,
};

export const GAMUT: Fields<GamutResult> = { oklch: true, hex: true, value: true, inSRGB: true, inP3: true, platforms: true };

export const GAMUT_ROW: Fields<GamutRow> = { platform: true, format: true, gamut: true, written: true, clipped: true, deltaE: false };

export const LINT_DELTA: Fields<LintDelta> = { added: true, removed: true };

/**
 * keysMatch reports how value's keys differ from fields: the keys Go sent
 * that the type lacks, and the always-sent keys missing. Both empty is a match.
 */
export function keysMatch(value: object, fields: Record<string, boolean>): { unknown: string[]; missing: string[] } {
  const got = Object.keys(value);
  return {
    unknown: got.filter((k) => !(k in fields)).sort(),
    missing: Object.keys(fields)
      .filter((k) => fields[k] && !got.includes(k))
      .sort(),
  };
}
