// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Retire Treatment…: `airframe retire --treatment` in the app. A treatment
// is a styling idiom the design system no longer allows, such as a
// hairline shadow; retiring it records in retired.yaml the spellings
// consumer code must stop using, and lint's retired-used reports each use.
// Core plans the entry and its uses; the app writes retired.yaml through
// applyEdit, which replans over the files as they are when it saves.

import { signal } from "@preact/signals";
import type {
  AirframeCore,
  Files,
  RetireTreatmentRequest,
  RetireTreatmentResult,
} from "@c65llc/airframe-core";

import type { EditOutcome } from "./state.ts";

/** Whether the Retire Treatment dialog is open. */
export const retireTreatmentOpen = signal(false);

/** The adapters a spelling can name, as `airframe retire --spelling` takes them. */
export const ADAPTERS = ["css", "swift", "kotlin", "xaml", "cs"] as const;

const plural = (n: number, one: string, many: string): string =>
  `${n} ${n === 1 ? one : many}`;

/** requestFrom is the dialog's fields as a request: trimmed, with blank spellings and options left out. */
export function requestFrom(
  id: string,
  spellings: { adapter: string; pattern: string }[],
  ruling: string,
  marker: string,
): RetireTreatmentRequest {
  const req: RetireTreatmentRequest = {
    id: id.trim(),
    spellings: spellings.filter((s) => s.pattern !== ""),
  };
  if (ruling.trim() !== "") req.ruling = ruling.trim();
  if (marker.trim() !== "") req.marker = marker.trim();
  return req;
}

/**
 * retirementChanges is what retiring writes over files: retired.yaml where
 * it changes, or the CLI's refusal as an Error (the first problem when the
 * project would no longer load).
 */
export async function retirementChanges(
  core: Pick<AirframeCore, "retireTreatment">,
  files: Files,
  req: RetireTreatmentRequest,
): Promise<{ result: RetireTreatmentResult; changes: Record<string, string> }> {
  const result = await core.retireTreatment(files, req);
  if (result.refused !== undefined) {
    const first = result.diagnostics.errors[0];
    throw new Error(
      result.refused ||
        `the project would not load with it${first ? ` (${first.message})` : ""}`,
    );
  }
  const changes = Object.fromEntries(
    Object.entries(result.files).filter(([p, text]) => files[p] !== text),
  );
  return { result, changes };
}

/** usesSummary is what lint will report once the treatment is retired. */
export function usesSummary(result: RetireTreatmentResult): string {
  if (result.uses.length === 0)
    return "No consumer code spells it: lint will report nothing.";
  const files = new Set(result.uses.map((u) => u.file)).size;
  return `Lint will report ${plural(result.uses.length, "use", "uses")} (retired-used) in ${plural(files, "file", "files")}:`;
}

/** retiredNotice is what Retire says once its write came out as outcome. */
export function retiredNotice(
  outcome: EditOutcome,
  id: string,
  result: RetireTreatmentResult,
): string | null {
  const uses =
    result.uses.length === 0
      ? ""
      : ` Lint now reports ${plural(result.uses.length, "use", "uses")} to replace.`;
  switch (outcome) {
    case "saved":
      return `Retired treatment ${id} in ${result.file}.${uses}`;
    case "pending":
      return `Retiring treatment ${id} (${result.file}) is ready to download with your other changes.`;
    default:
      return null; // failed, reloaded or refused: the save already said why
  }
}
