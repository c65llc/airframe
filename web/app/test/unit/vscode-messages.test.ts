// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The guards between the VS Code extension and the panel's webview: every
// message is checked for shape, id, path and size before anything acts on it.

import { describe, expect, it } from "vitest";

import { checkEmbedConfig, checkFromExtension, checkToExtension, MAX_TEST_TEXT, MAX_WRITE_BYTES } from "../../src/host/vscode-messages.ts";

describe("checkToExtension (webview → extension)", () => {
  it("accepts every message shape", () => {
    const good = [
      { type: "readAll", id: 0 },
      { type: "stat", id: 1, path: "design-system/tokens.yaml" },
      { type: "core", id: 2, fn: "values", args: [{}] },
      { type: "core", id: 2, fn: "values", args: [] },
      { type: "core", id: 2, fn: "values", args: [{ contexts: [], file: "a.ts" }] },
      { type: "core", id: 2, fn: "values", args: [{ contexts: [], origins: true }] },
      { type: "core", id: 2, fn: "values", args: [{ origins: false }] },
      { type: "core", id: 2, fn: "matrix", args: [] },
      { type: "core", id: 2, fn: "lint", args: [] },
      { type: "core", id: 2, fn: "lint", args: [true] },
      { type: "core", id: 2, fn: "gamut", args: [{ space: "srgb", value: [0, 0, 0] }] },
      { type: "core", id: 3, fn: "tokenSet", args: [{ name: "x", set: {} }] },
      { type: "core", id: 3, fn: "show", args: ["color.brand"] },
      { type: "core", id: 3, fn: "find", args: ["brand"] },
      { type: "core", id: 3, fn: "find", args: ["brand", { limit: 5, retired: true }] },
      { type: "core", id: 3, fn: "find", args: ["", { type: "color", file: "src/a.css" }] },
      { type: "write", id: 4, changes: { "a/b.yaml": "text" } },
      { type: "usages", token: "color.brand" },
      { type: "ready" },
      { type: "test-status", project: "demo", route: "tokens", status: "", notice: "", text: "Tokens", preview: false },
    ];
    for (const m of good) expect(checkToExtension(m)).toEqual({ ok: true, value: m });
  });

  it("refuses bad messages", () => {
    const bad: [string, unknown, RegExp?][] = [
      ["not an object", "readAll"],
      ["null", null],
      ["an array", []],
      ["unknown type", { type: "nope", id: 1 }],
      ["missing id", { type: "readAll" }],
      ["negative id", { type: "readAll", id: -1 }],
      ["fractional id", { type: "readAll", id: 1.5 }],
      ["core scope", { type: "core", id: 1, fn: "scope", args: [] }],
      ["core args not a list", { type: "core", id: 1, fn: "values", args: {} }],
      ["stat parent path", { type: "stat", id: 1, path: "../x" }],
      ["stat absolute path", { type: "stat", id: 1, path: "/abs" }],
      ["stat backslash path", { type: "stat", id: 1, path: "a\\b" }],
      ["stat empty path", { type: "stat", id: 1, path: "" }],
      ["write null value", { type: "write", id: 1, changes: { "a.yaml": null } }, /never deletes/],
      ["write over the cap", { type: "write", id: 1, changes: { "a.yaml": "x".repeat(MAX_WRITE_BYTES + 1) } }],
      ["write over the cap across files", { type: "write", id: 1, changes: { "a.yaml": "x".repeat(MAX_WRITE_BYTES), "b.yaml": "y" } }],
      ["write non-string", { type: "write", id: 1, changes: { "a.yaml": 3 } }],
      ["write bad path", { type: "write", id: 1, changes: { "../a.yaml": "x" } }],
      ["write empty", { type: "write", id: 1, changes: {} }],
      ["write non-string is text", { type: "write", id: 1, changes: { "a.yaml": 3 } }, /a change is text/],
      ["tokenSet with files", { type: "core", id: 1, fn: "tokenSet", args: [{ name: "x", set: {}, files: {} }] }, /files/],
      ["values with files", { type: "core", id: 1, fn: "values", args: [{ files: {} }] }, /files/],
      ["gamut with base", { type: "core", id: 1, fn: "gamut", args: [{ base: {} }] }, /base/],
      ["values with head", { type: "core", id: 1, fn: "values", args: [{ head: {} }] }, /head/],
      ["values unknown option", { type: "core", id: 1, fn: "values", args: [{ nope: 1 }] }, /nope/],
      ["values non-boolean origins", { type: "core", id: 1, fn: "values", args: [{ origins: "true" }] }, /origins.*true or false/],
      ["values null origins", { type: "core", id: 1, fn: "values", args: [{ origins: null }] }, /origins.*true or false/],
      ["tokenSet no name", { type: "core", id: 1, fn: "tokenSet", args: [{ set: {} }] }, /name/],
      ["tokenSet empty name", { type: "core", id: 1, fn: "tokenSet", args: [{ name: "", set: {} }] }, /name/],
      ["tokenSet two args", { type: "core", id: 1, fn: "tokenSet", args: [{ name: "x", set: {} }, {}] }, /one object/],
      ["tokenSet set not object", { type: "core", id: 1, fn: "tokenSet", args: [{ name: "x", set: [] }] }, /set/],
      ["matrix with an arg", { type: "core", id: 1, fn: "matrix", args: [{}] }, /no arguments/],
      ["lint with a string", { type: "core", id: 1, fn: "lint", args: ["strict"] }, /lint/],
      ["gamut no arg", { type: "core", id: 1, fn: "gamut", args: [] }, /gamut/],
      ["show no arg", { type: "core", id: 1, fn: "show", args: [] }, /show/],
      ["show empty name", { type: "core", id: 1, fn: "show", args: [""] }, /show/],
      ["show with options", { type: "core", id: 1, fn: "show", args: ["x", { component: true }] }, /show/],
      ["show with files", { type: "core", id: 1, fn: "show", args: [{ files: {} }] }, /files/],
      ["find no query", { type: "core", id: 1, fn: "find", args: [] }, /find/],
      ["find query not text", { type: "core", id: 1, fn: "find", args: [3] }, /find/],
      ["find with files", { type: "core", id: 1, fn: "find", args: ["x", { files: {} }] }, /files/],
      ["find unknown option", { type: "core", id: 1, fn: "find", args: ["x", { nope: 1 }] }, /nope/],
      ["find limit not a count", { type: "core", id: 1, fn: "find", args: ["x", { limit: 1.5 }] }, /limit/],
      ["find retired not boolean", { type: "core", id: 1, fn: "find", args: ["x", { retired: "yes" }] }, /retired/],
      ["find file outside the project", { type: "core", id: 1, fn: "find", args: ["x", { file: "../a" }] }, /file/],
      ["find three args", { type: "core", id: 1, fn: "find", args: ["x", {}, {}] }, /find/],
      ["usages empty token", { type: "usages", token: "" }],
      ["test-status no project", { type: "test-status", route: "tokens", status: "", notice: "", text: "", preview: false }, /test-status/],
      ["test-status preview not boolean", { type: "test-status", project: "d", route: "tokens", status: "", notice: "", text: "", preview: "no" }, /test-status/],
      [
        "test-status text over the cap",
        { type: "test-status", project: "d", route: "tokens", status: "", notice: "", text: "x".repeat(MAX_TEST_TEXT + 1), preview: false },
        /test-status/,
      ],
    ];
    for (const [what, msg, re] of bad) {
      const got = checkToExtension(msg);
      expect(got.ok, what).toBe(false);
      if (!got.ok) {
        expect(got.error, what).not.toBe("");
        if (re) expect(got.error, what).toMatch(re);
      }
    }
  });
});

