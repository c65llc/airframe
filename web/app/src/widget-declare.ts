// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Declare Starboard Widget…: `airframe widget declare` in the app. The
// Starboard project is the one in the same folder, as the CLI's default;
// its files are not among the project's, so core names each one it needs
// (starboard.yaml, then its screens.yaml) and the host reads it. Declaring
// recomputes from the files as they are when it saves, through applyEdit,
// so a change made while the dialog was open is not lost.

import { signal } from "@preact/signals";
import type { AirframeCore, DeclareWidgetResult, Files } from "@c65llc/airframe-core";

import type { Host } from "./host/host.ts";
import type { EditOutcome } from "./state.ts";

/** Whether the Declare Starboard Widget dialog is open. */
export const declareWidgetOpen = signal(false);

/** The Starboard project as read: its files and widgets, or the file that is missing. */
export type StarboardRead = { starboard: Files; widgets: DeclareWidgetResult["widgets"] } | { missing: string };

/** readStarboard reads the Starboard files core asks for until it can list the widgets, or one is missing. */
export async function readStarboard(core: Pick<AirframeCore, "declareWidget">, host: Pick<Host, "read" | "readAll">, files: Files): Promise<StarboardRead> {
  const starboard: Files = {};
  let all: Files | null = null;
  for (;;) {
    const res = await core.declareWidget(files, starboard);
    const path = res.needs?.[0];
    if (path === undefined) return { starboard, widgets: res.widgets };
    let text: string | null;
    if (host.read) text = await host.read(path);
    else {
      all ??= await host.readAll();
      text = Object.hasOwn(all, path) ? (all[path] as string) : null;
    }
    // A file core asked for twice would loop: it is as missing as one the host lacks.
    if (text === null || Object.hasOwn(starboard, path)) return { missing: path };
    starboard[path] = text;
  }
}

/** declarationChanges is what declaring id writes over files: the files the plan changes, or a refusal's reason as an Error. */
export async function declarationChanges(core: Pick<AirframeCore, "declareWidget">, files: Files, starboard: Files, id: string): Promise<{ result: DeclareWidgetResult; changes: Record<string, string> }> {
  const result = await core.declareWidget(files, starboard, id);
  if (result.refused) {
    const first = result.diagnostics?.errors[0];
    throw new Error(`the design system would have errors with the widget's tokens${first ? ` (${first.message})` : ""}`);
  }
  const changes = Object.fromEntries(Object.entries(result.files ?? {}).filter(([p, text]) => files[p] !== text));
  return { result, changes };
}

/** declaredNotice is what Declare says once its write came out as outcome. */
export function declaredNotice(outcome: EditOutcome, id: string, result: DeclareWidgetResult): string | null {
  const n = result.minted?.length ?? 0;
  const tokens = `${n} ${n === 1 ? "token" : "tokens"}`;
  switch (outcome) {
    case "saved":
      return `Declared widget ${id}: ${tokens} in ${result.file}. Run Build Outputs, then point the widget's styles at these tokens in Starboard.`;
    case "pending":
      return `Widget ${id}'s ${tokens} (${result.file}) are ready to download with your other changes.`;
    default:
      return null; // failed, reloaded or refused: the save already said why
  }
}
