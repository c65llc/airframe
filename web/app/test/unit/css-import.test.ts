// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Import CSS… (css-import.ts): reading the picked stylesheets, when the
// planned import may be written, what it writes, and what it says after.

import { describe, expect, it } from "vitest";
import type { ImportCSSResult } from "@c65llc/airframe-core";

import { blocker, CSS_IMPORT_LIMITS, importChanges, importedNotice, readSheets } from "../../src/css-import.ts";

const clean = (over: Partial<ImportCSSResult> = {}): ImportCSSResult => ({
  files: { "ds/tokens/primitive.tokens.json": "{\"a\":1}\n", "ds/tokens/semantic.tokens.json": "{}\n" },
  existing: [],
  stale: [],
  summary: "imported 2 tokens from 2 declarations (0 non-custom ignored); equivalent in 2 environments across 2 properties",
  failed: false,
  diagnostics: { errors: [], warnings: [] } as unknown as ImportCSSResult["diagnostics"],
  ...over,
});

describe("Import CSS", () => {
  it("reads the picked stylesheets by name, and refuses ones over the limits", async () => {
    const a = new File([":root { --a: 1px; }"], "a.css");
    const b = new File([":root { --b: 2px; }"], "b.css");
    expect(await readSheets([b, a])).toEqual({ text: { "a.css": ":root { --a: 1px; }", "b.css": ":root { --b: 2px; }" }, order: ["b.css", "a.css"] });
    const big = new File(["x".repeat(CSS_IMPORT_LIMITS.each + 1)], "big.css");
    await expect(readSheets([big])).rejects.toThrow("big.css is too large to import here (1 MB each, 2 MB in all). Run airframe import css in a terminal instead.");
  });

  it("refuses two stylesheets with one name rather than dropping one", async () => {
    const first = new File([":root { --a: 1px; }"], "theme.css");
    const second = new File([":root { --b: 2px; }"], "theme.css");
    await expect(readSheets([first, second])).rejects.toThrow(
      "Two of the stylesheets are named theme.css, and findings could not tell them apart. Rename one, then choose them again.",
    );
  });

  it("says why a planned import cannot be written: errors, a stale file, or files to replace", () => {
    expect(blocker(clean(), false)).toBeNull();
    expect(blocker(clean({ failed: true }), true)).toMatch(/has errors/);
    expect(blocker(clean({ existing: ["ds/tokens/semantic.tokens.json"], stale: ["ds/tokens/semantic.tokens.json"] }), true)).toBe(
      "Airframe never deletes files, and ds/tokens/semantic.tokens.json would be left from an earlier import. Delete it, then import again, or run airframe import css --force.",
    );
    const existing = clean({ existing: ["ds/tokens/primitive.tokens.json"] });
    expect(blocker(existing, false)).toBe("ds/tokens/primitive.tokens.json already exist. Tick Replace to overwrite them.");
    expect(blocker(existing, true)).toBeNull();
  });

  it("writes only the token files that change, and refuses a blocked import", async () => {
    const result = clean();
    const orders: (readonly string[] | undefined)[] = [];
    const core = {
      importCSS: (_f: unknown, _s: unknown, order?: readonly string[]) => {
        orders.push(order);
        return Promise.resolve(result);
      },
    };
    const files = { "airframe.yaml": "version: 1\n", "ds/tokens/semantic.tokens.json": "{}\n" };
    const sheets = { text: { "a.css": "", "b.css": "" }, order: ["b.css", "a.css"] };
    expect((await importChanges(core, files, sheets, false)).changes).toEqual({ "ds/tokens/primitive.tokens.json": "{\"a\":1}\n" });
    expect(orders).toEqual([["b.css", "a.css"]]);
    const failing = { importCSS: () => Promise.resolve(clean({ failed: true })) };
    await expect(importChanges(failing, files, sheets, true)).rejects.toThrow(/has errors/);
  });

  it("says where the tokens went once saved, or that they wait for download", () => {
    expect(importedNotice("saved", clean())).toBe(
      "Wrote ds/tokens/primitive.tokens.json and ds/tokens/semantic.tokens.json: imported 2 tokens from 2 declarations (0 non-custom ignored); equivalent in 2 environments across 2 properties. Run Build Outputs to write the platforms' files.",
    );
    expect(importedNotice("pending", clean())).toMatch(/ready to download/);
    expect(importedNotice("failed", clean())).toBeNull();
  });
});
