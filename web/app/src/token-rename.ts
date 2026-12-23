// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Rename Token…: `airframe rename` in the app. Core plans the rename over
// the project's files and gives every file it would write: the token
// files, airframe.yaml, components, invariants, each platform's consumer
// files and the rebuilt outputs. The app writes them as one edit, which
// recomputes from the files as they are when it saves, so a change made
// while the dialog was open is planned over, not lost.

import { signal } from "@preact/signals";
import type { AirframeCore, Files, RenameResult } from "@c65llc/airframe-core";

import type { EditOutcome } from "./state.ts";

/** The token the Rename Token dialog is renaming, or null when it is closed. */
export const renameTarget = signal<string | null>(null);

/** The rename asked for: old to new, at path when given (`--path`). */
export interface RenameAsk {
  old: string;
  new: string;
  path?: string;
  /** Write the rest though some references are left to finish by hand (`--allow-manual`). */
  allowManual?: boolean;
}

const plural = (n: number, one: string, many: string): string => `${n} ${n === 1 ? one : many}`;

/**
 * suggestedPath is where a token at path goes under its new name, for one
 * whose path does not follow from its name (`ink-muted` at ink-muted, not
 * ink.muted), which core would ask for: the groups it is in, if the new
 * name still starts with them. "" where core works it out, or cannot be
 * told.
 */
export function suggestedPath(path: readonly string[], old: string, wanted: string): string {
  if (wanted === "" || wanted === old || path.join(".") === old.replaceAll("-", ".")) return "";
  const groups = path.slice(0, -1);
  const start = groups.map((group) => `${group}-`).join("");
  return wanted.length > start.length && wanted.startsWith(start) ? [...groups, wanted.slice(start.length)].join(".") : "";
}

/** The last rename that left Gantry rulings on the old name, for its notice to link them. */
export const renamedCitations = signal<{ notice: string; rulings: string[] } | null>(null);

/** refusal is a refused plan's reason: the CLI's message, then the first problem it names. */
function refusal(result: RenameResult): string {
  const msg = (result.refused ?? "").replace(/^rename: /, "");
  const first = result.diagnostics.errors[0];
  return first ? `${msg} (${first.message})` : msg;
}

/**
 * renameChanges is what renaming writes over files: the files the plan
 * changes, or why not as an Error: the CLI's refusal, or manual items
 * without allowManual, as the CLI writes nothing then either.
 */
export async function renameChanges(core: Pick<AirframeCore, "rename">, files: Files, ask: RenameAsk): Promise<{ result: RenameResult; changes: Record<string, string> }> {
  const result = await core.rename(files, ask.old, ask.new, ask.path ?? "");
  if (result.refused) throw new Error(refusal(result));
  if (result.manual.length > 0 && !ask.allowManual) {
    throw new Error(`${plural(result.manual.length, "reference is", "references are")} left to finish by hand; allow that to write the rest`);
  }
  const changes = Object.fromEntries(Object.entries(result.files).filter(([p, text]) => files[p] !== text));
  return { result, changes };
}

/** A place a rename leaves on the old name: a record of a sister app that cites the token. */
export interface Citation {
  file: string;
  /** 1-based. */
  line: number;
  /** The Gantry ruling whose file it is. */
  ruling: string;
}

/**
 * rulingCitations is where the project's Gantry rulings cite the token
 * old, which a rename does not touch: a ruling is changed in Gantry, by
 * amendment. A longer name that starts with old is another token.
 */
export function rulingCitations(files: Files, old: string): Citation[] {
  const cited = new RegExp(`@token:${old.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}(?![\\w-]|\\.\\w)`);
  return Object.keys(files).sort().flatMap((file) => {
    const ruling = /(?:^|\/)rulings\/([^/]+)\.md$/.exec(file)?.[1];
    if (ruling === undefined) return [];
    return (files[file] ?? "").split("\n").flatMap((text, i) => (cited.test(text) ? [{ file, line: i + 1, ruling }] : []));
  });
}

/** changedPlaces is the sources a plan changes, each with its lines, in order; outputs are only counted. */
export function changedPlaces(result: Pick<RenameResult, "edits" | "moves">): { file: string; lines: number[] }[] {
  const places = new Map<string, Set<number>>();
  for (const { file, line } of [...result.edits, ...result.moves]) {
    let lines = places.get(file);
    if (!lines) places.set(file, (lines = new Set()));
    lines.add(line);
  }
  return [...places].map(([file, lines]) => ({ file, lines: [...lines].sort((a, b) => a - b) })).sort((a, b) => a.file.localeCompare(b.file));
}

/** planSummary is a plan in one sentence: what changes where, and what is left to the user. */
export function planSummary(result: RenameResult, changes: number): string {
  const parts = [`${plural(result.edits.length, "edit", "edits")} and ${plural(result.moves.length, "move", "moves")} in ${plural(changes, "file", "files")}, outputs included`];
  if (result.manual.length > 0) parts.push(`${plural(result.manual.length, "reference", "references")} to finish by hand`);
  if (result.stale.length > 0) parts.push(`${plural(result.stale.length, "stale colorset", "stale colorsets")} to delete`);
  if (result.kept.length > 0) parts.push(`${plural(result.kept.length, "stale colorset", "stale colorsets")} holding your own files to check`);
  return `${parts.join("; ")}.`;
}

/** renamedNotice is what Rename says once its write came out as outcome. */
export function renamedNotice(outcome: EditOutcome, result: RenameResult, citations: readonly Citation[] = []): string | null {
  const left: string[] = [];
  const rulings = [...new Set(citations.map((c) => c.ruling))];
  if (rulings.length > 0) left.push(`amend ${plural(rulings.length, "Gantry ruling that still cites", "Gantry rulings that still cite")} ${result.old} (${rulings.join(", ")})`);
  if (result.manual.length > 0) left.push(`finish ${plural(result.manual.length, "reference", "references")} by hand (${result.manual.map((m) => `${m.file}:${m.line}`).join(", ")})`);
  if (result.stale.length > 0) left.push(`delete ${result.stale.join(", ")}, which the build no longer writes`);
  if (result.kept.length > 0) {
    const kept = result.kept.map((k) => `${k.dir} (it holds ${k.foreign.join(", ")})`).join(", ");
    left.push(`check ${kept}, which the build no longer writes but holds files Airframe did not write`);
  }
  const then = left.length > 0 ? ` Next: ${left.join("; ")}.` : "";
  switch (outcome) {
    case "saved":
      return `Renamed ${result.old} to ${result.new}.${then}`;
    case "pending":
      return `Renaming ${result.old} to ${result.new} is ready to download with your other changes.${then}`;
    default:
      return null; // failed, reloaded or refused: the save already said why
  }
}

/** inThisDialog is the core's reason with its command line flag as this dialog's field. */
export function inThisDialog(reason: string): string {
  return reason
    .replace(/^rename: /, "")
    .replace("give the new path with --path", "fill in “Place in the token file” with the new one")
    .replace("--path", "the place");
}
