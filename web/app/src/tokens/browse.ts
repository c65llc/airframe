// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The tier browser's view logic: which axes are the table's columns and
// which the switcher sets, the contexts it asks the core to resolve, and
// how the core's rows are grouped and filtered. Nothing here resolves,
// converts or measures a value: every value shown is the core's (the
// values bridge call), and this only decides where it goes.

import type { Context, DiffValue, ValuesAxis, ValuesToken } from "@c65llc/airframe-core";

/** How the axes are laid out: main gives one column per value, each extra axis a column group, and the switcher sets the switches. */
export interface Layout {
  main: ValuesAxis | null;
  extra: ValuesAxis[];
  switches: ValuesAxis[];
}

/** A switch axis: bound at build time, fanned out over, or an accent group. Its value is chosen, not laid out side by side. */
function isSwitch(a: ValuesAxis): boolean {
  return a.binding === "build" || a.fanOut === true || a.group === "accent";
}

/**
 * layoutAxes splits the configured axes: the build, fan-out and accent
 * axes go to the switcher; the rest are columns, with the one called
 * appearance (or else the first) as the main columns and the others as
 * column groups. An axis whose values are not loaded yet is left out.
 */
export function layoutAxes(axes: ValuesAxis[]): Layout {
  const loaded = axes.filter((a) => a.values.length > 0);
  const columns = loaded.filter((a) => !isSwitch(a));
  const main = columns.find((a) => a.name === "appearance") ?? columns[0] ?? null;
  return { main, extra: columns.filter((a) => a !== main), switches: loaded.filter(isSwitch) };
}

/** A selection: the value chosen for each switch axis. */
export type Selection = Record<string, string>;

/** defaultSelection is each switch axis at its value in prev, if it still has it, or else at its base. */
export function defaultSelection(switches: ValuesAxis[], prev: Selection = {}): Selection {
  const out: Selection = {};
  for (const a of switches) {
    const kept = prev[a.name];
    out[a.name] = kept !== undefined && a.values.includes(kept) ? kept : (a.base ?? a.values[0] ?? "");
  }
  return out;
}

export function sameSelection(a: Selection, b: Selection): boolean {
  const ka = Object.keys(a);
  return ka.length === Object.keys(b).length && ka.every((k) => a[k] === b[k]);
}

/** One value column: the context the core resolves it in, under its group's heading. */
export interface Column {
  id: string;
  /** The axis whose values the group spans; "" for the single value column. */
  group: string;
  /** The column axis this column sets; "" for the single value column. */
  axis: string;
  label: string;
  context: Context;
}

/**
 * columnsFor is the table's value columns under selection: one per value
 * of the main axis, then a group per extra axis that some token varies on.
 * Each column's context sets its own axis and the switcher's; every other
 * axis is at its base, as the core reads a context that leaves it out.
 */
export function columnsFor(layout: Layout, selection: Selection, tokens: ValuesToken[], includeEmpty = false): Column[] {
  if (!layout.main) return [{ id: "value", group: "", label: "Value", axis: "", context: { ...selection } }];
  const cols: Column[] = [];
  const add = (a: ValuesAxis) => {
    for (const v of a.values) {
      cols.push({ id: `${a.name}:${v}`, group: a.name, axis: a.name, label: v, context: { [a.name]: v, ...selection } });
    }
  };
  add(layout.main);
  for (const a of layout.extra) if (includeEmpty || tokens.some((t) => t.varies.includes(a.name))) add(a);
  return cols;
}

export interface IndexedColumn {
  column: Column;
  index: number;
}

/** Preserve the core's value indexes when filtering out empty axis groups. */
export function visibleColumns(columns: Column[], rows: ValuesToken[], showEmpty: boolean): IndexedColumn[] {
  const main = columns[0]?.axis;
  const varied = new Set(rows.flatMap((token) => token.varies));
  return columns
    .map((column, index) => ({ column, index }))
    .filter(({ column }) => showEmpty || column.axis === main || varied.has(column.axis));
}

/**
 * sectionColumns is one tier section's columns: those of visibleColumns for
 * the section's own tokens and, when none of them varies on the main axis
 * either (primitives, most often), the main axis's first column alone,
 * labelled as the value every one of its values shares. Showing the
 * hidden columns keeps every column.
 */
