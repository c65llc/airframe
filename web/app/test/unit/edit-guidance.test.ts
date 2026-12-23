// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

// What the forms say about an edit before it is made: why it is refused,
// what contrast it leaves, and what else a removed mode value takes along.

import { describe, expect, it } from "vitest";
import type { ContrastCell, Diagnostic } from "@c65llc/airframe-core";

import { refusalText } from "../../src/edit/EditPage.tsx";
import { valuesOf, withoutMapping } from "../../src/edit/ModeAxisFields.tsx";
import { contrastSummary } from "../../src/edit/TokenContrast.tsx";
import { transitionParts } from "../../src/components/TokenInspector.tsx";
import { hrefFor, parseRoute } from "../../src/router.ts";
import { tokensWith } from "../../src/views/Modes.tsx";

const error = (message: string, severity: Diagnostic["severity"] = "error"): Diagnostic => ({ rule: "r", severity, file: "a.json", path: "", message });
const refused = (added: Diagnostic[], errors: Diagnostic[] = []) => ({
  refused: "refused: the edit would make airframe build fail (emit-failed); nothing was written. Preview it to see the lint report",
  lint: { version: 1 as const, errors, warnings: [] },
  lintDelta: { added, removed: [] },
});

describe("refusalText", () => {
  it("gives the errors the edit would add, not the core's words for an agent", () => {
    expect(refusalText(refused([error("cycle a → b → a"), error("late", "warn"), error("cycle a → b → a")]))).toBe("cycle a → b → a.");
    expect(refusalText(refused([], [error("one."), error("two")]))).toBe("one.; two.");
    expect(refusalText(refused([error("1"), error("2"), error("3"), error("4"), error("5")]))).toBe("1; 2; 3; and 2 more.");
  });

  it("falls back to the core's reason, and is nothing for an edit that can be saved", () => {
    expect(refusalText({ ...refused([]), refused: "refused: give a value" })).toBe("give a value");
    expect(refusalText({ lint: refused([]).lint, lintDelta: refused([]).lintDelta })).toBeUndefined();
  });
});

describe("contrastSummary", () => {
  const cell = (pass: boolean) => ({ pass }) as ContrastCell;
  it.each([
    [[true], "Its contrast check passes."],
    [[true, true], "All 2 checks pass."],
    [[false], "1 of 1 check fails."],
    [[true, false], "1 of 2 checks fail."],
    [[false, false], "2 of 2 checks fail."],
  ])("says %o as %s", (passes, text) => {
    expect(contrastSummary(passes.map(cell))).toBe(text);
  });
});

describe("a mode value taken off its axis", () => {
  it("takes its selector and its fallback with it", () => {
    const web = JSON.stringify({ attr: "data-theme", light: ":root", dark: [".dark"], also: { dark: "@media (x)", light: "@media (y)" } });
    expect(JSON.parse(withoutMapping(web, "dark"))).toEqual({ attr: "data-theme", light: ":root", also: { light: "@media (y)" } });
    expect(withoutMapping(JSON.stringify({ dark: ".dark", also: { dark: "@media (x)" } }), "dark")).toBe("");
    expect(withoutMapping("", "dark")).toBe("");
  });

  it("is counted on the tokens that still have one, combinations included", () => {
    const tokens = [{ set: { "modes.appearance:dark": 1 } }, { set: { "modes.appearance:dark+density:compact": 1 } }, { set: { "modes.appearance:darker": 1, $value: 1 } }];
    expect(tokensWith(tokens, "appearance", "dark")).toBe(2);
  });

  it("reads the names an axis lists, none when a file has them", () => {
    expect(valuesOf('["light","dark"]')).toEqual(["light", "dark"]);
    expect(valuesOf('"from accents.json"')).toEqual([]);
  });
});

describe("transitionParts", () => {
  const set = { $value: { duration: "{motion.duration.medium}", delay: { value: 0, unit: "ms" }, timingFunction: "{motion.ease.settle}" } };
  it("names the tokens a transition bundles, and says when its curve is a spring", () => {
    expect(transitionParts({ type: "transition", set, springs: [true] })).toEqual([
      { label: "Duration", text: "motion.duration.medium" },
      { label: "Easing", text: "motion.ease.settle, a spring" },
    ]);
    expect(transitionParts({ type: "color", set })).toEqual([]);
  });
});

describe("the tier browser's group in the address", () => {
  it.each([
    [{ name: "tokens", within: { tier: "primitive", group: "leaf" } }, "#/tokens?in=primitive/leaf"],
    [{ name: "tokens", token: "leaf-600", within: { tier: "primitive" } }, "#/tokens/leaf-600?in=primitive"],
    [{ name: "tokens", within: { tier: "", group: "a/b" } }, "#/tokens?in=/a%2Fb"],
  ] as const)("goes there and back: %o", (route, href) => {
    expect(hrefFor(route)).toBe(href);
    expect(parseRoute(href)).toEqual(route);
  });

  it.each(["#/contrast?in=primitive", "#/tokens?tier=primitive", "#/tokens?in=a/b/c", "#/tokens?in=%", "#/tokens?in=a?in=b"])("refuses %s", (href) => {
    expect(parseRoute(href)).toEqual({ name: "notFound" });
  });
});
