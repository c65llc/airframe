// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import { h, options, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, expect, it, vi } from "vitest";
import type { EditResult, Files } from "@c65llc/airframe-core";
import type { Field } from "../../src/edit/form.ts";

vi.mock("../../src/core.ts", () => ({ getCore: () => ({}) }));
import { EditPage } from "../../src/edit/EditPage.tsx";
import { draftOf, editDraftKey, forgetDrafts } from "../../src/drafts.ts";
import { app } from "../../src/store.ts";
import { MemoryHost } from "../../src/host/memory.ts";

const fields: Field[] = [{ key: "description", label: "Description", kind: "text", initial: "Original", group: "fields", removable: true }];
const result: EditResult = { files: { "component.yaml": "description: First" }, generated: {}, diffs: { "component.yaml": "+ First" }, lint: { version: 1, errors: [], warnings: [] }, lintDelta: { added: [], removed: [] } };
const originalFiles = app.files.value;
const originalHost = app.host.value;
let container: HTMLDivElement;

function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (error: Error) => void;
  const promise = new Promise<T>((yes, no) => { resolve = yes; reject = no; });
  return { promise, resolve, reject };
}
afterEach(async () => { forgetDrafts();
  if (container) { await act(async () => render(null, container)); container.remove(); }
  app.files.value = originalFiles;
  app.host.value = originalHost;
  vi.restoreAllMocks();
});
async function editor(run: () => Promise<EditResult>, studio = false, onApplied?: (set: Record<string, unknown>) => string | undefined) {
  app.files.value = { "component.yaml": "description: Original" };
  container = document.body.appendChild(document.createElement("div"));
  const draw = () => render(h(EditPage, { what: "component outline-row", fields, source: null, run, studio, onApplied }), container);
  await act(async () => { draw(); });
  const input = container.querySelector("input");
  const form = container.querySelector("form");
  const save = [...container.querySelectorAll("button")].find(button => button.textContent === "Save");
  if (!input || !form || !save) throw new Error("Missing editor controls");
  const change = async (text: string) => act(async () => { input.value = text; input.dispatchEvent(new Event("input", { bubbles: true })); });
  const preview = async () => act(async () => { form.dispatchEvent(new Event("submit", { bubbles: true, cancelable: true })); });
  return { input, save, change, preview, draw };
}

it("saves a desktop draft before the browser has painted it", async () => {
  const run = vi.fn(() => deferred<EditResult>().promise);
  const controls = await editor(run, true);
  const animate = options.requestAnimationFrame;
  const afterPaint = vi.fn<(callback: () => void) => void>();
  options.requestAnimationFrame = afterPaint;
  try {
    controls.input.focus();
    controls.input.value = "First";
    controls.input.dispatchEvent(new Event("input", { bubbles: true }));
    await Promise.resolve();
    expect(controls.save.disabled).toBe(false);

    const shortcut = new KeyboardEvent("keydown", { key: "s", ctrlKey: true, bubbles: true, cancelable: true });
    controls.input.dispatchEvent(shortcut);
    expect(shortcut.defaultPrevented).toBe(true);
    expect(run).toHaveBeenCalledWith(app.files.value, { description: "First" });
  } finally {
    if (animate) options.requestAnimationFrame = animate;
    else delete options.requestAnimationFrame;
    for (const [finish] of afterPaint.mock.calls) finish();
  }
});

it("saves the form being typed in when two on a page have changes", async () => {
  app.files.value = { "component.yaml": "description: Original" };
  container = document.body.appendChild(document.createElement("div"));
  const pending = () => new Promise<EditResult>(() => undefined);
  const [first, second] = [vi.fn(pending), vi.fn(pending)];
  await act(async () => render(h("div", {},
    h(EditPage, { what: "token ink", fields, source: null, run: first }),
    h(EditPage, { what: "component outline-row", fields, source: null, run: second })), container));
  const inputs = [...container.querySelectorAll("input")];
  const press = () => act(async () => { document.activeElement?.dispatchEvent(new KeyboardEvent("keydown", { key: "s", ctrlKey: true, bubbles: true, cancelable: true })); });
  const change = (at: number) => act(async () => { const input = inputs[at]; if (input) { input.value = "Typed"; input.dispatchEvent(new Event("input", { bubbles: true })); } });
  await change(0);
  await change(1);
  first.mockClear();
  second.mockClear();
  inputs[1]?.focus();
  await press();
  expect([first.mock.calls.length, second.mock.calls.length]).toEqual([0, 1]);
});

