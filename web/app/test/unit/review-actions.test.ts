// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import type { DiffReport } from "@c65llc/airframe-core";
import type { Host } from "../../src/host/host.ts";
import { createMemoryHost } from "../../src/host/memory.ts";
const mocks = vi.hoisted(() => ({ lint: vi.fn(), local: vi.fn(), request: vi.fn(), diff: vi.fn(), folder: vi.fn(), desktop: false, openDesktopFolder: vi.fn() }));
vi.mock("../../src/core.ts", () => ({ getCore: () => ({ lint: mocks.lint, diff: mocks.diff }) }));
vi.mock("../../src/host/readonly.ts", () => ({ fromDirectoryInput: mocks.folder }));
vi.mock("../../src/shell.ts", async () => {
  const { signal } = await import("@preact/signals");
  const { agentOpen } = await import("../../src/agent/store.ts");
  const paneOpen = signal(false);
  return {
    paneOpen,
    sidebarSlot: signal(null),
    openPane: (tab: "inspector" | "agent") => {
      paneOpen.value = true;
      agentOpen.value = tab === "agent";
    },
  };
});
vi.mock("../../src/store.ts", async () => {
  const { signal } = await import("@preact/signals");
  return {
    app: { host: signal<Host | null>(null), files: signal({}), notice: signal<string | null>(null) },
    get desktop() { return mocks.desktop; },
    openDesktopFolder: mocks.openDesktopFolder,
  };
});
vi.mock("../../src/agent/store.ts", async () => {
  const { signal } = await import("@preact/signals");
  return { usingLocal: mocks.local, agentDraft: { request: mocks.request }, agentOpen: signal(false) };
});
import { app } from "../../src/store.ts";
import { paneOpen } from "../../src/shell.ts";
import { agentOpen } from "../../src/agent/store.ts";
import { ReviewActions } from "../../src/components/ReviewActions.tsx";

const report: DiffReport = { version: 1, from: { workingTree: true }, to: { workingTree: true }, added: [], removed: [], renamed: [], changed: [] };
const source = { kind: "import" as const, name: "diff.json" };
const lint = { version: 1, errors: [], warnings: [] };
const draw = () => render(h(ReviewActions, { report, source, disabled: false }), document.body);
const button = (text: string) => [...document.querySelectorAll("button")].find((b) => b.textContent === text) as HTMLButtonElement;

beforeEach(() => {
  vi.useFakeTimers(); mocks.lint.mockReset().mockResolvedValue(lint); mocks.local.mockReturnValue(false); mocks.request.mockClear(); mocks.diff.mockReset(); mocks.folder.mockReset();
  mocks.desktop = false;
  mocks.openDesktopFolder.mockReset();
  app.host.value = createMemoryHost({}, { name: "Example" }); app.files.value = {}; agentOpen.value = false; paneOpen.value = false;
  URL.createObjectURL = vi.fn(() => "blob:review"); URL.revokeObjectURL = vi.fn();
  vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(() => undefined);
});
afterEach(async () => { await act(() => render(null, document.body)); vi.runOnlyPendingTimers(); vi.useRealTimers(); vi.restoreAllMocks(); });

it("downloads notes after fresh lint and offers no Git action in the browser", async () => {
  await act(draw);
  expect(button("Prepare PR request")).toBeUndefined();
  await act(async () => { button("Download review notes").click(); });
  expect(mocks.lint).toHaveBeenCalledWith(app.files.value);
  expect(URL.createObjectURL).toHaveBeenCalledOnce();
  vi.advanceTimersByTime(60_000); expect(URL.revokeObjectURL).toHaveBeenCalledWith("blob:review");
});

it("discards an old lint completion after the project changes", async () => {
  let finish!: (value: typeof lint) => void;
  mocks.lint.mockReturnValueOnce(new Promise((resolve) => { finish = resolve; }));
  await act(draw); await act(() => button("Download review notes").click());
  await act(() => { app.host.value = createMemoryHost({}, { name: "Other" }); draw(); });
  await act(async () => { finish(lint); });
  expect(URL.createObjectURL).not.toHaveBeenCalled();
});

it("opens an unsent project-bound request only for a selected desktop local agent", async () => {
  Object.defineProperty(app.host.value, "kind", { value: "desktop" }); mocks.local.mockReturnValue(true);
  await act(draw); await act(async () => { button("Prepare PR request").click(); });
  expect(mocks.request).toHaveBeenCalledWith(app.host.value, expect.stringContaining("actual repository status"));
  expect(agentOpen.value).toBe(true);
  expect(paneOpen.value).toBe(true);
});

it("preserves the lint failure cause and gives a retry action", async () => {
  mocks.lint.mockRejectedValueOnce(new Error("source could not be read"));
  await act(draw); await act(async () => { button("Download review notes").click(); });
  expect(document.querySelector('[role="alert"]')?.textContent).toMatch(/source could not be read.*Retry/);
  expect(URL.createObjectURL).not.toHaveBeenCalled();
});

