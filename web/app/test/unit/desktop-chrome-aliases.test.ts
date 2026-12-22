// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import { readFileSync } from "node:fs";
import { expect, it } from "vitest";

it("binds Airframe chrome aliases inside the desktop workspace", () => {
  const stylesheet = document.createElement("style");
  stylesheet.textContent = readFileSync("src/app.css", "utf8");
  document.head.append(stylesheet);
  try {
    const rule = [...(stylesheet.sheet?.cssRules ?? [])].find(
      (candidate): candidate is CSSStyleRule => "selectorText" in candidate && candidate.selectorText === ".window--studio",
    );
    expect(rule?.style.getPropertyValue("--toolbar-bg")).toBe("var(--bg-toolbar)");
    expect(rule?.style.getPropertyValue("--group-box-bg")).toBe("var(--bg-window)");
    expect(rule?.style.getPropertyValue("--search-field-placeholder")).toBe("var(--label-secondary)");
  } finally {
    stylesheet.remove();
  }
});
