// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

// Ported from Starboard's.

import { describe, expect, it } from "vitest";

import { navigate, replaceRoute, route } from "../../src/router.ts";

describe("replaceRoute", () => {
  it("changes the address and the route without a new history entry", () => {
    location.hash = "#/components";
    const before = history.length;
    replaceRoute({ name: "components", component: "button" });
    expect(location.hash).toBe("#/components/button");
    expect(history.length).toBe(before);
    expect(route.value).toEqual({ name: "components", component: "button" });
  });
});

describe("navigate", () => {
  it("adds a history entry and sets the route at once, before any hashchange", () => {
    location.hash = "#/tokens";
    route.value = { name: "tokens" };
    const before = history.length;
    let changes = 0;
    const count = () => changes++;
    addEventListener("hashchange", count);
    try {
      navigate({ name: "usages", token: "accent-bg" });
      // hashchange is a later task: the route is already the new one without it.
      expect(changes).toBe(0);
      expect(route.value).toEqual({ name: "usages", token: "accent-bg" });
      expect(location.hash).toBe("#/usages/accent-bg");
      expect(history.length).toBe(before + 1);
    } finally {
      removeEventListener("hashchange", count);
    }
  });
});
