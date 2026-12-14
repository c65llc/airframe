// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { RUNTIME_PROPERTY_TYPES, runtimeDefaultFields, setRuntimeDefault } from "../../src/edit/runtime-property-defaults.ts";

const properties = {
  enabled: { type: "boolean", default: false },
  text: { type: "string", default: "Café 漢字 🐟\nالعربية" },
  depth: { type: "integer", default: 0, minimum: 0 },
  size: { type: "enum", default: "", values: ["", "compact", "relaxed"] },
};
const source = JSON.stringify(properties, null, 2);
function required(value: string | undefined): string {
  if (value === undefined) throw new Error("Expected an updated default draft");
  return value;
}

describe("runtime property default drafts", () => {
  it("covers every property kind declared by the canonical contract schema", () => {
    const schema = JSON.parse(readFileSync(new URL("../../../../internal/schema/component.schema.json", import.meta.url), "utf8"));
    expect([...RUNTIME_PROPERTY_TYPES].sort()).toEqual(schema.$defs.property.properties.type.enum.sort());
    expect(runtimeDefaultFields(source).map(field => field.type).sort()).toEqual([...RUNTIME_PROPERTY_TYPES].sort());
  });

  it("exposes false, zero, empty enum choices and Unicode without replacing them with fallbacks", () => {
    expect(runtimeDefaultFields(source)).toEqual([
      { name: "enabled", ...properties.enabled, text: "false" },
      { name: "text", ...properties.text, text: properties.text.default },
      { name: "depth", ...properties.depth, text: "0" },
      { name: "size", ...properties.size, text: "" },
    ]);
  });

  it("changes one default while preserving all other schemas, constraints and choice order", () => {
    const result = setRuntimeDefault(source, "text", "New \"quoted\" text\nالعربية");
    expect(JSON.parse(required(result))).toEqual({ ...properties, text: { ...properties.text, default: "New \"quoted\" text\nالعربية" } });
    expect(source).toBe(JSON.stringify(properties, null, 2));
  });

  it.each(["-9007199254740991", "0", "9007199254740991"])("encodes safe integer %s exactly", text => {
    const result = JSON.parse(required(setRuntimeDefault(source, "depth", text)));
    expect(result.depth.default).toBe(Number(text));
    expect(result.depth.minimum).toBe(0);
  });

  it.each(["", "-", "1.5", "9007199254740992", "-9007199254740992", "not an integer"])(
    "retains incomplete or invalid integer %j for canonical Preview validation without rounding", text => {
      const result = required(setRuntimeDefault(source, "depth", text));
      expect(JSON.parse(result).depth.default).toBe(text);
      expect(runtimeDefaultFields(result).find(field => field.name === "depth")?.default).toBe(text);
    },
  );

  it("retains below-minimum numeric drafts for the canonical validator to refuse", () => {
    expect(JSON.parse(required(setRuntimeDefault(source, "depth", "-1"))).depth).toEqual({ ...properties.depth, default: -1 });
  });

  it("edits booleans and declared enum values without allowing undeclared choices or coercion", () => {
    expect(JSON.parse(required(setRuntimeDefault(source, "enabled", true))).enabled.default).toBe(true);
    expect(JSON.parse(required(setRuntimeDefault(source, "text", ""))).text.default).toBe("");
    expect(JSON.parse(required(setRuntimeDefault(source, "size", "relaxed"))).size.default).toBe("relaxed");
    expect(setRuntimeDefault(source, "size", "missing")).toBeUndefined();
    expect(setRuntimeDefault(source, "enabled", "false")).toBeUndefined();
    expect(setRuntimeDefault(source, "text", false)).toBeUndefined();
  });

  it.each(["", "{", "[]", "null", "true"])("leaves incomplete or nonobject schema %j to its existing editor", text => {
    expect(runtimeDefaultFields(text)).toEqual([]);
    expect(setRuntimeDefault(text, "enabled", true)).toBeUndefined();
  });

  it("preserves unknown working schema entries and refuses writes to missing properties", () => {
    const working = JSON.stringify({ ...properties, future: { type: "future", default: { opaque: [1, 2] } } });
    expect(runtimeDefaultFields(working)).toHaveLength(4);
    expect(JSON.parse(required(setRuntimeDefault(working, "enabled", true))).future).toEqual({ type: "future", default: { opaque: [1, 2] } });
    expect(setRuntimeDefault(working, "missing", "value")).toBeUndefined();
    expect(setRuntimeDefault(working, "toString", "value")).toBeUndefined();
  });

  it("preserves every unrelated JSON byte, including imprecise working literals", () => {
    const working = '{ "text": {"type":"string", "default":"before"}, "future":{"type":"future","default":9007199254740993} }';
    expect(setRuntimeDefault(working, "text", "after")).toBe(working.replace('"before"', '"after"'));
    const unsafe = '{"depth":{"type":"integer","default":9007199254740993}}';
    expect(runtimeDefaultFields(unsafe)[0]?.text).toBe("9007199254740993");
  });

  it("keeps a negative-zero draft signed while the user continues typing", () => {
    const zero = required(setRuntimeDefault(source, "depth", "-0"));
    expect(runtimeDefaultFields(zero).find(field => field.name === "depth")?.text).toBe("-0");
    expect(JSON.parse(required(setRuntimeDefault(zero, "depth", "-01"))).depth.default).toBe(-1);
  });

  it("leaves an unchanged escaped string literal byte-identical", () => {
    const escaped = '{"text":{"type":"string","default":"\\u00e9"}}';
    expect(setRuntimeDefault(escaped, "text", "é")).toBe(escaped);
  });

  it("treats prototype-like property names as ordinary data without changing object prototypes", () => {
    const working = '{"__proto__":{"type":"string","default":"before"}}';
    const result = JSON.parse(required(setRuntimeDefault(working, "__proto__", "after")));
    expect(Object.hasOwn(result, "__proto__")).toBe(true);
    expect(result.__proto__.default).toBe("after");
    expect(Object.getPrototypeOf(result)).toBe(Object.prototype);
  });
});
