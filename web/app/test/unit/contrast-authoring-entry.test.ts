// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom
import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, expect, it, vi } from "vitest";
const core = vi.hoisted(() => ({ matrix: vi.fn(), contrastRules: vi.fn() }));
vi.mock("../../src/core.ts", () => ({ getCore: () => core }));
import { Contrast } from "../../src/views/Contrast.tsx";
import { route, availableRoutes } from "../../src/router.ts";
const initialRoute = route.value;
const initialRoutes = availableRoutes.value;
let container: HTMLDivElement;
afterEach(async () => { if (container) { await act(async () => render(null, container)); container.remove(); } route.value = initialRoute; availableRoutes.value = initialRoutes; vi.clearAllMocks(); });
async function matrix(rules: unknown[], error?: Error) {
 core.matrix.mockResolvedValue([]);
 if (error) core.contrastRules.mockRejectedValue(error); else core.contrastRules.mockResolvedValue(rules);
 container = document.body.appendChild(document.createElement("div"));
 await act(async () => render(h(Contrast, {}), container));
}
it("offers rule creation without requiring external YAML edits", async () => {
 await matrix([]);
 const create = [...container.querySelectorAll("button")].find(button => button.textContent === "New contrast rule");
 if (!create) throw new Error("Missing contrast creation action");
 await act(async () => create.click());
 expect(route.value).toEqual({ name: "contrastEdit" });
 expect(container.textContent).not.toContain("Declare one in");
});
it("keeps existing rules inspectable even when they produce no measured cells", async () => {
 await matrix([{ id: "missing-color", file: "ds/invariants.yaml", inherited: false }, { id: "base-text", file: "extends/foundation/ds/invariants.yaml", inherited: true }]);
 expect(container.querySelector('[aria-label="Edit contrast rule missing-color"]')?.getAttribute("href")).toBe("#/contrast/missing-color/edit");
 expect(container.querySelector('[aria-label="Inspect contrast rule base-text"]')?.getAttribute("href")).toBe("#/contrast/base-text/edit");
 expect(container.textContent).toContain("read-only");
});

it("reports invalid policy sources without claiming no rules or offering creation", async () => {
 await matrix([], new Error("ds/invariants.yaml: invalid minimum; fix the policy file"));
 expect(container.querySelector('[role="alert"]')?.textContent).toContain("ds/invariants.yaml");
 expect(container.textContent).not.toContain("declares no contrast invariants");
 const button = [...container.querySelectorAll("button")].find(button => button.textContent === "New contrast rule");
 expect(button?.disabled).toBe(true);
});

it("gives a failing cell a way to fix it: the suggested value in the studio, the token editor elsewhere", async () => {
  const { FixLink } = await import("../../src/views/Contrast.tsx");
  const failing = { invariant: "ink-on-surface", fg: "ink", bg: "surface", context: "", ratio: 3.1, ratioText: "3.10:1", min: 4.5, pass: false };
  const repair = { modeKey: "", aliasChain: ["ink"], lightness: 0.4, chroma: 0, hue: 0, alpha: 1, ratio: 4.6, ratioText: "4.60:1" };
  container = document.body.appendChild(document.createElement("div"));
  await act(async () => render(h(FixLink, { cell: { ...failing, repair }, studio: true }), container));
  const fix = container.querySelector("a");
  expect(fix?.getAttribute("href")).toBe("#/tokens/ink");
  expect(fix?.textContent).toBe("Fix: 4.60:1");
  const { chosenContrastFix } = await import("../../src/contrast/fix.ts");
  const shell = await import("../../src/shell.ts");
  shell.paneOpen.value = false;
  const { agentOpen } = await import("../../src/agent/store.ts");
  agentOpen.value = true;
  fix?.addEventListener("click", (event) => event.preventDefault());
  await act(async () => fix?.click());
  expect(chosenContrastFix.value).toEqual({ invariant: "ink-on-surface", fg: "ink", bg: "surface", context: "" });
  expect(shell.paneShows()).toBe("inspector");
  expect(agentOpen.value).toBe(false);
  chosenContrastFix.value = null;
  await act(async () => render(h(FixLink, { cell: failing, studio: false }), container));
  expect(container.querySelector("a")?.getAttribute("href")).toBe("#/tokens/ink/edit");
  availableRoutes.value = new Set(["contrast"]) as never;
  await act(async () => render(h(FixLink, { cell: failing, studio: false }), container));
  expect(container.querySelector("a")).toBeNull();
});
