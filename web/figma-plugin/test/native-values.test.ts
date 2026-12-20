// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import test from "node:test";
import { FigmaPlanningError, projectNativeValues, readNativeModes } from "../src/index.ts";
import type { NativeModeFile } from "../src/index.ts";

function file(collection: string, mode: string, tokens: Record<string, unknown>): NativeModeFile {
  return { path: `${collection}/${mode}.tokens.json`, text: JSON.stringify({ $extensions: { "com.figma.modeName": mode }, ...tokens }) };
}
function token(type: string, value: unknown, extensions: Record<string, unknown> = {}): Record<string, unknown> {
  return { $type: type, $value: value, $extensions: extensions };
}
function refuses(callback: () => unknown, reason: RegExp): void {
  assert.throws(callback, (error: unknown) => error instanceof FigmaPlanningError && reason.test(error.message));
}

test("projects native literals into actual Figma scalar and easing shapes without mutation", () => {
  const source = readNativeModes([file("Tokens", "Value", {
    ink: token("color", { colorSpace: "srgb", components: [0.1, 0.2, 0.3], alpha: 0.4 }),
    red: token("color", { colorSpace: "hsl", components: [0, 100, 50] }),
    gray: token("color", { colorSpace: "hsl", components: ["none", 0, 20] }),
    size: token("dimension", { value: 8, unit: "px" }),
    rem: token("dimension", { value: 2, unit: "rem" }),
    number: token("number", -1.5), weight: token("fontWeight", 500),
    family: token("fontFamily", "Inter"), empty: token("string", ""),
    delay: token("duration", { value: 150, unit: "ms" }), seconds: token("duration", { value: 0.4, unit: "s" }),
    curve: token("cubicBezier", [0.2, -0.1, 0.8, 1.2]),
  })]);
  const before = structuredClone(source);
  const projected = projectNativeValues(source, 20);
  assert.deepEqual(source, before);
  const variables = projected[0]?.variables.map(({ name, type, value }) => ({ name, type, value }));
  assert.deepEqual(variables, [
    { name: "ink", type: "COLOR", value: { kind: "literal", value: { r: 0.1, g: 0.2, b: 0.3, a: 0.4 } } },
    { name: "red", type: "COLOR", value: { kind: "literal", value: { r: 1, g: 0, b: 0, a: 1 } } },
    { name: "gray", type: "COLOR", value: { kind: "literal", value: { r: 0.2, g: 0.2, b: 0.2, a: 1 } } },
    { name: "size", type: "FLOAT", value: { kind: "literal", value: 8 } },
    { name: "rem", type: "FLOAT", value: { kind: "literal", value: 40 } },
    { name: "number", type: "FLOAT", value: { kind: "literal", value: -1.5 } },
    { name: "weight", type: "FLOAT", value: { kind: "literal", value: 500 } },
    { name: "family", type: "STRING", value: { kind: "literal", value: "Inter" } },
    { name: "empty", type: "STRING", value: { kind: "literal", value: "" } },
    { name: "delay", type: "TIMING", value: { kind: "literal", value: 0.15 } },
    { name: "seconds", type: "TIMING", value: { kind: "literal", value: 0.4 } },
    { name: "curve", type: "EASING", value: { kind: "literal", value: { type: "CUSTOM_CUBIC_BEZIER", easingFunctionCubicBezier: { x1: 0.2, y1: -0.1, x2: 0.8, y2: 1.2 } } } },
  ]);
});

test("resolves source paths and authoritative cross-collection alias data without borrowing foreign IDs", () => {
  const source = readNativeModes([
    file("Primitives", "Value", { group: { size: token("dimension", { unit: "px", value: 4 }) } }),
    file("Tokens", "light", { local: token("number", 2), alias: token("number", "{local}"), remote: { ...token("number", 4, { "com.figma.aliasData": { targetVariableName: "group/size", targetVariableSetName: "Primitives", targetVariableId: "published-key" } }), $description: "Remote size" } }),
    file("Tokens", "dark", { local: token("number", 3), alias: token("number", "{local}"), remote: token("number", 4, { "com.figma.aliasData": { targetVariableName: "group/size", targetVariableSetName: "Primitives" } }) }),
  ]);
  const result = projectNativeValues(source);
  assert.deepEqual(result[1]?.variables[1]?.value, { kind: "alias", collection: "Tokens", name: "local" });
  assert.deepEqual(result[1]?.variables[2]?.value, { kind: "alias", collection: "Primitives", name: "group/size" });
  assert.equal(result[1]?.variables[2]?.description, "Remote size");
  assert.deepEqual(result[1]?.variables[2]?.metadata, source[1]?.variables[2]?.metadata);
  assert.deepEqual(result[2]?.variables[2]?.value, { kind: "alias", collection: "Primitives", name: "group/size" });
});

