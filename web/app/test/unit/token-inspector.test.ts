// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

// Where a build has no usages or components page (the VS Code panel), the
// inspector draws no link to it: Usages becomes the host's own button, and
// the component's name is text.

import type { ValuesToken } from "@c65llc/airframe-core";
import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("../../src/core.ts", () => ({
  getCore: () => ({ show: () => new Promise(() => undefined) }),
}));

import { TokenInspector } from "../../src/components/TokenInspector.tsx";
import { createMemoryHost } from "../../src/host/memory.ts";
import type { Host } from "../../src/host/host.ts";
import { availableRoutes } from "../../src/router.ts";
import type { RouteName } from "../../src/router.ts";
import { app } from "../../src/store.ts";

const token = {
  name: "gap",
  path: ["gap"],
  tier: "semantic",
  component: "button",
  type: "dimension",
  description: "",
  retired: false,
  file: "a.json",
  line: 1,
  set: {},
  varies: [],
  values: [],
  names: [],
} as ValuesToken;

const mount = () => document.body.appendChild(document.createElement("div"));

afterEach(() => {
  vi.restoreAllMocks();
  document.body.innerHTML = "";
  availableRoutes.value = null;
  app.host.value = null;
});

describe("TokenInspector without a usages or components page", () => {
  it("shows a Usages button that calls the host's showUsages, and the component as text", () => {
    const shown: string[] = [];
    const host: Host = Object.assign(createMemoryHost({}, { name: "p" }), { showUsages: (t: string) => void shown.push(t) });
    app.host.value = host;
    availableRoutes.value = new Set<RouteName>(["tokens", "tokenEdit", "contrast"]);
    const el = mount();
    act(() => render(h(TokenInspector, { token, close: () => undefined }), el));
    const usages = [...el.querySelectorAll("button")].find((b) => b.textContent?.startsWith("Usages"));
    if (!usages) throw new Error("no Usages button");
    act(() => usages.click());
    expect(shown).toEqual(["gap"]);
    expect(el.querySelector('a[href^="#/usages"]')).toBeNull();
    expect(el.querySelector('a[href^="#/components"]')).toBeNull();
    expect([...el.querySelectorAll("dd")].some((d) => d.textContent === "button" && d.querySelector("a") === null)).toBe(true);
  });

  it("hides Usages when the host has no showUsages", () => {
    app.host.value = createMemoryHost({}, { name: "p" });
    availableRoutes.value = new Set<RouteName>(["tokens"]);
    const el = mount();
    act(() => render(h(TokenInspector, { token, close: () => undefined }), el));
    expect(el.textContent).not.toContain("Usages");
  });

  it("keeps the links in the PWA", () => {
    const el = mount();
    act(() => render(h(TokenInspector, { token, close: () => undefined }), el));
    expect(el.querySelector('a[href^="#/usages"]')).not.toBeNull();
    expect(el.querySelector('a[href^="#/components"]')).not.toBeNull();
  });
});

describe("TokenInspector for a base token", () => {
  it("names the base, says it is read-only, and offers no Edit", () => {
    const el = mount();
    act(() => render(h(TokenInspector, { token: { ...token, layer: "app-design", file: "extends/app-design/a.json" }, close: () => undefined }), el));
    expect(el.querySelector('a[href^="#/tokens/gap/edit"]')).toBeNull();
    expect([...el.querySelectorAll("dd")].some((d) => d.textContent === "app-design (read-only)")).toBe(true);
    expect(el.textContent).toContain("airframe extends update");
  });

  it("offers Edit for the app's own", () => {
    const el = mount();
    act(() => render(h(TokenInspector, { token, close: () => undefined }), el));
    expect(el.querySelector('a[href^="#/tokens/gap/edit"]')).not.toBeNull();
  });
});

// The inspector focuses its heading as it opens, but only within a page
// that has focus: in the VS Code panel, focus taken into the webview makes
// it the active editor, and the page opens (or follows the editor back to
// the token) while the person may be typing in the editor.
describe("TokenInspector's focus", () => {
  it("moves to the heading in a page that has focus", () => {
    vi.spyOn(document, "hasFocus").mockReturnValue(true);
    const el = mount();
    act(() => render(h(TokenInspector, { token, close: () => undefined }), el));
    expect(document.activeElement).toBe(el.querySelector("h2"));
  });

  it("is not taken into a page that has none", () => {
    vi.spyOn(document, "hasFocus").mockReturnValue(false);
    const el = mount();
    act(() => render(h(TokenInspector, { token, close: () => undefined }), el));
    expect(document.activeElement).toBe(document.body);
  });
});
