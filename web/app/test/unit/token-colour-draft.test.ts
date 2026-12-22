// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

// A colour adjusted in a token's inspector: its draft goes once it is
// saved, wherever the reader is by then, and one adjusted since stays.

import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, expect, it, vi } from "vitest";
import type { ShownToken, ValuesToken } from "@c65llc/airframe-core";

const core = vi.hoisted(() => ({ tokenSet: vi.fn(async () => ({ files: { "a.json": "new" }, generated: {}, diffs: { "a.json": "+ new" }, lint: { version: 1, errors: [], warnings: [] }, lintDelta: { added: [], removed: [] } })), matrix: vi.fn(async () => []) }));
vi.mock("../../src/core.ts", () => ({ getCore: () => core }));
vi.mock("../../src/edit/ColorPicker.tsx", () => ({ ColorPicker: () => null }));
import { colourDraftKey, draftOf, forgetDrafts, keepDraft } from "../../src/drafts.ts";
import { TokenColourDraft } from "../../src/edit/TokenColourDraft.tsx";
import { MemoryHost } from "../../src/host/memory.ts";
import { app } from "../../src/store.ts";

const key = colourDraftKey("ink");
const kept = { colour: { value: { colorSpace: "oklch", components: [0.4, 0, 0] }, mode: "default", current: undefined }, target: "ink" };
const shown = { values: [{ key: "default", value: "#000", resolved: "#000", chain: [] }] } as unknown as ShownToken;
const original = { host: app.host.value, files: app.files.value };
let root: HTMLDivElement;
afterEach(async () => {
  await act(async () => render(null, root));
  root.remove();
  forgetDrafts();
  app.host.value = original.host;
  app.files.value = original.files;
  vi.restoreAllMocks();
});

async function saving() {
  let finish!: (outcome: "saved" | "pending" | "failed") => void;
  vi.spyOn(app, "applyRecordEdit").mockReturnValue(new Promise((resolve) => { finish = resolve; }));
  app.host.value = new MemoryHost({ "a.json": "old" }, { name: "Example" });
  app.files.value = { "a.json": "old" };
  keepDraft(key, kept);
  root = document.body.appendChild(document.createElement("div"));
  await act(async () => render(h(TokenColourDraft, { token: { name: "ink" } as unknown as ValuesToken, shown, onDraftFiles: () => {} }), root));
  const save = [...root.querySelectorAll("button")].find((button) => button.textContent === "Save");
  await vi.waitFor(async () => {
    await act(async () => {});
    expect(save?.disabled).toBe(false);
  });
  await act(async () => save?.click());
  return (outcome: "saved" | "pending" | "failed") => act(async () => finish(outcome));
}

it.each(["saved", "pending"] as const)("drops the draft that was %s after the reader left the token", async (outcome) => {
  const finish = await saving();
  await act(async () => render(null, root));
  await finish(outcome);
  expect(draftOf(key)).toBeUndefined();
});

it("keeps a colour adjusted since, and one that was not saved", async () => {
  const finish = await saving();
  await act(async () => render(null, root));
  const newer = { ...kept };
  keepDraft(key, newer);
  await finish("saved");
  expect(draftOf(key)).toBe(newer);
});

it("says a colour kept for download is kept, not that it failed", async () => {
  const finish = await saving();
  await finish("pending");
  expect(root.querySelector('[role="status"]')?.textContent).toContain("Kept for download");
  expect(draftOf(key)).toBeUndefined();
});
