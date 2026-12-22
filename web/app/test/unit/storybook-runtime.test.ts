// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import { readFileSync } from "node:fs";
import { stripTypeScriptTypes } from "node:module";
import { join } from "node:path";
import { beforeEach, describe, expect, it } from "vitest";

// The Storybook emitter appends this file to the mode plan it generates, so
// it is run here as emitted: after a plan, as a module of its own.
const runtime = readFileSync(join(import.meta.dirname, "../../../../internal/emit/storybook-runtime.ts"), "utf8");

type Action = { attributes?: Record<string, string>; classes?: string[]; presence?: string[] };
type Apply = (root: HTMLElement, globals: Record<string, unknown>) => void;

async function emitted(initialGlobals: Record<string, string>, plan: Record<string, Record<string, Action>>, alternatives: Action[] = []): Promise<Apply> {
  const modeAlternatives = alternatives.map(action => ({ attributes: {}, classes: [], ...action }));
  const modeActions = Object.fromEntries(Object.entries(plan).map(([axis, choices]) => [axis, Object.fromEntries(
    Object.entries(choices).map(([value, action]) => [value, { attributes: {}, classes: [], ...action }]),
  )]));
  const module = stripTypeScriptTypes(
    `const initialGlobals = ${JSON.stringify(initialGlobals)};\nconst modeActions = ${JSON.stringify(modeActions)};\nconst modeAlternatives = ${JSON.stringify(modeAlternatives)};\n${runtime}`,
  );
  const loaded = await import(/* @vite-ignore */ `data:text/javascript,${encodeURIComponent(module)}`) as { applyAirframeModes: Apply };
  return loaded.applyAirframeModes;
}

describe("the emitted Storybook mode decorator", () => {
  let root: HTMLElement;
  beforeEach(() => { root = document.createElement("html"); });

  it("clears a mode class the page started with, and keeps unrelated ones", async () => {
    const apply = await emitted({ theme: "light" }, { theme: { light: {}, dark: { classes: ["dark"] } } });
    root.className = "dark app-shell";
    apply(root, { theme: "light" });
    expect(root.className).toBe("app-shell");
    apply(root, { theme: "dark" });
    expect([...root.classList].sort()).toEqual(["app-shell", "dark"]);
    apply(root, { theme: "light" });
    expect(root.className).toBe("app-shell");
  });

  it("clears a mode attribute the page started with, and restores a value no mode sets", async () => {
    const apply = await emitted({ theme: "light" }, { theme: { light: {}, dark: { attributes: { "data-theme": "dark" } } } });
    root.setAttribute("data-theme", "dark");
    root.setAttribute("data-page", "dark");
    apply(root, { theme: "light" });
    expect(root.hasAttribute("data-theme")).toBe(false);
    expect(root.getAttribute("data-page")).toBe("dark");

    root.setAttribute("data-theme", "brand");
    apply(root, { theme: "dark" });
    expect(root.getAttribute("data-theme")).toBe("dark");
    apply(root, { theme: "light" });
    expect(root.getAttribute("data-theme")).toBe("brand");
  });

  it("clears a mode the page started with through another of its selectors", async () => {
    const apply = await emitted({ theme: "light" }, { theme: { light: {}, dark: { classes: ["dark"] } } },
      [{ attributes: { "data-theme": "dark" } }, { classes: ["night"] }]);
    root.setAttribute("data-theme", "dark");
    root.className = "night app-shell";
    apply(root, { theme: "light" });
    expect(root.hasAttribute("data-theme")).toBe(false);
    expect(root.className).toBe("app-shell");
    apply(root, { theme: "dark" });
    expect(root.className).toBe("app-shell dark");
    expect(root.hasAttribute("data-theme")).toBe(false);
  });

  it("clears an attribute that selects a mode by presence, whatever its value", async () => {
    const apply = await emitted({ theme: "light" }, { theme: {
      light: {}, dark: { attributes: { "data-dark": "" }, presence: ["data-dark"] }, plain: { attributes: { "data-plain": "" } },
    } });
    root.setAttribute("data-dark", "true");
    root.setAttribute("data-plain", "other");
    apply(root, { theme: "light" });
    expect(root.hasAttribute("data-dark")).toBe(false);
    expect(root.getAttribute("data-plain")).toBe("other");
    root.setAttribute("data-dark", "true");
    apply(root, { theme: "dark" });
    expect(root.getAttribute("data-dark")).toBe("");
    apply(root, { theme: "light" });
    expect(root.hasAttribute("data-dark")).toBe(false);
  });

  it("keeps a class another axis still selects, and refuses axes that disagree without touching the root", async () => {
    const apply = await emitted({ theme: "light", contrast: "normal" }, {
      theme: { light: {}, dark: { classes: ["dim"], attributes: { "data-mode": "dark" } } },
      contrast: { normal: {}, soft: { classes: ["dim"] }, high: { attributes: { "data-mode": "high" } } },
    });
    apply(root, { theme: "dark", contrast: "soft" });
    apply(root, { theme: "light", contrast: "soft" });
    expect(root.className).toBe("dim");
    expect(() => apply(root, { theme: "dark", contrast: "high" })).toThrow("disagree on data-mode");
    expect(root.className).toBe("dim");
    expect(root.hasAttribute("data-mode")).toBe(false);
  });
});
