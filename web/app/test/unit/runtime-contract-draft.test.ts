// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { expect, it } from "vitest";
import { contractMembers, duplicateContractNames, editContractMember } from "../../src/edit/runtime-contract-draft.ts";

const states = '{ "selected": {"text":"Café 🐟","depth":9007199254740993,"future":1e-400}, "disabled": {"enabled":false} }';
it("reads literal snapshots and edits only one state assignment without rounding neighbours", () => {
  expect(contractMembers(states,["selected"])).toEqual([{name:"text",literal:'"Café 🐟"'},{name:"depth",literal:"9007199254740993"},{name:"future",literal:"1e-400"}]);
  expect(editContractMember(states,["selected"],"text",{kind:"set",literal:JSON.stringify("العربية\nCafé")})).toBe(states.replace('"Café 🐟"','"العربية\\nCafé"'));
  expect(editContractMember(states,["selected"],"text",{kind:"rename",name:"caption"})).toBe(states.replace('"text"','"caption"'));
  const next=editContractMember(states,["selected"],"expanded",{kind:"set",literal:"false"});
  expect(next).toContain('"future":1e-400, "expanded": false');
});
it("adds/removes states, assignments and ordered event payloads without rewriting unrelated members", () => {
  const next=editContractMember("",[],"editing",{kind:"set",literal:"{}"});
  expect(next).toBe('{"editing": {}}');
  expect(editContractMember(states,[],"selected",{kind:"remove"})).toBe('{ "disabled": {"enabled":false} }');
  expect(editContractMember(states,[],"disabled",{kind:"remove"})).toBe('{ "selected": {"text":"Café 🐟","depth":9007199254740993,"future":1e-400} }');
  expect(editContractMember('{"only":{}}',[],"only",{kind:"remove"})).toBe('{}');
  const events='{ "commit": ["text", "depth"], "submit": [] }';
  expect(editContractMember(events,[],"commit",{kind:"set",literal:'["depth","text"]'})).toBe('{ "commit": ["depth","text"], "submit": [] }');
  expect(editContractMember(states,["selected"],"depth",{kind:"remove"})).toBe(states.replace('"depth":9007199254740993,',''));
});
it("detects duplicate escaped names at every object depth before JSON parsing loses them", () => {
  expect(duplicateContractNames('{"a":{},"\\u0061":{}}')).toBe(true);
  expect(duplicateContractNames('{"state":{"text":"a","text":"b"}}')).toBe(true);
  expect(duplicateContractNames('{"extra":[{"text":1,"text":2}]}')).toBe(true);
  expect(duplicateContractNames(states)).toBe(false);
  const duplicate=editContractMember(states,[],"selected",{kind:"rename",name:"disabled"});
  expect(duplicateContractNames(duplicate ?? "")).toBe(true);
  expect(contractMembers(duplicate ?? "")).toBeNull();
});
it("leaves malformed, nonobject, ambiguous or unavailable drafts untouched", () => {
  for (const text of ['{"x":','[]','null','{"x":{},"x":{}}']) {
    expect(contractMembers(text)).toBeNull();
    expect(editContractMember(text,[],"new",{kind:"set",literal:"{}"})).toBeUndefined();
  }
  expect(contractMembers(states,["selected","text"])).toBeNull();
  expect(editContractMember(states,["missing"],"text",{kind:"set",literal:'"x"'})).toBeUndefined();
  expect(editContractMember(states,[],"missing",{kind:"remove"})).toBeUndefined();
  expect(editContractMember(states,[],"new",{kind:"set",literal:"["})).toBeUndefined();
  expect(duplicateContractNames('{"bad":')).toBe(false);
});
