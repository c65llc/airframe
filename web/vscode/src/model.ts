// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// What the hover, colour, definition and completion providers read of a
// project between changes: its files, and the core's values (every token
// resolved in the hover grid's contexts) and components. Nothing here
// resolves a value: the grid only decides which contexts to ask the core
// for, as the PWA's tier browser does (web/app's layoutAxes), so a hover
// shows the same cells as the app.

import type { Component, Context, Files, ValuesAxis, ValuesToken } from "@c65llc/airframe-core";

import { defaultSelection, layoutAxes } from "../../app/src/tokens/browse.ts";

/** The hover grid: a row per value of main, a column group per extra axis, the switch axes at their base. */
export interface Grid {
  /** The row axis: appearance, or else the first column axis; null when there is none. */
  main: ValuesAxis | null;
  /** The column axes (density …): a token varying on one gets its columns. */
  extra: ValuesAxis[];
  /** The contexts values is asked for, in the order cell finds them. */
  contexts: Context[];
}

/** The key of a cell: its row value and, for an extra axis's column, "axis=value". */
function cellKey(row: string, column: string): string {
  return `${row}\u0000${column}`;
}

/**
 * gridFor lays the axes out as the tier browser does: the appearance (or
 * first runtime) axis as rows, every other runtime axis as columns, build,
 * fan-out and accent axes held at their base. Its contexts are one per row,
 * then one per row and extra-axis value.
 */
export function gridFor(axes: ValuesAxis[]): Grid & { index: Map<string, number> } {
  const layout = layoutAxes(axes);
  const base = defaultSelection(layout.switches);
  const contexts: Context[] = [];
  const index = new Map<string, number>();
  const add = (row: string, column: string, ctx: Context) => {
    index.set(cellKey(row, column), contexts.length);
    contexts.push({ ...ctx, ...base });
  };
  const rows = layout.main ? layout.main.values : [""];
  for (const r of rows) {
    const own: Context = layout.main ? { [layout.main.name]: r } : {};
    add(r, "", own);
    for (const e of layout.extra) for (const v of e.values) add(r, `${e.name}=${v}`, { ...own, [e.name]: v });
  }
  return { main: layout.main, extra: layout.extra, contexts, index };
}

/** A project as the providers read it, from one reading of its files. */
export interface Model {
  files: Files;
  grid: Grid & { index: Map<string, number> };
  tokens: Map<string, ValuesToken>;
  components: Map<string, Component>;
}

/** One row of a token's hover table: its row value and its cells, in column order. */
export interface Row {
  row: string;
  cells: { column: string; value: string; hex?: string; error?: string }[];
}

/**
 * rowsOf is token t's hover table: the grid's rows, each with the plain
 * cell when t varies on no extra axis, or else one cell per value of each
 * extra axis t varies on.
 */
export function rowsOf(model: Model, t: ValuesToken): { columns: string[]; rows: Row[] } {
  const extra = model.grid.extra.filter((e) => t.varies.includes(e.name));
  const columns = extra.length === 0 ? [""] : extra.flatMap((e) => e.values.map((v) => `${e.name}=${v}`));
  const rows = (model.grid.main ? model.grid.main.values : [""]).map((row) => ({
    row,
    cells: columns.map((column) => {
      const v = t.values[model.grid.index.get(cellKey(row, column)) ?? -1];
      return {
        column,
        value: v?.value ?? "",
        ...(v?.hex !== undefined ? { hex: v.hex } : {}),
        ...(v?.error !== undefined ? { error: v.error } : {}),
      };
    }),
  }));
  return { columns, rows };
}
