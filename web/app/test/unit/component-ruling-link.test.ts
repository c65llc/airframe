// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import type { Component } from "@c65llc/airframe-core";
import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

const mocks = vi.hoisted(() => ({ components: vi.fn(), has: vi.fn(), jump: vi.fn() }));
vi.mock("../../src/core.ts", () => ({ getCore: () => ({ components: mocks.components }) }));
vi.mock("../../src/shell-adapter.ts", () => ({ hasSuiteRecord: mocks.has, jumpToSuiteRecord: mocks.jump }));

import { holdsDemo } from "../../src/demo.ts";
import { createMemoryHost } from "../../src/host/memory.ts";
import { app } from "../../src/store.ts";
import { Components } from "../../src/views/Components.tsx";

const ruling = { ref: "@ruling:button", status: "ruled" };
const component: Component = {
  id: "button",
  noun: "Button",
  description: "",
  ruling,
  rulings: [ruling],
  variants: [],
  shared: true,
  hostedBy: "",
  hosts: [],
  tokens: [],
  owners: [],
  implementations: {},
  consumers: {},
};

beforeEach(() => {
  mocks.components.mockResolvedValue({ platforms: [], components: [component] });
  mocks.has.mockReset().mockReturnValue(false);
  mocks.jump.mockReset();
});
afterEach(() => {
  act(() => render(null, document.body));
  app.host.value = null;
});

it("keeps the ruling readable when the linked Gantry record is unavailable", async () => {
  await act(() => render(h(Components, { route: { name: "components" } }), document.body));
  await vi.waitFor(() => expect(document.body.textContent).toContain("@ruling:button"));
  expect(document.querySelector('button[aria-label="Open ruling button in Gantry"]')).toBeNull();
  expect(mocks.jump).not.toHaveBeenCalled();
});

it("opens the resolved Gantry ruling from component details", async () => {
  mocks.has.mockReturnValue(true);
  await act(() => render(h(Components, { route: { name: "components", component: "button" } }), document.body));
  const button = () => document.querySelector<HTMLButtonElement>('button[aria-label="Open ruling button in Gantry"]');
  await vi.waitFor(() => expect(button()?.textContent).toBe("@ruling:button"));
  act(() => button()?.click());
  expect(mocks.has).toHaveBeenCalledWith("gantry", "ruling", "button");
  expect(mocks.jump).toHaveBeenCalledWith("gantry", "ruling", "button");
});

it("links the ruling's page in Gantry on the web, with what it rules on", async () => {
  mocks.components.mockResolvedValue({ platforms: [], components: [{ ...component, rulings: [{ ...ruling, noun: "Primary button" }] }] });
  await act(() => render(h(Components, { route: { name: "components", component: "button" } }), document.body));
  const link = () => document.querySelector<HTMLAnchorElement>("a[target=_blank]");
  await vi.waitFor(() => expect(link()?.getAttribute("href")).toBe("https://gantry.uijig.com/app/#/ruling/button"));
  expect(link()?.closest("dd")?.textContent).toContain("Primary button @ruling:button");
  app.host.value = holdsDemo(createMemoryHost({}, { name: "calendar" }), "calendar");
  await act(() => render(null, document.body));
  await act(() => render(h(Components, { route: { name: "components", component: "button" } }), document.body));
  await vi.waitFor(() => expect(link()?.getAttribute("href")).toBe("https://gantry.uijig.com/app/?demo=calendar#/ruling/button"));
});

it("leaves the demo out once another project is open at the demo's address", async () => {
  history.replaceState(null, "", "/app/?demo=calendar");
  app.host.value = createMemoryHost({}, { name: "calendar" });
  await act(() => render(h(Components, { route: { name: "components", component: "button" } }), document.body));
  await vi.waitFor(() => expect(document.querySelector("a[target=_blank]")?.getAttribute("href")).toBe("https://gantry.uijig.com/app/#/ruling/button"));
  history.replaceState(null, "", "/");
});

it("marks a ruling Gantry does not hold, and names the nearest", async () => {
  mocks.components.mockResolvedValue({ platforms: [], components: [{ ...component, rulings: [{ ref: "@ruling:buton", status: "missing", nearest: "@ruling:button" }] }] });
  await act(() => render(h(Components, { route: { name: "components" } }), document.body));
  await vi.waitFor(() => expect(document.querySelector("tbody")?.textContent).toContain("@ruling:buton not found in Gantry nearest name: @ruling:button"));
  expect(document.querySelector("a[target=_blank]")).toBeNull();
});
