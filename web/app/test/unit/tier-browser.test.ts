// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The tier browser's view logic: which axes are columns and which the
// switcher sets, the contexts it asks the core for, and how rows group and
// filter. No value is computed here; every value is the core's.

import { describe, expect, it } from "vitest";
import type { ValuesAxis, ValuesToken } from "@c65llc/airframe-core";

import { columnsFor, defaultSelection, describeValue, filterRows, groupRows, layoutAxes, sameSelection, sectionColumns, visibleColumns } from "../../src/tokens/browse.ts";

const appearance: ValuesAxis = { name: "appearance", values: ["light", "dark"], base: "light", binding: "runtime" };
const density: ValuesAxis = { name: "density", values: ["compact", "standard", "relaxed"], base: "standard", binding: "runtime" };
const app: ValuesAxis = { name: "app", values: ["notes", "tasks"], base: "notes", binding: "build", fanOut: true };
const channel: ValuesAxis = { name: "channel", values: ["stable", "next"], base: "stable", binding: "build" };
const swatch: ValuesAxis = { name: "swatch", values: ["red", "teal"], base: "red", binding: "runtime", group: "accent" };

function tok(name: string, over: Partial<ValuesToken> = {}): ValuesToken {
  return {
    name,
    path: name.split("-"),
    tier: "semantic",
    component: "",
    type: "color",
    description: "",
    retired: false,
    file: "ds/a.tokens.json",
    line: 1,
    set: {},
    varies: [],
    values: [],
    names: [],
    ...over,
  };
}

describe("layoutAxes", () => {
  it("makes runtime axes columns, appearance first, and build, fan-out and accent axes the switcher", () => {
    const l = layoutAxes([density, appearance, app, channel, swatch]);
    expect(l.main?.name).toBe("appearance");
    expect(l.extra.map((a) => a.name)).toEqual(["density"]);
    expect(l.switches.map((a) => a.name)).toEqual(["app", "channel", "swatch"]);
  });

  it("takes the first column axis as the main one when none is called appearance", () => {
    const l = layoutAxes([density, app]);
    expect(l.main?.name).toBe("density");
    expect(l.extra).toEqual([]);
  });

  it("has no main axis when there are no column axes", () => {
    expect(layoutAxes([app]).main).toBeNull();
    expect(layoutAxes([]).main).toBeNull();
  });

  it("leaves out a deferred axis, which has no values yet", () => {
    const deferred: ValuesAxis = { name: "brand", values: [], binding: "runtime", group: "accent" };
    expect(layoutAxes([appearance, deferred]).switches).toEqual([]);
  });
});

describe("defaultSelection and sameSelection", () => {
  it("starts each switch axis at its base", () => {
    expect(defaultSelection([app, swatch])).toEqual({ app: "notes", swatch: "red" });
  });

  it("keeps a selection whose values still exist and resets the rest", () => {
    expect(defaultSelection([app, swatch], { app: "tasks", swatch: "gone" })).toEqual({ app: "tasks", swatch: "red" });
  });

  it("compares selections by value", () => {
    expect(sameSelection({ a: "1" }, { a: "1" })).toBe(true);
    expect(sameSelection({ a: "1" }, { a: "2" })).toBe(false);
    expect(sameSelection({ a: "1" }, {})).toBe(false);
  });
});

describe("columnsFor", () => {
  it("is one column per appearance value, then density columns when a token varies on density, each under the switcher's values", () => {
    const l = layoutAxes([appearance, density, app]);
    const cols = columnsFor(l, { app: "tasks" }, [tok("gap", { varies: ["density"] })]);
    expect(cols.map((c) => [c.group, c.label, c.context])).toEqual([
      ["appearance", "light", { appearance: "light", app: "tasks" }],
      ["appearance", "dark", { appearance: "dark", app: "tasks" }],
      ["density", "compact", { density: "compact", app: "tasks" }],
      ["density", "standard", { density: "standard", app: "tasks" }],
      ["density", "relaxed", { density: "relaxed", app: "tasks" }],
    ]);
  });

  it("leaves out an extra axis no token varies on", () => {
    const l = layoutAxes([appearance, density]);
    expect(columnsFor(l, {}, [tok("surface", { varies: ["appearance"] })]).map((c) => c.group)).toEqual(["appearance", "appearance"]);
  });

  it("is one value column when there is no column axis", () => {
    expect(columnsFor(layoutAxes([app]), { app: "notes" }, [])).toEqual([
      { id: "value", group: "", label: "Value", axis: "", context: { app: "notes" } },
    ]);
  });
});