it("does not keep an old preview after a newer field edit", async () => {
  const pending = deferred<EditResult>();
  const controls = await editor(() => pending.promise);
  await controls.change("First");
  await controls.preview();
  await controls.change("Second");
  await act(async () => { pending.resolve(result); });
  expect(controls.input.value).toBe("Second");
  // Save prepares the draft itself, so it stays on; what must not stay is the old preview.
  expect(controls.save.disabled).toBe(false);
  expect(container.querySelector(".edit__preview")).toBeNull();
});

it("discards an old preview error after a newer field edit", async () => {
  const pending = deferred<EditResult>();
  const controls = await editor(() => pending.promise);
  await controls.change("First");
  await controls.preview();
  await controls.change("Second");
  await act(async () => { pending.reject(new Error("First draft cannot be previewed. Fix its description.")); });
  expect(container.querySelector('[role="status"]')?.textContent).toBe("");
  expect(container.querySelector(".edit__preview")).toBeNull();
});

it("discards a preview from a project replaced while it was pending", async () => {
  const pending = deferred<EditResult>();
  const controls = await editor(() => pending.promise);
  await controls.change("First");
  await controls.preview();
  await act(async () => { app.files.value = { "component.yaml": "description: Other project" }; controls.draw(); });
  await act(async () => { pending.resolve(result); });
  expect(container.querySelector(".edit__preview")).toBeNull();
});

it("preserves newer field text when an earlier save completes", async () => {
  const pending = deferred<"saved">();
  vi.spyOn(app, "applyRecordEdit").mockImplementation(() => pending.promise);
  const controls = await editor(async () => result);
  await controls.change("First");
  await controls.preview();
  expect(controls.save.disabled).toBe(false);
  await act(async () => { controls.save.click(); });
  await controls.change("Second");
  await act(async () => { pending.resolve("saved"); });
  expect(controls.input.value).toBe("Second");
  expect(container.querySelector(".edit__preview")).toBeNull();
});

it("enables the current preview and clears its saved draft", async () => {
  vi.spyOn(app, "applyRecordEdit").mockResolvedValue("saved");
  const controls = await editor(async () => result);
  await controls.change("First");
  await controls.preview();
  expect(controls.save.disabled).toBe(false);
  await act(async () => { controls.save.click(); });
  expect(controls.input.value).toBe("Original");
  expect(container.querySelector('[role="status"]')?.textContent).toBe("Saved: wrote 1 file.");
});

it("releases the pending state after discarding a stale response", async () => {
  const pending = deferred<EditResult>();
  const run = vi.fn().mockReturnValueOnce(pending.promise).mockResolvedValue(result);
  const controls = await editor(run);
  await controls.change("First");
  await controls.preview();
  await controls.change("Second");
  await act(async () => { pending.resolve(result); });
  const button = container.querySelector('button[type="submit"]');
  expect((button as HTMLButtonElement).disabled).toBe(false);
  await controls.preview();
  expect(run).toHaveBeenLastCalledWith(app.files.value, { description: "Second" });
  expect(controls.save.disabled).toBe(false);
});

it("keeps a newer preview when an older request completes last", async () => {
  const older = deferred<EditResult>();
  const newer = deferred<EditResult>();
  const run = vi.fn().mockReturnValueOnce(older.promise).mockReturnValueOnce(newer.promise);
  const controls = await editor(run);
  await controls.change("First");
  await controls.preview();
  await controls.change("Second");
  await controls.preview();
  await act(async () => { newer.resolve({ ...result, diffs: { "component.yaml": "+ Second" } }); });
  await act(async () => { older.resolve(result); });
  expect(container.querySelector(".edit__preview")?.textContent).toContain("Second");
  expect(container.querySelector(".edit__preview")?.textContent).not.toContain("First");
  expect(controls.save.disabled).toBe(false);
});

it("discards a failed save status after newer text was entered", async () => {
  const pending = deferred<"saved">();
  vi.spyOn(app, "applyRecordEdit").mockImplementation(() => pending.promise);
  const controls = await editor(async () => result);
  await controls.change("First");
  await controls.preview();
  await act(async () => { controls.save.click(); });
  await controls.change("Second");
  await act(async () => { pending.reject(new Error("Earlier save failed. Retry it.")); });
  expect(controls.input.value).toBe("Second");
  expect(container.querySelector('[role="status"]')?.textContent).toBe("");
});

