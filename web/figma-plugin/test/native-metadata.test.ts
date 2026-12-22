// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import test from "node:test";
import { FigmaPlanningError, planNativeVariables, readNativeModes } from "../src/index.ts";
import type { NativeModeFile } from "../src/index.ts";

function file(collection: string, mode: string, records: Record<string, unknown>): NativeModeFile {
  return { path: `${collection}/${mode}.tokens.json`, text: JSON.stringify({ $extensions: { "com.figma.modeName": mode }, ...records }) };
}
function token(type: string, value: unknown, metadata: Record<string, unknown> = {}, description = "") {
  return { $type: type, $value: value, $description: description, $extensions: metadata };
}
function plan(...files: NativeModeFile[]) {
  return planNativeVariables(readNativeModes(files));
}
function refuses(callback: () => unknown, reason: RegExp) {
  assert.throws(callback, (error: unknown) => error instanceof FigmaPlanningError && reason.test(error.message));
}

test("normalizes global metadata once while retaining all independent mode cells", () => {
  const source = { "com.figma.scopes": ["FONT_STYLE", "GAP"], "com.figma.codeSyntax": { iOS: "Tokens.gap", WEB: "var(--gap)" }, "com.figma.hiddenFromPublishing": true };
  const other = { ...source, "com.figma.scopes": ["GAP", "FONT_WEIGHT"], "com.figma.codeSyntax": { WEB: "var(--gap)", iOS: "Tokens.gap" } };
  const result = plan(file("Tokens", "light", { gap: token("number", 4, source, "Gap") }), file("Tokens", "dark", { gap: token("number", 8, other, "Gap") }));
  assert.deepEqual(result, [{
    collection: "Tokens", name: "gap", type: "FLOAT",
    metadata: { description: "Gap", scopes: ["FONT_WEIGHT", "GAP"], codeSyntax: { WEB: "var(--gap)", iOS: "Tokens.gap" }, hiddenFromPublishing: true },
    values: [{ mode: "light", value: { kind: "literal", value: 4 } }, { mode: "dark", value: { kind: "literal", value: 8 } }],
  }]);
  const color = { colorSpace: "srgb", components: [0, 0, 0] };
  const normalized = plan(file("Tokens", "Value", {
    ink: token("color", color, { "com.figma.scopes": ["STROKE"] }),
    font: token("fontFamily", "Inter", { "com.figma.scopes": ["FONT_STYLE"] }),
    empty: token("number", 4, { "com.figma.scopes": [] }),
    absent: token("number", 4),
    timing: token("duration", { unit: "ms", value: 200 }, { "com.figma.scopes": [] }),
  }));
  assert.deepEqual(normalized.map(v => v.metadata.scopes), [["STROKE_COLOR"], ["FONT_STYLE"], [], null, null]);
});

test("rejects incompatible, ambiguous and inconsistent native metadata", () => {
  const bad: Array<[string, unknown, Record<string, unknown>, RegExp]> = [
    ["number", 4, { "com.figma.scopes": "GAP" }, /scope array/],
    ["number", 4, { "com.figma.scopes": [3] }, /scope name/],
    ["number", 4, { "com.figma.scopes": ["STROKE_COLOR"] }, /not supported/],
    ["number", 4, { "com.figma.scopes": ["FONT_STYLE", "FONT_WEIGHT"] }, /duplicate scope/],
    ["number", 4, { "com.figma.scopes": ["ALL_SCOPES", "GAP"] }, /ALL_SCOPES/],
    ["color", { colorSpace: "srgb", components: [0,0,0] }, {"com.figma.scopes": ["ALL_FILLS","FRAME_FILL"]}, /ALL_FILLS/],
    ["number", 4, { "com.figma.scopes": ["FONT_VARIATIONS"] }, /not supported/],
    ["duration", { unit: "ms", value: 1 }, { "com.figma.scopes": ["ALL_SCOPES"] }, /not supported/],
    ["number", 4, { "com.figma.codeSyntax": [] }, /code syntax/],
    ["number", 4, { "com.figma.codeSyntax": { IOS: "bad" } }, /code syntax platform/],
    ["number", 4, { "com.figma.codeSyntax": { WEB: 4 } }, /code syntax value/],
    ["number", 4, { "com.figma.hiddenFromPublishing": 1 }, /publishing visibility/],
  ];
  for (const [type, value, metadata, reason] of bad) refuses(() => plan(file("Tokens", "Value", { x: token(type, value, metadata) })), reason);
  for (const [metadata, description] of [
    [{"com.figma.scopes": []}, "Same"],
    [{"com.figma.codeSyntax": {WEB: "other"}}, "Same"],
    [{"com.figma.hiddenFromPublishing": true}, "Same"],
    [{}, "Different"],
  ] as const) {
    refuses(() => plan(file("Tokens","light",{x:token("number",1,{},"Same")}), file("Tokens","dark",{x:token("number",2,metadata,description)})), /metadata differs across modes/);
  }
});

