// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import type { RetireTreatmentResult } from "@c65llc/airframe-core";
import { describe, expect, it, vi } from "vitest";

import { requestFrom, retiredNotice, retirementChanges, usesSummary } from "../../src/treatment-retire.ts";

const report = (errors: { message: string }[] = []) => ({ version: 1, errors, warnings: [] }) as unknown as RetireTreatmentResult["diagnostics"];
const FILE = "design-system/retired.yaml";
const use = (file: string, line: number) => ({ platform: "web", file, line, col: 1, raw: "0 0 0 1px" });

function result(over: Partial<RetireTreatmentResult> = {}): RetireTreatmentResult {
  return { file: FILE, files: { [FILE]: "- id: t\n" }, uses: [], diagnostics: report(), ...over };
}

describe("requestFrom", () => {
  it("trims, drops blank spellings and leaves out blank options", () => {
    expect(requestFrom(" t ", [{ adapter: "css", pattern: "x" }, { adapter: "swift", pattern: "" }], " ", "")).toEqual({
      id: "t",
      spellings: [{ adapter: "css", pattern: "x" }],
    });
    expect(requestFrom("t", [], " @ruling:x ", " audited ")).toEqual({ id: "t", spellings: [], ruling: "@ruling:x", marker: "audited" });
  });
});

describe("retirementChanges", () => {
  it("is retired.yaml where it changes", async () => {
    const retireTreatment = vi.fn(async () => result());
    const req = { id: "t", spellings: [{ adapter: "css", pattern: "x" }] };
    expect((await retirementChanges({ retireTreatment }, {}, req)).changes).toEqual({ [FILE]: "- id: t\n" });
    expect(retireTreatment).toHaveBeenCalledWith({}, req);
    expect((await retirementChanges({ retireTreatment }, { [FILE]: "- id: t\n" }, req)).changes).toEqual({});
  });

  it("refuses what the CLI refuses", async () => {
    const req = { id: "t", spellings: [] };
    await expect(retirementChanges({ retireTreatment: async () => result({ refused: "treatment t is already retired (x:1)", files: {} }) }, {}, req)).rejects.toThrow(
      /^treatment t is already retired \(x:1\)$/,
    );
    const unloadable = result({ refused: "", files: {}, diagnostics: report([{ message: "id must be kebab-case" }]) });
    await expect(retirementChanges({ retireTreatment: async () => unloadable }, {}, req)).rejects.toThrow("the project would not load with it (id must be kebab-case)");
    await expect(retirementChanges({ retireTreatment: async () => result({ refused: "", files: {} }) }, {}, req)).rejects.toThrow(/^the project would not load with it$/);
  });
});

describe("usesSummary and retiredNotice", () => {
  it("say what lint will report", () => {
    expect(usesSummary(result())).toBe("No consumer code spells it: lint will report nothing.");
    expect(usesSummary(result({ uses: [use("a.css", 1)] }))).toBe("Lint will report 1 use (retired-used) in 1 file:");
    expect(usesSummary(result({ uses: [use("a.css", 1), use("a.css", 2), use("b.css", 1)] }))).toBe("Lint will report 3 uses (retired-used) in 2 files:");
    expect(retiredNotice("saved", "t", result())).toBe(`Retired treatment t in ${FILE}.`);
    expect(retiredNotice("saved", "t", result({ uses: [use("a.css", 1), use("b.css", 1)] }))).toBe(`Retired treatment t in ${FILE}. Lint now reports 2 uses to replace.`);
    expect(retiredNotice("pending", "t", result())).toBe(`Retiring treatment t (${FILE}) is ready to download with your other changes.`);
    expect(retiredNotice("refused", "t", result())).toBeNull();
  });
});
