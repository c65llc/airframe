// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import type { DiffReport, ValuesResult } from "@c65llc/airframe-core";
import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

const core = vi.hoisted(() => ({ values: vi.fn(), matrix: vi.fn(), lint: vi.fn(), components: vi.fn() }));
vi.mock("../../src/core.ts", () => ({ getCore: () => core }));
vi.mock(import("../../src/agent/store.ts"), async (importOriginal) => ({
  ...await importOriginal(),
  usingLocal: () => true,
}));

import { agentOpen } from "../../src/agent/store.ts";
import { AppShell } from "../../src/components/AppShell.tsx";
import { ReviewActions } from "../../src/components/ReviewActions.tsx";
import { InInspector, inShell } from "../../src/components/Slots.tsx";
import { createMemoryHost } from "../../src/host/memory.ts";
import { navigate } from "../../src/router.ts";
import { type PaneTab, openPane, paneShows, resetStudioPaneChoices, studioPaneLayout, togglePane } from "../../src/shell.ts";
import { enableStudio, shellHost } from "../../src/shell-adapter.ts";
import { app } from "../../src/store.ts";
import { Tokens } from "../../src/views/Tokens.tsx";

const originalHost = app.host.value;
const originalNotice = app.notice.value;
const originalFiles = app.files.value;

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
  app.files.value = originalFiles;
  agentOpen.value = false;
  studioPaneLayout.value = null;
  inShell.value = false;
  resetStudioPaneChoices();
  history.replaceState(null, "", "#/");
  vi.clearAllMocks();
});

const values: ValuesResult = {
  axes: [],
  sheets: [],
  tokens: [{
    name: "surface", path: ["surface"], tier: "semantic", component: "", type: "color", description: "",
    retired: false, file: "semantic.tokens.json", line: 1, set: {}, varies: [], values: [], names: [],
  }],
};

it("reopens a hidden desktop inspector when a token is selected", async () => {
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

let catalogEnabled = false;
async function indexedToken() {
  core.values.mockResolvedValue(values);
  core.components.mockResolvedValue({ components: [] });
  app.files.value = { "airframe.yaml": "name: Desktop test" };
  app.host.value = createMemoryHost({}, { name: "Current project" });
  if (!catalogEnabled) {
    enableStudio({ invoke: async () => null }, () => undefined);
    catalogEnabled = true;
  }
  return vi.waitFor(() => {
    const entry = shellHost.studio?.entries().find((candidate) => candidate.id === "surface");
    if (!entry) throw new Error("Airframe should index the current token");
    return entry;
  });
}

it("reopens the Inspector for a token search result from either pane state", async () => {
  const token = await indexedToken();
  navigate({ name: "tokens" });
  hidePane("inspector");
  await act(() => token.run());
  expect(location.hash).toBe("#/tokens/surface");
  expect(paneShows()).toBe("inspector");
  openPane("agent");
  await act(() => token.run());
  expect(paneShows()).toBe("inspector");
});

it("does not offer the previous project's tokens while the new catalog is loading", async () => {
  await indexedToken();
  core.values.mockImplementationOnce(() => new Promise<ValuesResult>(() => {}));
  await act(() => { app.host.value = createMemoryHost({}, { name: "Next project" }); });
  expect(shellHost.studio?.entries()).toEqual([]);
});

it("reveals a searched token after crossing from another view in Presentation", async () => {
  const token = await indexedToken();
  navigate({ name: "modes" });
  await act(() => render(h(AppShell, { inProject: true, children: h(InInspector, { children: "Token properties" }) }), document.body));
  await act(() => button("Present").click());
  expect(studioPaneLayout.value?.presenting).toBe(true);
  expect(paneShows()).toBeNull();

  await act(() => token.run());
  expect(location.hash).toBe("#/tokens/surface");
  await vi.waitFor(() => expect(paneShows()).toBe("inspector"));

  await act(async () => {
    navigate({ name: "modes" });
    token.run();
    navigate({ name: "components" });
    await new Promise<void>((finish) => requestAnimationFrame(() => finish()));
  });
  expect(paneShows()).toBeNull();
});
