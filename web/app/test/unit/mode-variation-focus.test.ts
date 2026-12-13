// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, expect, it, vi } from "vitest";
import type { ValuesAxis } from "@c65llc/airframe-core";

vi.mock("../../src/core.ts", () => ({ getCore: () => ({ values: async () => ({ tokens: [] }) }) }));
import { ModeVariation } from "../../src/edit/ModeVariation.tsx";
import { app } from "../../src/store.ts";

const axes: ValuesAxis[] = [{ name: "appearance", values: ["light", "dark"], base: "light", binding: "runtime", explicitBase: false }];
const containers: HTMLElement[] = [];
let host: HTMLElement | null = null;
const originalFiles = app.files.value;
afterEach(async () => {
  const container = host;
  if (container) await act(async () => render(null, container));
  for (const element of containers.splice(0)) element.remove();
  host = null;
  app.files.value = originalFiles;
  vi.unstubAllGlobals();
});

async function editor() {
  const container = document.createElement("div");
  const nativeName = document.createElement("input");
  const variation = document.createElement("textarea");
  variation.id = "field-modes.appearance:dark";
  document.body.append(container, nativeName, variation);
  containers.push(container, nativeName, variation); host = container;
  await act(async () => render(h(ModeVariation, { axes, token: "outline-gap", add: () => undefined }), container));
  const select = container.querySelector("select");
  const button = container.querySelector("button");
  if (!select || !button) throw new Error("Missing variation controls");
  await act(async () => { select.value = "dark"; select.dispatchEvent(new Event("change", { bubbles: true })); });
  const frames = new Map<number, FrameRequestCallback>();
  let next = 0;
  vi.stubGlobal("requestAnimationFrame", (callback: FrameRequestCallback) => { frames.set(++next, callback); return next; });
  vi.stubGlobal("cancelAnimationFrame", (id: number) => { frames.delete(id); });
  const flush = async () => { const pending = [...frames.values()]; frames.clear(); await act(async () => { for (const frame of pending) frame(0); }); };
  return { button, select, nativeName, variation, flush, container };
}

it("focuses the added variation when the author has not selected another field", async () => {
  const controls = await editor();
  controls.button.focus(); controls.button.click();
  await controls.flush();
  expect(document.activeElement).toBe(controls.variation);
});

it("keeps a newer native-name field selection when deferred variation focus completes", async () => {
  const controls = await editor();
  controls.button.focus(); controls.button.click();
  controls.nativeName.focus();
  await controls.flush();
  expect(document.activeElement).toBe(controls.nativeName);
});

it("does not focus a stale variation after its context changes", async () => {
  const controls = await editor();
  controls.select.focus(); controls.button.click();
  await act(async () => { controls.select.value = ""; controls.select.dispatchEvent(new Event("change", { bubbles: true })); });
  await controls.flush();
  expect(document.activeElement).toBe(controls.select);
});

it("does not focus a stale target after navigating away from the variation control", async () => {
  const controls = await editor();
  controls.nativeName.focus(); controls.button.click();
  await act(async () => render(null, controls.container));
  await controls.flush();
  expect(document.activeElement).toBe(controls.nativeName);
});


it("keeps the new project selection when its fields reuse the same variation id", async () => {
  const controls = await editor();
  controls.nativeName.focus(); controls.button.click();
  app.files.value = { ...app.files.value };
  await controls.flush();
  expect(document.activeElement).toBe(controls.nativeName);
});
