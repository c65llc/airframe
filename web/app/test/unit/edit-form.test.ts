// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The edit forms' logic: a form starts from the record's fields as the core
// gives them, and an edit sends only the fields the user changed, so a
// field left alone is never rewritten. The diff and the lint delta are the
// core's; this only turns form text into tokenSet's and componentSet's set.

import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import type { Component, ValuesAxis, ValuesToken } from "@c65llc/airframe-core";

import { startColor } from "../../src/edit/ColorPicker.tsx";
import { contextLabel, modeKey, changedSet, componentFields, diffLines, inheritedFrom, tokenChoices, tokenFields } from "../../src/edit/form.ts";

const surface: ValuesToken = {
  name: "surface",
  path: ["surface"],
  tier: "semantic",
  component: "",
  type: "color",
  description: "",
  retired: false,
  file: "ds/semantic.tokens.json",
  line: 2,
  set: { $value: "{gray.50}", "modes.appearance:dark": "{gray.900}", "modes.density:compact": "{gray.100}" },
  varies: ["appearance"],
  values: [],
  names: [],
};
const axes: ValuesAxis[] = [
  { name: "appearance", values: ["light", "dark"], base: "light", binding: "runtime", explicitBase: true },
  { name: "density", values: ["compact", "standard"], base: "standard", binding: "runtime", explicitBase: true },
];

describe("tokenFields", () => {
  it("explains dimension objects and aliases for shared, density and added platform/environment values", () => {
    const dimension = { ...surface, type: "dimension", set: { $value: "{space.2}" } };
    const fields = tokenFields(dimension, axes, ["platform:macos+text-scale:large"]);
    const values = fields.filter((field) => field.key === "$value" || field.key.startsWith("modes."));
    expect(values.map((field) => field.key)).toContain("modes.platform:macos+text-scale:large");
    for (const field of values) {
      expect(field.hint).toContain('{"value":16,"unit":"px"}');
      expect(field.hint).toContain("rem");
      expect(field.hint).toContain('"{space.2}"');
    }
    expect(tokenFields(surface, axes)[0]?.hint).not.toContain('"unit"');
  });

  it("starts from the token: $value and mode values as JSON, the rest as text, a field per density value", () => {
    const f = tokenFields(surface, axes);
    expect(f.map((x) => [x.key, x.kind, x.initial])).toEqual([
      ["$value", "json", '"{gray.50}"'],
      ["$description", "text", ""],
      ["$type", "text", "color"],
      ["tier", "text", "semantic"],
      ["component", "text", ""],
      ["widget", "text", ""],
      ["emit", "list", ""],
      ["retired", "bool", "false"],
      ["figma.scopes", "json", ""],
      ["names.swift", "text", ""],
      ["names.kotlin", "text", ""],
      ["names.xaml", "text", ""],
      ["names.css", "text", ""],
      ["names.json", "text", ""],
      ["names.colorsets", "text", ""],
      ["names.tokens-studio", "text", ""],
      ["names.figma", "text", ""],
      ["names.resolver", "text", ""],
      ["names.storybook", "text", ""],
      ["names.sketch", "text", ""],
      ["names.sketch", "text", ""],
      ["modes.density:compact", "json", '"{gray.100}"'],
      ["modes.appearance:dark", "json", '"{gray.900}"'],
      ["modes.density:compact", "json", '"{gray.100}"'],
    ]);
    expect(f.find((x) => x.key === "modes.density:compact")?.group).toBe("density");
    expect(f.find((x) => x.key === "modes.appearance:dark")).toMatchObject({ group: "value", label: "Dark value", context: "dark", valueType: "color" });
  });

  it("offers xaml on a dimension token alone, starting from its set", () => {
    const pad = tokenFields({ ...surface, type: "dimension", set: { $value: "{space.2}", xaml: "thickness" } }, axes);
    expect(pad.find((x) => x.key === "xaml")).toMatchObject({ kind: "text", initial: "thickness", group: "details", removable: true });
    expect(pad.map((x) => x.key).indexOf("xaml")).toBe(pad.map((x) => x.key).indexOf("retired") + 1);
    expect(tokenFields(surface, axes).some((x) => x.key === "xaml")).toBe(false);
    // Emptying it removes the key, so the token is an x:Double again.
    expect(changedSet(pad, { xaml: "" }).set).toEqual({ xaml: null });
  });

  it("offers each density value the token has no value for yet, empty", () => {
    const f = tokenFields({ ...surface, set: { $value: "1px" } }, axes);
    expect(f.find((x) => x.key === "modes.density:compact")).toMatchObject({ initial: "", group: "density" });
    // The base value is $value itself: no field for it.
    expect(f.find((x) => x.key === "modes.density:standard")).toBeUndefined();
  });
});

