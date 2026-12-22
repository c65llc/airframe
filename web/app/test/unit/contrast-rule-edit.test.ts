// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

const core = vi.hoisted(() => ({ contrastRules: vi.fn(), values: vi.fn(), contrastRuleSet: vi.fn(), matrix: vi.fn(), lint: vi.fn() }));
vi.mock("../../src/core.ts", () => ({ getCore: () => core }));
import { ContrastEdit, ruleId } from "../../src/views/ContrastEdit.tsx";
import { forgetDrafts } from "../../src/drafts.ts";
import { MemoryHost } from "../../src/host/memory.ts";
import { app } from "../../src/store.ts";
import { route } from "../../src/router.ts";
import type { Route } from "../../src/router.ts";

const originalFiles = app.files.value;
const originalRoute = route.value;
const policy = { id: "body", file: "ds/invariants.yaml", inherited: false, recordVersion: "sha256:original", set: { fg: "ink", bg: "surface", min: 4.5, forEach: "appearance" } };
const result = { files: { "ds/invariants.yaml": "changed policy" }, generated: {}, diffs: { "ds/invariants.yaml": "+ changed policy" }, lint: { version: 1, errors: [], warnings: [] }, lintDelta: { added: [], removed: [] } };
let container: HTMLDivElement;
beforeEach(() => {
  vi.clearAllMocks();
  core.contrastRules.mockResolvedValue([policy]);
  core.values.mockResolvedValue({ axes: [{ name: "appearance", values: ["light", "dark"] }, { name: "platform", values: ["shared", "macos", "android"] }], tokens: [{ name: "ink", type: "color", varies: ["appearance"] }, { name: "surface", type: "color", varies: [] }] });
  core.contrastRuleSet.mockResolvedValue(result);
  core.matrix.mockResolvedValue([]);
  core.lint.mockResolvedValue(result.lint);
  app.files.value = { "airframe.yaml": "version: 1", "ds/invariants.yaml": "original policy" };
  vi.spyOn(app, "applyRecordEdit").mockResolvedValue("saved");
});
afterEach(async () => { forgetDrafts();
  if (container) { await act(async () => render(null, container)); container.remove(); }
  app.files.value = originalFiles; route.value = originalRoute; vi.restoreAllMocks();
});
async function editor(current: Route = { name: "contrastEdit", rule: "body" }) {
  container = document.body.appendChild(document.createElement("div"));
  await act(async () => { render(h(ContrastEdit, { route: current }), container); });
}
function control(label: string): HTMLInputElement | HTMLSelectElement {
  const node = [...container.querySelectorAll("label")].find(element => element.textContent?.trim() === label);
  const input = node?.control;
  if (!(input instanceof HTMLInputElement || input instanceof HTMLSelectElement)) throw new Error(`Missing control: ${label}`);
  return input;
}
async function change(label: string, value: string | boolean) {
  await act(async () => {
    const input = control(label);
    if (typeof value === "boolean") (input as HTMLInputElement).checked = value; else input.value = value;
    input.dispatchEvent(new Event(input instanceof HTMLSelectElement || typeof value === "boolean" ? "change" : "input", { bubbles: true }));
  });
}
function required<T>(value: T | null | undefined): T { if (value === null || value === undefined) throw new Error("Missing contrast editor control"); return value; }
async function preview() { await act(async () => { required(container.querySelector("form")).dispatchEvent(new Event("submit", { bubbles: true, cancelable: true })); }); }
function save() { return required([...container.querySelectorAll("button")].find(button => button.textContent === "Save")); }

it("creates a rule from structured controls and explicit defaults without writing during Preview", async () => {
  core.contrastRules.mockResolvedValue([]);
  await editor({ name: "contrastEdit" });
  await change("Rule ID", "error-café"); await change("Foreground", "ink"); await change("Background layer 1", "surface");
  // No colour differs by platform, so a new rule does not check it.
  expect((control("Check platform") as HTMLInputElement).checked).toBe(false);
  await preview();
  expect(core.contrastRuleSet).toHaveBeenLastCalledWith(app.files.value, { id: "error-café", create: true, set: { fg: "ink", bg: "surface", min: 4.5, forEach: ["appearance"] } });
  expect(app.applyRecordEdit).not.toHaveBeenCalled();
  await act(async () => { save().click(); });
  expect(route.value).toEqual({ name: "contrastEdit", rule: "error-café" });
});

