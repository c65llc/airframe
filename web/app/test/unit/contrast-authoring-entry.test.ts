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