it("drops the draft once Save again lands its failed save, unless more was typed", async () => {
  const kept = () => draftOf(editDraftKey("component outline-row"));
  const landLater = async (typed?: string) => {
    let retried: (() => void) | undefined;
    vi.spyOn(app, "applyRecordEdit").mockImplementation(async (_base, _make, onRetried) => { retried = onRetried; return "failed"; });
    const controls = await editor(async () => result);
    await controls.change("First");
    await controls.preview();
    await act(async () => { controls.save.click(); });
    expect(kept()).toEqual({ description: "First" });
    if (typed !== undefined) await controls.change(typed);
    await act(async () => { retried?.(); });
  };
  await landLater();
  expect(kept()).toBeUndefined();
  expect(container.textContent).toContain("Saved.");
  await act(async () => render(null, container));
  container.remove();
  await landLater("Second");
  expect(kept()).toEqual({ description: "Second" });
});

it("ignores a pending preview after its form is disposed", async () => {
  const pending = deferred<EditResult>();
  const controls = await editor(() => pending.promise);
  await controls.change("First");
  await controls.preview();
  await act(async () => render(null, container));
  await act(async () => { pending.resolve(result); });
  expect(container.textContent).toBe("");
});

it("releases busy state when a newer preview has no changes", async () => {
  const pending = deferred<EditResult>();
  const controls = await editor(() => pending.promise);
  await controls.change("First");
  await controls.preview();
  await controls.change("Original");
  await controls.preview();
  await act(async () => { pending.resolve(result); });
  const button = container.querySelector<HTMLButtonElement>('button[type="submit"]');
  // Nothing to preview, so its button waits for a change; Return in a field says so.
  expect(button?.disabled).toBe(true);
  expect(container.querySelector('[role="status"]')?.textContent).toContain("Nothing has changed yet");
  expect(controls.save.disabled).toBe(true);
  await controls.change("Second");
  expect(button?.disabled).toBe(false);
});

it("does not release a newer request when an older preview finishes", async () => {
  const older = deferred<EditResult>();
  const newer = deferred<EditResult>();
  const controls = await editor(vi.fn().mockReturnValueOnce(older.promise).mockReturnValueOnce(newer.promise));
  await controls.change("First");
  await controls.preview();
  await controls.change("Second");
  await controls.preview();
  await act(async () => { older.resolve(result); });
  expect(container.querySelector<HTMLButtonElement>('button[type="submit"]')?.disabled).toBe(true);
  expect(controls.save.disabled).toBe(true);
  await act(async () => { newer.resolve(result); });
  expect(controls.save.disabled).toBe(false);
});

it("shows the current preview error without changing its draft", async () => {
  const controls = await editor(async () => { throw new Error("The component source is invalid. Fix its title."); });
  await controls.change("First");
  await controls.preview();
  expect(controls.input.value).toBe("First");
  expect(container.querySelector('[role="status"]')?.textContent).toBe("The component source is invalid. Fix its title.");
});

it("ignores a completed save after the project host was replaced", async () => {
  const pending = deferred<"saved">();
  vi.spyOn(app, "applyRecordEdit").mockImplementation(() => pending.promise);
  const controls = await editor(async () => result);
  await controls.change("First");
  await controls.preview();
  await act(async () => { controls.save.click(); });
  await act(async () => { app.host.value = new MemoryHost({}, { name: "Other project" }); controls.draw(); });
  await act(async () => { pending.resolve("saved"); });
  // The draft was the other project's: this one starts with none.
  expect(controls.input.value).toBe("Original");
  expect(container.querySelector('[role="status"]')?.textContent).toBe("");
});

it("ignores a pending preview after navigating to another record", async () => {
  const pending = deferred<EditResult>();
  const controls = await editor(() => pending.promise);
  await controls.change("First");
  await controls.preview();
  await act(async () => render(h(EditPage, { what: "component toolbar", fields, source: null, run: async () => result }), container));
  await act(async () => { pending.resolve(result); });
  expect(controls.save.disabled).toBe(true);
  expect(container.querySelector(".edit__preview")).toBeNull();
});