it("names a new rule by its pair, shows what it measures, and says it was saved on the rule's own page", async () => {
  core.contrastRules.mockResolvedValue([]);
  core.matrix.mockResolvedValue([
    { invariant: "ink-on-surface", fg: "ink", bg: "surface", context: "appearance:dark", ratio: 3.1, ratioText: "3.1:1", min: 4.5, pass: false },
    { invariant: "other", fg: "ink", bg: "surface", context: "", ratio: 9, ratioText: "9:1", min: 4.5, pass: true },
  ]);
  await editor({ name: "contrastEdit" });
  await change("Foreground", "ink"); await change("Background layer 1", "surface");
  expect(container.textContent).toContain("Saved as ink-on-surface.");
  await vi.waitFor(() => expect(container.querySelector(".rule-cells")?.textContent).toBe("Dark✗ 3.1:1fails, needs 4.5"));
  await act(async () => { required([...container.querySelectorAll("button")].find((b) => b.textContent?.startsWith("Save"))).click(); });
  expect(core.contrastRuleSet).toHaveBeenLastCalledWith(app.files.value, { id: "ink-on-surface", create: true, set: { fg: "ink", bg: "surface", min: 4.5, forEach: ["appearance"] } });
  await vi.waitFor(() => expect(route.value).toEqual({ name: "contrastEdit", rule: "ink-on-surface" }));
  core.contrastRules.mockResolvedValue([{ ...policy, id: "ink-on-surface" }]);
  await act(async () => { app.files.value = { ...app.files.value }; render(h(ContrastEdit, { route: route.value }), container); });
  await vi.waitFor(() => expect(container.querySelector(".edit__status")?.textContent).toContain("Saved: wrote 1 file."));
});

it("writes a typed ID as the file does", () => {
  expect(ruleId("Accent On Surface!")).toBe("accent-on-surface");
  expect(ruleId("error-café")).toBe("error-café");
  expect(ruleId(" -- ")).toBe("");
});

it("renames only the changed field, retaining the source record's version", async () => {
  await editor(); await change("Rule ID", "error-new"); await preview();
  expect(core.contrastRuleSet).toHaveBeenLastCalledWith(app.files.value, { id: "body", baseVersion: "sha256:original", set: { id: "error-new" } });
  await act(async () => { save().click(); });
  expect(route.value).toEqual({ name: "contrastEdit", rule: "error-new" });
});

it("previews removal before Save and refuses invalid writes", async () => {
  await editor(); await change("Remove this rule", true); await preview();
  expect(core.contrastRuleSet).toHaveBeenLastCalledWith(app.files.value, { id: "body", baseVersion: "sha256:original", remove: true });
  expect(app.applyRecordEdit).not.toHaveBeenCalled();
  core.contrastRuleSet.mockResolvedValue({ ...result, refused: "refused: invalid contrast; fix the fields and preview again" });
  await change("Remove this rule", false); await change("Minimum ratio", "-1"); await preview();
  expect(save().disabled).toBe(true); expect(app.files.value["ds/invariants.yaml"]).toBe("original policy");
});

it("shows inherited ownership without offering a mutable form", async () => {
  core.contrastRules.mockResolvedValue([{ ...policy, inherited: true, file: "extends/foundation/ds/invariants.yaml" }]);
  await editor(); expect(container.textContent).toContain("read-only"); expect(container.querySelector("form")).toBeNull();
  const details = required(container.querySelector("dl"));
  expect(details.textContent).toContain("Foregroundink");
  expect(details.textContent).toContain("Background layerssurface");
  expect(details.textContent).toContain("Minimum ratio4.5");
  expect(details.textContent).toContain("Checked contextsappearance");
  expect(core.contrastRuleSet).not.toHaveBeenCalled();
});

it("disables ignored required fields during removal and restores their drafts when cancelled", async () => {
  core.contrastRules.mockResolvedValue([{ ...policy, set: { ...policy.set, fg: "" } }]);
  await editor();
  await change("Minimum ratio", ""); await change("Remove this rule", true);
  expect(control("Foreground").matches(":disabled")).toBe(true);
  expect(control("Minimum ratio").matches(":disabled")).toBe(true);
  expect(required(container.querySelector("form")).checkValidity()).toBe(true);
  await preview();
  expect(core.contrastRuleSet).toHaveBeenLastCalledWith(app.files.value, { id: "body", baseVersion: "sha256:original", remove: true });
  await change("Remove this rule", false);
  expect(control("Foreground").matches(":disabled")).toBe(false);
  expect(control("Minimum ratio").value).toBe("");
});

