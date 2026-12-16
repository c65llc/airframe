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
afterEach(() => act(() => render(null, document.body)));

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
