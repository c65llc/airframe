// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import type { ContrastCell, ValuesToken } from "@c65llc/airframe-core";
import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, expect, it, vi } from "vitest";

vi.mock(import("../../src/store.ts"), async (importOriginal) => ({
  ...await importOriginal(),
  desktop: true,
}));

const core = vi.hoisted(() => ({ values: vi.fn(), matrix: vi.fn(), show: vi.fn(), gamut: vi.fn(), specimen: vi.fn() }));
vi.mock("../../src/core.ts", () => ({ getCore: () => core }));

import { TokenInspector } from "../../src/components/TokenInspector.tsx";
import { Specimen } from "../../src/views/Specimen.tsx";
import { Tokens } from "../../src/views/Tokens.tsx";

const token: ValuesToken = {
  name: "ink",
  path: ["ink"],
  tier: "semantic",
  component: "",
  type: "color",
  description: "",
  retired: false,
  file: "semantic.tokens.json",
  line: 1,
  set: {},
  varies: [],
  values: [],
  names: [{ platform: "web", format: "css", key: "", name: "--ink" }],
};
const failure: ContrastCell = {
  invariant: "text-contrast",
  fg: "ink",
  bg: "surface",
  context: "",
  ratio: 2,
  ratioText: "2.00:1",
  min: 4.5,
  pass: false,
  repair: { modeKey: "", aliasChain: ["ink", "gray"], target: "gray", lightness: 0.44, chroma: 0, hue: 0, alpha: 1, ratio: 4.5, ratioText: "4.50:1" },
};

function press(element: HTMLElement, key: string, options: KeyboardEventInit = {}) {
  element.focus();
  return element.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true, ...options }));
}

function control<ElementType extends HTMLElement>(selector: string): ElementType {
  const element = document.querySelector<ElementType>(selector);
  if (!element) throw new Error(`Missing desktop control ${selector}`);
  return element;
}

afterEach(async () => {
  await act(() => render(null, document.body));
  history.replaceState(null, "", "#/");
  Reflect.deleteProperty(navigator, "clipboard");
  vi.restoreAllMocks();
  vi.clearAllMocks();
});

it("filters failing desktop rows on C and toggles empty mode columns on D while focused in the matrix", async () => {
  const surface = { ...token, name: "surface", path: ["surface"] };
  core.values.mockResolvedValue({
    axes: [{ name: "appearance", values: ["light", "dark"], binding: "runtime" }, { name: "density", values: ["regular", "compact"], binding: "runtime" }],
    sheets: [],
    tokens: [token, surface],
  });
  core.matrix.mockResolvedValue([failure]);
  await act(() => render(h(Tokens, { route: { name: "tokens" } }), document.body));
  const row = await vi.waitFor(() => control<HTMLButtonElement>('[data-token="ink"]'));
  await act(() => expect(press(control("input[type=search]"), "c")).toBe(true));
  expect(document.querySelector('[data-token="surface"]')).not.toBeNull();
  await act(() => expect(press(row, "c")).toBe(false));
  expect(document.querySelector('[data-token="surface"]')).toBeNull();
  const filter = control('[aria-keyshortcuts="C"]');
  expect(filter).toHaveProperty("checked", true);
  expect(document.activeElement).toBe(filter);
  await act(() => expect(press(row, "d")).toBe(false));
  expect(document.querySelector('[aria-keyshortcuts="D"]')).toHaveProperty("checked", true);
  await vi.waitFor(() => expect([...document.querySelectorAll("th")].some((cell) => cell.textContent === "compact")).toBe(true));
});

it("names token usage links with their visible singular and plural read count", async () => {
  const surface = { ...token, name: "surface", path: ["surface"] };
  core.values.mockResolvedValue({
    axes: [],
    sheets: [],
    tokens: [token, surface],
    usageCounts: { ink: 1, surface: 2 },
  });
  core.matrix.mockResolvedValue([]);
  await act(() => render(h(Tokens, { route: { name: "tokens" } }), document.body));

  const oneRead = await vi.waitFor(() => control<HTMLAnchorElement>('a[href="#/usages/ink"]'));
  expect(oneRead.textContent).toBe("1 read");
  expect(oneRead.getAttribute("aria-label")).toBe("1 read of ink");
  const twoReads = control<HTMLAnchorElement>('a[href="#/usages/surface"]');
  expect(twoReads.textContent).toBe("2 reads");
  expect(twoReads.getAttribute("aria-label")).toBe("2 reads of surface");
});

it("stages an inspector repair, copies a focused emitted name, and opens its usages", async () => {
  const writeText = vi.fn().mockResolvedValue(undefined);
  Object.defineProperty(navigator, "clipboard", { configurable: true, value: { writeText } });
  core.gamut.mockResolvedValue({
    oklch: "oklch(80% 0 0)", value: { colorSpace: "oklch", components: [0.8, 0, 0] },
    inSRGB: true, inP3: true, platforms: [],
  });
  core.show.mockResolvedValue({
    ...token,
    values: [{ key: "default", value: "var(--gray)", resolved: "oklch(80% 0 0)", chain: ["ink", "gray"] }],
  });
  await act(() => render(h(TokenInspector, { token, close: vi.fn(), studio: true, contrast: failure, draft: vi.fn() }), document.body));
  await vi.waitFor(() => control('[aria-keyshortcuts="Shift+F"]'));
  const heading = control("h2");
  await act(() => expect(press(heading, "F", { shiftKey: true })).toBe(false));
  expect(document.querySelector('[aria-label="Alias edit choices"]')).not.toBeNull();
  const copy = control('[aria-label="Copy --ink"]');
  await act(() => expect(press(copy, "c", { metaKey: true })).toBe(false));
  expect(writeText).toHaveBeenCalledWith("--ink");
  const selection = window.getSelection();
  if (!selection) throw new Error("Missing text selection");
  selection.selectAllChildren(copy);
  await act(() => expect(press(copy, "c", { ctrlKey: true })).toBe(true));
  expect(writeText).toHaveBeenCalledOnce();
  selection.removeAllRanges();
  await act(() => expect(press(copy, "c", { ctrlKey: true })).toBe(false));
  expect(writeText).toHaveBeenCalledTimes(2);
  await act(() => expect(press(heading, "u")).toBe(false));
  expect(location.hash).toBe("#/usages/ink");
});

it("cycles the specimen backdrop from the controls without intercepting select typing", async () => {
  core.values.mockResolvedValue({ axes: [], sheets: [""], tokens: [] });
  core.specimen.mockResolvedValue('<svg xmlns="http://www.w3.org/2000/svg" />');
  await act(() => render(h(Specimen, {}), document.body));
  const stage = control(".specimen__sheet");
  const select = control<HTMLSelectElement>("select");
  const button = control(".specimen__exports button");
  await act(() => expect(press(select, "b")).toBe(true));
  expect(stage.dataset.backdrop).toBe("dark");
  for (const mode of ["mid", "light", "dark"]) {
    await act(() => expect(press(button, "b")).toBe(false));
    expect(stage.dataset.backdrop).toBe(mode);
  }
});