export function sectionColumns(columns: Column[], rows: ValuesToken[], showEmpty: boolean): IndexedColumn[] {
  const shown = visibleColumns(columns, rows, showEmpty);
  const main = columns[0]?.axis;
  if (showEmpty || !main || rows.some((token) => token.varies.includes(main))) return shown;
  const mainColumns = shown.filter(({ column }) => column.axis === main);
  const first = mainColumns[0];
  if (!first || mainColumns.length < 2) return shown;
  return [
    { index: first.index, column: { ...first.column, id: `${main}:*`, label: `Every ${main}` } },
    ...shown.filter(({ column }) => column.axis !== main),
  ];
}

/** The tiers in the order the browser shows them; any other tier follows, by name, and untiered ("") comes last. */
const TIER_ORDER = ["primitive", "semantic", "component"];

function tierRank(tier: string): [number, string] {
  const i = TIER_ORDER.indexOf(tier);
  if (i >= 0) return [i, ""];
  return tier === "" ? [TIER_ORDER.length + 1, ""] : [TIER_ORDER.length, tier];
}

export interface Group {
  name: string;
  tokens: ValuesToken[];
  /** Whether the group gets a heading row: not for a lone top-level token, whose row already says the group's name. */
  heading: boolean;
}

export interface Section {
  tier: string;
  groups: Group[];
}

/** groupRows sections tokens by tier and groups each section by the token's first path segment, keeping the core's order within. */
export function groupRows(tokens: ValuesToken[]): Section[] {
  const sections = new Map<string, Map<string, ValuesToken[]>>();
  for (const t of tokens) {
    let groups = sections.get(t.tier);
    if (!groups) sections.set(t.tier, (groups = new Map()));
    const name = t.path[0] ?? t.name;
    let list = groups.get(name);
    if (!list) groups.set(name, (list = []));
    list.push(t);
  }
  return [...sections.entries()]
    .sort(([a], [b]) => {
      const [ra, na] = tierRank(a);
      const [rb, nb] = tierRank(b);
      return ra - rb || na.localeCompare(nb);
    })
    .map(([tier, groups]) => ({
      tier,
      groups: [...groups.entries()].map(([name, list]) => ({ name, tokens: list, heading: !(list.length === 1 && (list[0]?.path.length ?? 0) <= 1) })),
    }));
}

export interface Filter {
  /** find's hits, by name; null for no search. */
  hits: string[] | null;
  /** Keep only the tokens the readable-by file may read. */
  readable: boolean;
}

/** filterRows keeps the tokens the search found and, when asked, those the file may read, in the table's order; rankedRows puts found ones in the search's. */
export function filterRows(tokens: ValuesToken[], f: Filter): ValuesToken[] {
  const hits = f.hits ? new Set(f.hits) : null;
  return tokens.filter((t) => (!hits || hits.has(t.name)) && (!f.readable || t.readable?.allowed === true));
}

/** rankedRows is tokens in the order the search ranked them, best first. */
export function rankedRows(tokens: ValuesToken[], hits: readonly string[]): ValuesToken[] {
  const at = new Map(hits.map((name, i) => [name, i]));
  return [...tokens].sort((a, b) => (at.get(a.name) ?? hits.length) - (at.get(b.name) ?? hits.length));
}

export type Shown = { kind: "color"; hex: string; text: string } | { kind: "value"; text: string } | { kind: "error"; text: string };

/** describeValue is how a cell shows the core's value: a colour by its hex and OKLCH, anything else by its CSS value, a missing one by why. */
export function describeValue(v: DiffValue | undefined): Shown {
  if (!v || (v.value === undefined && v.error === undefined)) return { kind: "error", text: "no value" };
  if (v.error !== undefined) return { kind: "error", text: v.error };
  if (v.hex !== undefined) return { kind: "color", hex: v.hex, text: v.value ?? "" };
  return { kind: "value", text: v.value ?? "" };
}

/** tierTitle names a section. */
export function tierTitle(tier: string): string {
  return tier === "" ? "Untiered" : tier.charAt(0).toUpperCase() + tier.slice(1);
}
