// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The app's tokens.css against Airframe's brand and WCAG: its --brand-*
// values are site/style.css's palette, and each text role reaches 4.5:1 on
// the grounds it sits on, in the light theme and the dark (ported from
// Starboard's tokens-contrast test).

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

import { describe, expect, it } from "vitest";

const read = (path: string) => readFileSync(fileURLToPath(new URL(path, import.meta.url)), "utf8");
const css = read("../../src/tokens.css");
const site = read("../../../../site/style.css");
const darkAt = css.indexOf("@media (prefers-color-scheme: dark)");
const themes = { light: css.slice(0, darkAt), dark: blockAt(css, darkAt) };

/** blockAt is the rule starting at at, to the brace that closes it: not the rest of the file. */
function blockAt(text: string, at: number): string {
  let depth = 0;
  for (let i = text.indexOf("{", at); i >= 0 && i < text.length; i++) {
    if (text[i] === "{") depth++;
    else if (text[i] === "}" && --depth === 0) return text.slice(at, i + 1);
  }
  throw new Error("the dark theme's block is not closed");
}

/** token is the #rrggbb value of --name in block, or, for a role the dark theme keeps, the light one. */
function token(block: string, name: string): string {
  const m = new RegExp(`--${name}:\\s*(#[0-9a-fA-F]{6})\\s*;`).exec(block) ?? new RegExp(`--${name}:\\s*(#[0-9a-fA-F]{6})\\s*;`).exec(themes.light);
  if (!m?.[1]) throw new Error(`--${name} is not a #rrggbb colour here`);
  return m[1].toLowerCase();
}

function luminance(hex: string): number {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  }) as [number, number, number];
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: string, b: string): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x) as [number, number];
  return (hi + 0.05) / (lo + 0.05);
}

describe("the brand palette", () => {
  it("is site/style.css's, value for value", () => {
    const names = [...css.matchAll(/--brand-([a-z-]+):\s*(#[0-9a-f]{6})/g)];
    expect(names.length).toBeGreaterThanOrEqual(10);
    for (const [, name, value] of names) {
      const m = new RegExp(`--${name}:\\s*(#[0-9a-fA-F]{6})\\s*;`).exec(site);
      expect(m?.[1]?.toLowerCase(), name).toBe(value);
    }
  });

  it("self-hosts the site's fonts", () => {
    expect(css).toContain('url("../../../site/assets/inter.woff2")');
    expect(css).toContain('url("../../../site/assets/jetbrains-mono.woff2")');
  });
});

describe("text contrast", () => {
  it("reads the dark theme from its own block only", () => {
    expect(darkAt).toBeGreaterThan(0);
    expect(blockAt("a{} @media x { b { c: d; } } e{}", 4)).toBe("@media x { b { c: d; } }");
    expect(contrast("#000000", "#ffffff")).toBeCloseTo(21, 5);
  });

  const pairs: [string, string[]][] = [
    ["color-ink", ["color-ground", "color-surface", "color-surface-sunken"]],
    ["color-secondary", ["color-ground", "color-surface"]],
    ["color-muted", ["color-ground", "color-surface"]],
    ["color-accent-ink", ["color-ground", "color-surface"]],
    ["color-nav", ["color-ground", "color-surface"]],
    ["color-error", ["color-surface", "color-error-bg"]],
    ["color-warn", ["color-surface", "color-warn-bg"]],
    ["color-ok", ["color-surface", "color-ok-bg"]],
    ["color-on-accent", ["color-accent", "color-accent-hover"]],
    ["color-header-ink", ["color-header"]],
    ["color-header-muted", ["color-header"]],
    ["color-brand", ["color-header"]],
  ];
  for (const [theme, block] of Object.entries(themes)) {
    for (const [fg, bgs] of pairs) {
      for (const bg of bgs) {
        it(`${theme}: --${fg} is at least 4.5:1 on --${bg}`, () => {
          expect(contrast(token(block, fg), token(block, bg))).toBeGreaterThanOrEqual(4.5);
        });
      }
    }
  }
});
