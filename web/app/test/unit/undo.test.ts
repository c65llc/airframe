// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

// Undo and Redo of saved edits (state.ts), their keys and their notices
// (undo.ts), and the drafts kept while the reader looks elsewhere.

import { afterEach, beforeEach, expect, it, vi } from "vitest";

// out.css is made from a.json, which no longer builds once it says "broken".
const core = vi.hoisted(() => ({
  lint: vi.fn(async (files: Record<string, string>): Promise<{ version: number; errors: { file: string; message: string }[]; warnings: [] }> => ({
    version: 1,
    errors: files["a.json"] === "broken" ? [{ file: "a.json", message: "does not parse" }, { file: "out.css", message: "stale" }] : [],
    warnings: [],
  })),
  scope: vi.fn(async (files: Record<string, string>) => ({ content: "design-system", outputs: "out.css" in files ? ["out.css"] : [] })),
  build: vi.fn(async (files: Record<string, string>) => ({
    files: "out.css" in files ? { "out.css": `made of ${files["a.json"]}` } : {},
    diagnostics: { errors: files["a.json"] === "broken" ? [{ rule: "parse", file: "a.json", message: "does not parse" }] : [] },
  })),
  values: vi.fn(async (files: Record<string, string>) => ({ tokens: Object.keys(files).filter((p) => p.startsWith("ds/")).map((file) => ({ name: file.slice(3, -5), path: [file.slice(3, -5)], file })) })),
}));
vi.mock("../../src/core.ts", () => ({ getCore: () => core }));
import { colourDraftKey, draftField, draftOf, draftsUndone, editDraftKey, forgetDrafts, hasDrafts, isUnsaved, keepDraft } from "../../src/drafts.ts";
import { MemoryHost } from "../../src/host/memory.ts";
import { subtitleFor } from "../../src/shell-adapter.ts";
import { createState } from "../../src/state.ts";
import type { StateOptions } from "../../src/state.ts";
import { app } from "../../src/store.ts";
import { navigate, route } from "../../src/router.ts";
import { saveAs } from "../../src/undo-steps.ts";
import { canUndo, listenUndo, redo, stepNotice, undo, undoLabel } from "../../src/undo.ts";

beforeEach(async () => {
  await app.open(new MemoryHost({ "airframe.yaml": "", "a.json": "1", "b.json": "1" }, { name: "Example" }));
});
afterEach(() => {
  forgetDrafts();
  app.close();
});

it("takes a saved edit back, and makes it again", async () => {
  await app.applyChanges({ "a.json": "2", "b.json": "2" });
  await saveAs("Rename Token", () => app.applyChanges({ "a.json": "3" }));
  expect(undoLabel.value).toBe("Rename Token");
  expect(await undo()).toBe("saved");
  expect(app.files.value).toEqual({ "airframe.yaml": "", "a.json": "2", "b.json": "2" });
  expect(app.notice.value).toBe("Undid Rename Token.");
  expect(stepNotice.value).toEqual({ notice: "Undid Rename Token.", offers: "redo" });
  await undo();
  expect(app.files.value).toEqual({ "airframe.yaml": "", "a.json": "1", "b.json": "1" });
  expect(app.canUndo.value).toBe(false);
  expect(await undo()).toBeNull();
  await redo();
  await redo();
  expect(app.files.value).toEqual({ "airframe.yaml": "", "a.json": "3", "b.json": "2" });
  expect(await redo()).toBeNull();
});

it("takes back two edits when asked twice before the first is written", async () => {
  await app.applyChanges({ "a.json": "2" });
  await app.applyChanges({ "a.json": "3" });
  expect(await Promise.all([app.undo(), app.undo(), app.undo()])).toEqual(["saved", "saved", null]);
  expect(app.files.value["a.json"]).toBe("1");
  expect(await Promise.all([app.redo(), app.redo()])).toEqual(["saved", "saved"]);
  expect(app.files.value["a.json"]).toBe("3");
});

