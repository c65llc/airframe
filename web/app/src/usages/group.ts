// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The usages view's logic: the core's reads grouped by platform, in its
// order, and each read's route and ownership in words.

import type { UsageRef } from "@c65llc/airframe-core";

export interface PlatformReads {
  platform: string;
  refs: UsageRef[];
}

export function byPlatform(refs: UsageRef[]): PlatformReads[] {
  const groups = new Map<string, UsageRef[]>();
  for (const r of refs) {
    let list = groups.get(r.platform);
    if (!list) groups.set(r.platform, (list = []));
    list.push(r);
  }
  return [...groups.entries()].map(([platform, list]) => ({ platform, refs: list }));
}

/** viaLabel says how the read reached the token: directly, or through a declared wrapper. */
export function viaLabel(via: string): string {
  if (via === "direct") return "direct";
  if (via.startsWith("wrapper:")) return `through wrapper ${via.slice("wrapper:".length)}`;
  return via;
}

/** readerLabel says whose read it is, for a component's token: its owner's, not, or any reader's of a shared one. */
export function readerLabel(r: UsageRef): string {
  if (r.shared) return "shared";
  if (r.owner === true) return "owner";
  if (r.owner === false) return "not owner";
  return "";
}
