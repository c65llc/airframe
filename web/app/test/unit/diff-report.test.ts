// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The diff view reads the core's diff, or an imported `airframe diff
// --format json` file; it checks an import is one before showing it.

import { describe, expect, it } from "vitest";

import { contextLabel, parseImported, sideLabel } from "../../src/diff/report.ts";

const report = {
  version: 1,
  from: { ref: "main", commit: "abc1234" },
  to: { workingTree: true },
  added: [],
  removed: [],
  renamed: [],
  changed: [{ name: "accent", changes: [{ kind: "value", context: "", before: { value: "a", hex: "#000000" }, after: { value: "b" } }] }],
};

describe("parseImported", () => {
  it("reads a diff --format json report", () => {
    expect(parseImported(JSON.stringify(report))).toEqual({ report });
  });

  it("refuses what is not JSON, or not a diff report", () => {
    expect(parseImported("{")).toEqual({ problem: "That file is not JSON. Import the output of `airframe diff --format json`." });
    for (const bad of [{}, { ...report, version: 2 }, { ...report, changed: "x" }, [], null]) {
      expect(parseImported(JSON.stringify(bad))).toEqual({
        problem: "That file is not an `airframe diff --format json` report (version 1).",
      });
    }
  });
});

describe("labels", () => {
  it("names a context, the base as base", () => {
    expect(contextLabel("")).toBe("base");
    expect(contextLabel("appearance:dark")).toBe("appearance:dark");
  });

  it("names a side: a ref with its short commit, or the working tree", () => {
    expect(sideLabel({ ref: "main", commit: "abc1234def" })).toBe("main (abc1234)");
    expect(sideLabel({ ref: "v1", commit: "abc1234", missing: true })).toBe("v1 (abc1234, before the project was adopted)");
    expect(sideLabel({ workingTree: true })).toBe("the working tree");
  });
});