it("moves an undo whose write failed as the files moved, and it can be made again before or after it is saved again", async () => {
  const host = new MemoryHost({ "airframe.yaml": "", "a.json": "1" }, { name: "Example" });
  await app.open(host);
  await app.applyChanges({ "a.json": "2" });
  vi.spyOn(host, "write").mockRejectedValueOnce(new Error("Disk full"));
  expect(await app.undo()).toBe("failed");
  expect([app.canUndo.value, app.canRedo.value]).toEqual([false, true]);
  expect(await app.retrySave()).toBe("saved");
  expect(app.files.value["a.json"]).toBe("1");
  expect([app.canUndo.value, app.canRedo.value]).toEqual([false, true]);
});

it("forgets what was undone once a new edit is saved", async () => {
  await app.applyChanges({ "a.json": "2" });
  await undo();
  await app.applyChanges({ "b.json": "9" });
  expect(app.canRedo.value).toBe(false);
});

it("records nothing for an edit that changed nothing", async () => {
  await app.applyChanges({ "a.json": "1" });
  expect(app.canUndo.value).toBe(false);
});

it("takes back an edit that made a file, deleting it only while it holds what the app wrote", async () => {
  const host = new MemoryHost({ "airframe.yaml": "", "a.json": "1" }, { name: "Example" });
  await app.open(host);
  await app.applyChanges({ "a.json": "2" });
  await app.applyChanges({ "a.json": "3", "new.json": "1" });
  expect(await undo()).toBe("saved");
  expect(await host.stat("new.json")).toBeNull();
  await redo();
  expect(await host.read("new.json")).toBe("1");
  host.put("new.json", "theirs");
  await app.reload();
  expect(await undo()).toBeNull();
  expect(app.notice.value).toBe("Can't undo Edit: new.json changed since. Nothing was written. Its older version is in git, if it was committed.");
  expect(await host.read("new.json")).toBe("theirs");
  // The step under it is still good.
  host.put("a.json", "2");
  await app.reload();
  expect(await undo()).toBe("saved");
  expect(app.files.value["a.json"]).toBe("1");
});

it("builds the outputs from the sources as they are now, not as they were when the step was made", async () => {
  const options: StateOptions = {
    scope: async () => ({ content: "design-system", outputs: ["out.css"] }),
    rebuild: async (files) => ({ "out.css": `${files["a.json"]}${files["b.json"]}` }),
  };
  const state = createState(core as unknown as Parameters<typeof createState>[0], options);
  const host = new MemoryHost({ "airframe.yaml": "", "a.json": "1", "b.json": "1", "out.css": "11" }, { name: "Example" });
  await state.open(host);
  await state.applyChanges({ "a.json": "2", "out.css": "21" });
  // Another program changes b.json, and builds nothing.
  host.put("b.json", "9");
  await state.reload();
  expect(await state.undo()).toBe("saved");
  expect(state.files.value["out.css"]).toBe("19");
  // A build alone is taken back as it was.
  await state.applyChanges({ "out.css": "built" });
  expect(await state.undo()).toBe("saved");
  expect(state.files.value["out.css"]).toBe("19");
});

it("keeps its steps when another program changes other files, and never writes over what it changed", async () => {
  const host = new MemoryHost({ "airframe.yaml": "", "a.json": "1", "b.json": "1" }, { name: "Example" });
  await app.open(host);
  await app.applyChanges({ "a.json": "2" });
  await app.applyChanges({ "b.json": "2" });
  host.put("b.json", "theirs");
  // Not yet noticed: the write finds it, and reads the project again.
  expect(await undo()).toBe("reloaded");
  expect(await undo()).toBeNull();
  expect(await undo()).toBe("saved");
  expect(app.files.value).toMatchObject({ "a.json": "1", "b.json": "theirs" });
});

