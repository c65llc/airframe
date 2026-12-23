// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom
import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, expect, it, vi } from "vitest";
import type { EditResult } from "@c65llc/airframe-core";
const core = vi.hoisted(() => ({ contrastRules: vi.fn(), values: vi.fn(), contrastRuleSet: vi.fn(), matrix: vi.fn(async () => []) }));
vi.mock("../../src/core.ts", () => ({ getCore: () => core }));
import { ContrastEdit } from "../../src/views/ContrastEdit.tsx";
import { app } from "../../src/store.ts";
import { route } from "../../src/router.ts";
const originalFiles = app.files.value;
const originalRoute = route.value;
let container: HTMLDivElement;
const rule = { id: "original", file: "ds/invariants.yaml", inherited: false, recordVersion: "one", set: { fg: "ink", bg: "surface", min: 4.5, forEach: [] } };
const result: EditResult = { files: { "ds/invariants.yaml": "changed" }, generated: {}, diffs: { "ds/invariants.yaml": "+ changed" }, lint: {version: 1, errors: [], warnings: []}, lintDelta: {added: [], removed: []} };
afterEach(async () => {
 if (container) { await act(async () => render(null, container)); container.remove(); }
 app.files.value = originalFiles;
 route.value = originalRoute;
 vi.restoreAllMocks();
});
async function editor() {
 app.files.value = { "ds/invariants.yaml": "original" };
 core.contrastRules.mockImplementation(async files => files["ds/invariants.yaml"] === "original" ? [rule] : []);
 core.values.mockResolvedValue({axes: [], tokens: [{name: "ink", type: "color"}, {name: "surface", type: "color"}]});
 core.contrastRuleSet.mockResolvedValue(result);
 container = document.body.appendChild(document.createElement("div"));
 const draw = () => render(h(ContrastEdit, {route: {name: "contrastEdit", rule: "original"}}), container);
 await act(async () => draw());
 return draw;
}
it.each(["rename", "remove"])("finishes %s navigation after refreshed rules arrive before host Save completes", async operation => {
 let complete!: (value: "saved") => void;
 const pending = new Promise<"saved">(resolve => { complete = resolve; });
 vi.spyOn(app, "applyRecordEdit").mockImplementation(async () => {
  app.files.value = { "ds/invariants.yaml": "changed" };
  return pending;
 });
 const draw = await editor();
 const input = container.querySelector<HTMLInputElement>(operation === "rename" ? "#field-id" : "#field-\\$remove");
 if (!input) throw new Error("Missing policy control");
 await act(async () => {
  if (operation === "rename") { input.value = "renamed"; input.dispatchEvent(new Event("input", {bubbles: true})); }
  else input.click();
 });
 await act(async () => { container.querySelector("form")?.dispatchEvent(new Event("submit", {bubbles: true, cancelable: true})); });
 const save = [...container.querySelectorAll("button")].find(button => button.textContent === "Save");
 if (!save) throw new Error("Missing Save");
 await act(async () => { save.click(); });
 await act(async () => { draw(); });
 expect(container.querySelector("form"), "The transaction must retain its editor while host Save is pending").not.toBeNull();
 expect(container.textContent).not.toContain("This rule was removed or renamed");
 await act(async () => complete("saved"));
 expect(route.value).toEqual(operation === "rename" ? {name: "contrastEdit", rule: "renamed"} : {name: "contrast"});
});
it("reports an externally removed rule when no local Save is pending", async () => {
 const draw = await editor();
 await act(async () => { app.files.value = {"ds/invariants.yaml": "changed"}; });
 await act(async () => { draw(); });
 expect(container.querySelector('[role="alert"]')?.textContent).toContain("removed or renamed");
 expect(container.querySelector("form")).toBeNull();
});
