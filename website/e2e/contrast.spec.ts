// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// A guard on the docs theme's colour tokens (@uijig/site-kit's
// docs-theme.css over the site tokens), as the browser resolves them, in
// both schemes; site-design's Airframe invariants hold the same pairs: axe only checks the pairs the audited
// pages happen to render, so a token change that breaks a pair no page shows
// today would pass it. Normal text needs 4.5:1 (WCAG 1.4.3 AA), and every
// pair here meets it: the light scheme's accent text is the darker ember
// (#A34C28), 4.86:1 even on the light gray-6 chrome.

import { expect, test } from "@playwright/test";

type Pair = [fg: string, bg: string, min: number];

const NORMAL = 4.5;

const PAIRS: Record<"light" | "dark", Pair[]> = {
  light: [
    ["white", "black", NORMAL],
    ["gray-1", "black", NORMAL],
    ["gray-2", "black", NORMAL],
    ["gray-3", "black", NORMAL],
    ["gray-2", "gray-6", NORMAL],
    ["text-accent", "black", NORMAL],
    ["text-accent", "gray-7", NORMAL],
    ["text-accent", "gray-6", NORMAL],
    ["accent-high", "accent-low", NORMAL],
    ["text-invert", "accent", NORMAL],
  ],
  dark: [
    ["white", "black", NORMAL],
    ["gray-1", "black", NORMAL],
    ["gray-2", "black", NORMAL],
    ["gray-3", "black", NORMAL],
    ["gray-2", "gray-6", NORMAL],
    ["text-accent", "black", NORMAL],
    ["text-accent", "gray-6", NORMAL],
    // A link in inline code: the dark scheme's inline code ground is gray-5.
    ["text-accent", "gray-5", NORMAL],
    ["accent-high", "accent-low", NORMAL],
    ["text-invert", "accent", NORMAL],
  ],
};

function luminance(hex: string): number {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const v = parseInt(hex.slice(i, i + 2), 16) / 255;
    return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: string, b: string): number {
  const [x, y] = [luminance(a), luminance(b)].sort((p, q) => q - p);
  return (x + 0.05) / (y + 0.05);
}

test("contrast() matches WCAG's reference values", () => {
  expect(contrast("#000000", "#ffffff")).toBeCloseTo(21, 5);
  expect(contrast("#a34c28", "#e6ecf0")).toBeCloseTo(4.86, 1);
});

for (const scheme of ["light", "dark"] as const) {
  test(`the ${scheme} scheme's text pairs meet their contrast minimum`, async ({ page }) => {
    await page.emulateMedia({ colorScheme: scheme });
    await page.goto("/start/");
    await expect(page.locator("html")).toHaveAttribute("data-theme", scheme);
    const names = [...new Set(PAIRS[scheme].flat().filter((v): v is string => typeof v === "string"))];
    const tokens: Record<string, string> = await page.evaluate((list) => {
      const style = getComputedStyle(document.documentElement);
      // Each as #rrggbb, through a canvas: the site tokens are OKLCH.
      const ctx = Object.assign(document.createElement("canvas"), { width: 1, height: 1 }).getContext("2d")!;
      const hex = (value: string) => {
        ctx.clearRect(0, 0, 1, 1);
        ctx.fillStyle = value;
        ctx.fillRect(0, 0, 1, 1);
        return "#" + [...ctx.getImageData(0, 0, 1, 1).data.slice(0, 3)].map((c) => c.toString(16).padStart(2, "0")).join("");
      };
      return Object.fromEntries(list.map((n) => [n, hex(style.getPropertyValue(`--sl-color-${n}`).trim())]));
    }, names);
    const failures: string[] = [];
    for (const [fg, bg, min] of PAIRS[scheme]) {
      for (const n of [fg, bg]) expect(tokens[n], `--sl-color-${n} is a #rrggbb colour`).toMatch(/^#[0-9a-f]{6}$/);
      const ratio = contrast(tokens[fg]!, tokens[bg]!);
      if (ratio < min) failures.push(`${fg} ${tokens[fg]} on ${bg} ${tokens[bg]}: ${ratio.toFixed(2)}:1, under ${min}:1`);
    }
    expect(failures).toEqual([]);
  });
}