describe("the colour picker's fields", () => {
  it("offers the picker on a colour token's value fields alone, starting from its resolved value", () => {
    const resolved = { ...surface, values: [{ value: "oklch(98% 0.004 250)", hex: "#f8fafc" }] };
    const f = tokenFields(resolved, axes);
    expect(f.filter((x) => x.color).map((x) => x.key)).toEqual(["$value", "modes.appearance:dark", "modes.density:compact"]);
    expect(f.find((x) => x.key === "$value")?.resolved).toBe("oklch(98% 0.004 250)");
    const space = tokenFields({ ...surface, type: "dimension", set: { $value: "{space.2}" } }, axes);
    expect(space.some((x) => x.color)).toBe(false);
  });

  it("starts from the field's OKLCH or sRGB literal, else the resolved value, else a default; it converts nothing itself", () => {
    const literal = '{"colorSpace":"oklch","components":[0.7,0.35,30]}';
    expect(startColor(literal, "oklch(10% 0 0)")).toEqual({ colorSpace: "oklch", components: [0.7, 0.35, 30] });
    expect(startColor('"{gray.50}"', "oklch(98% 0.004 250)")).toBe("oklch(98% 0.004 250)");
    // An sRGB literal goes to the core as written: gamut converts it.
    expect(startColor('{"colorSpace": "srgb", "components": [1, 0, 0]}', undefined)).toEqual({ colorSpace: "srgb", components: [1, 0, 0] });
    expect(startColor('{"colorSpace": "srgb", "hex": "#3366ff"}', "oklch(10% 0 0)")).toEqual({ colorSpace: "srgb", hex: "#3366ff" });
    expect(startColor('{"colorSpace": "display-p3", "components": [1, 0, 0]}', undefined)).toBe("oklch(60% 0.1 250)");
    expect(startColor("{not json", undefined)).toBe("oklch(60% 0.1 250)");
  });

  it("starts a relative colour (from) at what it resolves to, not at its expressions", () => {
    const derived = '{"colorSpace":"oklch","from":"{accent}","components":["l - 0.08","c","h"]}';
    expect(startColor(derived, "oklch(52% 0.15 255)")).toBe("oklch(52% 0.15 255)");
    expect(startColor(derived, undefined)).toBe("oklch(60% 0.1 250)");
  });
});

describe("changedSet", () => {
  const fields = tokenFields(surface, axes);

  it("is empty when nothing changed", () => {
    expect(changedSet(fields, {})).toEqual({ set: {}, problems: [] });
    expect(changedSet(fields, { $description: "" })).toEqual({ set: {}, problems: [] });
  });

  it("sends only the changed fields, JSON parsed, a list split, a flag as a boolean", () => {
    expect(
      changedSet(fields, {
        $value: ' { "colorSpace": "oklch", "components": [0.5, 0.1, 200] } ',
        $description: "The page.",
        emit: "css, swift",
        retired: "true",
      }),
    ).toEqual({
      set: {
        $value: { colorSpace: "oklch", components: [0.5, 0.1, 200] },
        $description: "The page.",
        emit: ["css", "swift"],
        retired: true,
      },
      problems: [],
    });
  });

  it("removes an emptied field (null), but never $value", () => {
    expect(changedSet(fields, { "modes.appearance:dark": "" }).set).toEqual({ "modes.appearance:dark": null });
    expect(changedSet(fields, { $value: "" })).toEqual({ set: {}, problems: ["$value: give a value; a token always has one"] });
  });

  it("removes a retired marker when the author clears the token flag", () => {
    const retired = tokenFields({ ...surface, retired: true, set: { ...surface.set, retired: true } }, axes);
    expect(changedSet(retired, { retired: "false" }).set).toEqual({ retired: null });
  });

  it("says which JSON field does not parse, and sends nothing then", () => {
    expect(changedSet(fields, { $value: "{gray.50}", $description: "x" })).toEqual({
      set: {},
      problems: ['$value: not JSON; an alias is written in quotes, such as "{gray.50}"'],
    });
  });
});