describe("groupRows", () => {
  it("sections by tier (primitive, semantic, component, others, untiered) and groups by the first path segment, in the core's order", () => {
    const sections = groupRows([
      tok("button-bg", { tier: "component", path: ["button", "bg"] }),
      tok("surface", { path: ["surface"] }),
      tok("gray-50", { tier: "primitive", path: ["gray", "50"] }),
      tok("blue-500", { tier: "primitive", path: ["blue", "500"] }),
      tok("gray-900", { tier: "primitive", path: ["gray", "900"] }),
      tok("odd", { tier: "", path: ["odd"] }),
      tok("brand-x", { tier: "brand", path: ["brand", "x"] }),
    ]);
    expect(sections.map((s) => [s.tier, s.groups.map((g) => [g.name, g.tokens.map((t) => t.name)])])).toEqual([
      [
        "primitive",
        [
          ["gray", ["gray-50", "gray-900"]],
          ["blue", ["blue-500"]],
        ],
      ],
      ["semantic", [["surface", ["surface"]]]],
      ["component", [["button", ["button-bg"]]]],
      ["brand", [["brand", ["brand-x"]]]],
      ["", [["odd", ["odd"]]]],
    ]);
  });

  it("groups a token with no path by its name", () => {
    expect(groupRows([tok("x", { path: [] })])[0]?.groups[0]?.name).toBe("x");
  });

  it("heads every group but a lone top-level token's, whose row already names it (#34)", () => {
    const sections = groupRows([
      tok("surface", { path: ["surface"] }),
      tok("ink", { path: ["ink"] }),
      tok("ink-faint", { path: ["ink", "faint"] }),
      tok("gray-50", { tier: "primitive", path: ["gray", "50"] }),
    ]);
    expect(sections.map((s) => s.groups.map((g) => [g.name, g.heading]))).toEqual([
      [["gray", true]],
      [
        ["surface", false],
        ["ink", true],
      ],
    ]);
  });
});

describe("filterRows", () => {
  const tokens = [
    tok("surface", { readable: { allowed: true, why: "semantic: readable by consumers" } }),
    tok("gray-50", { tier: "primitive", readable: { allowed: false, why: "primitive: not readable by consumers" } }),
    tok("ink"),
  ];

  it("keeps every token with no filter", () => {
    expect(filterRows(tokens, { hits: null, readable: false }).map((t) => t.name)).toEqual(["surface", "gray-50", "ink"]);
  });

  it("keeps find's hits, in the table's order", () => {
    expect(filterRows(tokens, { hits: ["ink", "surface"], readable: false }).map((t) => t.name)).toEqual(["surface", "ink"]);
  });

  it("keeps the tokens the file may read", () => {
    expect(filterRows(tokens, { hits: null, readable: true }).map((t) => t.name)).toEqual(["surface"]);
  });
});

describe("describeValue", () => {
  it("says a colour by its hex and OKLCH, as the core gives them", () => {
    expect(describeValue({ value: "oklch(0.5 0.1 200)", hex: "#336677" })).toEqual({
      kind: "color",
      hex: "#336677",
      text: "oklch(0.5 0.1 200)",
    });
  });

  it("says anything else by its value, and a missing value by why", () => {
    expect(describeValue({ value: "8px" })).toEqual({ kind: "value", text: "8px" });
    expect(describeValue({ error: "token \"x\" has no value for this context" })).toEqual({
      kind: "error",
      text: 'token "x" has no value for this context',
    });
    expect(describeValue(undefined)).toEqual({ kind: "error", text: "no value" });
  });
});

describe("visible column indexes", () => {
  it("hides unused density columns for a filtered browse while retaining each value index", () => {
    const layout = layoutAxes([appearance, density]);
    const gap = tok("gap", { varies: ["density"] });
    const surface = tok("surface", { varies: ["appearance"] });
    const columns = columnsFor(layout, {}, [gap, surface], true);

    expect(visibleColumns(columns, [surface], false).map(({ index }) => index)).toEqual([0, 1]);
    expect(visibleColumns(columns, [gap], false).map(({ index }) => index)).toEqual([0, 1, 2, 3, 4]);
    expect(visibleColumns(columns, [surface], true).map(({ index }) => index)).toEqual([0, 1, 2, 3, 4]);
  });

  it("lets the operator reveal extra axes used by none of the project’s tokens", () => {
    const layout = layoutAxes([appearance, density]);
    expect(columnsFor(layout, {}, [tok("surface")], true)).toHaveLength(5);
  });
});

describe("sectionColumns", () => {
  const layout = layoutAxes([appearance, density]);
  const columns = columnsFor(layout, {}, [tok("ink", { varies: ["appearance", "density"] })], true);

  it("should show one shared column for a tier whose tokens never vary on the main axis", () => {
    const shown = sectionColumns(columns, [tok("grey-50", { varies: [] })], false);
    expect(shown.map(({ column, index }) => [column.label, index])).toEqual([["Every appearance", 0]]);
  });

  it("should keep every main column when a token in the tier varies on it", () => {
    const shown = sectionColumns(columns, [tok("ink", { varies: ["appearance"] })], false);
    expect(shown.map(({ column }) => column.label)).toEqual(["light", "dark"]);
  });

  it("should keep every column when asked to show the hidden ones", () => {
    expect(sectionColumns(columns, [tok("grey-50", { varies: [] })], true)).toHaveLength(columns.length);
  });

  it("should keep a lone value column when there is no main axis", () => {
    const single = columnsFor(layoutAxes([]), {}, []);
    expect(sectionColumns(single, [tok("grey-50", { varies: [] })], false).map(({ column }) => column.label)).toEqual(["Value"]);
  });
});
