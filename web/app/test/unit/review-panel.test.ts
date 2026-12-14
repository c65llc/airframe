// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, expect, it, vi } from "vitest";
vi.mock("../../src/core.ts", () => ({ getCore: () => ({ lint: async () => ({ version: 1, errors: [], warnings: [] }) }) }));
import { AgentPanel } from "../../src/components/AgentPanel.tsx";
import { app } from "../../src/store.ts";
import { createMemoryHost } from "../../src/host/memory.ts";
import { createLocalSession } from "../../src/agent/local.ts";
import { agentDraft, agentKeyReady, agentOpen, localAgent, localChoice } from "../../src/agent/store.ts";

afterEach(async () => {
  await act(() => render(null, document.body));
  localAgent.value = null; app.host.value = null; agentOpen.value = false;
  vi.restoreAllMocks();
});

it("appends an editable review request without sending and clears it on project change", async () => {
  HTMLElement.prototype.scrollTo = vi.fn();
  const host = createMemoryHost({}, { name: "First" });
  app.host.value = host;
  const local = createLocalSession({ bridge: { invoke: async () => null, listen: async () => () => undefined }, rootId: () => 1 });
  const send = vi.spyOn(local, "send");
  localAgent.value = local; localChoice.save({ mode: "local", agentId: "codex" });
  agentKeyReady.value = true; agentOpen.value = true;
  await act(() => render(h(AgentPanel, {}), document.body));
  const input = document.querySelector("#agent-input") as HTMLTextAreaElement;
  await act(() => { input.value = "Keep my note"; input.dispatchEvent(new Event("input", { bubbles: true })); });
  await act(() => { agentDraft.request(host, "Review this comparison"); });
  expect(input.value).toBe("Keep my note\n\nReview this comparison");
  expect(send).not.toHaveBeenCalled();
  expect(agentDraft.pending.value).toBeNull();
  await act(() => { app.host.value = createMemoryHost({}, { name: "Second" }); });
  expect(input.value).toBe("");
  expect(send).not.toHaveBeenCalled();
});
