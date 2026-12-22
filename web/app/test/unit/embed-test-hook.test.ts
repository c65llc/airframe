// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import { signal } from "@preact/signals";
import { afterEach, expect, it, vi } from "vitest";
import type { Channel } from "../../src/embed/channel.ts";
import type { FromExtension } from "../../src/host/vscode-messages.ts";
vi.mock("../../src/core.ts", () => ({ getCore: () => ({}) }));
import { MemoryHost } from "../../src/host/memory.ts";
import { app } from "../../src/store.ts";
import { startTestHook } from "../../src/embed/test-hook.ts";

const originalFiles = app.files.value;
const originalHost = app.host.value;
const cleanups: Array<() => void> = [];
afterEach(() => {
  for (const dispose of cleanups.splice(0)) dispose();
  vi.useRealTimers(); vi.restoreAllMocks(); vi.unstubAllGlobals();
  app.files.value = originalFiles; app.host.value = originalHost; app.notice.value = null;
  document.body.replaceChildren();
});

it.each(["token", "contrast"].flatMap(kind => ["current", "switch during read", "switch before submit", "obsolete read error", "current read error", "host replaced"].map(scenario => ({kind, scenario}))))("owns the editor buffer read and Preview: $kind / $scenario", async ({kind, scenario}) => {
  vi.useFakeTimers();
  vi.stubGlobal("CSS", { escape: (value: string) => value });
  vi.stubGlobal("MutationObserver", class { observe() {} disconnect() {} });
  document.body.innerHTML = kind === "token"
    ? '<main id="main"><form class="edit__form" aria-label="Edit token accent"><input id="field-description"></form></main>'
    : '<main id="main"><form class="edit__form" aria-label="Edit contrast rule body"><label for="minimum">Minimum ratio</label><input id="minimum"></form></main>';
  const form = document.querySelector("form");
  const input = document.querySelector("input");
  if (!form || !input) throw new Error("Missing Preview controls");
  const handlers = new Map<string, (message: FromExtension) => void>();
  const channel: Channel = {
    request: vi.fn(), post: vi.fn(),
    on(type, handler) { handlers.set(type, handler); return () => handlers.delete(type); },
  };
  let release!: () => void;
  let reject!: (error: Error) => void;
  const pending = new Promise<void>((yes, no) => { release = yes; reject = no; });
  const revision = signal(1);
  app.host.value = new MemoryHost({}, { name: "demo" });
  app.files.value = { "tokens.json": "previous fixture" };
  const reload = vi.spyOn(app, "reload").mockImplementation(async () => {
    await pending; app.files.value = { "tokens.json": "restored fixture" };
  });
  const submit = vi.spyOn(form, "requestSubmit").mockImplementation(() => {
    expect(app.files.value).toEqual({ "tokens.json": "restored fixture" });
    expect(input.value).toBe(kind === "token" ? "Fresh draft" : "7");
  });
  cleanups.push(startTestHook(channel, signal("demo"), revision));
  try {
    const preview = handlers.get(kind === "token" ? "test-preview" : "test-contrast-preview");
    if (!preview) throw new Error("Missing Preview handler");
    preview(kind === "token" ? { type: "test-preview", token: "accent", fields: { description: "Fresh draft" } }
      : {type: "test-contrast-preview", rule: "body", fields: {min: "7"}});
    await vi.advanceTimersByTimeAsync(100);
    expect(reload).toHaveBeenCalledTimes(1);
    expect(input.value).toBe("");
    expect(submit).not.toHaveBeenCalled();
    if (scenario === "switch during read" || scenario === "obsolete read error") revision.value++;
    if (scenario === "host replaced") app.host.value = new MemoryHost({}, { name: "replacement" });
    if (scenario.endsWith("read error")) reject(new Error("Read denied; reopen the panel."));
    else release();
    await vi.advanceTimersByTimeAsync(0);
    if (scenario === "switch before submit") revision.value++;
    await vi.advanceTimersByTimeAsync(100);
    expect(submit).toHaveBeenCalledTimes(scenario === "current" ? 1 : 0);
    if (scenario === "switch during read" || scenario === "host replaced" || scenario.endsWith("read error")) expect(input.value).toBe("");
    expect(app.notice.value).toBe(scenario === "current read error" ? "test hook: Read denied; reopen the panel." : null);
  } finally { release(); await vi.advanceTimersByTimeAsync(100); }
});