test("refuses invalid value shapes, ranges and unsupported source types before planning writes", () => {
  const cases: Array<[string, unknown, RegExp]> = [
    ["boolean", true, /unsupported source type/], ["shadow", {}, /unsupported source type/],
    ["number", "12", /finite number/], ["fontWeight", 0, /fontWeight/], ["fontWeight", 1001, /fontWeight/],
    ["fontFamily", ["Inter"], /single nonempty/], ["fontFamily", " ", /single nonempty/], ["string", 12, /string value/],
    ["dimension", "3px", /unit object/], ["dimension", { unit: "em", value: 3 }, /dimension units/],
    ["duration", { unit: "px", value: 1 }, /duration units/], ["duration", { unit: "s", value: 1, extra: true }, /unit object/],
    ["color", {}, /color components/], ["color", { colorSpace: "srgb", components: [0, 0] }, /color components/],
    ["color", { colorSpace: "display-p3", components: [0, 0, 0] }, /color space/],
    ["color", { colorSpace: "srgb", components: [2, 0, 0] }, /color channels/],
    ["color", { colorSpace: "srgb", components: [0, 0, 0], alpha: null }, /alpha/],
    ["color", { colorSpace: "hsl", components: [360, 0, 0] }, /HSL channels/],
    ["color", { colorSpace: "hsl", components: ["none", 100, 0] }, /HSL channels/],
    ["cubicBezier", [0, 0, 1], /four/], ["cubicBezier", [2, 0, 1, 1], /x coordinates/],
    ["cubicBezier", [0, "x", 1, 1], /finite number/],
  ];
  for (const [type, value, reason] of cases) refuses(() => projectNativeValues(readNativeModes([file("Tokens", "Value", { x: token(type, value) })])), reason);
  const rem = readNativeModes([file("Tokens", "Value", { x: token("dimension", { unit: "rem", value: 1e308 }) })]);
  refuses(() => projectNativeValues(rem, 0), /rem base/);
  refuses(() => projectNativeValues(rem, 16), /converted value/);
  const tiny = readNativeModes([file("Tokens", "Value", { x: token("duration", { unit: "ms", value: 5e-324 }) })]);
  refuses(() => projectNativeValues(tiny), /converted value/);
});

test("refuses malformed, missing, ambiguous or incompatible alias targets and inconsistent mode inventories", () => {
  const create = (tokens: Record<string, unknown>) => readNativeModes([file("Tokens", "Value", tokens)]);
  refuses(() => projectNativeValues(create({ x: token("number", "{a..b}") })), /alias path/);
  refuses(() => projectNativeValues(create({ x: token("number", "{missing}") })), /target is missing/);
  refuses(() => projectNativeValues(create({ "a.b": token("number", 1), a: { b: token("number", 2) }, x: token("number", "{a.b}") })), /ambiguous alias/);
  refuses(() => projectNativeValues(create({ a: token("string", "x"), x: token("number", "{a}") })), /alias type/);
  for (const aliasData of [null, [], {}, { targetVariableName: "x", targetVariableSetName: 2 }]) {
    refuses(() => projectNativeValues(create({ x: token("number", 1, { "com.figma.aliasData": aliasData }) })), /alias data/);
  }
  refuses(() => projectNativeValues(create({ x: token("number", "{x}", { "com.figma.aliasData": { targetVariableName: "a", targetVariableSetName: "Elsewhere" } }) })), /two alias representations/);
  refuses(() => projectNativeValues(create({ x: token("number", 1, { "com.figma.aliasData": { targetVariableName: "a", targetVariableSetName: "Elsewhere" } }) })), /target is missing/);
  const first = file("Tokens", "light", { x: token("number", 1) });
  refuses(() => projectNativeValues(readNativeModes([first, file("Tokens", "dark", {})])), /mode inventory/);
  refuses(() => projectNativeValues(readNativeModes([first, file("Tokens", "dark", { y: token("number", 1) })])), /mode inventory/);
  refuses(() => projectNativeValues(readNativeModes([first, file("Tokens", "dark", { x: token("string", "a") })])), /type changes/);
  const mode = readNativeModes([first])[0];
  assert.ok(mode);
  const variable = mode.variables[0];
  assert.ok(variable);
  refuses(() => projectNativeValues([mode, mode]), /repeated mode/);
  refuses(() => projectNativeValues([{ ...mode, variables: [variable, variable] }]), /repeated variable/);
});

test("projects the repository's app-design native export with stable target identities", () => {
  const root = new URL("../../../internal/emit/testdata/figma/app-design/", import.meta.url);
  const inputs: NativeModeFile[] = [];
  for (const entry of readdirSync(root, { withFileTypes: true }).filter(item => item.isDirectory()).sort((a, b) => a.name.localeCompare(b.name))) {
    const collection = entry.name;
    const directory = new URL(`${collection}/`, root);
    for (const name of readdirSync(directory).sort()) {
      if (name.endsWith(".tokens.json")) inputs.push({ path: join(collection, name), text: readFileSync(new URL(name, directory), "utf8") });
    }
  }
  const result = projectNativeValues(readNativeModes(inputs));
  assert.equal(result.length, 8);
  assert.equal(result.flatMap(mode => mode.variables).length, 272);
  assert.equal(result.flatMap(mode => mode.variables).filter(variable => variable.value.kind === "alias").length, 174);
  assert.equal(result.flatMap(mode => mode.variables.filter(variable => variable.value.kind === "alias" && variable.value.collection !== mode.collection)).length, 160);
  assert.equal(result.flatMap(mode => mode.variables.filter(variable => variable.value.kind === "alias" && variable.value.collection === mode.collection)).length, 14);
});