describe("componentFields", () => {
  const button: Component = {
    id: "button",
    noun: "Button",
    description: "",
    ruling: { ref: "@ruling:button", status: "ruled" },
    rulings: [{ ref: "@ruling:button", status: "ruled" }],
    variants: [],
    shared: false,
    hostedBy: "",
    hosts: [],
    tokens: [
      { name: "button-bg", tier: "component" },
      { name: "button-ink", tier: "component" },
    ],
    owners: ["web/src/button/**", "apple/Sources/Button*.swift"],
    implementations: { web: "web/src/Button.tsx" },
    consumers: {},
  };

  it("starts from the component: every field, and an implementation per platform", () => {
    const f = componentFields(button, ["web", "apple"]);
    expect(f.map((x) => [x.key, x.kind, x.initial])).toEqual([
      ["noun", "text", "Button"],
      ["description", "text", ""],
      ["ruling", "lines", "button"],
      ["tokens", "list", "button-bg, button-ink"],
      ["variants", "json", ""],
      ["owners", "lines", "web/src/button/**\napple/Sources/Button*.swift"],
      ["hostedBy", "text", ""],
      ["shared", "bool", "false"],
      ["contract.properties", "json", ""],
      ["contract.states", "json", ""],
      ["contract.events", "json", ""],
      ["implementations.web", "text", "web/src/Button.tsx"],
      ["implementations.apple", "text", ""],
    ]);
  });

  it("reopens readable runtime contract sections without preparing an unchanged edit", () => {
    const contract: NonNullable<Component["contract"]> = {
      properties: { text: { type: "string", default: "Café 漢字 🐟" }, enabled: { type: "boolean", default: true } },
      states: { disabled: { enabled: false } },
      events: { commit: ["text"], submit: ["text"] },
    };
    const fields = componentFields({ ...button, contract }, ["macos", "android"]);
    const initial: Record<string, string> = {};
    for (const [section, expected] of Object.entries(contract)) {
      const field = fields.find((field) => field.key === `contract.${section}`);
      if (!field) throw new Error(`Missing runtime contract field: ${section}`);
      expect(field.initial).toMatch(/^\{\n {2}"/);
      expect(JSON.parse(field.initial)).toEqual(expected);
      initial[field.key] = field.initial;
    }
    expect(changedSet(fields, initial)).toEqual({ set: {}, problems: [] });
  });

  it("sends owners one per line and an implementation as text", () => {
    const f = componentFields(button, ["web", "apple"]);
    expect(changedSet(f, { owners: "web/src/button/**\n\n web/src/ui/** ", "implementations.apple": "n/a: no button" }).set).toEqual({
      owners: ["web/src/button/**", "web/src/ui/**"],
      "implementations.apple": "n/a: no button",
    });
  });
});

describe("componentFields' ruling", () => {
  const two: Component = {
    id: "toolbar",
    noun: "",
    description: "",
    ruling: { ref: "@ruling:toolbar", status: "ruled" },
    rulings: [
      { ref: "@ruling:toolbar", status: "ruled" },
      { ref: "@ruling:chrome", status: "ruled" },
    ],
    variants: [],
    shared: true,
    hostedBy: "",
    hosts: [],
    tokens: [],
    owners: [],
    implementations: {},
    consumers: {},
  };

  it("starts from every ruling, one per line, and sends one as a string and several as a list", () => {
    const f = componentFields(two, []);
    expect(f.find((x) => x.key === "ruling")?.initial).toBe("toolbar\nchrome");
    expect(changedSet(f, { ruling: "toolbar" }).set).toEqual({ ruling: "@ruling:toolbar" });
    expect(changedSet(f, { ruling: "toolbar\n@ruling:chrome\nnew" }).set).toEqual({
      ruling: ["@ruling:toolbar", "@ruling:chrome", "@ruling:new"],
    });
  });
});

describe("diffLines", () => {
  it("marks each line of the core's unified diff by its first character, text as given", () => {
    expect(diffLines('--- a/x\n+++ b/x\n@@ -1 +1 @@\n-old\n+<img src=x onerror=alert(1)>\n same\n')).toEqual([
      { kind: "file", text: "--- a/x" },
      { kind: "file", text: "+++ b/x" },
      { kind: "hunk", text: "@@ -1 +1 @@" },
      { kind: "del", text: "-old" },
      { kind: "add", text: "+<img src=x onerror=alert(1)>" },
      { kind: "same", text: " same" },
    ]);
  });
});


describe("canonical token writer field coverage (#106)", () => {
  it("offers every exact core writable key and each name format accepted by the token schema", () => {
    const coreWriter = readFileSync(new URL("../../../../internal/mcp/tools_write.go", import.meta.url), "utf8");
    const declaredKeys = /var tokenKeys = \[\]string\{([^}]+)\}/.exec(coreWriter)?.[1];
    expect(declaredKeys).toBeDefined();
    const coreKeys = JSON.parse(`[${declaredKeys?.trim().replace(/,\s*$/, "")}]`) as string[];
    const schema = JSON.parse(readFileSync(new URL("../../../../internal/schema/tokens.schema.json", import.meta.url), "utf8")) as {
      $defs: { airframe: { properties: { names: { propertyNames: { enum: string[] } } } } };
    };
    const formats = schema.$defs.airframe.properties.names.propertyNames.enum;
    const fields = tokenFields({ ...surface, type: "dimension", set: { $value: { value: 8, unit: "px" } } }, axes);
    const keys = fields.filter((field) => !field.key.startsWith("modes.")).map((field) => field.key).sort();
    expect(keys).toEqual([...coreKeys, ...formats.map((format) => `names.${format}`)].sort());
    expect(fields.find((field) => field.key === "modes.density:compact")).toBeDefined();
    expect(fields.find((field) => field.key === "names.resolver")).toMatchObject({ label: "Resolver name", hint: "Only the generated spelling is supported for this format; leave empty to use it" });
    expect(fields.find((field) => field.key === "names.sketch")).toMatchObject({ label: "Sketch name", hint: "Only the generated spelling is supported for this format; leave empty to use it" });
  });

  it("edits or resets exact Figma scopes while preserving explicit empty and inference", () => {
    const inferred = tokenFields(surface, axes);
    expect(inferred.find((field) => field.key === "figma.scopes")).toMatchObject({ initial: "", kind: "json", removable: true });
    expect(changedSet(inferred, { "figma.scopes": "[]" })).toEqual({ set: { "figma.scopes": [] }, problems: [] });
    const explicit = tokenFields({ ...surface, set: { ...surface.set, "figma.scopes": ["ALL_FILLS"] } }, axes);
    expect(explicit.find((field) => field.key === "figma.scopes")?.initial).toBe('["ALL_FILLS"]');
    expect(changedSet(explicit, { "figma.scopes": "" }).set).toEqual({ "figma.scopes": null });
    expect(changedSet(explicit, { "figma.scopes": '"ALL_FILLS"' }).problems.join(" ")).toContain("JSON array");
    expect(changedSet(explicit, { "figma.scopes": "[1]" }).problems.join(" ")).toContain("JSON array");
  });

  it("round-trips every writable name field with the fixed-format contract made explicit", () => {
    const coreConfig = readFileSync(new URL("../../../../internal/config/config.go", import.meta.url), "utf8");
    const fixedList = /var FixedNaming = \[\]string\{([^}]+)\}/.exec(coreConfig)?.[1];
    expect(fixedList).toBeDefined();
    const fixed = JSON.parse(`[${fixedList?.trim().replace(/,\s*$/, "")}]`) as string[];
    const names: Record<string, string> = {
      css: "--surface", json: "surface", swift: "surfaceApple", colorsets: "Surface",
      kotlin: "surfaceAndroid", xaml: "SurfaceWindows", "tokens-studio": "surface", figma: "surface",
    };
    for (const [format, name] of Object.entries(names)) {
      const key = `names.${format}`;
      const fields = tokenFields(surface, axes);
      expect(fields.find((field) => field.key === key)?.hint?.includes("Only the generated spelling")).toBe(fixed.includes(format));
      expect(changedSet(fields, { [key]: name }).set).toEqual({ [key]: name });
      const authored = tokenFields({ ...surface, set: { ...surface.set, [key]: name } }, axes);
      expect(authored.find((field) => field.key === key)?.initial).toBe(name);
      expect(changedSet(authored, { [key]: "" }).set).toEqual({ [key]: null });
    }
  });
});