describe("checkFromExtension (extension → webview)", () => {
  it("accepts both reply forms, reload and project", () => {
    const good = [
      { type: "reply", id: 1, ok: true, value: { a: 1 } },
      { type: "reply", id: 2, ok: false, error: "boom", name: "Error" },
      { type: "reload" },
      { type: "project", name: "design" },
      { type: "test-preview", token: "accent", fields: { $value: '"#112233"' } },
      { type: "test-apply" },
    ];
    for (const m of good) expect(checkFromExtension(m)).toEqual({ ok: true, value: m });
  });

  it("refuses a malformed message", () => {
    const bad = [
      { type: "reply", id: 1 },
      { type: "reply", ok: true, value: 1 },
      { type: "reply", id: 1, ok: false },
      { type: "project" },
      { type: "test-preview", fields: {} },
      { type: "test-preview", token: "", fields: {} },
      { type: "test-preview", token: "accent", fields: { $value: 3 } },
      { type: "test-preview", token: "accent", fields: [] },
      { type: "nope" },
      null,
    ];
    for (const m of bad) {
      const got = checkFromExtension(m);
      expect(got.ok).toBe(false);
      if (!got.ok) expect(got.error).not.toBe("");
    }
  });
});

describe("checkEmbedConfig (the panel page's config)", () => {
  it("reads a project and route, and test only when it is true", () => {
    expect(checkEmbedConfig({ project: "demo", route: "tokens" })).toEqual({ project: "demo", route: "tokens" });
    expect(checkEmbedConfig({ project: "demo", route: "tokens", test: true })).toEqual({ project: "demo", route: "tokens", test: true });
    expect(checkEmbedConfig({ project: "demo", route: "tokens", test: "yes" })).toEqual({ project: "demo", route: "tokens" });
  });

  it("refuses anything else", () => {
    for (const raw of [null, "x", [], { project: 1, route: "tokens" }, { project: "demo" }]) expect(checkEmbedConfig(raw)).toBeNull();
  });
});

