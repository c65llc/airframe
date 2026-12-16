// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { describe, expect, it } from "vitest";
import { runtimeMinimumFields, setRuntimeMinimum } from "../../src/edit/runtime-property-minimum.ts";

const source = '{ "text":{"type":"string","default":"秘密"}, "depth": {"type":"integer", "default":0, "minimum":0}, "future":9007199254740993 }';
function updated(text: string, input: string): string {
  const result = setRuntimeMinimum(text, "depth", input);
  if (result === undefined) throw new Error("Expected an updated minimum draft");
  return result;
}

describe("runtime minimum drafts", () => {
  it("offers optional numeric constraints only for declared integer properties", () => {
    expect(runtimeMinimumFields(source)).toEqual([{ name: "depth", text: "0" }]);
    expect(runtimeMinimumFields('{"depth":{"type":"integer","default":0}}')).toEqual([{ name: "depth", text: "" }]);
    for (const value of ["{", "null", "[]", '{"depth":{"type":"future","default":0}}']) expect(runtimeMinimumFields(value)).toEqual([]);
    expect(setRuntimeMinimum(source, "text", "2")).toBeUndefined();
    expect(setRuntimeMinimum(source, "missing", "2")).toBeUndefined();
  });

  it.each(["-2.5", "1e-3", "100000000000000000000", "-0"])("retains the exact finite numeric spelling %s and every unrelated byte", input => {
    const result = updated(source, input);
    expect(result).toBe(source.replace('"minimum":0', `"minimum":${input}`));
    expect(runtimeMinimumFields(result)).toEqual([{ name: "depth", text: input }]);
  });

  it.each(["-", "1.", "1e", "1e309", "NaN", "+2", "9007199254740993", "-9007199254740993", "9.007199254740993e15", "0.10000000000000001", "1e-400"])("keeps incomplete/nonfinite numeric input %s for Preview refusal", input => {
    const result = updated(source, input);
    expect(JSON.parse(result).depth.minimum).toBe(input);
    expect(runtimeMinimumFields(result)).toEqual([{ name: "depth", text: input }]);
    expect(result).toContain('"future":9007199254740993');
  });

  it.each([
    '{"depth":{"type":"integer","default":0,"minimum":0}}',
    '{"depth":{"minimum":0,"type":"integer","default":0}}',
    '{"depth":{"type":"integer","minimum":0,"default":0}}',
    '{"depth":{"type":"integer","minimum":1,"minimum":2,"default":0,"minimum":3}}',
  ])("removes the optional constraint without leaving invalid punctuation: %s", text => {
    const result = updated(text, "");
    expect(JSON.parse(result)).toEqual({ depth: { type: "integer", default: 0 } });
    expect(runtimeMinimumFields(result)).toEqual([{ name: "depth", text: "" }]);
    expect(updated(result, "")).toBe(result);
    expect(JSON.parse(updated(result, "-0.25")).depth.minimum).toBe(-0.25);
  });
});
