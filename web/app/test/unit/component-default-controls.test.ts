// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, expect, it, vi } from "vitest";
import type { EditResult } from "@c65llc/airframe-core";
import type { Field } from "../../src/edit/form.ts";

vi.mock("../../src/core.ts", () => ({ getCore: () => ({}) }));
import { EditPage } from "../../src/edit/EditPage.tsx";
import { app } from "../../src/store.ts";

const properties = JSON.stringify({
  text: { type: "string", default: "" },
  enabled: { type: "boolean", default: false },
  depth: { type: "integer", default: 0, minimum: 0 },
  appearance: { type: "enum", default: "", values: ["", "plain", "accent"] },
});
const fields: Field[] = [
  { key: "contract.properties", label: "Runtime properties", kind: "json", initial: properties, group: "fields", removable: true },
  { key: "contract.states", label: "Runtime states", kind: "json", initial: '{"disabled":{"enabled":false}}', group: "fields", removable: true },
  { key: "_resetContract", label: "Reset runtime contract", kind: "bool", initial: "false", group: "fields", removable: false },
];
const result: EditResult = { files: { "component.yaml": "edited" }, generated: {}, diffs: { "component.yaml": "+ edited" }, lint: { version: 1, errors: [], warnings: [] }, lintDelta: { added: [], removed: [] } };
const originalFiles = app.files.value;
let container: HTMLDivElement;
afterEach(async () => {
  if (container) { await act(async () => render(null, container)); container.remove(); }
  app.files.value = originalFiles;
  vi.restoreAllMocks();
});
async function editor(run: () => Promise<EditResult> = async () => result) {
  app.files.value = { "component.yaml": "original" };
  container = document.body.appendChild(document.createElement("div"));
  await act(async () => render(h(EditPage, { what: "component row", fields, source: "component.yaml", run }), container));
}
function control<T extends HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>(label: string): T {
  const element = [...container.querySelectorAll("input,textarea,select")].find(input => [...(input as HTMLInputElement).labels ?? []].some(labelElement => labelElement.textContent?.trim() === label));
  if (!element) throw new Error(`Missing native control: ${label}`);
  return element as T;
}
async function input(label: string, value: string) {
  const field = label === "Runtime properties" ? raw() : control<HTMLInputElement | HTMLTextAreaElement>(label);
  await act(async () => { field.value = value; field.dispatchEvent(new Event("input", { bubbles: true })); });
}
function required<T>(value: T | null | undefined): T {
  if (value == null) throw new Error("Missing expected form control or completion");
  return value;
}
const raw = () => required(container.querySelector<HTMLTextAreaElement>('[id="field-contract.properties"]'));
const save = () => required([...container.querySelectorAll("button")].find(button => button.textContent === "Save"));
const preview = async () => act(async () => { required(container.querySelector("form")).dispatchEvent(new Event("submit", { bubbles: true, cancelable: true })); });

it("provides labelled native controls for all four property types and falsy defaults", async () => {
  await editor();
  expect(control<HTMLTextAreaElement>("Default for text").tagName).toBe("TEXTAREA");
  expect(control<HTMLInputElement>("Default for enabled").type).toBe("checkbox");
  expect(control<HTMLInputElement>("Default for enabled").checked).toBe(false);
  expect(control<HTMLInputElement>("Default for depth").value).toBe("0");
  const choices = control<HTMLSelectElement>("Default for appearance");
  expect(choices.tagName).toBe("SELECT");
  expect(required(choices.selectedOptions[0]).textContent).toBe("(empty string)");
});

it("keeps raw schema and native edits in one draft without losing constraints", async () => {
  await editor();
  const text = 'Café 🐟\n"quoted"';
  await input("Default for text", text);
  await act(async () => control<HTMLInputElement>("Default for enabled").click());
  const choices = control<HTMLSelectElement>("Default for appearance");
  await act(async () => { choices.value = "2"; choices.dispatchEvent(new Event("change", { bubbles: true })); });
  expect(JSON.parse(raw().value)).toEqual({ ...JSON.parse(properties), text: { type: "string", default: text }, enabled: { type: "boolean", default: true }, appearance: { type: "enum", default: "accent", values: ["", "plain", "accent"] } });
  await input("Runtime properties", properties.replace('"default":0', '"default":7'));
  expect(control<HTMLInputElement>("Default for depth").value).toBe("7");
});

it("keeps intermediate and unsafe integers visible without rounding", async () => {
  await editor();
  for (const value of ["-", "-0", "-01", "9007199254740993", "1.5", ""]) {
    await input("Default for depth", value);
    const expected = value === "-01" ? "-1" : value;
    expect(control<HTMLInputElement>("Default for depth").value).toBe(expected);
    if (["-", "9007199254740993", "1.5", ""].includes(value)) expect(JSON.parse(raw().value).depth.default).toBe(value);
  }
});