describe("outliner property and environment authoring (#106)", () => {
  it("offers all configured single-axis contexts even before an override exists", () => {
    const fields = tokenFields({ ...surface, set: { $value: "{gray.50}" } }, axes);
    expect(fields.find((field) => field.key === "modes.appearance:dark")).toMatchObject({ initial: "", removable: true });
  });
  it("preserves and edits widget ownership and every native name override", () => {
    const fields = tokenFields({ ...surface, set: { ...surface.set, widget: "outline-row", "names.kotlin": "outlineGap" } }, axes);
    expect(fields.find((field) => field.key === "widget")).toMatchObject({ initial: "outline-row" });
    expect(fields.find((field) => field.key === "names.kotlin")).toMatchObject({ initial: "outlineGap" });
    expect(changedSet(fields, { "names.kotlin": "" }).set).toEqual({ "names.kotlin": null });
  });
  it("offers an explicitly added combined context without rewriting another override", () => {
    const fields = tokenFields(surface, axes, ["appearance:dark+density:compact"]);
    expect(changedSet(fields, { "modes.appearance:dark+density:compact": '"{gray.900}"' }).set)
      .toEqual({ "modes.appearance:dark+density:compact": "{gray.900}" });
  });
});


describe("modeKey", () => {
  it("preserves explicit base constraints, canonicalizes and rejects invalid choices", () => {
    expect(modeKey(axes, { density: "compact", appearance: "dark" })).toBe("appearance:dark+density:compact");
    expect(modeKey(axes, { appearance: "light" })).toBe("appearance:light");
    expect(modeKey(axes, { appearance: "light", density: "compact" })).toBe("appearance:light+density:compact");
    expect(modeKey(axes, {})).toBeNull();
    expect(modeKey(axes, { appearance: "wrong" })).toBeNull();
    expect(modeKey(axes, { unknown: "dark" })).toBeNull();
    expect(modeKey([{ name: "platform", values: ["macos", "android"], binding: "build" }], { platform: "android" })).toBe("platform:android");
  });
});


