// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import assert from "node:assert/strict";
import test from "node:test";
import { FigmaPlanningError, readNativeModes } from "../src/index.ts";

const file = (collection: string, mode: string, tokens: Record<string, unknown>) => ({
  path: `exports/${collection}/${mode}.tokens.json`,
  text: JSON.stringify({ ...tokens, $extensions: { "com.figma.modeName": mode } }),
});

function refuses(action: () => unknown, problem: RegExp): void {
  assert.throws(action, (error: unknown) =>
    error instanceof FigmaPlanningError && error.code === "invalid-source" && problem.test(error.message));
}

test("reads each selected native mode, with inherited types, root tokens, aliases and identity metadata", () => {
  const color = { colorSpace: "srgb", components: [1, 0, 0], alpha: 0.5 };
  const metadata = {
    "com.figma.variableId": "VariableID:1:2",
    "com.figma.aliasData": { targetVariableName: "red", targetVariableSetName: "Primitives" },
    "com.figma.scopes": ["ALL_FILLS"],
    "com.figma.hiddenFromPublishing": false,
    "com.figma.codeSyntax": { WEB: "var(--ink)" },
  };
  const primitives = file("Primitives", "Value", { red: { $type: "color", $value: color } });
  const light = file("Appearance", "light", { ink: { $type: "color", $description: "Ink", $root: { $value: color, $description: "Root ink", $extensions: metadata }, inverse: { $value: "{ink}" } } });
  const dark = file("Appearance", "dark", { ink: { $type: "color", $value: color } });
  const inputs = [primitives, light, dark];
  const before = structuredClone(inputs);
  assert.deepEqual(readNativeModes(inputs), [
    { collection: "Primitives", mode: "Value", path: primitives.path, variables: [
      { name: "red", type: "color", value: color, description: "", metadata: {} },
    ] },
    { collection: "Appearance", mode: "light", path: light.path, variables: [
      { name: "ink", type: "color", value: color, description: "Root ink", metadata },
      { name: "ink/inverse", type: "color", value: "{ink}", description: "", metadata: {} },
    ] },
    { collection: "Appearance", mode: "dark", path: dark.path, variables: [
      { name: "ink", type: "color", value: color, description: "", metadata: {} },
    ] },
  ]);
  assert.deepEqual(inputs, before);
});

test("uses collection folders and mode metadata, never the file name, and refuses ambiguous selections", () => {
  const input = file("Appearance", "light", {});
  assert.equal(readNativeModes([{ ...input, path: "Appearance/arbitrary.json" }])[0]?.mode, "light");
  for (const path of ["file.json", "/Appearance/file.json", "a/../file.json", "a/./file.json", "a//file.json", "a\\file.json", "a/file.txt"]) {
    refuses(() => readNativeModes([{ ...input, path }]), /relative JSON path|collection folder/);
  }
  refuses(() => readNativeModes([input, { ...input, path: "Appearance/copy.json" }]), /repeated collection\/mode/);
  refuses(() => readNativeModes([]), /no mode files/);
});

test("rejects malformed JSON, duplicate keys at any depth, excessive nesting and malformed mode names", () => {
  const path = "Tokens/Value.json";
  for (const text of ["{", '{"x":1,"x":2}', '{"x":[{"a":1,"\\u0061":2}]}']) {
    refuses(() => readNativeModes([{ path, text }]), /invalid JSON|duplicate JSON key/);
  }
  refuses(() => readNativeModes([{ path, text: "[".repeat(130) + "0" + "]".repeat(130) }]), /JSON nesting/);
  for (const value of [123, null, [], {}, { $extensions: [] }, { $extensions: { "com.figma.modeName": 1 } }, { $extensions: { "com.figma.modeName": " " } }]) {
    refuses(() => readNativeModes([{ path, text: JSON.stringify(value) }]), /object|modeName/);
  }
  refuses(() => readNativeModes([file("Tokens", "\ud800", {})]), /Unicode/);
  refuses(() => readNativeModes([{ path, text: '{"$extensions":{"com.figma.modeName":"Value"},"x":{"$type":"number","$value":1e400}}' }]), /number must be finite/);
  const spaced = '{ "$extensions" : { "com.figma.modeName" : "明るい😀" }, "色🙂" : { "$type" : "number", "$value" : -1.5e+2 } }';
  assert.equal(readNativeModes([{ path, text: spaced }])[0]?.variables[0]?.value, -150);
});

