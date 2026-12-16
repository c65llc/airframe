// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Extract Patterns…: `airframe extract` in the app. It reads an HTML board
// the comps globs in airframe.yaml match and lists the classes it repeats,
// with the tokens each property reads, so a designer can see which comp
// patterns still need a component. It writes nothing.

import { signal } from "@preact/signals";
import type { ExtractPattern, ExtractProp } from "@c65llc/airframe-core";

/** Whether the Extract Patterns dialog is open. */
export const extractOpen = signal(false);

/** A pattern's header, as `airframe extract` prints it: its kind, uses, line and whether a component models it. */
export function describePattern(pt: ExtractPattern): string {
  const uses = `${pt.uses} uses from line ${pt.line}`;
  if (pt.kind === "") return uses;
  if (pt.modelled) return `${pt.kind}, ${uses}; a component models ${pt.kind}s`;
  return `${pt.kind}, ${uses}; no component models a ${pt.kind}`;
}

/** What a property's value reads, as `airframe extract` prints it: tokens, custom properties that are not tokens, or hardcoded. */
export function propReads(prop: ExtractProp): string {
  const parts: string[] = [];
  if (prop.tokens?.length) parts.push(`token ${prop.tokens.join(", ")}`);
  if (prop.unknown?.length) parts.push(`not a token: --${prop.unknown.join(", --")}`);
  return parts.length ? parts.join("; ") : "hardcoded";
}
