// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { describe, expect, it, vi } from "vitest";

import { arrivalFor } from "../../src/arrival.ts";
import type { Route } from "../../src/router.ts";

const files = { "airframe.yaml": "version: 1" };
const core = {
  values: vi.fn(async () => ({ axes: [], sheets: [], tokens: [{ name: "leaf-600", path: ["leaf", "600"] }] })),
  components: vi.fn(async () => ({ components: [{ id: "button" }] })),
  contrastRules: vi.fn(async () => [{ id: "body" }]),
} as unknown as Parameters<typeof arrivalFor>[1];

describe("arrivalFor", () => {
  it.each<Route>([
    { name: "tokens", token: "leaf-600" },
    { name: "tokenEdit", token: "leaf.600" },
    { name: "usages", token: "leaf-600" },
    { name: "components", component: "button" },
    { name: "contrastEdit", rule: "body" },
    { name: "contrastEdit" },
    { name: "contrast" },
    { name: "tokens", within: { tier: "primitive", group: "leaf" } },
  ])("keeps the link %o, which the project can show", async (wanted) => {
    expect(await arrivalFor(wanted, core, files)).toEqual({ to: wanted });
  });

  it("starts at the tokens where no link was followed", async () => {
    expect(await arrivalFor({ name: "open" }, core, files)).toEqual({ to: { name: "tokens" } });
    expect(await arrivalFor({ name: "notFound" }, core, files)).toEqual({ to: { name: "tokens" } });
  });

  it.each<[Route, string]>([
    [{ name: "usages", token: "gone" }, "the token gone"],
    [{ name: "componentEdit", component: "gone" }, "the component gone"],
    [{ name: "contrastEdit", rule: "gone" }, "the contrast rule gone"],
  ])("says what the project does not have, for %o", async (wanted, record) => {
    expect(await arrivalFor(wanted, core, files)).toEqual({ to: { name: "tokens" }, notice: `This project does not have ${record}, so these are its tokens.` });
  });

  it("keeps the link of a project that cannot be read, whose view says why", async () => {
    const broken = { ...core, values: async () => { throw new Error("airframe.yaml: not YAML"); } } as typeof core;
    expect(await arrivalFor({ name: "usages", token: "gone" }, broken, files)).toEqual({ to: { name: "usages", token: "gone" } });
  });
});