it("edits ordered background layers and context axes without rewriting untouched fields", async () => {
  await editor();
  const button = (name: string) => required([...container.querySelectorAll("button")].find(element => element.textContent === name));
  await act(async () => { button("Add background layer").click(); });
  await change("Background layer 2", "ink");
  await act(async () => { button("Move background layer 2 earlier").click(); });
  await preview();
  expect(core.contrastRuleSet).toHaveBeenLastCalledWith(app.files.value, { id: "body", baseVersion: "sha256:original", set: { bg: ["ink", "surface"] } });
  await change("Check platform", true); await preview();
  expect(core.contrastRuleSet).toHaveBeenLastCalledWith(app.files.value, { id: "body", baseVersion: "sha256:original", set: { bg: ["ink", "surface"], forEach: ["appearance", "platform"] } });
  await act(async () => { button("Remove background layer 2").click(); }); await preview();
  expect(core.contrastRuleSet).toHaveBeenLastCalledWith(app.files.value, { id: "body", baseVersion: "sha256:original", set: { bg: ["ink"], forEach: ["appearance", "platform"] } });
});

it("shows a missing required minimum as unset and can repair it to the creation default", async () => {
  const { min: omitted, ...incomplete } = policy.set;
  expect(omitted).toBe(4.5);
  core.contrastRules.mockResolvedValue([{ ...policy, set: incomplete }]);
  await editor(); expect(control("Minimum ratio").value).toBe("");
  await change("Minimum ratio", "4.5"); await preview();
  expect(core.contrastRuleSet).toHaveBeenLastCalledWith(app.files.value, { id: "body", baseVersion: "sha256:original", set: { min: 4.5 } });
});

it("keeps keyboard focus on the edited layer after adding, moving and removing", async () => {
  await editor();
  const button = (name: string) => required([...container.querySelectorAll("button")].find(element => element.textContent === name));
  await act(async () => { button("Add background layer").click(); });
  expect(document.activeElement).toBe(control("Background layer 2"));
  await change("Background layer 2", "ink");
  await act(async () => { button("Move background layer 2 earlier").click(); });
  expect(document.activeElement).toBe(control("Background layer 1"));
  expect(control("Background layer 1").value).toBe("ink");
  await act(async () => { button("Remove background layer 1").click(); });
  expect(document.activeElement).toBe(control("Background layer 1"));
  expect(control("Background layer 1").value).toBe("surface");
});

it.each([
  ["a new rule", { name: "contrastEdit" } as Route, [["Rule ID", "caption"], ["Foreground", "ink"], ["Background layer 1", "surface"]], "caption"],
  ["a renamed rule", { name: "contrastEdit", rule: "body" } as Route, [["Rule ID", "copy"]], "copy"],
])("keeps the way back beside %s, whose page Undo and Redo change with it", async (_, start, changes, id) => {
  vi.mocked(app.applyRecordEdit).mockRestore();
  const written = `rule ${id}`;
  await app.open(new MemoryHost({ "airframe.yaml": "version: 1", "ds/invariants.yaml": "original policy" }, { name: "Example" }));
  core.contrastRules.mockImplementation(async (files: Record<string, string>) => [{ ...policy, id: files["ds/invariants.yaml"] === written ? id : "body" }]);
  core.contrastRuleSet.mockResolvedValue({ ...result, files: { "ds/invariants.yaml": written } });
  route.value = start;
  await editor(start);
  const redraw = route.subscribe((now) => render(h(ContrastEdit, { route: now }), container));
  const press = (name: string) => act(async () => { required([...container.querySelectorAll("button")].find((b) => b.textContent === name)).click(); });
  const status = () => container.querySelector(".edit__status")?.textContent;
  try {
    for (const [label, value] of changes) await change(required(label), required(value));
    await preview();
    await act(async () => { save().click(); });
    await vi.waitFor(() => expect(status()).toBe("Saved: wrote 1 file. Undo"));
    expect(route.value).toEqual({ name: "contrastEdit", rule: id });
    await press("Undo");
    await vi.waitFor(() => expect(status()).toBe("Undone. Redo"));
    expect(route.value).toEqual(start);
    await press("Redo");
    await vi.waitFor(() => expect(status()).toBe("Made again. Undo"));
    expect(route.value).toEqual({ name: "contrastEdit", rule: id });
    // From the keyboard or the menu the page follows as well; the notice says it.
    await act(async () => { await app.undo(); });
    expect(route.value).toEqual(start);
    await vi.waitFor(() => expect(status()).toBe(""));
  } finally {
    redraw();
    app.close();
  }
});
