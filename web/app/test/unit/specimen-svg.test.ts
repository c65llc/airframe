// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

// The specimen sheet is the core's SVG, but a project's names and values
// are in it, so it is sanitised before it reaches the page.

import { describe, expect, it } from "vitest";

import { sanitizeSheet } from "../../src/specimen/svg.ts";

const sheet = (body: string) => `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><title>t</title>${body}</svg>`;

describe("sanitizeSheet", () => {
  it("keeps the drawing: rects, text and their presentation attributes", () => {
    const el = sanitizeSheet(sheet('<rect width="4" height="4" fill="#ff0000"/><text x="1" y="2" font-family="Inter">surface</text>'), document);
    expect(el?.localName).toBe("svg");
    expect(el?.querySelector("rect")?.getAttribute("fill")).toBe("#ff0000");
    expect(el?.querySelector("text")?.textContent).toBe("surface");
  });

  it("drops scripts, handlers, foreignObject, styles, outside links and images", () => {
    const el = sanitizeSheet(
      sheet(
        '<script>alert(1)</script><rect onload="alert(2)" width="1" height="1"/>' +
          '<foreignObject><img src="x" onerror="alert(3)"/></foreignObject>' +
          '<style>rect{fill:url(https://x)}</style><rect style="fill:red" fill="url(https://evil/x)"/>' +
          '<a href="javascript:alert(4)"><text>x</text></a><image href="https://evil/i.png"/>',
      ),
      document,
    );
    const html = el?.outerHTML ?? "";
    expect(html).not.toMatch(/script|onload|onerror|foreignObject|<style|style=|javascript:|https:|<image|<a /i);
  });

  it("is null for anything but an SVG", () => {
    expect(sanitizeSheet("<div>hi</div>", document)).toBeNull();
    expect(sanitizeSheet("", document)).toBeNull();
  });

  it("is an image named by the sheet", () => {
    const el = sanitizeSheet(sheet(""), document, "Colors sheet");
    expect(el?.getAttribute("role")).toBe("img");
    expect(el?.getAttribute("aria-label")).toBe("Colors sheet");
  });
});