it("finishes saving when its inherited component gains the source that save created", async () => {
  const pending = deferred<"saved">();
  vi.spyOn(app, "applyRecordEdit").mockImplementation(async (_base, make) => {
    const changes = await make(app.files.value);
    const source = changes["component.yaml"];
    if (typeof source !== "string") throw new Error("Expected the component's created source");
    app.files.value = { ...app.files.value, "component.yaml": source };
    return pending.promise;
  });
  const controls = await editor(async () => result);
  await act(async () => { app.files.value = { "base/component.yaml": "description: Original" }; controls.draw(); });
  await controls.change("First");
  await controls.preview();
  expect(controls.save.disabled).toBe(false);
  await act(async () => { controls.save.click(); });
  expect(app.applyRecordEdit).toHaveBeenCalledOnce();
  expect(app.files.value["component.yaml"]).toBe(result.files["component.yaml"]);
  await act(async () => {
    app.files.value = { ...app.files.value, ...result.files };
    render(h(EditPage, { what: "component outline-row", fields: fields.map(field => ({ ...field, initial: "First" })), source: "component.yaml", run: async () => result }), container);
  });
  const write = vi.mocked(app.applyRecordEdit).mock.results[0];
  if (!write || write.type !== "return") throw new Error("Save did not start its write");
  await act(async () => { pending.resolve("saved"); await write.value; });
  expect(container.querySelector('[role="status"]')?.textContent).toBe("Saved: wrote 1 file.");
  expect(controls.input.value).toBe("First");
  expect(controls.save.disabled).toBe(true);
  expect(container.querySelector(".edit__preview")).toBeNull();
});

it("keeps Preview's source fence when an inherited component gains a local source", async () => {
  const pending = deferred<EditResult>();
  const controls = await editor(() => pending.promise);
  await controls.change("First");
  await controls.preview();
  await act(async () => render(h(EditPage, { what: "component outline-row", fields, source: "component.yaml", run: async () => result }), container));
  await act(async () => { pending.resolve(result); });
  expect(container.querySelector(".edit__preview")).toBeNull();
});

it.each([
  { initialSource: null, nextSource: "unrelated.yaml" },
  { initialSource: "original.yaml", nextSource: "component.yaml" },
])("preserves a draft after an unrelated source move: $initialSource → $nextSource", async ({ initialSource, nextSource }) => {
  const pending = deferred<"saved">();
  const prepared = deferred<undefined>();
  vi.spyOn(app, "applyRecordEdit").mockImplementation(async (_base, make) => {
    await make(app.files.value);
    prepared.resolve(undefined);
    return pending.promise;
  });
  const controls = await editor(async () => result);
  await act(async () => {
    app.files.value = { "original.yaml": "description: Original" };
    render(h(EditPage, { what: "component outline-row", fields, source: initialSource, run: async () => result }), container);
  });
  await controls.change("First");
  await controls.preview();
  expect(controls.save.disabled).toBe(false);
  await act(async () => { controls.save.click(); await prepared.promise; });
  await act(async () => render(h(EditPage, { what: "component outline-row", fields, source: nextSource, run: async () => result }), container));
  const write = vi.mocked(app.applyRecordEdit).mock.results[0];
  if (!write || write.type !== "return") throw new Error("Save did not start its write");
  await act(async () => { pending.resolve("saved"); await write.value; });
  expect(controls.input.value).toBe("First");
  expect(container.querySelector('[role="status"]')?.textContent).toBe("");
});


it("keeps a pending preview across a reload with identical file contents", async () => {
  const pending = deferred<EditResult>();
  const controls = await editor(() => pending.promise);
  await controls.change("First");
  await controls.preview();
  await act(async () => { app.files.value = { ...app.files.value }; controls.draw(); });
  await act(async () => { pending.resolve(result); });
  expect(controls.save.disabled).toBe(false);
  expect(container.querySelector(".edit__preview")).not.toBeNull();
});

it("shows the current preview error across an identical reload", async () => {
  const pending = deferred<EditResult>();
  const controls = await editor(() => pending.promise);
  await controls.change("First");
  await controls.preview();
  await act(async () => { app.files.value = { ...app.files.value }; controls.draw(); });
  await act(async () => { pending.reject(new Error("Invalid description. Enter a shorter description.")); });
  expect(container.querySelector('[role="status"]')?.textContent).toContain("Enter a shorter description");
});