it("refuses duplicate names in every contract map before serialization discards a member", () => {
  for (const key of ["contract.properties","contract.states","contract.events"]) {
    const fields = [{key,label:key,kind:"json" as const,initial:"{}",group:"fields" as const,removable:true}];
    for (const text of ['{"same":{},"same":{}}','{"preset":{"text":"first","text":"second"}}']) {
      const changed=changedSet(fields,{[key]:text});
      expect(changed.set).toEqual({}); expect(changed.problems.join(" ")).toContain("duplicate");
    }
  }
});

describe("tokenChoices", () => {
  const gray50: ValuesToken = { ...surface, name: "gray-50", path: ["gray", "50"], tier: "primitive", set: {} };
  const button: ValuesToken = { ...surface, name: "button-bg", path: ["button", "bg"], tier: "component", component: "button", set: { widget: "toolbar" } };
  const gap: ValuesToken = { ...surface, name: "gap", path: ["gap"], type: "dimension", set: {} };
  const old: ValuesToken = { ...surface, name: "old-ink", path: ["old", "ink"], retired: true, set: {} };

  it("should offer the project's components and widgets, and same-type live tokens to alias", () => {
    expect(tokenChoices(surface, [surface, gray50, button, gap, old])).toEqual({
      components: ["button"],
      widgets: ["toolbar"],
      // A component's token reads this tier, not the other way round.
      aliases: { color: ["gray.50"], dimension: ["gap"] },
    });
  });

  it("should not offer a token that already takes its value from this one", () => {
    const direct: ValuesToken = { ...surface, name: "panel", path: ["panel"], set: { $value: "{surface}" } };
    const inDark: ValuesToken = { ...surface, name: "card", path: ["card"], set: { $value: "{gray.50}", "modes.appearance:dark": "{panel}" } };
    const free: ValuesToken = { ...surface, name: "page", path: ["page"], set: { $value: "{gray.50}" } };
    expect(tokenChoices(surface, [surface, gray50, direct, inDark, free]).aliases["color"]).toEqual(["gray.50", "page"]);
  });

  it("should show a movement's reduced value beside it, and dark only where it has one", () => {
    const enter: ValuesToken = { ...surface, name: "enter", path: ["enter"], type: "transition", set: {} };
    const motion: ValuesAxis = { name: "motion", values: ["full", "reduced"], base: "full", binding: "runtime", explicitBase: false };
    const fields = tokenFields(enter, [...axes, motion]);
    expect(fields.filter((f) => f.group === "value").map((f) => [f.key, f.context])).toEqual([["$value", "full"], ["modes.motion:reduced", "reduced"]]);
    expect(fields.some((f) => f.key === "modes.appearance:dark")).toBe(false);
    expect(tokenFields({ ...enter, set: { "modes.appearance:dark": "{x}" } }, [...axes, motion]).some((f) => f.key === "modes.appearance:dark")).toBe(true);
  });

  it("should say a mode key in words, with or without its modes prefix", () => {
    expect(contextLabel("appearance:light+density:standard")).toBe("Light, standard");
    expect(contextLabel("modes.appearance:dark")).toBe("Dark");
  });

  it("should ask whether a curve is a spring where the field's value applies", () => {
    const enter: ValuesToken = { ...surface, name: "enter", path: ["enter"], type: "transition", set: {} };
    const fields = tokenFields(enter, axes, [], undefined, undefined, (path, key) => path === "ease.settle" && key === "$value");
    const isSpring = (key: string, path: string) => fields.find((f) => f.key === key)?.aliases?.isSpring?.(path);
    expect(isSpring("$value", "ease.settle")).toBe(true);
    expect(isSpring("$value", "ease.plain")).toBe(false);
    expect(isSpring("modes.density:compact", "ease.settle")).toBe(false);
  });

  it("should inherit from the most specific other value that applies", () => {
    const token: ValuesToken = { ...surface, set: { $value: "{a}", "modes.appearance:dark": "{b}", "modes.density:compact": "{c}" } };
    const fields = tokenFields(token, axes, ["appearance:dark+density:compact"]);
    const from = (key: string, texts: Record<string, string> = {}) => {
      const field = fields.find((f) => f.key === key);
      if (!field) throw new Error(`no field ${key}`);
      return inheritedFrom(fields, field, (f) => texts[f.key] ?? f.initial)?.key;
    };
    expect(from("modes.appearance:dark")).toBe("$value");
    expect(from("modes.appearance:dark+density:compact")).toBe("modes.appearance:dark");
    expect(from("modes.appearance:dark+density:compact", { "modes.appearance:dark": "" })).toBe("modes.density:compact");
    expect(from("$value")).toBeUndefined();
  });

  it("should give the form tier, component and widget suggestions and the alias list", () => {
    const fields = tokenFields(surface, axes, [], tokenChoices(surface, [surface, gray50, button]));
    expect(fields.find((f) => f.key === "tier")?.choices).toEqual(["primitive", "semantic", "component"]);
    expect(fields.find((f) => f.key === "component")?.choices).toEqual(["button"]);
    expect(fields.find((f) => f.key === "widget")?.choices).toEqual(["toolbar"]);
    expect(fields.find((f) => f.key === "$value")?.aliases?.paths("color")).toEqual(["gray.50"]);
    expect(fields.find((f) => f.key === "modes.appearance:dark")?.aliases?.paths("color")).toEqual(["gray.50"]);
  });

  it("should leave out empty suggestion lists", () => {
    const fields = tokenFields(surface, axes, [], tokenChoices(surface, [surface]));
    expect(fields.find((f) => f.key === "component")?.choices).toBeUndefined();
    expect(fields.find((f) => f.key === "$value")?.aliases?.paths("color")).toEqual([]);
  });
});
