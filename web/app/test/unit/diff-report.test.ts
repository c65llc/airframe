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

  it("refuses a report whose sides or entries are not what diff writes, before anything is shown", () => {
    const bad = (over: Record<string, unknown>) => parseImported(JSON.stringify({ ...report, ...over }));
    const problem = { problem: "That file is not a report from airframe diff --format json (version 1)." };
    // The reviewer's case: a changed entry with no changes, and sides that are not sides.
    expect(parseImported('{"version":1,"added":[],"removed":[],"renamed":[],"changed":[{"name":"x"}],"from":null,"to":{}}')).toEqual(problem);
    expect(bad({ from: null })).toEqual(problem);
    expect(bad({ to: {} })).toEqual(problem);
    expect(bad({ from: { ref: "main" } })).toEqual(problem);
    expect(bad({ from: { ref: "main", commit: 7 } })).toEqual(problem);
    expect(bad({ to: { workingTree: false } })).toEqual(problem);
    expect(bad({ added: [{ name: "x", type: "color" }] })).toEqual(problem);
    expect(bad({ added: [{ name: 1, type: "color", value: {} }] })).toEqual(problem);
    expect(bad({ removed: [{ name: "x", type: "color", value: { hex: 3 } }] })).toEqual(problem);
    expect(bad({ renamed: [{ from: "a" }] })).toEqual(problem);
    expect(bad({ changed: [{ name: "x", changes: [{ kind: "value", context: "" }] }] })).toEqual(problem);
    expect(bad({ changed: [{ name: "x", changes: [{ kind: "tier", before: 1, after: "b" }] }] })).toEqual(problem);
    expect(bad({ changed: [{ name: "x", changes: [{ kind: "nope", before: "a", after: "b" }] }] })).toEqual(problem);
    expect(bad({ changed: [{ name: "x", changes: [{ kind: "retired", before: "no", after: true }] }] })).toEqual(problem);
  });

  it("reads every kind of entry diff writes", () => {
    const full = {
      ...report,
      from: { ref: "v1", commit: "abc", missing: true },
      added: [{ name: "a", type: "color", tier: "semantic", value: { value: "x", hex: "#000000" } }],
      removed: [{ name: "r", type: "dimension", component: "button", value: { error: "why" } }],
      renamed: [{ from: "r", to: "a" }],
      changed: [
        {
          name: "c",
          changes: [
            { kind: "value", context: "appearance:dark", before: { value: "1px" }, after: { value: "2px" } },
            { kind: "retired", before: false, after: true },
            { kind: "xaml", before: "", after: "thickness" },
            { kind: "description", before: "", after: "d" },
          ],
        },
      ],
    };
    expect(parseImported(JSON.stringify(full))).toEqual({ report: full });
  });

  it("refuses what is not JSON, or not a diff report", () => {
    expect(parseImported("{")).toEqual({ problem: "That file is not JSON. Import what airframe diff --format json printed." });
    for (const bad of [{}, { ...report, version: 2 }, { ...report, changed: "x" }, [], null]) {
      expect(parseImported(JSON.stringify(bad))).toEqual({
        problem: "That file is not a report from airframe diff --format json (version 1).",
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
