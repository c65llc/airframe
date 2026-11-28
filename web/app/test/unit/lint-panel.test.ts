// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { describe, expect, it } from "vitest";
import type { Diagnostic } from "@c65llc/airframe-core";

import { ruleUrl, subjectOf } from "../../src/findings.ts";

const d = (over: Partial<Diagnostic>): Diagnostic => ({ rule: "contrast-below", severity: "error", file: "", path: "", message: "m", ...over });

describe("a finding's links", () => {
  it("links to its rule's page on the website", () => {
    expect(ruleUrl(d({ docs: "https://airframe.c65llc.com/rules/contrast-below/" }))).toBe("https://airframe.c65llc.com/rules/contrast-below/");
    // A finding the core gave no docs link (a build warning) still gets its rule's page.
    expect(ruleUrl(d({ rule: "emitted-stale" }))).toBe("https://airframe.c65llc.com/rules/emitted-stale/");
    // A docs link anywhere else is never followed.
    expect(ruleUrl(d({ docs: "javascript:alert(1)" }))).toBe("https://airframe.c65llc.com/rules/contrast-below/");
  });

  it("links to the component or token the core says it is about", () => {
    expect(subjectOf(d({ file: "design-system/components/button.yaml", component: "button" }))).toEqual({
      label: "Component button",
      route: { name: "components", component: "button" },
    });
    expect(subjectOf(d({ file: "design-system/tokens/semantic.tokens.json", path: "accent.bg", token: "accent-bg" }))).toEqual({
      label: "Token accent-bg",
      route: { name: "tokens", token: "accent-bg" },
    });
    // Nothing is read from the path or the file name: no subject from the core, no link.
    expect(subjectOf(d({ file: "design-system/components/button.yaml" }))).toBeNull();
    expect(subjectOf(d({ file: "design-system/tokens/semantic.tokens.json", path: "accent.bg" }))).toBeNull();
    expect(subjectOf(d({ file: "web/src/app.css" }))).toBeNull();
  });
});