test("validates group and token paths, inherited types and metadata structure", () => {
  const cases: Array<[Record<string, unknown>, RegExp]> = [
    [{ x: 1 }, /token or group must be an object/],
    [{ x: { $type: 2, $value: 1 } }, /type must be a string/],
    [{ x: { $value: 1 } }, /name and type/],
    [{ $type: "number", $value: 1 }, /name and type/],
    [{ x: { $root: { group: {} } } }, /\$root must be a token/],
    [{ "": { $type: "number", $value: 1 } }, /must not be empty/],
    [{ x: { $type: "number", $value: 1, $description: 2 } }, /description must be a string/],
    [{ x: { $type: "number", $value: 1, $extensions: [] } }, /metadata must be an object/],
    [{ "a/b": { $type: "number", $value: 1 }, a: { b: { $type: "number", $value: 2 } } }, /repeated variable path/],
    [{ x: { $type: "number", $value: 1, $root: { $value: 2 } } }, /repeated variable path/],
    [{ ["x".repeat(4097)]: { $type: "number", $value: 1 } }, /4096 UTF-8 bytes/],
  ];
  for (const [tokens, reason] of cases) refuses(() => readNativeModes([file("Tokens", "Value", tokens)]), reason);
  let nested: Record<string, unknown> = { $type: "number", $value: 1 };
  for (let depth = 0; depth < 65; depth++) nested = { x: nested };
  refuses(() => readNativeModes([file("Tokens", "Value", nested)]), /group depth/);
});

test("bounds mode count and individual and aggregate source size", () => {
  const input = file("Tokens", "Value", {});
  refuses(() => readNativeModes(Array.from({ length: 1025 }, () => input)), /1,024 mode files/);
  refuses(() => readNativeModes([{ ...input, text: "é".repeat(8 * 1024 * 1024 + 1) }]), /16 MiB/);
  refuses(() => readNativeModes([{ ...input, text: " ".repeat(16 * 1024 * 1024 + 1) }]), /16 MiB/);
  const big = " ".repeat(15 * 1024 * 1024);
  refuses(() => readNativeModes(Array.from({ length: 5 }, (_, i) => ({ path: `Tokens/mode-${i}.json`, text: big }))), /64 MiB/);
});

test("bounds total variable records and expanded variable paths", () => {
  const vars = Object.fromEntries(Array.from({ length: 100_001 }, (_, index) => [`v${index}`, { $type: "number", $value: 1 }]));
  refuses(() => readNativeModes([file("Tokens", "Value", vars)]), /100,000 variable/);
  const group = Object.fromEntries(Array.from({ length: 17_000 }, (_, index) => [`v${index}`, { $value: 1 }]));
  refuses(() => readNativeModes([file("Tokens", "Value", { ["x".repeat(4000)]: { $type: "number", ...group } })]), /expanded variable paths/);
});

test("retains numeric values and metadata, including falsy data and a literal with JSON punctuation", () => {
  const input = file("Tokens", "Value", {
    $type: "number",
    zero: { $value: 0, $description: "", $extensions: { optional: null, display: '{"literal":true}', hidden: false } },
    nullable: { $value: null },
  });
  const variables = readNativeModes([input])[0]?.variables;
  assert.deepEqual(variables, [
    { name: "zero", type: "number", value: 0, description: "", metadata: { optional: null, display: '{"literal":true}', hidden: false } },
    { name: "nullable", type: "number", value: null, description: "", metadata: {} },
  ]);
});
