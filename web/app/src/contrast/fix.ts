// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Which failing contrast check a Fix link asked to repair. The link goes to
// the foreground token's inspector, whose route names only the token, so the
// check rides alongside in a signal: without it, every Fix link for one token
// would open the same (first) repair, in a mode the person did not pick.

import { signal } from "@preact/signals";
import type { ContrastCell } from "@c65llc/airframe-core";

/** The check a Fix link chose: its invariant, foreground, background and context identify one cell. */
export type ContrastCheck = Pick<ContrastCell, "invariant" | "fg" | "bg" | "context">;

/** The check the last Fix link chose, or null when none was. */
export const chosenContrastFix = signal<ContrastCheck | null>(null);

/** sameCheck reports whether cell is the check named by check. */
function sameCheck(cell: ContrastCell, check: ContrastCheck): boolean {
  return cell.invariant === check.invariant && cell.fg === check.fg && cell.bg === check.bg && cell.context === check.context;
}

/**
 * repairFor is the failing, repairable cell the inspector of token offers to
 * fix: the chosen check when it belongs to token and still fails with a
 * repair, otherwise token's first failing cell that has one.
 */
export function repairFor(
  cells: readonly ContrastCell[] | null | undefined,
  token: string,
  chosen: ContrastCheck | null,
): ContrastCell | undefined {
  const repairable = (cells ?? []).filter((cell) => cell.fg === token && !cell.pass && cell.repair);
  return (chosen && repairable.find((cell) => sameCheck(cell, chosen))) || repairable[0];
}
