// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

// Undo and Redo of saved edits (state.ts), their keys and their notices
// (undo.ts), and the drafts kept while the reader looks elsewhere.

import { afterEach, beforeEach, expect, it, vi } from "vitest";

const core = vi.hoisted(() => ({ lint: vi.fn(async () => ({ version: 1, errors: [], warnings: [] })) }));
vi.mock("../../src/core.ts", () => ({ getCore: () => core }));
import { draftOf, editDraftKey, forgetDrafts, hasDrafts, isUnsaved, keepDraft } from "../../src/drafts.ts";
import { MemoryHost } from "../../src/host/memory.ts";
import { subtitleFor } from "../../src/shell-adapter.ts";
import { app } from "../../src/store.ts";
import { listenUndo, redo, undo } from "../../src/undo.ts";

beforeEach(async () => {
  await app.open(new MemoryHost({ "airframe.yaml": "", "a.json": "1", "b.json": "1" }, { name: "Example" }));
});
afterEach(() => {
  forgetDrafts();
  app.close();
});

it("takes a saved edit back, and makes it again", async () => {
  await app.applyChanges({ "a.json": "2", "b.json": "2" });
  await app.applyChanges({ "a.json": "3" });
  expect(await undo()).toBe("saved");
  expect(app.files.value).toEqual({ "airframe.yaml": "", "a.json": "2", "b.json": "2" });
  expect(app.notice.value).toBe("Undid the last edit. Redo makes it again.");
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

it("offers neither undo nor redo of an undo whose write failed, before or after it is saved again", async () => {
  const host = new MemoryHost({ "airframe.yaml": "", "a.json": "1" }, { name: "Example" });
  await app.open(host);
  await app.applyChanges({ "a.json": "2" });
  vi.spyOn(host, "write").mockRejectedValueOnce(new Error("Disk full"));
  expect(await app.undo()).toBe("failed");
  expect([app.canUndo.value, app.canRedo.value]).toEqual([false, false]);
  expect(await app.retrySave()).toBe("saved");
  expect(app.files.value["a.json"]).toBe("1");
  expect([app.canUndo.value, app.canRedo.value]).toEqual([false, false]);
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

it("cannot take back an edit that made a file, nor what came before it", async () => {
  await app.applyChanges({ "a.json": "2" });
  await app.applyChanges({ "a.json": "3", "new.json": "1" });
  expect(app.canUndo.value).toBe(false);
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