it("bounds native default controls and rejects malformed variation selectors", () => {
  expect(checkFromExtension({type: "test-component-preview", component: "row", defaults: {enabled: false, text: "", depth: "0"}}).ok).toBe(true);
  for (const defaults of [null, [], {depth: 2}, {text: "x".repeat(MAX_TEST_TEXT + 1)}, Object.fromEntries(Array.from({length: 129}, (_, index) => [String(index), "x"]))]) {
    expect(checkFromExtension({type: "test-component-preview", component: "row", defaults}).ok).toBe(false);
    expect(checkToExtension({type: "test-status", project: "demo", route: "#/components", status: "", notice: "", text: "", preview: false, defaults}).ok).toBe(false);
  }
  expect(checkFromExtension({type: "test-preview", token: "gap", fields: {}, variation: []}).ok).toBe(false);
  expect(checkFromExtension({type: "test-preview", token: "gap", fields: {}, variation: {platform: false}}).ok).toBe(false);
});


it("bounds native variant actions to named controls without selectors or writes", () => {
  const valid = [
    {kind: "add"}, {kind: "empty"}, {kind: "reset"},
    ...["remove", "up", "down", "omit-description", "omit-tokens"].map(kind => ({kind, index: 0})),
    {kind: "id", index: 0, value: ""}, {kind: "description", index: 1, value: "Café 🐟"},
    {kind: "token", index: 1, name: "gap", checked: false},
  ];
  const message = {type: "test-component-variants", component: "row", actions: valid};
  expect(checkFromExtension(message).ok).toBe(true);
  for (const actions of [null, {}, [null], ["add"], [{kind: ["add"]}], [{kind: "script", value: "x"}],
    [{kind: "id", index: -1, value: "x"}], [{kind: "id", index: 128, value: "x"}],
    [{kind: "id", index: 0.5, value: "x"}], [{kind: "description", index: 0, value: false}],
    [{kind: "token", index: 0, name: "gap", checked: "true"}],
    [{kind: "add", selector: "input"}], [{kind: "id", index: 0, value: "x".repeat(MAX_TEST_TEXT + 1)}],
    Array.from({length: 129}, () => ({kind: "add"})),
  ]) expect(checkFromExtension({...message, actions}).ok).toBe(false);
  expect(checkFromExtension({...message, files: {"a.yaml": "forged"}}).ok).toBe(false);
});


it("bounds native property actions and Apply status without selector or write capabilities", () => {
  const valid = [{kind:"add"},{kind:"remove",name:"mode"},
    ...["name","type","values","minimum"].map(kind => ({kind,name:"depth",value:"Café 🐟"}))];
  const message = {type:"test-component-preview",component:"row",defaults:{depth:"2"},properties:valid};
  expect(checkFromExtension(message).ok).toBe(true);
  for (const properties of [null,{},[null],[{kind:["name"],name:"depth",value:"x"}],[{kind:"script",value:"x"}],[{kind:"add",selector:"input"}],
    [{kind:"remove",name:2}],[{kind:"type",name:"mode",value:false}],
    [{kind:"name",name:"mode"}],[{kind:"minimum",name:"depth",value:"x".repeat(MAX_TEST_TEXT)}],
    Array.from({length:129},()=>({kind:"add"}))]) expect(checkFromExtension({...message,properties}).ok).toBe(false);
  expect(checkFromExtension({...message,files:{"a.yaml":"forged"}}).ok).toBe(false);
  const status = {type:"test-status",project:"demo",route:"#/components",status:"",notice:"",text:"",preview:true,canApply:false};
  expect(checkToExtension(status).ok).toBe(true);
  expect(checkToExtension({...status,canApply:"false"}).ok).toBe(false);
});

