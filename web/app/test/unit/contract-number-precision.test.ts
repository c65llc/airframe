// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { describe, expect, it } from "vitest";
import { changedSet, type Field } from "../../src/edit/form.ts";

function field(key: string): Field {
  return { key, label: key, kind: "json", initial: "{}", group: "fields", removable: true };
}

describe("original contract JSON numbers", () => {
  it.each(["1.00000000000000000001", "9007199254740993", "-9007199254740993", "0.10000000000000001", "1e-10000", "1e400"])("refuses %s before Preview serialization loses its numeric meaning", literal => {
    const key = "contract.properties";
    const text = `{"depth":{"type":"integer","default":2,"minimum":${literal}}}`;
    const texts = { [key]: text, noun: "Updated row" };
    const result = changedSet([field(key), { ...field("noun"), kind: "text" }], texts);
    expect(result.set).toEqual({});
    expect(result.problems.join(" ")).toContain(key);
    expect(result.problems.join(" ")).toContain("precision");
    expect(result.problems.join(" ")).toContain("preview again");
    expect(texts[key]).toBe(text);
  });

  it.each([
    ["contract.properties", '{"depth":{"type":"integer","default":9007199254740993}}'],
    ["contract.states", '{"active":{"depth":9007199254740993}}'],
  ])("qualifies rounded defaults and preset assignments in %s", (key, text) => {
    const result = changedSet([field(key)], { [key]: text });
    expect(result.set).toEqual({});
    expect(result.problems.join(" ")).toContain("precision");
  });

  it.each(["0.1", "1.5", "15e-1", "-0.0", "0e1000000000000000000000"])("keeps the ordinary numeric value of %s", literal => {
    const key = "contract.properties";
    const text = `{"depth":{"type":"integer","default":2,"minimum":${literal}},"text":{"type":"string","default":"秘密 9007199254740993"}}`;
    expect(changedSet([field(key)], { [key]: text })).toEqual({ set: { [key]: JSON.parse(text) }, problems: [] });
  });

  it("leaves non-contract numeric interpretation and malformed JSON with their existing validators", () => {
    expect(changedSet([field("$value")], { $value: "1.00000000000000000001" })).toEqual({ set: { $value: 1 }, problems: [] });
    const result = changedSet([field("contract.properties")], { "contract.properties": "{" });
    expect(result.set).toEqual({});
    expect(result.problems.join(" ")).toContain("not JSON");
  });
});