test("distinguishes actual alias cycles from mutually exclusive mode edges", () => {
  const a = file("Tokens", "light", { a: token("number", "{b}"), b: token("number", 1) });
  const b = file("Tokens", "dark", { a: token("number", 2), b: token("number", "{a}") });
  assert.equal(plan(a,b).length, 2);
  refuses(() => plan(file("Tokens","Value",{a:token("number","{a}")})), /alias cycle/);
  refuses(() => plan(file("Tokens","Value",{a:token("number","{b}"),b:token("number","{a}")})), /alias cycle/);
  const cross = (collection: string, name: string) => ({ "com.figma.aliasData": { targetVariableSetName: collection, targetVariableName: name } });
  refuses(() => plan(
    file("First","light",{a:token("number",1,cross("Second","b"))}), file("First","dark",{a:token("number",2)}),
    file("Second","light",{b:token("number",3)}), file("Second","dark",{b:token("number",4,cross("First","a"))}),
  ), /alias cycle/);
});

test("bounds ambiguous alias analyses before expanding independent mode products", () => {
  const contextFiles = (collectionCount: number) => Array.from({ length: collectionCount }, (_, index) => [
    file(`Collection${index}`, "light", { x: token("number", 1) }),
    file(`Collection${index}`, "dark", { x: token("number", 2) }),
  ]).flat();
  const cycleLight = { a: token("number", "{b}"), b: token("number", 1) };
  const cycleDark = { a: token("number", 2), b: token("number", "{a}") };
  refuses(() => plan(
    file("Tokens", "light", cycleLight), file("Tokens", "dark", cycleDark),
    ...contextFiles(12),
  ), /4,096 independent mode combinations/);
  const many = Object.fromEntries(Array.from({ length: 2_000 }, (_, index) => [`token-${index}`, token("number", index)]));
  refuses(() => plan(
    file("Tokens", "light", {...cycleLight, ...many}),
    file("Tokens", "dark", {...cycleDark, ...many}),
    ...contextFiles(11),
  ), /8 million variable-context evaluations/);
});

test("the real app-design source has consistent variable metadata and no selectable cycles", () => {
  const root = new URL("../../../internal/emit/testdata/figma/app-design/", import.meta.url);
  const files: NativeModeFile[] = [];
  // Counted from the files themselves: the app's design changes, and this is
  // about every variable in it being planned once with a cell for each mode.
  const variables = new Set<string>();
  let cells = 0;
  const count = (collection: string, name: string, node: unknown): void => {
    if (typeof node !== "object" || node === null) return;
    if (Object.hasOwn(node, "$value")) {
      variables.add(`${collection}:${name}`);
      cells++;
      return;
    }
    for (const [key, child] of Object.entries(node)) if (!key.startsWith("$")) count(collection, `${name}/${key}`, child);
  };
  for (const entry of readdirSync(root, { withFileTypes: true }).filter(e=>e.isDirectory())) {
    for (const name of readdirSync(new URL(`${entry.name}/`, root)).filter(n=>n.endsWith(".tokens.json"))) {
      const path = `${entry.name}/${name}`;
      const text = readFileSync(new URL(path,root),"utf8");
      files.push({path,text});
      count(entry.name, "", JSON.parse(text));
    }
  }
  const result = planNativeVariables(readNativeModes(files));
  assert.ok(variables.size > 200, "the app's design holds its whole palette");
  assert.equal(result.length, variables.size);
  assert.equal(result.flatMap(v=>v.values).length, cells);
});
