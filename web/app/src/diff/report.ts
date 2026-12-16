// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The diff view's logic: reading an imported `airframe diff --format json`
// file, and naming its sides and contexts. The comparison itself is the
// core's (core.diff, or the CLI that wrote the import).

import type { DiffReport, DiffSide } from "@c65llc/airframe-core";

const NOT_REPORT = "That file is not a report from airframe diff --format json (version 1).";

type Obj = Record<string, unknown>;

const isObj = (v: unknown): v is Obj => typeof v === "object" && v !== null && !Array.isArray(v);
const isStr = (v: unknown): v is string => typeof v === "string";
const optStr = (o: Obj, k: string) => o[k] === undefined || isStr(o[k]);
const listOf = (v: unknown, ok: (x: unknown) => boolean) => Array.isArray(v) && v.every(ok);

/** isSide: the working tree, or a ref with its commit (missing, when the project did not exist there). */
function isSide(v: unknown): boolean {
  if (!isObj(v)) return false;
  if ("workingTree" in v) return v["workingTree"] === true;
  return isStr(v["ref"]) && isStr(v["commit"]) && (v["missing"] === undefined || typeof v["missing"] === "boolean");
}

/** isValue: a resolved value or why there is none, each part a string when present. */
const isValue = (v: unknown) => isObj(v) && optStr(v, "value") && optStr(v, "hex") && optStr(v, "error");

const isToken = (v: unknown) =>
  isObj(v) && isStr(v["name"]) && isStr(v["type"]) && optStr(v, "tier") && optStr(v, "component") && isValue(v["value"]);

const isRename = (v: unknown) => isObj(v) && isStr(v["from"]) && isStr(v["to"]);

const TEXT_KINDS = ["type", "tier", "component", "xaml", "description"];

function isChange(v: unknown): boolean {
  if (!isObj(v)) return false;
  if (v["kind"] === "value") return isStr(v["context"]) && isValue(v["before"]) && isValue(v["after"]);
  if (v["kind"] === "retired") return typeof v["before"] === "boolean" && typeof v["after"] === "boolean";
  return TEXT_KINDS.includes(v["kind"] as string) && isStr(v["before"]) && isStr(v["after"]);
}

const isChanged = (v: unknown) => isObj(v) && isStr(v["name"]) && listOf(v["changes"], isChange) && optStr(v, "propagatedFrom");

/**
 * parseImported reads an imported report, checking every part of it has
 * the shape `airframe diff --format json` writes (its sides, and each
 * entry's fields) before anything of it is shown.
 */
export function parseImported(text: string): { report: DiffReport } | { problem: string } {
  let doc: unknown;
  try {
    doc = JSON.parse(text);
  } catch {
    return { problem: "That file is not JSON. Import what airframe diff --format json printed." };
  }
  const ok =
    isObj(doc) &&
    doc["version"] === 1 &&
    isSide(doc["from"]) &&
    isSide(doc["to"]) &&
    listOf(doc["added"], isToken) &&
    listOf(doc["removed"], isToken) &&
    listOf(doc["renamed"], isRename) &&
    listOf(doc["changed"], isChanged);
  return ok ? { report: doc as unknown as DiffReport } : { problem: NOT_REPORT };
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
