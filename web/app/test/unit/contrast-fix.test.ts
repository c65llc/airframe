// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import type { ContrastCell } from "@c65llc/airframe-core";
import { describe, expect, it } from "vitest";
import { repairFor } from "../../src/contrast/fix.ts";

const repair = (modeKey: string): NonNullable<ContrastCell["repair"]> => ({
  modeKey, aliasChain: ["ink"], lightness: 0.4, chroma: 0, hue: 0, alpha: 1, ratio: 4.6, ratioText: "4.60:1",
});
const cell = (context: string, extra: Partial<ContrastCell> = {}, hasRepair = true): ContrastCell => {
  const base: ContrastCell = { invariant: "ink-on-surface", fg: "ink", bg: "surface", context, ratio: 3, ratioText: "3.00:1", min: 4.5, pass: false };
  const withRepair = hasRepair ? { ...base, repair: repair(context) } : base;
  return { ...withRepair, ...extra };
};

describe("repairFor", () => {
  const light = cell("appearance:light");
  const dark = cell("appearance:dark");
  const cells = [cell("appearance:none", { pass: true }, false), light, dark, cell("x", { fg: "other" })];

  it("offers the check the Fix link chose, not the token's first failure", () => {
    expect(repairFor(cells, "ink", { invariant: "ink-on-surface", fg: "ink", bg: "surface", context: "appearance:dark" })).toBe(dark);
  });

  it("falls back to the token's first repairable failure with no choice, or a choice for another token", () => {
    expect(repairFor(cells, "ink", null)).toBe(light);
    expect(repairFor(cells, "ink", { invariant: "x", fg: "other", bg: "surface", context: "x" })).toBe(light);
  });

  it("falls back when the chosen check now passes or has no repair", () => {
    const fixed = [light, cell("appearance:dark", { pass: true })];
    expect(repairFor(fixed, "ink", { invariant: "ink-on-surface", fg: "ink", bg: "surface", context: "appearance:dark" })).toBe(light);
  });

  it("has nothing to offer without cells or a failing one", () => {
    expect(repairFor(undefined, "ink", null)).toBeUndefined();
    expect(repairFor([cell("", { pass: true })], "ink", null)).toBeUndefined();
  });
});
