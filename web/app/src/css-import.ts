// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// File → Import CSS… (`airframe import css`): read the stylesheets the user
// picks, plan the import with the core (the import, then the proof that the
// CSS Airframe would generate matches them), and write the token files it
// plans. The app never deletes a file, so an import that would leave an
// earlier import's file stale is refused with the step to take.

import { signal } from "@preact/signals";
import type { AirframeCore, Files, ImportCSSResult } from "@c65llc/airframe-core";

import type { EditOutcome } from "./state.ts";

/** Whether the Import CSS… dialog is open. */
export const importCSSOpen = signal(false);

/** The most a stylesheet, and all of them together, may hold. */
export const CSS_IMPORT_LIMITS = { each: 1_000_000, total: 2_000_000 } as const;

/** Picked stylesheets: their text by name, and the names in the order picked, since a later sheet's declaration wins. */
export interface Sheets {
  text: Files;
  order: string[];
}

/** readSheets reads the picked stylesheets as text, by name, refusing ones over the limits and two with one name. */
export async function readSheets(picked: readonly File[]): Promise<Sheets> {
  let total = 0;
  const text: Files = {};
  const order: string[] = [];
  for (const file of picked) {
    total += file.size;
    if (file.size > CSS_IMPORT_LIMITS.each || total > CSS_IMPORT_LIMITS.total) {
      throw new Error(`${file.name} is too large to import here (1 MB each, 2 MB in all). Run airframe import css in a terminal instead.`);
    }
    if (Object.hasOwn(text, file.name)) {
      throw new Error(`Two of the stylesheets are named ${file.name}, and findings could not tell them apart. Rename one, then choose them again.`);
    }
    text[file.name] = await file.text();
    order.push(file.name);
  }
  return { text, order };
}

/** blocker is why the planned import cannot be written as it stands, in words that say what to do; null when it can. */
export function blocker(result: ImportCSSResult, replace: boolean): string | null {
  if (result.failed) return "The import has errors (listed above). Fix the stylesheets, then choose them again.";
  if (result.stale.length > 0) {
    return `Airframe never deletes files, and ${result.stale.join(", ")} would be left from an earlier import. Delete it, then import again, or run airframe import css --force.`;
  }
  if (result.existing.length > 0 && !replace) return `${result.existing.join(", ")} already exist. Tick Replace to overwrite them.`;
  return null;
}

/** importChanges is what importing sheets writes over files: the token files that change, or why not as an Error. */
export async function importChanges(core: Pick<AirframeCore, "importCSS">, files: Files, sheets: Sheets, replace: boolean): Promise<{ result: ImportCSSResult; changes: Record<string, string> }> {
  const result = await core.importCSS(files, sheets.text, sheets.order);
  const why = blocker(result, replace);
  if (why !== null) throw new Error(why);
  const changes = Object.fromEntries(Object.entries(result.files).filter(([p, text]) => files[p] !== text));
  return { result, changes };
}

/** importedNotice is what Import says once its write came out as outcome. */
export function importedNotice(outcome: EditOutcome, result: ImportCSSResult): string | null {
  const names = Object.keys(result.files).sort().join(" and ");
  switch (outcome) {
    case "saved":
      return `Wrote ${names}: ${result.summary}. Run Build Outputs to write the platforms' files.`;
    case "pending":
      return `The imported tokens (${names}) are ready to download with your other changes.`;
    default:
      return null; // failed, reloaded or refused: the save already said why
  }
}
