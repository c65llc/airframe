// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// A component's platform coverage, as the inventory shows it: the core's
// implementations entry for each configured platform, verbatim, or missing
// when it has none. Whether the entry is complete is lint's call
// (implementations-incomplete); this only shows what is declared.

import type { Component } from "@c65llc/airframe-core";

export interface Coverage {
  platform: string;
  /** file: an implementation path; na: "n/a: <reason>"; missing: no entry. */
  kind: "file" | "na" | "missing";
  text: string;
}

export function coverage(c: Component, platforms: string[]): Coverage[] {
  return platforms.map((platform) => {
    const v = c.implementations[platform];
    if (v === undefined) return { platform, kind: "missing", text: "missing" };
    return { platform, kind: v.startsWith("n/a") ? "na" : "file", text: v };
  });
}