it("builds the outputs again when a program built them since, and leaves them when the sources do not build", async () => {
  const host = new MemoryHost({ "airframe.yaml": "", "a.json": "1", "out.css": "made of 1" }, { name: "Example" });
  await app.open(host);
  await app.applyChanges({ "a.json": "2", "out.css": "made of 2" });
  host.put("out.css", "/* newer */ made of 2");
  await app.reload();
  expect(await undo()).toBe("saved");
  expect(app.files.value).toMatchObject({ "a.json": "1", "out.css": "made of 1" });
  expect(await app.applyRestore({ "a.json": "broken" }, app.files.value)).toBe("saved");
  expect(app.files.value).toMatchObject({ "a.json": "broken", "out.css": "made of 1" });
  const unmade = "The outputs were left as they were: a.json: does not parse. Fix that, then choose Build Outputs.";
  expect(app.notice.value).toBe(`Restored. ${unmade}`);
  await saveAs("Edit Token", () => app.applyChanges({ "a.json": "3", "out.css": "made of 3" }));
  host.put("out.css", "/* newer */ made of 3");
  await app.reload();
  expect(await undo()).toBe("saved");
  expect(app.files.value["a.json"]).toBe("broken");
  expect(app.notice.value).toBe(`Undid Edit Token. ${unmade}`);
  // Nor does it put back the outputs the step remembers, with every file as the step left it.
  await saveAs("Edit Token", () => app.applyChanges({ "a.json": "4", "out.css": "made of 4" }));
  expect(await undo()).toBe("saved");
  expect(app.files.value).toMatchObject({ "a.json": "broken", "out.css": "made of 4" });
  expect(app.notice.value).toBe(`Undid Edit Token. ${unmade}`);
});

it("restores older texts as a step, and says which errors they would bring", async () => {
  expect(await app.newErrors({ "a.json": "broken" })).toEqual(["a.json: does not parse", "out.css: stale"]);
  expect(await app.newErrors({ "b.json": "2" })).toEqual([]);
  await saveAs("Restore a.json", () => app.applyRestore({ "a.json": "0" }, app.files.value));
  expect(undoLabel.value).toBe("Restore a.json");
  await undo();
  expect(app.files.value["a.json"]).toBe("1");
});

it("restores nothing over a file an edit queued ahead of it changed", async () => {
  const shown = app.files.value;
  const ahead = app.applyChanges({ "a.json": "2" });
  await expect(app.applyRestore({ "a.json": "0" }, shown)).rejects.toThrow("Not restored: a.json changed");
  expect(await ahead).toBe("saved");
  expect(app.files.value["a.json"]).toBe("2");
  expect(await app.applyRestore({ "a.json": "0" }, app.files.value)).toBe("saved");
});

it("tells the host what a save is called and which files are authored", async () => {
  const host = new MemoryHost({ "airframe.yaml": "", "a.json": "1", "out.css": "made of 1" }, { name: "Example" });
  await app.open(host);
  const write = vi.spyOn(host, "write");
  await saveAs("Edit Token", () => app.applyChanges({ "a.json": "2", "out.css": "made of 2" }));
  expect(write).toHaveBeenLastCalledWith({ "a.json": "2", "out.css": "made of 2" }, { label: "Edit Token", kept: ["a.json"] });
  await undo();
  expect(write).toHaveBeenLastCalledWith({ "a.json": "1", "out.css": "made of 1" }, { label: "Undo Edit Token", kept: ["a.json"] });
});

it("goes back to the record an edit was made on, while it is there", async () => {
  const host = new MemoryHost({ "airframe.yaml": "", "ds/ink.json": "1", "ds/paper.json": "1" }, { name: "Example" });
  await app.open(host);
  navigate({ name: "tokens", token: "ink" });
  await app.applyChanges({ "ds/ink.json": "2" });
  navigate({ name: "contrast" });
  await undo();
  expect(route.value).toEqual({ name: "tokens", token: "ink" });
  // Another view of the same record is left as it is.
  navigate({ name: "usages", token: "ink" });
  await redo();
  expect(route.value.name).toBe("usages");
  navigate({ name: "tokens", token: "gone" });
  await app.applyChanges({ "ds/ink.json": "3" });
  navigate({ name: "contrast" });
  await undo();
  expect(route.value.name).toBe("contrast");
  navigate({ name: "tokens" });
});

