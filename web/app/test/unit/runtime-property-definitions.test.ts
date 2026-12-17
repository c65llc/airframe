// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { expect, it } from "vitest";
import { propertyDefinitions, editPropertyDefinition } from "../../src/edit/runtime-property-definitions.ts";

const draft = '{ "depth": {"type":"integer","default":9007199254740993,"minimum":1e-400,"future":true}, "text": {"type":"string","default":"Café 🐟"} }';
it("changes only the selected name, type or enum members and preserves numeric literals", () => {
  expect(editPropertyDefinition(draft, 0, "name", "level")).toBe(draft.replace('"depth"', '"level"'));
  expect(editPropertyDefinition(draft, 0, "type", "enum")).toBe(draft.replace('"integer"', '"enum"'));
  const next = editPropertyDefinition(draft, 0, "values", "plain\naccent\n");
  expect(next).toContain('"minimum":1e-400,"future":true, "values": ["plain","accent",""]');
  expect(next).toContain('"default":9007199254740993');
  expect(propertyDefinitions(next ?? "")).toEqual([{name:"depth",type:"integer",values:["plain","accent",""]},{name:"text",type:"string",values:[]}]);
});
it("keeps invalid names visible for Preview without collapsing duplicate definitions", () => {
  const duplicate = editPropertyDefinition(draft, 0, "name", "text");
  expect(duplicate).toBe(draft.replace('"depth"', '"text"'));
  expect(propertyDefinitions(duplicate ?? "")).toBeNull();
  expect(editPropertyDefinition(duplicate ?? "", 0, "remove")).toBeUndefined();
  expect(editPropertyDefinition(draft, 0, "name", "")).toContain('"": {"type":"integer"');
});
it("adds unique string properties and removes any position without modifying neighbours", () => {
  let next = editPropertyDefinition("", 0, "add") ?? "";
  expect(JSON.parse(next)).toEqual({property:{type:"string",default:""}});
  next = editPropertyDefinition(next, 0, "add") ?? "";
  expect(Object.keys(JSON.parse(next))).toEqual(["property","property2"]);
  expect(JSON.parse(editPropertyDefinition(next, 0, "remove") ?? "")).toEqual({property2:{type:"string",default:""}});
  expect(JSON.parse(editPropertyDefinition(next, 1, "remove") ?? "")).toEqual({property:{type:"string",default:""}});
  expect(JSON.parse(editPropertyDefinition(draft, 0, "remove") ?? "")).toEqual({text:{type:"string",default:"Café 🐟"}});
  expect(JSON.parse(editPropertyDefinition('{"x":{"type":"string","default":""}}',0,"remove") ?? "")).toEqual({});
});
it("refuses malformed drafts, unsupported inputs and missing positions without replacing source", () => {
  for (const text of ['{"x":', '[]', 'null', '{"x":{"type":"future"}}']) {
    expect(propertyDefinitions(text)).toBeNull();
    expect(editPropertyDefinition(text,0,"add")).toBeUndefined();
  }
  expect(editPropertyDefinition(draft,9,"remove")).toBeUndefined();
  expect(editPropertyDefinition(draft,0,"type","future")).toBeUndefined();
  expect(editPropertyDefinition(draft,0,"name")).toBeUndefined();
});
