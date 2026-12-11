// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The contrast matrix, component inventory and usages views' logic: how
// the core's answers are laid out and filtered. No ratio, coverage or read
// is worked out here; each is the core's.

import { describe, expect, it } from "vitest";
import type { Component, ContrastCell, UsageRef } from "@c65llc/airframe-core";

import { contrastColumns, contrastRows, filterContrast, invariantsOf, minText, onLayers } from "../../src/contrast/matrix.ts";
import { coverage } from "../../src/inventory/coverage.ts";
import { byPlatform, readerLabel, viaLabel } from "../../src/usages/group.ts";

const cell = (over: Partial<ContrastCell>): ContrastCell => ({
  invariant: "ink-on-surface",
  fg: "ink",
  bg: "surface",
  context: "appearance:light",
  ratio: 12.3456,
  ratioText: "12.35:1",
  min: 4.5,
  pass: true,
  ...over,
});

const cells: ContrastCell[] = [
  cell({}),
  cell({ context: "appearance:dark", ratio: 11 }),
  cell({ invariant: "accent-text", fg: "accent-ink", bg: "accent", context: "app:notes+appearance:light", ratio: 5 }),
  cell({ invariant: "accent-text", fg: "accent-ink", bg: "accent", context: "app:notes+appearance:dark", ratio: 4.6 }),
  cell({ invariant: "accent-text", fg: "accent-ink", bg: "accent", context: "app:tasks+appearance:light", ratio: 2.1, pass: false }),
  cell({ invariant: "accent-text", fg: "accent-ink", bg: "accent", context: "app:tasks+appearance:dark", ratio: 4.8 }),
];

describe("contrast matrix", () => {
  it("has a column per context, in the core's order, grouped by the accent part with appearance beneath", () => {
    expect(contrastColumns(cells).map((c) => [c.key, c.group, c.label])).toEqual([
      ["appearance:light", "", "light"],
      ["appearance:dark", "", "dark"],
      ["app:notes+appearance:light", "app: notes", "light"],
      ["app:notes+appearance:dark", "app: notes", "dark"],
      ["app:tasks+appearance:light", "app: tasks", "light"],
      ["app:tasks+appearance:dark", "app: tasks", "dark"],
    ]);
  });

  it("keeps a group's columns together when the core varies appearance slowest", () => {
    const interleaved = ["app:notes+appearance:light", "app:tasks+appearance:light", "app:notes+appearance:dark", "app:tasks+appearance:dark"];
    expect(contrastColumns(interleaved.map((context) => cell({ context }))).map((c) => c.key)).toEqual([
      "app:notes+appearance:light",
      "app:notes+appearance:dark",
      "app:tasks+appearance:light",
      "app:tasks+appearance:dark",
    ]);
  });

  it("labels a context with no appearance by its pairs, and the empty context as every context", () => {
    expect(contrastColumns([cell({ context: "app:notes" }), cell({ context: "" })]).map((c) => [c.group, c.label])).toEqual([
      ["app: notes", "—"],
      ["", "every context"],
    ]);
  });

  it("has a row per pair of each invariant, holding its cells by context", () => {
    const rows = contrastRows(cells);
    expect(rows.map((r) => [r.invariant, r.fg, r.on, [...r.cells.keys()]])).toEqual([
      ["ink-on-surface", "ink", ["surface"], ["appearance:light", "appearance:dark"]],
      [
        "accent-text",
        "accent-ink",
        ["accent"],
        ["app:notes+appearance:light", "app:notes+appearance:dark", "app:tasks+appearance:light", "app:tasks+appearance:dark"],
      ],
    ]);
    expect(invariantsOf(cells)).toEqual(["ink-on-surface", "accent-text"]);
  });

  it("names a stacked background from the top layer down, one row per stack", () => {
    const stacked = [
      cell({ invariant: "row", fg: "label", bg: "selection", stack: ["sidebar", "selection"], composite: "#dcdcdc" }),
      cell({ invariant: "row", fg: "label", bg: "selection", stack: ["sidebar", "selection"], context: "appearance:dark" }),
      cell({ invariant: "row", fg: "label", bg: "selection", stack: ["window", "selection"] }),
    ];
    expect(onLayers(cell({ bg: "selection", stack: ["sidebar", "selection"] }))).toEqual(["selection", "sidebar"]);
    expect(onLayers(cell({}))).toEqual(["surface"]);
    expect(contrastRows(stacked).map((r) => [r.on, [...r.cells.keys()]])).toEqual([
      [["selection", "sidebar"], ["appearance:light", "appearance:dark"]],
      [["selection", "window"], ["appearance:light"]],
    ]);
  });

  it("filters to failing rows and the columns where they fail, and to one invariant", () => {
    const failing = filterContrast(cells, { failingOnly: true, invariant: "" });
    expect(failing.map((c) => c.context)).toEqual(["app:tasks+appearance:light"]);
    expect(filterContrast(cells, { failingOnly: false, invariant: "ink-on-surface" }).map((c) => c.context)).toEqual([
      "appearance:light",
      "appearance:dark",
    ]);
    expect(filterContrast(cells, { failingOnly: true, invariant: "ink-on-surface" })).toEqual([]);
  });

  it("writes the minimum as given", () => {
    expect(minText(4.5)).toBe("4.5");
    expect(minText(3)).toBe("3");
  });
});

const component = (over: Partial<Component>): Component => ({
  id: "button",
  noun: "Button",
  description: "",
  ruling: { ref: "", status: "none" },
  rulings: [],
  variants: [],
  shared: false,
  hostedBy: "",
  hosts: [],
  tokens: [],
  owners: [],
  implementations: {},
  consumers: {},
  ...over,
});

describe("coverage", () => {
  it("is each platform's implementation, its n/a reason, or missing, in the platforms' order", () => {
    const c = component({ implementations: { web: "web/src/Button.tsx", android: "n/a: no buttons there", stray: "x" } });
    expect(coverage(c, ["web", "apple", "android"])).toEqual([
      { platform: "web", kind: "file", text: "web/src/Button.tsx" },
      { platform: "apple", kind: "missing", text: "missing" },
      { platform: "android", kind: "na", text: "n/a: no buttons there" },
    ]);
  });
});

const ref = (over: Partial<UsageRef>): UsageRef => ({ platform: "web", file: "a.css", line: 1, col: 2, raw: "var(--x)", via: "direct", ...over });

describe("usages", () => {
  it("groups reads by platform in the core's order", () => {
    const refs = [ref({ platform: "apple" }), ref({}), ref({ platform: "apple", line: 9 })];
    expect(byPlatform(refs).map((g) => [g.platform, g.refs.map((r) => r.line)])).toEqual([
      ["apple", [1, 9]],
      ["web", [1]],
    ]);
  });

  it("says how a read got there and whose it is", () => {
    expect(viaLabel("direct")).toBe("direct");
    expect(viaLabel("wrapper:theme.space")).toBe("through wrapper theme.space");
    expect(viaLabel("something-else")).toBe("something-else");
    expect(readerLabel(ref({ owner: true }))).toBe("owner");
    expect(readerLabel(ref({ owner: false }))).toBe("not owner");
    expect(readerLabel(ref({ shared: true }))).toBe("shared");
    expect(readerLabel(ref({}))).toBe("");
  });
});