it("takes back what is typed and not saved in the record showing before any saved edit", async () => {
  vi.useFakeTimers({ toFake: ["Date"] });
  await app.applyChanges({ "a.json": "2" });
  navigate({ name: "tokenEdit", token: "ink" });
  draftField("token ink", "description", "D", "");
  draftField("token ink", "description", "Da", "");
  vi.setSystemTime(Date.now() + 2000);
  draftField("token ink", "description", "Dark", "");
  draftField("token ink", "tier", "semantic", "primitive");
  expect(undoLabel.value).toBe("Unsaved Change");
  await undo();
  expect(draftOf(editDraftKey("token ink"))).toEqual({ description: "Dark" });
  await undo();
  expect(draftOf(editDraftKey("token ink"))).toEqual({ description: "Da" });
  const undone = draftsUndone.value;
  await undo();
  expect(draftOf(editDraftKey("token ink"))).toBeUndefined();
  expect(draftsUndone.value).toBe(undone + 1);
  expect(app.files.value["a.json"]).toBe("2");
  // A draft of a record that is not showing is left alone, and one saved or discarded has nothing to take back.
  keepDraft(colourDraftKey("paper"), { colour: "red" });
  draftField("axis theme", "values", "x", "");
  draftField("token ink", "tier", "semantic", "primitive");
  keepDraft(editDraftKey("token ink"), undefined);
  expect(undoLabel.value).toBe("Edit");
  navigate({ name: "modes" });
  expect(undoLabel.value).toBe("Unsaved Change");
  navigate({ name: "contrastEdit" });
  // A rule not yet made is a draft of the form that makes it.
  draftField("contrast rule new", "min", "4", "");
  expect(undoLabel.value).toBe("Unsaved Change");
  navigate({ name: "contrastEdit", rule: "body" });
  expect(undoLabel.value).toBe("Edit");
  navigate({ name: "contrastEdit" });
  await undo();
  expect(draftOf(editDraftKey("contrast rule new"))).toBeUndefined();
  navigate({ name: "contrast" });
  await undo();
  expect(app.files.value["a.json"]).toBe("1");
  expect(canUndo.value).toBe(false);
  navigate({ name: "tokens" });
  vi.useRealTimers();
});

it("starts a newly opened project with nothing to undo", async () => {
  await app.applyChanges({ "a.json": "2" });
  await app.open(new MemoryHost({ "airframe.yaml": "", "a.json": "1" }, { name: "Other" }));
  expect(app.canUndo.value).toBe(false);
});

it("adds nothing to a project opened while the last one's edit was being checked", async () => {
  let checked!: () => void;
  core.lint.mockImplementationOnce(() => new Promise((resolve) => { checked = () => resolve({ version: 1, errors: [], warnings: [] }); }));
  const saving = app.applyChanges({ "a.json": "2" });
  await vi.waitFor(() => expect(checked).toBeDefined());
  await app.open(new MemoryHost({ "airframe.yaml": "", "a.json": "2" }, { name: "Other" }));
  checked();
  await saving;
  expect(app.canUndo.value).toBe(false);
});

it("adds no redo to a project opened while an undo was being checked", async () => {
  await app.applyChanges({ "a.json": "2" });
  let checked!: () => void;
  core.lint.mockImplementationOnce(() => new Promise((resolve) => { checked = () => resolve({ version: 1, errors: [], warnings: [] }); }));
  const undoing = undo();
  await vi.waitFor(() => expect(checked).toBeDefined());
  await app.open(new MemoryHost({ "airframe.yaml": "", "a.json": "1" }, { name: "Other" }));
  checked();
  await undoing;
  expect(app.canRedo.value).toBe(false);
});

it("listens for the undo keys outside text fields, whose own undo they are", async () => {
  const stop = listenUndo(document);
  const input = document.body.appendChild(document.createElement("input"));
  await app.applyChanges({ "a.json": "2" });
  const press = (target: EventTarget, init: KeyboardEventInit) => {
    const event = new KeyboardEvent("keydown", { bubbles: true, cancelable: true, composed: true, ...init });
    target.dispatchEvent(event);
    return event.defaultPrevented;
  };
  expect(press(input, { key: "z", ctrlKey: true })).toBe(false);
  expect(press(document.body, { key: "z" })).toBe(false);
  expect(press(document.body, { key: "z", ctrlKey: true, shiftKey: true })).toBe(false);
  expect(press(document.body, { key: "z", metaKey: true })).toBe(true);
  await vi.waitFor(() => expect(app.files.value["a.json"]).toBe("1"));
  await vi.waitFor(() => expect(app.canRedo.value).toBe(true));
  expect(press(document.body, { key: "y", ctrlKey: true })).toBe(true);
  await vi.waitFor(() => expect(app.files.value["a.json"]).toBe("2"));
  stop();
  input.remove();
});