it("stops contrast controls when the real editor reports a source error", async () => {
  vi.useFakeTimers();
  vi.stubGlobal("MutationObserver", class {observe() {} disconnect() {}});
  document.body.innerHTML = '<main id="main"><h1 id="contrast-edit-title">New contrast rule</h1><p role="alert">ds/invariants.yaml: fix the policy file</p></main>';
  app.host.value = new MemoryHost({}, {name: "demo"});
  vi.spyOn(app, "reload").mockResolvedValue(undefined);
  const handlers = new Map<string, (message: FromExtension) => void>();
  const channel: Channel = {request: vi.fn(), post: vi.fn(), on(type, handler) {handlers.set(type, handler); return () => handlers.delete(type);}};
  cleanups.push(startTestHook(channel, signal("demo"), signal(1)));
  const preview = handlers.get("test-contrast-preview");
  if (!preview) throw new Error("Missing contrast controls");
  preview({type: "test-contrast-preview", fields: {id: "new-policy"}});
  await vi.advanceTimersByTimeAsync(30_100);
  expect(app.notice.value).toBeNull();
});

it("disposes status observers, subscriptions and pending reports before its document closes", async () => {
  vi.useFakeTimers();
  const disconnect = vi.fn();
  vi.stubGlobal("MutationObserver", class {observe() {} disconnect = disconnect;});
  const handlers = new Map<string, (message: FromExtension) => void>();
  const channel: Channel = {request: vi.fn(), post: vi.fn(), on(type, handler) {handlers.set(type, handler); return () => {handlers.delete(type);};}};
  const dispose = startTestHook(channel, signal("demo"), signal(1));
  expect(dispose).toBeTypeOf("function");
  dispose();
  expect(disconnect).toHaveBeenCalledTimes(1);
  expect(handlers.size).toBe(0);
  const reports = vi.mocked(channel.post).mock.calls.length;
  app.notice.value = "A later project notice";
  await vi.advanceTimersByTimeAsync(100);
  expect(channel.post).toHaveBeenCalledTimes(reports);
  expect(vi.getTimerCount()).toBe(0);
});

it("does not count a preview as done while the page still shows the one before it", async () => {
  vi.useFakeTimers();
  vi.stubGlobal("MutationObserver", class {observe() {} disconnect() {}});
  document.body.innerHTML = '<main id="main"><form class="edit__form" aria-label="Edit contrast rule body"><label for="minimum">Minimum ratio</label><input id="minimum"></form><div class="edit__preview"></div></main>';
  const form = document.querySelector("form");
  if (!form) throw new Error("Missing contrast form");
  vi.spyOn(form, "requestSubmit").mockImplementation(() => undefined);
  let release!: () => void;
  vi.spyOn(app, "reload").mockImplementation(() => new Promise<void>(done => {release = done;}));
  app.host.value = new MemoryHost({}, {name: "demo"});
  const handlers = new Map<string, (message: FromExtension) => void>();
  const channel: Channel = {request: vi.fn(), post: vi.fn(), on(type, handler) {handlers.set(type, handler); return () => handlers.delete(type);}};
  cleanups.push(startTestHook(channel, signal("demo"), signal(1)));
  const drive = handlers.get("test-contrast-preview");
  if (!drive) throw new Error("Missing contrast controls");
  drive({type: "test-contrast-preview", rule: "body", fields: {min: "7"}});
  // The page reports again for a reason of its own, with the earlier preview open.
  app.notice.value = "Reloaded: the editor's files changed";
  await vi.advanceTimersByTimeAsync(100);
  expect(channel.post).toHaveBeenLastCalledWith(expect.objectContaining({preview: true, drives: 0}));
  release();
  await vi.advanceTimersByTimeAsync(200);
  expect(channel.post).toHaveBeenLastCalledWith(expect.objectContaining({preview: true, drives: 1}));
});
