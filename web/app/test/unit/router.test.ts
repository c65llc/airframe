// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { describe, expect, it } from "vitest";

import { availableRoutes, hrefFor, parseRoute, routeAvailable } from "../../src/router.ts";
import type { Route, RouteName } from "../../src/router.ts";

describe("parseRoute", () => {
  it("reads each of the plan's routes", () => {
    const cases: [string, Route][] = [
      ["", { name: "open" }],
      ["#/", { name: "open" }],
      ["#/tokens", { name: "tokens" }],
      ["#/contrast", { name: "contrast" }],
      ["#/contrast/new", { name: "contrastEdit" }],
      ["#/contrast/error-caf%C3%A9/edit", { name: "contrastEdit", rule: "error-café" }],
      ["#/components", { name: "components" }],
      ["#/components/button", { name: "components", component: "button" }],
      ["#/usages/accent-bg", { name: "usages", token: "accent-bg" }],
      ["#/usages/accent.bg", { name: "usages", token: "accent.bg" }],
      ["#/diff", { name: "diff" }],
      ["#/lint", { name: "lint" }],
      ["#/specimen", { name: "specimen" }],
      ["#/tokens/", { name: "tokens" }],
      ["#/tokens/surface", { name: "tokens", token: "surface" }],
      ["#/tokens/surface/edit", { name: "tokenEdit", token: "surface" }],
      ["#/components/button/edit", { name: "componentEdit", component: "button" }],
      ["#/tokens/accent.bg/edit", { name: "tokenEdit", token: "accent.bg" }],
    ];
    for (const [hash, want] of cases) expect(parseRoute(hash), hash).toEqual(want);
  });

  it("an unknown or malformed route is not found", () => {
    for (const hash of ["#/nope", "#/components//edit", "#/tokens/x/view", "#/tokens//edit", "#/tokens/x/edit/y", "#/usages", "#/usages/", "#/components/a/b", "#/lint?x=1", "#/components/%E0%A4%A"]) {
      expect(parseRoute(hash), hash).toEqual({ name: "notFound" });
    }
  });
});

describe("hrefFor", () => {
  it("is the inverse of parseRoute", () => {
    const routes: Route[] = [
      { name: "open" },
      { name: "tokens" },
      { name: "contrast" },
      { name: "contrastEdit" },
      { name: "contrastEdit", rule: "new" },
      { name: "contrastEdit", rule: "error-café/ink" },
      { name: "components" },
      { name: "components", component: "tab-strip" },
      { name: "usages", token: "accent-bg" },
      { name: "diff" },
      { name: "lint" },
      { name: "specimen" },
      { name: "tokenEdit", token: "accent-bg" },
      { name: "tokens", token: "accent-bg" },
      { name: "componentEdit", component: "tab-strip" },
    ];
    for (const r of routes) expect(parseRoute(hrefFor(r))).toEqual(r);
  });

  it("round-trips a name with ? / # and a space", () => {
    const r: Route = { name: "usages", token: "a?b/c#d e" };
    expect(parseRoute(hrefFor(r))).toEqual(r);
  });

  it("round-trips a token edit whose name has a slash", () => {
    const r: Route = { name: "tokenEdit", token: "a/b" };
    expect(hrefFor(r)).toBe("#/tokens/a%2Fb/edit");
    expect(parseRoute(hrefFor(r))).toEqual(r);
  });

  it("sends not found home", () => {
    expect(hrefFor({ name: "notFound" })).toBe("#/");
  });
});

describe("routeAvailable", () => {
  it("is true for every route while availableRoutes is null, and only for the set's routes otherwise", () => {
    expect(availableRoutes.value).toBeNull();
    expect(routeAvailable("usages")).toBe(true);
    availableRoutes.value = new Set<RouteName>(["tokens", "tokenEdit", "contrast"]);
    try {
      expect(routeAvailable("usages")).toBe(false);
      expect(routeAvailable("contrast")).toBe(true);
    } finally {
      availableRoutes.value = null;
    }
  });
});