it("bounds semantic native state and event controls without scripts or writes",()=>{
  const contract=[{kind:"add-state"},{kind:"add-event"},{kind:"rename-state",name:"state",value:"editing"},
    {kind:"remove-event",name:"change"},{kind:"state-assign",state:"editing",property:"text",checked:true},
    {kind:"state-value",state:"editing",property:"text",value:"Café 🐟"},
    {kind:"state-value",state:"editing",property:"enabled",value:false},
    {kind:"add-payload",event:"change"},{kind:"payload",event:"change",index:0,value:"text"},
    {kind:"payload-up",event:"change",index:1},{kind:"payload-down",event:"change",index:0},
    {kind:"remove-payload",event:"change",index:0}];
  const message={type:"test-component-preview",component:"row",defaults:{},contract};
  expect(checkFromExtension(message).ok).toBe(true);
  for(const actions of [null,{},[null],[{kind:["add-state"]}],[{kind:"add-state",selector:"input"}],
    [{kind:"rename-state",name:"state",value:2}],[{kind:"state-assign",state:"editing",property:"text",checked:"true"}],
    [{kind:"state-value",state:"editing",property:"depth",value:2}],
    [{kind:"payload",event:"change",index:-1,value:"text"}],[{kind:"payload-up",event:"change",index:1.5}],
    [{kind:"remove-payload",event:"change",index:128}],[{kind:"add-payload",event:""}],
    [{kind:"remove-event",name:"change",files:{"x":"forged"}}],Array.from({length:129},()=>({kind:"add-event"})),
    [{kind:"state-value",state:"editing",property:"text",value:"x".repeat(MAX_TEST_TEXT)}]]) {
    expect(checkFromExtension({...message,contract:actions}).ok).toBe(false);
  }
  expect(checkFromExtension({...message,defaults:{text:"x".repeat(MAX_TEST_TEXT-20)}}).ok).toBe(false);
});

describe("contrast authoring requests", () => {
  it("accepts bounded rule reads and preview operations", () => {
    for (const request of [
      { fn: "contrastRules", args: [] },
      { fn: "contrastRuleSet", args: [{ id: "body", set: { min: 7 }, baseVersion: "sha256:previous" }] },
      { fn: "contrastRuleSet", args: [{ id: "new", create: true, set: { fg: "ink", bg: ["surface"], min: 4.5 } }] },
      { fn: "contrastRuleSet", args: [{ id: "body", remove: true, baseVersion: "sha256:previous" }] },
    ]) expect(checkToExtension({ type: "core", id: 71, ...request })).toEqual({ ok: true, value: { type: "core", id: 71, ...request } });
  });
  it("rejects snapshot replacement, ambiguous operations and malformed identities before invoking core", () => {
    for (const options of [
      { id: "body", set: {}, files: {} }, { id: "body", set: {}, path: "outside.yaml" },
      { id: "", set: {} }, { id: "body", set: [] },
      { id: "body", remove: true, set: {} }, { id: "body", remove: true, create: true },
      { id: "body", set: {}, baseVersion: 1 }, { id: "body", set: {}, create: "yes" },
    ]) expect(checkToExtension({ type: "core", id: 71, fn: "contrastRuleSet", args: [options] }).ok).toBe(false);
  });
});

it("bounds native contrast preview controls without selectors or writes", () => {
  const message = {type: "test-contrast-preview", rule: "body", fields: {id: "café", fg: "ink", bg: "surface", min: "7", contexts: {appearance: true}, remove: false}};
  expect(checkFromExtension(message).ok).toBe(true);
  expect(checkFromExtension({type: "test-contrast-preview", fields: {}}).ok).toBe(true);
  for (const fields of [null, [], {selector: "input"}, {id: false}, {remove: "true"}, {contexts: []}, {contexts: {appearance: "true"}}, {fg: "x".repeat(MAX_TEST_TEXT)}, {files: {"a.yaml": "forged"}}]) {
    expect(checkFromExtension({...message, fields}).ok).toBe(false);
  }
  expect(checkFromExtension({...message, script: "forged"}).ok).toBe(false);
  expect(checkFromExtension({...message, rule: ""}).ok).toBe(false);
});