it("preserves incomplete raw JSON until the user repairs it", async () => {
  await editor();
  await input("Runtime properties", '{"text":');
  expect(raw().value).toBe('{"text":');
  expect(container.textContent).not.toContain("Default for text");
  await input("Runtime properties", properties);
  expect(control<HTMLTextAreaElement>("Default for text").value).toBe("");
});

it("disables contract controls for reset without discarding the working draft", async () => {
  await editor();
  await input("Default for text", "keep my draft");
  await act(async () => control<HTMLInputElement>("Reset runtime contract").click());
  expect(raw().matches(":disabled")).toBe(true);
  expect(control<HTMLTextAreaElement>("Default for text").matches(":disabled")).toBe(true);
  await act(async () => control<HTMLInputElement>("Reset runtime contract").click());
  expect(control<HTMLTextAreaElement>("Default for text").matches(":disabled")).toBe(false);
  expect(control<HTMLTextAreaElement>("Default for text").value).toBe("keep my draft");
});

it("invalidates a pending preview after a newer native default edit", async () => {
  let finish: ((result: EditResult) => void) | undefined;
  const pending = new Promise<EditResult>(resolve => { finish = resolve; });
  const run = vi.fn().mockReturnValue(pending);
  await editor(run);
  await input("Default for text", "first");
  await preview();
  await input("Default for text", "newer");
  await act(async () => required(finish)(result));
  expect(control<HTMLTextAreaElement>("Default for text").value).toBe("newer");
  expect(container.querySelector(".edit__preview")).toBeNull();
  expect(save().disabled).toBe(true);
});

it("resets the shared runtime contract without parsing its discarded malformed schema", async () => {
  const run = vi.fn(async () => result); await editor(run);
  await input("Runtime properties", "[");
  await act(async () => control<HTMLInputElement>("Reset runtime contract").click());
  await preview();
  expect(run).toHaveBeenLastCalledWith(expect.anything(), {_resetContract: true});
  expect(raw().value).toBe("[");
});


it("authors property names, all types and enum members in the same raw draft", async () => {
  await editor();
  await act(async () => required([...container.querySelectorAll("button")].find(button => button.textContent === "Add property")).click());
  expect(control<HTMLInputElement>("Name for property 5")).toBe(document.activeElement);
  await input("Name for property 5", "mode");
  const type = control<HTMLSelectElement>("Type for mode");
  expect([...type.options].map(option => option.value)).toEqual(["boolean","string","integer","enum"]);
  await act(async () => { type.value = "enum"; type.dispatchEvent(new Event("change", {bubbles:true})); });
  await input("Enum members for mode", "plain\naccent");
  const choices = control<HTMLSelectElement>("Default for mode");
  await act(async () => { choices.value = "1"; choices.dispatchEvent(new Event("change", {bubbles:true})); });
  expect(JSON.parse(raw().value).mode).toEqual({type:"enum",default:"accent",values:["plain","accent"]});
  await act(async () => required([...container.querySelectorAll("button")].find(button => button.textContent === "Remove property mode")).click());
  expect(JSON.parse(raw().value)).toEqual(JSON.parse(properties));
  expect(control<HTMLInputElement>("Name for property 4")).toBe(document.activeElement);
});

it("keeps incompatible defaults until Preview and preserves malformed raw drafts", async () => {
  const run = vi.fn(async () => result); await editor(run);
  const type = control<HTMLSelectElement>("Type for depth");
  await act(async () => { type.value = "boolean"; type.dispatchEvent(new Event("change", {bubbles:true})); });
  expect(JSON.parse(raw().value).depth).toEqual({type:"boolean",default:0,minimum:0});
  await input("Runtime properties", '{"text":');
  expect(container.textContent).toContain("Repair Runtime properties JSON");
  expect(required([...container.querySelectorAll("button")].find(button => button.textContent === "Add property")).disabled).toBe(true);
  expect(raw().value).toBe('{"text":');
});

it("invalidates an in-flight preview after renaming and disables definition edits during reset", async () => {
  let finish: ((result: EditResult) => void) | undefined;
  const pending = new Promise<EditResult>(resolve => {finish=resolve;});
  await editor(vi.fn().mockReturnValue(pending));
  await input("Name for property 1", "title"); await preview();
  await input("Name for property 1", "caption");
  await act(async () => required(finish)(result));
  expect(container.querySelector(".edit__preview")).toBeNull(); expect(save().disabled).toBe(true);
  await act(async () => control<HTMLInputElement>("Reset runtime contract").click());
  expect(control<HTMLInputElement>("Name for property 1").matches(":disabled")).toBe(true);
  await act(async () => control<HTMLInputElement>("Reset runtime contract").click());
  expect(control<HTMLInputElement>("Name for property 1").value).toBe("caption");
});