it("keeps a draft for its record in the open project alone, and the toolbar says so", async () => {
  const key = editDraftKey("token ink");
  expect(subtitleFor({ name: "tokens" }, false)).toBe("Saved");
  keepDraft(key, { tier: "semantic" });
  expect(draftOf(key)).toEqual({ tier: "semantic" });
  expect(isUnsaved("token ink")).toBe(true);
  expect(isUnsaved("token paper")).toBe(false);
  expect(subtitleFor({ name: "contrast" }, false)).toBe("Unsaved changes");
  await app.open(new MemoryHost({ "airframe.yaml": "" }, { name: "Other" }));
  expect(hasDrafts()).toBe(false);
  keepDraft(key, {});
  keepDraft(key, undefined);
  expect(hasDrafts()).toBe(false);
});

it("takes what goes beside an edit back and forth with it, and only once it is saved", async () => {
  const seen: string[] = [];
  const beside = { apply: () => { seen.push("apply"); }, revert: () => { seen.push("revert"); } };
  await app.applyEdit(async () => ({ "a.json": "2" }), beside);
  await app.applyChanges({ "b.json": "2" });
  await undo();
  expect(seen).toEqual(["apply"]);
  await undo();
  await redo();
  expect(seen).toEqual(["apply", "revert", "apply"]);

  const host = new MemoryHost({ "airframe.yaml": "", "a.json": "1" }, { name: "Example" });
  await app.open(host);
  vi.spyOn(host, "write").mockRejectedValueOnce(new Error("Disk full"));
  expect(await app.applyEdit(async () => ({ "a.json": "2" }), beside)).toBe("failed");
  expect(seen).toHaveLength(3);

  // Save again lands the edit, and what goes beside it, once.
  expect(await app.retrySave()).toBe("saved");
  expect(await app.retrySave()).not.toBe("failed");
  expect(seen).toEqual(["apply", "revert", "apply", "apply"]);
});

it("owes what goes beside a failed undo or redo, until another project opens", async () => {
  const seen: string[] = [];
  const beside = { apply: () => { seen.push("apply"); }, revert: () => { seen.push("revert"); } };
  const host = new MemoryHost({ "airframe.yaml": "", "a.json": "1" }, { name: "Example" });
  await app.open(host);
  await app.applyEdit(async () => ({ "a.json": "2" }), beside);
  const write = vi.spyOn(host, "write").mockRejectedValueOnce(new Error("Disk full"));
  expect(await undo()).toBe("failed");
  expect(seen).toEqual(["apply"]);
  await app.retrySave();
  expect(seen).toEqual(["apply", "revert"]);

  await app.applyEdit(async () => ({ "a.json": "2" }), beside);
  await undo();
  write.mockRejectedValueOnce(new Error("Disk full"));
  expect(await app.redo()).toBe("failed");
  seen.length = 0;
  const other = new MemoryHost({ "airframe.yaml": "", "a.json": "1" }, { name: "Other" });
  await app.open(other);
  await app.applyChanges({ "a.json": "3" });
  expect(seen).toEqual([]);

  // A record's edit is told when Save again lands it, and only then.
  const retried = vi.fn();
  await app.applyRecordEdit({ "a.json": "3" }, async () => ({ "a.json": "4" }), retried);
  vi.spyOn(other, "write").mockRejectedValueOnce(new Error("Disk full"));
  expect(await app.applyRecordEdit({ "a.json": "4" }, async () => ({ "a.json": "5" }), retried)).toBe("failed");
  expect(retried).not.toHaveBeenCalled();
  await app.retrySave();
  expect(retried).toHaveBeenCalledOnce();
});
