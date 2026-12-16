// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import type { RenameResult } from "@c65llc/airframe-core";
import { describe, expect, it, vi } from "vitest";

import { planSummary, renameChanges, renamedNotice } from "../../src/token-rename.ts";

const report = (errors: { message: string }[] = []) => ({ version: 1, errors, warnings: [] }) as unknown as RenameResult["diagnostics"];

function result(over: Partial<RenameResult> = {}): RenameResult {
  return {
    old: "gap",
    new: "spacing",
    oldPath: "gap",
    newPath: "spacing",
    edits: [{ file: "a.json", line: 1, col: 1, old: "gap", new: "spacing" }],
    moves: [],
    manual: [],
    files: { "a.json": "new\n", "same.css": "same\n" },
    stale: [],
    kept: [],
    diagnostics: report(),
    ...over,
  };
}

describe("renameChanges", () => {
  it("is the files the plan changes, asking core with the path", async () => {
    const rename = vi.fn(async () => result());
    const { changes } = await renameChanges({ rename }, { "a.json": "old\n", "same.css": "same\n" }, { old: "gap", new: "spacing", path: "space.gap" });
    expect(changes).toEqual({ "a.json": "new\n" });
    expect(rename).toHaveBeenCalledWith({ "a.json": "old\n", "same.css": "same\n" }, "gap", "spacing", "space.gap");
    await renameChanges({ rename }, {}, { old: "gap", new: "spacing" });
    expect(rename).toHaveBeenLastCalledWith({}, "gap", "spacing", "");
  });

  it("refuses what the CLI refuses, naming the first problem", async () => {
    const refused = result({ refused: "rename: the renamed project does not load (1 problem(s))", diagnostics: report([{ message: "alias loops" }]), files: {} });
    await expect(renameChanges({ rename: async () => refused }, {}, { old: "gap", new: "x" })).rejects.toThrow(
      "the renamed project does not load (1 problem(s)) (alias loops)",
    );
    const bare = result({ refused: "rename: token hairline already exists", files: {} });
    await expect(renameChanges({ rename: async () => bare }, {}, { old: "gap", new: "hairline" })).rejects.toThrow(/^token hairline already exists$/);
  });

  it("writes manual items only when allowed", async () => {
    const manual = result({ manual: [{ file: "Button.tsx", line: 9, message: "reads space-2" }] });
    await expect(renameChanges({ rename: async () => manual }, {}, { old: "gap", new: "x" })).rejects.toThrow("1 reference is left to finish by hand");
    const two = result({ manual: [...manual.manual, ...manual.manual] });
    await expect(renameChanges({ rename: async () => two }, {}, { old: "gap", new: "x" })).rejects.toThrow("2 references are left");
    const { changes } = await renameChanges({ rename: async () => manual }, {}, { old: "gap", new: "x", allowManual: true });
    expect(Object.keys(changes)).toEqual(["a.json", "same.css"]);
  });
});

describe("planSummary", () => {
  it("counts the edits, moves and files, and what is left to the user", () => {
    expect(planSummary(result(), 3)).toBe("1 edit and 0 moves in 3 files, outputs included.");
    const all = result({
      edits: [],
      moves: [{ file: "a", line: 1, from: "a", to: "b", reordered: false }],
      manual: [{ file: "x", line: 1, message: "m" }, { file: "y", line: 2, message: "m" }],
      stale: ["apple/Ink.colorset"],
      kept: [{ dir: "apple/Mine.colorset", foreign: ["notes.txt"] }],
    });
    expect(planSummary(all, 1)).toBe("0 edits and 1 move in 1 file, outputs included; 2 references to finish by hand; 1 stale colorset to delete; 1 stale colorset holding your own files to check.");
  });
});

describe("renamedNotice", () => {
  it("says it renamed, and what is left", () => {
    expect(renamedNotice("saved", result())).toBe("Renamed gap to spacing.");
    const left = result({ manual: [{ file: "Button.tsx", line: 9, message: "m" }], stale: ["apple/Ink.colorset"] });
    expect(renamedNotice("saved", left)).toBe(
      "Renamed gap to spacing. Next: finish 1 reference by hand (Button.tsx:9); delete apple/Ink.colorset, which the build no longer writes.",
    );
    const kept = result({ kept: [{ dir: "apple/Mine.colorset", foreign: ["notes.txt"] }] });
    expect(renamedNotice("saved", kept)).toBe("Renamed gap to spacing. Next: check apple/Mine.colorset (it holds notes.txt), which the build no longer writes but holds files Airframe did not write.");
    expect(renamedNotice("pending", result())).toBe("Renaming gap to spacing is ready to download with your other changes.");
    expect(renamedNotice("failed", result())).toBeNull();
  });
});