it("refuses duplicate property names before JSON parsing can discard a definition", async () => {
  const run = vi.fn(async () => result); await editor(run);
  await input("Name for property 1", "enabled"); await preview();
  expect(run).not.toHaveBeenCalled();
  expect(container.querySelector(".edit__problems")?.textContent).toContain("duplicate property names");
  expect(raw().value).toContain('"enabled":{"type":"string"');
  expect(save().disabled).toBe(true);
});

const states = () => required(container.querySelector<HTMLTextAreaElement>('[id="field-contract.states"]'));
async function clickButton(text: string) {
  await act(async () => required([...container.querySelectorAll("button")].find(button => button.textContent === text)).click());
}
async function toggle(label: string) { await act(async () => control<HTMLInputElement>(label).click()); }
it("authors state assignments for all types and preserves explicit false versus omission", async () => {
  await editor(); await clickButton("Add state preset");
  expect(control<HTMLInputElement>("Name for state preset 2")).toBe(document.activeElement);
  await input("Name for state preset 2", "editing");
  for (const name of ["text", "enabled", "depth", "appearance"]) await toggle(`Assign ${name} in editing`);
  await input("Value for text in editing", 'Café 🐟\n"quoted"');
  await toggle("Value for enabled in editing"); await input("Value for depth in editing", "7");
  const choice = control<HTMLSelectElement>("Value for appearance in editing");
  await act(async () => { choice.value = "2"; choice.dispatchEvent(new Event("change", {bubbles:true})); });
  expect(JSON.parse(states().value)).toEqual({disabled:{enabled:false},editing:{text:'Café 🐟\n"quoted"',enabled:true,depth:7,appearance:"accent"}});
  await toggle("Assign enabled in editing");
  expect(JSON.parse(states().value).editing).not.toHaveProperty("enabled");
  expect(control<HTMLInputElement>("Value for enabled in editing").disabled).toBe(true);
  await clickButton("Remove state preset editing");
  expect(JSON.parse(states().value)).toEqual({disabled:{enabled:false}});
  expect(control<HTMLInputElement>("Name for state preset 1")).toBe(document.activeElement);
});
it("retains unsafe literals and unknown references while following live defaults", async () => {
  await editor(); await input("Default for depth", "9"); await toggle("Assign depth in disabled");
  expect(control<HTMLInputElement>("Value for depth in disabled").value).toBe("9");
  await input("Value for depth in disabled", "9007199254740993");
  expect(JSON.parse(states().value).disabled.depth).toBe("9007199254740993");
  await act(async () => { states().value = '{"disabled":{"unknown":9007199254740993,"depth":2}}'; states().dispatchEvent(new Event("input",{bubbles:true})); });
  await input("Value for depth in disabled", "3"); expect(states().value).toContain('"unknown":9007199254740993');
  await clickButton("Remove unknown assignment unknown in disabled");
  expect(JSON.parse(states().value)).toEqual({disabled:{depth:3}});
});
it("retains state drafts through reset and malformed source repair", async () => {
  await editor(); await toggle("Assign text in disabled"); await input("Value for text in disabled", "keep");
  await toggle("Reset runtime contract");
  expect(control<HTMLTextAreaElement>("Value for text in disabled").matches(":disabled")).toBe(true);
  await toggle("Reset runtime contract"); expect(control<HTMLTextAreaElement>("Value for text in disabled").value).toBe("keep");
  await act(async () => { states().value = '{"broken":'; states().dispatchEvent(new Event("input",{bubbles:true})); });
  expect(states().value).toBe('{"broken":'); expect(container.textContent).toContain("Repair Runtime states JSON");
});
it("keeps state controls usable while a live integer default is incomplete", async () => {
  await editor(); await input("Default for depth", "-");
  await toggle("Assign depth in disabled");
  expect(control<HTMLInputElement>("Value for depth in disabled").value).toBe("-");
  expect(JSON.parse(states().value).disabled.depth).toBe("-");
});
it("discards a late Preview after a newer state assignment", async () => {
  let finish:((result:EditResult)=>void)|undefined;
  const pending=new Promise<EditResult>(resolve=>{finish=resolve;});
  await editor(vi.fn().mockReturnValue(pending));
  await toggle("Assign text in disabled"); await input("Value for text in disabled","first"); await preview();
  await input("Value for text in disabled","newer"); await act(async()=>required(finish)(result));
  expect(container.querySelector(".edit__preview")).toBeNull(); expect(save().disabled).toBe(true);
  expect(control<HTMLTextAreaElement>("Value for text in disabled").value).toBe("newer");
});
