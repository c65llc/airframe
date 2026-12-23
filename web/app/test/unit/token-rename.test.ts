// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import type { RenameResult } from "@c65llc/airframe-core";
import { describe, expect, it, vi } from "vitest";

import { changedPlaces, inThisDialog, planSummary, renameChanges, renamedNotice, rulingCitations, suggestedPath } from "../../src/token-rename.ts";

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

  it("names the rulings still on the old name, each once", () => {
    const cited = [{ file: "r/rulings/bar.md", line: 3, ruling: "bar" }, { file: "r/rulings/bar.md", line: 9, ruling: "bar" }];
    expect(renamedNotice("saved", result(), cited)).toContain("Next: amend 1 Gantry ruling that still cites gap (bar).");
  });
});

describe("rulingCitations", () => {
  it("finds the token itself in rulings, not a longer name or another record", () => {
    const files = {
      "docs/design/rulings/bar.md": "---\nid: bar\n---\nUses @token:gap.\nAnd @token:gap-lg.\n(@token:gap)\n",
      "docs/design/rulings/other.md": "@token:gap.small and gap\n",
      "docs/notes.md": "@token:gap\n",
    };
    expect(rulingCitations(files, "gap").map((c) => [c.ruling, c.line])).toEqual([["bar", 4], ["bar", 6]]);
  });
});

describe("changedPlaces", () => {
  it("lists each source once, with its lines in order", () => {
    const edit = (file: string, line: number) => ({ file, line, col: 1, old: "gap", new: "spacing" });
    expect(changedPlaces({ edits: [edit("b.css", 9), edit("b.css", 2), edit("a.json", 1)], moves: [{ file: "a.json", line: 1, from: "gap", to: "spacing", reordered: false }] })).toEqual([
      { file: "a.json", lines: [1] }, { file: "b.css", lines: [2, 9] },
    ]);
  });
});

it("fills in the place of a token whose path does not follow from its name", () => {
  expect(suggestedPath(["ink-muted"], "ink-muted", "ink-secondary")).toBe("ink-secondary");
  expect(suggestedPath(["checkout", "main-action"], "checkout-main-action", "checkout-pay-now")).toBe("checkout.pay-now");
  // Core works this one out, and only a person knows where a token goes that leaves its group.
  expect(suggestedPath(["leaf", "600"], "leaf-600", "leaf-650")).toBe("");
  expect(suggestedPath(["checkout", "main-action"], "checkout-main-action", "pay-now")).toBe("");
});

it("says a refusal in the dialog's words, not the command line's", () => {
  expect(inThisDialog("rename: gray-500 is at path neutral.500, not gray.500; give the new path with --path"))
    .toBe("gray-500 is at path neutral.500, not gray.500; fill in “Place in the token file” with the new one");
  expect(inThisDialog("rename: --path a..b has an empty segment")).toBe("the place a..b has an empty segment");
});
