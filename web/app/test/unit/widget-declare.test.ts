// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import type { DeclareWidgetResult, Files } from "@c65llc/airframe-core";
import { describe, expect, it, vi } from "vitest";

import { declarationChanges, declaredNotice, readStarboard } from "../../src/widget-declare.ts";

const SB = { "starboard.yaml": "version: 1\n", "docs/flows/screens.yaml": "widgets: {}\n" };

/** fakeCore asks for each Starboard file in turn, then lists one widget. */
function fakeCore(plan: Partial<DeclareWidgetResult> = {}) {
  const declareWidget = vi.fn(async (_files: Files, starboard: Files, id = "") => {
    for (const path of Object.keys(SB)) if (!Object.hasOwn(starboard, path)) return { needs: [path], widgets: [] };
    if (id === "") return { widgets: [{ id: "card", title: "Card" }] };
    return { widgets: [{ id: "card", title: "Card" }], file: "design-system/widgets/card.tokens.json", ...plan };
  });
  return { declareWidget };
}

describe("readStarboard", () => {
  it("reads what core asks for, then lists the widgets", async () => {
    const core = fakeCore();
    const read = vi.fn(async (p: string) => SB[p as keyof typeof SB] ?? null);
    const r = await readStarboard(core, { read, readAll: vi.fn() }, {});
    expect(r).toEqual({ starboard: SB, widgets: [{ id: "card", title: "Card" }] });
    expect(read.mock.calls.map((c) => c[0])).toEqual(["starboard.yaml", "docs/flows/screens.yaml"]);
  });

  it("reads through readAll on a host that cannot read one file", async () => {
    const readAll = vi.fn(async () => ({ ...SB }));
    const r = await readStarboard(fakeCore(), { readAll }, {});
    expect("widgets" in r && r.widgets).toEqual([{ id: "card", title: "Card" }]);
    expect(readAll).toHaveBeenCalledTimes(1);
  });

  it("says which file is missing", async () => {
    expect(await readStarboard(fakeCore(), { read: async () => null, readAll: vi.fn() }, {})).toEqual({ missing: "starboard.yaml" });
    expect(await readStarboard(fakeCore(), { readAll: async () => ({ "starboard.yaml": "x" }) }, {})).toEqual({ missing: "docs/flows/screens.yaml" });
  });

  it("stops when core asks for a file it was given", async () => {
    const core = { declareWidget: vi.fn(async () => ({ needs: ["starboard.yaml"], widgets: [] })) };
    expect(await readStarboard(core, { read: async () => "version: 1\n", readAll: vi.fn() }, {})).toEqual({ missing: "starboard.yaml" });
  });
});

describe("declarationChanges", () => {
  it("is the files the plan changes", async () => {
    const file = "design-system/widgets/card.tokens.json";
    const core = fakeCore({ files: { [file]: "{}\n", "design-system/components/card.yaml": "same\n" }, minted: [{ name: "card-box-surface", target: "surface" }] });
    const { changes, result } = await declarationChanges(core, { "design-system/components/card.yaml": "same\n" }, SB, "card");
    expect(changes).toEqual({ [file]: "{}\n" });
    expect(result.minted).toHaveLength(1);
  });

  it("refuses a plan that leaves errors, naming the first", async () => {
    const core = fakeCore({ refused: true, diagnostics: { version: 1, errors: [{ message: "alias loops" } as never], warnings: [] } });
    await expect(declarationChanges(core, {}, SB, "card")).rejects.toThrow("would have errors with the widget's tokens (alias loops)");
    const bare = fakeCore({ refused: true });
    await expect(declarationChanges(bare, {}, SB, "card")).rejects.toThrow(/tokens$/);
  });
});

describe("declaredNotice", () => {
  const result = { widgets: [], file: "design-system/widgets/card.tokens.json", minted: [{ name: "a", target: "b" }] };
  it("says where the tokens went and what comes next", () => {
    expect(declaredNotice("saved", "card", result)).toBe(
      "Declared widget card: 1 token in design-system/widgets/card.tokens.json. Run Build Outputs, then point the widget's styles at these tokens in Starboard.",
    );
    expect(declaredNotice("pending", "card", { ...result, minted: [] })).toBe("Widget card's 0 tokens (design-system/widgets/card.tokens.json) are ready to download with your other changes.");
    expect(declaredNotice("failed", "card", result)).toBeNull();
  });
});