it.each<Files>([
  { "component.yaml": "description: Original", "unrelated.yaml": "changed" },
  { "renamed.yaml": "description: Original" },
  {},
])("discards a pending preview when the project file set changes: %j", async (files) => {
  const pending = deferred<EditResult>();
  const controls = await editor(() => pending.promise);
  await controls.change("First");
  await controls.preview();
  await act(async () => { app.files.value = files; controls.draw(); });
  await act(async () => { pending.resolve(result); });
  expect(container.querySelector(".edit__preview")).toBeNull();
  expect(container.querySelector('[role="status"]')?.textContent).toBe("Project files changed during Preview. Review your draft, then preview again.");
});

it("discards a pending preview after a different host opens identical files", async () => {
  const pending = deferred<EditResult>();
  const controls = await editor(() => pending.promise);
  await controls.change("First");
  await controls.preview();
  await act(async () => {
    app.host.value = new MemoryHost({ ...app.files.value }, { name: "Other project" });
    controls.draw();
  });
  await act(async () => { pending.resolve(result); });
  expect(container.querySelector(".edit__preview")).toBeNull();
});


it("discards a pending preview when only an unrelated file changes", async () => {
  const pending = deferred<EditResult>();
  const controls = await editor(() => pending.promise);
  await act(async () => { app.files.value = { ...app.files.value, "unrelated.yaml": "Original" }; controls.draw(); });
  await controls.change("First");
  await controls.preview();
  await act(async () => { app.files.value = { ...app.files.value, "unrelated.yaml": "Changed" }; controls.draw(); });
  await act(async () => { pending.resolve(result); });
  expect(container.querySelector(".edit__preview")).toBeNull();
});

it("discards a preview error after the project files changed", async () => {
  const pending = deferred<EditResult>();
  const controls = await editor(() => pending.promise);
  await controls.change("First");
  await controls.preview();
  await act(async () => { app.files.value = { "component.yaml": "description: Changed" }; controls.draw(); });
  await act(async () => { pending.reject(new Error("Obsolete preview failed")); });
  expect(container.querySelector('[role="status"]')?.textContent).toBe("");
});

it("reports the applied field set only after a current save succeeds", async () => {
  vi.spyOn(app, "applyRecordEdit").mockResolvedValue("saved");
  const applied = vi.fn();
  const controls = await editor(async () => result, false, applied);
  await controls.change("First"); await controls.preview();
  expect(applied).not.toHaveBeenCalled();
  await act(async () => { controls.save.click(); });
  expect(applied).toHaveBeenCalledExactlyOnceWith({ description: "First" });
});

it("does not navigate an earlier save after the author starts a newer draft", async () => {
  const pending = deferred<"saved">();
  vi.spyOn(app, "applyRecordEdit").mockImplementation(() => pending.promise);
  const applied = vi.fn();
  const controls = await editor(async () => result, false, applied);
  await controls.change("First"); await controls.preview();
  await act(async () => { controls.save.click(); });
  await controls.change("Second");
  await act(async () => { pending.resolve("saved"); });
  expect(applied).not.toHaveBeenCalled();
  expect(controls.input.value).toBe("Second");
});

it.each(["saved", "pending"] as const)("drops a draft that was %s after the reader left the page", async (outcome) => {
  const write = deferred<"saved" | "pending">();
  vi.spyOn(app, "applyRecordEdit").mockReturnValue(write.promise);
  const controls = await editor(async () => result);
  await controls.change("First");
  await controls.preview();
  await act(async () => controls.save.click());
  await act(async () => render(null, container));
  await act(async () => write.resolve(outcome));
  expect(draftOf(editDraftKey("component outline-row"))).toBeUndefined();
});

it("keeps what was typed after Save when the reader left the page", async () => {
  const write = deferred<"saved">();
  vi.spyOn(app, "applyRecordEdit").mockReturnValue(write.promise);
  const controls = await editor(async () => result);
  await controls.change("First");
  await controls.preview();
  await act(async () => controls.save.click());
  await controls.change("Second");
  await act(async () => render(null, container));
  await act(async () => write.resolve("saved"));
  expect(draftOf(editDraftKey("component outline-row"))).toEqual({ description: "Second" });
});
