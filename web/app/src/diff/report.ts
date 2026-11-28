// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The diff view's logic: reading an imported `airframe diff --format json`
// file, and naming its sides and contexts. The comparison itself is the
// core's (core.diff, or the CLI that wrote the import).

import type { DiffReport, DiffSide } from "@c65llc/airframe-core";

const NOT_REPORT = "That file is not an `airframe diff --format json` report (version 1).";

/** parseImported reads an imported report, checking it has a diff report's shape before it is shown. */
export function parseImported(text: string): { report: DiffReport } | { problem: string } {
  let doc: unknown;
  try {
    doc = JSON.parse(text);
  } catch {
    return { problem: "That file is not JSON. Import the output of `airframe diff --format json`." };
  }
  if (typeof doc !== "object" || doc === null || Array.isArray(doc)) return { problem: NOT_REPORT };
  const d = doc as Record<string, unknown>;
  const lists = ["added", "removed", "renamed", "changed"].every((k) => Array.isArray(d[k]));
  if (d["version"] !== 1 || !lists || typeof d["from"] !== "object" || typeof d["to"] !== "object") return { problem: NOT_REPORT };
  return { report: doc as DiffReport };
}

/** contextLabel names a value change's context: its mode key, or base. */
export function contextLabel(context: string): string {
  return context === "" ? "base" : context;
}

/** sideLabel names a side of a diff. */
export function sideLabel(side: DiffSide): string {
  if ("workingTree" in side) return "the working tree";
  const commit = side.commit.slice(0, 7);
  return side.missing ? `${side.ref} (${commit}, before the project was adopted)` : `${side.ref} (${commit})`;
}
