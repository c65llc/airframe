// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom
import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, expect, it, vi } from "vitest";
import type { EditResult } from "@c65llc/airframe-core";
import type { Field } from "../../src/edit/form.ts";
vi.mock("../../src/core.ts", () => ({getCore: () => ({})}));
import { EditPage } from "../../src/edit/EditPage.tsx";
import { forgetDrafts } from "../../src/drafts.ts";
let container: HTMLDivElement;
const original = [{id: "plain"}, {id: "accent", description: "", tokens: []}];
const result: EditResult = {files: {}, generated: {}, diffs: {}, lint: {version: 1, errors: [], warnings: []}, lintDelta: {added: [], removed: []}};
afterEach(async () => { forgetDrafts(); if (container) { await act(async () => render(null, container)); container.remove(); } });
function required<T>(value: T | null | undefined): T { if (value == null) throw new Error("Missing variant authoring control"); return value; }
const raw = () => required(container.querySelector<HTMLTextAreaElement>('[id="field-variants"]'));
function control(label: string) { return required([...container.querySelectorAll<HTMLInputElement | HTMLTextAreaElement>("input,textarea")].find(field => [...field.labels ?? []].some(item => item.textContent?.trim() === label))); }
function button(label: string) { return required([...container.querySelectorAll("button")].find(item => item.textContent === label)); }
async function click(label: string) { await act(async () => button(label).click()); }
async function input(label: string, value: string) { await act(async () => { const field = control(label); field.value = value; field.dispatchEvent(new Event("input", {bubbles: true})); }); }
async function editor() {
  const field: Field & {ownedTokens: string[]} = {key: "variants", label: "Variants", kind: "json", initial: JSON.stringify(original), group: "fields", removable: true, ownedTokens: ["row-gap", "row-ink"]};
  const run = vi.fn(async () => result);
  container = document.body.appendChild(document.createElement("div"));
  await act(async () => render(h(EditPage, {what: "component row", fields: [field, {key: "_resetVariants", label: "Reset to shared variants", kind: "bool", initial: "false", group: "fields", removable: false}], source: null, run}), container));
  return run;
}
it("edits all fields through one JSON draft without materializing omissions", async () => {
  const run = await editor();
  await input("ID for variant 1", "simple");
  await input("Description for variant 2", "Café 🐟\nالعربية");
  await act(async () => control("row-gap for variant 2").click());
  expect(JSON.parse(raw().value)).toEqual([{id: "simple"}, {id: "accent", description: "Café 🐟\nالعربية", tokens: ["row-gap"]}]);
  await click("Omit description for variant 2"); await click("Omit token list for variant 2");
  expect(JSON.parse(raw().value)).toEqual([{id: "simple"}, {id: "accent"}]);
  await click("Preview");
  expect(run).toHaveBeenLastCalledWith(expect.anything(), {variants: [{id: "simple"}, {id: "accent"}]});
});
it("adds, reorders and removes with predictable keyboard focus", async () => {
  await editor(); await click("Add variant");
  expect(document.activeElement).toBe(control("ID for variant 3"));
  await input("ID for variant 3", "third"); await click("Move variant 3 up");
  expect(document.activeElement).toBe(control("ID for variant 2"));
  expect(JSON.parse(raw().value).map((variant: {id: string}) => variant.id)).toEqual(["plain", "third", "accent"]);
  await click("Move variant 2 down"); await click("Remove variant 3");
  expect(JSON.parse(raw().value)).toEqual(original);
  await click("Use no variants"); expect(raw().value).toBe("[]");
  expect(document.activeElement).toBe(button("Add variant"));
  button("Use no variants").focus(); await click("Use no variants"); expect(document.activeElement).toBe(button("Add variant"));
});
it("keeps malformed JSON and duplicate IDs visible until repaired", async () => {
  const run = await editor();
  await act(async () => { raw().value = "["; raw().dispatchEvent(new Event("input", {bubbles: true})); });
  expect(button("Add variant").disabled).toBe(true); await click("Add variant"); expect(raw().value).toBe("[");
  await click("Preview"); expect(run).not.toHaveBeenCalled(); expect(container.textContent).toContain("not JSON");
  await act(async () => { raw().value = JSON.stringify([{id: "same"}, {id: "same"}]); raw().dispatchEvent(new Event("input", {bubbles: true})); });
  expect(control("ID for variant 1").value).toBe("same"); expect(control("ID for variant 2").value).toBe("same");
});

it("resets shared variants without parsing the malformed draft being discarded", async () => {
  const run = await editor();
  await act(async () => { raw().value = "["; raw().dispatchEvent(new Event("input", {bubbles: true})); });
  await act(async () => control("Reset to shared variants").click());
  expect(raw().matches(":disabled")).toBe(true);
  await click("Preview");
  expect(run).toHaveBeenLastCalledWith(expect.anything(), {_resetVariants: true});
  expect(raw().value).toBe("[");
});
