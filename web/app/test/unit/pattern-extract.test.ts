// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { describe, expect, it } from "vitest";
import type { ExtractPattern } from "@c65llc/airframe-core";

import { describePattern, propReads } from "../../src/pattern-extract.ts";

const pattern = (over: Partial<ExtractPattern>): ExtractPattern => ({ class: "chip", kind: "chip", uses: 2, line: 7, props: [], modelled: false, ...over });

describe("Extract Patterns…", () => {
  it("heads a pattern as airframe extract does: kind, uses, line and whether a component models it", () => {
    expect(describePattern(pattern({}))).toBe("chip, 2 uses from line 7; no component models a chip");
    expect(describePattern(pattern({ modelled: true }))).toBe("chip, 2 uses from line 7; a component models chips");
    expect(describePattern(pattern({ class: "hero", kind: "" }))).toBe("2 uses from line 7");
  });

  it("says what a value reads as airframe extract does: tokens, custom properties that are not tokens, or hardcoded", () => {
    expect(propReads({ name: "background", value: "var(--accent)", tokens: ["accent"] })).toBe("token accent");
    expect(propReads({ name: "color", value: "var(--gone)", unknown: ["gone", "also"] })).toBe("not a token: --gone, --also");
    expect(propReads({ name: "border", value: "var(--a) var(--b)", tokens: ["a"], unknown: ["b"] })).toBe("token a; not a token: --b");
    expect(propReads({ name: "padding", value: "4px", tokens: [], unknown: [] })).toBe("hardcoded");
  });
});
