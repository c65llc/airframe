// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import type { BuildResult, Files } from "@c65llc/airframe-core";
import { describe, expect, it } from "vitest";

import { rebuilt } from "../../src/agent/rebuild.ts";

// The fake build's one output joins the two sources, so it holds both edits or loses one.
const core = {
  build: (f: Files): Promise<BuildResult> =>
    Promise.resolve({ files: { "out.css": `${f["a.json"] ?? ""}|${f["b.json"] ?? ""}` }, diagnostics: { version: 1, errors: [], warnings: [] } }),
};

describe("rebuilt", () => {
  it("writes the proposal's sources and rebuilds its outputs from the files as they are now", async () => {
    // The agent changed a.json; the user changed b.json since.
    const proposal = { "a.json": "A2", "out.css": "A2|B1" };
    const make = rebuilt(core, proposal, ["out.css"]);
    expect(await make({ "a.json": "A1", "b.json": "B2", "out.css": "A1|B2" })).toEqual({ "a.json": "A2", "out.css": "A2|B2" });
  });

  it("writes an output the app does not hold, and none it already holds", async () => {
    const make = rebuilt(core, { "a.json": "A2", "out.css": "A2|B1" }, ["out.css"]);
    expect(await make({ "a.json": "A1", "b.json": "B1" })).toEqual({ "a.json": "A2", "out.css": "A2|B1" });
    expect(await rebuilt(core, { "a.json": "A1", "out.css": "x" }, ["out.css"])({ "a.json": "A0", "b.json": "B", "out.css": "A1|B" })).toEqual({
      "a.json": "A1",
    });
  });

  it("writes changes as they are when nothing is generated, and refuses a build that fails", async () => {
    expect(await rebuilt(core, { "a.json": "A2" }, [])({})).toEqual({ "a.json": "A2" });
    const failing = {
      build: (): Promise<BuildResult> =>
        Promise.resolve({ files: {}, diagnostics: { version: 1, errors: [{ rule: "alias-cycle", severity: "error", file: "a.json", path: "", message: "" }], warnings: [] } } as unknown as BuildResult),
    };
    await expect(rebuilt(failing, { "a.json": "A2", "out.css": "x" }, ["out.css"])({})).rejects.toThrow("alias-cycle");
  });
});
