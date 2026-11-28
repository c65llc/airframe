// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

// In the desktop app's window an external link would navigate the app
// itself away (its navigation guard refuses it, and there is no opener),
// so there the footer's Docs and Source and each finding's rule page are
// plain text with their URL; in a browser they stay links.

import { h, render } from "preact";
import { act } from "preact/test-utils";
import type { Diagnostic } from "@c65llc/airframe-core";
import { afterEach, describe, expect, it } from "vitest";

import { Finding } from "../../src/components/Finding.tsx";
import { Footer } from "../../src/components/Footer.tsx";

const finding: Diagnostic = { rule: "contrast-below", severity: "error", file: "a.json", path: "", message: "m" };

const host = () => document.body.appendChild(document.createElement("div"));

function external(el: Element): string[] {
  return [...el.querySelectorAll("a")].map((a) => a.getAttribute("href") ?? "").filter((href) => /^[a-z][a-z0-9+.-]*:/i.test(href));
}

afterEach(() => {
  document.body.innerHTML = "";
  delete (globalThis as Record<string, unknown>)["__TAURI_INTERNALS__"];
});

describe("external links", () => {
  it("are links in a browser", () => {
    const el = host();
    act(() => render(h("div", null, h(Footer, null), h("ul", null, h(Finding, { d: finding }))), el));
    expect(external(el)).toEqual([
      "https://github.com/c65llc/airframe/blob/main/docs/guides/app.md",
      "https://github.com/c65llc/airframe",
      "https://airframe.c65llc.com/rules/contrast-below/",
    ]);
  });

  it("are plain text with their URL in the desktop app, which renders no external anchor", () => {
    (globalThis as Record<string, unknown>)["__TAURI_INTERNALS__"] = {};
    const el = host();
    act(() => render(h("div", null, h(Footer, null), h("ul", null, h(Finding, { d: finding }))), el));
    expect(external(el)).toEqual([]);
    expect(el.textContent).toContain("https://github.com/c65llc/airframe/blob/main/docs/guides/app.md");
    expect(el.textContent).toContain("https://github.com/c65llc/airframe");
    expect(el.textContent).toContain("https://airframe.c65llc.com/rules/contrast-below/");
  });
});
