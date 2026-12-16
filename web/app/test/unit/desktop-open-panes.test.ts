// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import type { DiffReport, ValuesResult } from "@c65llc/airframe-core";
import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

const core = vi.hoisted(() => ({ values: vi.fn(), matrix: vi.fn(), lint: vi.fn() }));
vi.mock("../../src/core.ts", () => ({ getCore: () => core }));
vi.mock(import("../../src/agent/store.ts"), async (importOriginal) => ({
  ...await importOriginal(),
  usingLocal: () => true,
}));

import { agentOpen } from "../../src/agent/store.ts";
import { ReviewActions } from "../../src/components/ReviewActions.tsx";
import { createMemoryHost } from "../../src/host/memory.ts";
import { type PaneTab, openPane, paneShows, resetStudioPaneChoices, studioPaneLayout, togglePane } from "../../src/shell.ts";
import { app } from "../../src/store.ts";
import { Tokens } from "../../src/views/Tokens.tsx";

const originalHost = app.host.value;
const originalNotice = app.notice.value;

function hidePane(tab: PaneTab) {
  openPane(tab);
  togglePane(tab);
  expect(paneShows()).toBeNull();
}

function button(label: string): HTMLButtonElement {
  const control = [...document.querySelectorAll("button")].find((candidate) => candidate.textContent?.trim() === label);
  if (!control) throw new Error(`Missing desktop action: ${label}`);
  return control;
}

beforeEach(() => {
  resetStudioPaneChoices();
  studioPaneLayout.value = { presenting: false, wide: false, hasInspector: true, hasAgent: true };
});

afterEach(async () => {
  await act(() => render(null, document.body));
  app.host.value = originalHost;
  app.notice.value = originalNotice;
  agentOpen.value = false;
  studioPaneLayout.value = null;
  resetStudioPaneChoices();
  history.replaceState(null, "", "#/");
  vi.clearAllMocks();
});

it("reopens a hidden desktop inspector when a token is selected", async () => {
  const values: ValuesResult = {
    axes: [],
    sheets: [],
    tokens: [{
      name: "surface", path: ["surface"], tier: "semantic", component: "", type: "color", description: "",
      retired: false, file: "semantic.tokens.json", line: 1, set: {}, varies: [], values: [], names: [],
    }],
  };
  core.values.mockResolvedValue(values);
  core.matrix.mockResolvedValue([]);
  hidePane("inspector");
  await act(() => render(h(Tokens, { route: { name: "tokens" } }), document.body));
  const row = await vi.waitFor(() => button("surface"));
  await act(() => row.click());
  expect(location.hash).toBe("#/tokens/surface");
  expect(paneShows()).toBe("inspector");
});

it("reopens a hidden desktop Agent pane when preparing a review request", async () => {
  const host = createMemoryHost({}, { name: "Example" });
  Object.defineProperty(host, "kind", { value: "desktop" });
  app.host.value = host;
  core.lint.mockResolvedValue({ version: 1, errors: [], warnings: [] });
  const report: DiffReport = { version: 1, from: { workingTree: true }, to: { workingTree: true }, added: [], removed: [], renamed: [], changed: [] };
  hidePane("agent");
  await act(() => render(h(ReviewActions, { report, source: { kind: "import", name: "diff.json" }, disabled: false }), document.body));
  await act(async () => { button("Prepare PR request").click(); });
  expect(app.notice.value).toMatch(/Review request added/);
  expect(paneShows()).toBe("agent");
});
