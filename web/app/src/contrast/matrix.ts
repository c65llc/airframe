// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The contrast matrix's view logic: rows are the declared pairs, columns
// the contexts, both in the order the core's matrix gives them. Every
// ratio, its text and the verdict are the core's (lint's own contrast
// evaluation and wording); this only places them.

import type { ContrastCell } from "@c65llc/airframe-core";

/** A context column: its mode key, the heading of its group (the non-appearance pairs) and its own label (the appearance value). */
export interface ContrastColumn {
  key: string;
  group: string;
  label: string;
}

/** The axis whose values sit side by side under each group. */
const APPEARANCE = "appearance";

function column(key: string): ContrastColumn {
  if (key === "") return { key, group: "", label: "every context" };
  const pairs = key.split("+").map((p) => {
    const i = p.indexOf(":");
    return { axis: p.slice(0, i), value: p.slice(i + 1) };
  });
  const appearance = pairs.find((p) => p.axis === APPEARANCE);
  const rest = pairs.filter((p) => p.axis !== APPEARANCE).map((p) => `${p.axis}: ${p.value}`);
  return { key, group: rest.join(", "), label: appearance?.value ?? "—" };
}

/**
 * contrastColumns is one column per distinct context, grouped so each
 * accent value's columns sit together: groups in first-seen order, and the
 * columns within a group in first-seen order.
 */
export function contrastColumns(cells: ContrastCell[]): ContrastColumn[] {
  const groups = new Map<string, ContrastColumn[]>();
  const seen = new Set<string>();
  for (const c of cells) {
    if (seen.has(c.context)) continue;
    seen.add(c.context);
    const col = column(c.context);
    let list = groups.get(col.group);
    if (!list) groups.set(col.group, (list = []));
    list.push(col);
  }
  return [...groups.values()].flat();
}

export interface ContrastRow {
  id: string;
  invariant: string;
  fg: string;
  /** The background's layers from the top down (the layer fg sits on first): one, unless bg is a stack. */
  on: string[];
  cells: Map<string, ContrastCell>;
}

/** onLayers is a cell's background from the top layer down, as lint's finding names it. */
export function onLayers(c: ContrastCell): string[] {
  return c.stack ? [...c.stack].reverse() : [c.bg];
}

/** contrastRows is one row per invariant's pair, holding its cells by context. */
export function contrastRows(cells: ContrastCell[]): ContrastRow[] {
  const rows = new Map<string, ContrastRow>();
  for (const c of cells) {
    const on = onLayers(c);
    const id = [c.invariant, c.fg, ...on].join("\u0000");
    let row = rows.get(id);
    if (!row) rows.set(id, (row = { id, invariant: c.invariant, fg: c.fg, on, cells: new Map() }));
    row.cells.set(c.context, c);
  }
  return [...rows.values()];
}

/** invariantsOf lists the invariants the matrix holds, in order. */
export function invariantsOf(cells: ContrastCell[]): string[] {
  return [...new Set(cells.map((c) => c.invariant))];
}

export interface ContrastFilter {
  failingOnly: boolean;
  /** One invariant's ID, or "" for all. */
  invariant: string;
}

/** filterContrast keeps the cells the filter asks for; rows and columns follow from what is kept. */
export function filterContrast(cells: ContrastCell[], f: ContrastFilter): ContrastCell[] {
  return cells.filter((c) => (!f.failingOnly || !c.pass) && (f.invariant === "" || c.invariant === f.invariant));
}

/** minText writes a minimum as lint does: its shortest form. */
export function minText(min: number): string {
  return String(min);
}