it("offers the native folder dialog when a desktop sandbox has no Git history", async () => {
  const { Diff } = await import("../../src/views/Diff.tsx");
  mocks.desktop = true;
  await act(() => render(h(Diff, {}), document.body));
  await act(() => button("Open Git Repository…").click());
  expect(mocks.openDesktopFolder).toHaveBeenCalledOnce();
});

it("keeps the newest imported comparison when file reads finish out of order", async () => {
  const { Diff } = await import("../../src/views/Diff.tsx");
  await act(() => render(h(Diff, {}), document.body));
  const input = document.querySelector('input[accept=".json,application/json"]') as HTMLInputElement;
  const choose = (name: string, text: Promise<string>) => {
    Object.defineProperty(input, "files", { configurable: true, value: [{ name, text: () => text }] });
    input.dispatchEvent(new Event("change", { bubbles: true }));
  };
  let finish!: (text: string) => void;
  await act(() => choose("older.json", new Promise((resolve) => { finish = resolve; })));
  await act(async () => choose("newer.json", Promise.resolve(JSON.stringify(report))));
  await act(async () => finish(JSON.stringify(report)));
  expect(document.querySelector("main")?.textContent).toContain("newer.json");
  expect(document.querySelector("main")?.textContent).not.toContain("older.json");
});

it("ignores an older lint result after newer files have been reviewed", async () => {
  let finish!: (value: typeof lint) => void;
  mocks.lint.mockReturnValueOnce(new Promise((resolve) => { finish = resolve; }));
  await act(draw); await act(() => button("Download review notes").click());
  await act(() => { app.files.value = { "new.tokens.json": "{}" }; draw(); });
  await act(async () => { button("Download review notes").click(); });
  await act(async () => finish(lint));
  expect(URL.createObjectURL).toHaveBeenCalledOnce();
});

it("refuses a local handoff if the selected agent changed during lint", async () => {
  Object.defineProperty(app.host.value, "kind", { value: "desktop" }); mocks.local.mockReturnValue(true);
  let finish!: (value: typeof lint) => void;
  mocks.lint.mockReturnValueOnce(new Promise((resolve) => { finish = resolve; }));
  await act(draw); await act(() => button("Prepare PR request").click());
  mocks.local.mockReturnValue(false);
  await act(async () => finish(lint));
  expect(mocks.request).not.toHaveBeenCalled();
  expect(document.querySelector('[role="alert"]')?.textContent).toMatch(/Select it.*retry/);
});

it("removes old comparison evidence if recomparing newer files fails", async () => {
  let opened!: (files: Record<string,string>) => void;
  let reading!: () => void;
  const readStarted = new Promise<void>((resolve) => { reading = resolve; });
  const baseFiles = new Promise<Record<string,string>>((resolve) => { opened = resolve; });
  mocks.folder.mockResolvedValue({ name: "baseline", readAll: () => { reading(); return baseFiles; } });
  let compared!: (value: DiffReport) => void;
  let failed!: (reason: Error) => void;
  const first = new Promise<DiffReport>((resolve) => { compared = resolve; });
  const second = new Promise<DiffReport>((_resolve, reject) => { failed = reject; });
  mocks.diff.mockReturnValueOnce(first).mockReturnValueOnce(second);
  const { Diff } = await import("../../src/views/Diff.tsx");
  await act(() => render(h(Diff, {}), document.body));
  const input = document.querySelector('[aria-label="The folder to compare with"]') as HTMLInputElement;
  Object.defineProperty(input, "files", { value: [{}] });
  await act(async () => { input.dispatchEvent(new Event("change", { bubbles: true })); await readStarted; });
  await act(async () => { opened({}); await baseFiles; });
  expect(mocks.diff).toHaveBeenCalledOnce();
  await act(async () => { compared(report); await first; });
  await act(() => render(h(Diff, {}), document.body));
  expect(button("Download review notes")).toBeDefined();
  await act(() => { app.files.value = { "new.tokens.json": "invalid" }; render(h(Diff, {}), document.body); });
  expect(button("Download review notes")).toBeUndefined();
  await act(async () => { failed(new Error("invalid source")); await second.catch(() => undefined); });
  expect(document.querySelector('[role="alert"]')?.textContent).toContain("invalid source");
});

it("keeps a report imported before the mount's passive effects run", async () => {
  const { Diff } = await import("../../src/views/Diff.tsx");
  render(h(Diff, {}), document.body);
  const input = document.querySelector('input[accept=".json,application/json"]') as HTMLInputElement;
  Object.defineProperty(input, "files", { value: [{ name: "immediate.json", text: async () => JSON.stringify(report) }] });
  input.dispatchEvent(new Event("change", { bubbles: true }));
  await act(async () => { await Promise.resolve(); });
  expect(document.querySelector("main")?.textContent).toContain("immediate.json");
});
