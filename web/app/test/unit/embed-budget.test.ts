// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// What the VS Code webview's build (vite.config.embed.ts) may hold, measured
// on dist-embed/. The panel shows three views and its core is the
// extension's, so the build must carry no WebAssembly, no service worker
// and no other view, and must call the core only through the methods the
// extension's guard (CORE_FNS) lets through. Without a build there is
// nothing to measure, so the suite skips and says so; in CI (CI set) a
// missing build fails it, so it is never skipped there.

import { existsSync, readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

import { describe, expect, it } from "vitest";

import { CORE_FNS } from "../../src/host/vscode-messages.ts";

const embed = fileURLToPath(new URL("../../dist-embed/", import.meta.url));
const pwa = fileURLToPath(new URL("../../dist/", import.meta.url));
const appRoot = fileURLToPath(new URL("../../", import.meta.url));

/** Every file under dir, as paths relative to it. */
function walk(dir: string, rel = ""): string[] {
  return readdirSync(join(dir, rel), { withFileTypes: true }).flatMap((e) =>
    e.isDirectory() ? walk(dir, join(rel, e.name)) : [join(rel, e.name)],
  );
}

/** UI markers identify excluded views; RPC method names also occur in guards. */
const EXCLUDED = [
  { view: "specimen", marker: "Specimen" },
  { view: "components", marker: "Component inventory" },
  { view: "diff", marker: "diff --format json" },
];

describe("the embed's themes", () => {
  // The webview follows the editor's theme through data-theme (src/embed.tsx), not the OS's.
  const css = readFileSync(`${appRoot}src/generated/chrome.css`, "utf8");

  it("writes the dark theme under data-theme, and lets data-theme=light win over a dark OS", () => {
    expect(css).toMatch(/:root\[data-theme='dark'\] \{[^}]*--bg-window: oklch\(23\.5% 0 0\);/);
    expect(css).toContain(":root:not([data-theme='light'])");
  });
});

if (!existsSync(`${embed}embed.js`) && process.env["CI"]) {
  describe("embed build", () => {
    it("has a build to measure", () => {
      expect.fail(`no build at ${embed}: CI must run \`pnpm build:embed\` before the tests`);
    });
  });
} else if (!existsSync(`${embed}embed.js`)) {
  describe.skip(`embed build: skipped, no build at ${embed} (run \`pnpm build:embed\` in web/app first)`, () => {
    it("measures nothing without a build", () => undefined);
  });
} else {
  describe("embed build", () => {
    const files = walk(embed);
    const js = files.filter((f) => f.endsWith(".js"));
    const text = (f: string) => readFileSync(join(embed, f), "utf8");
    const all = js.map(text).join("\n");

    it("is named as the panel's page links it", () => {
      expect(files).toContain("embed.js");
      expect(files).toContain("embed.css");
    });

    it("holds exactly one script, which the panel's nonce-only CSP loads", () => {
      expect(js).toEqual(["embed.js"]);
    });

    it("dist-embed holds no wasm and no service worker", () => {
      expect(files.filter((f) => /\.wasm$|sw\.js|workbox/.test(f))).toEqual([]);
      // Nor does any chunk name one.
      expect(all).not.toMatch(/serviceWorker\.register|WebAssembly\.(instantiate|compile)/);
    });

    it("the bundle carries only the three views", () => {
      const pwaJs = existsSync(`${pwa}assets`)
        ? walk(`${pwa}assets`)
            .filter((f) => f.endsWith(".js"))
            .map((f) => readFileSync(join(pwa, "assets", f), "utf8"))
            .join("\n")
        : null;
      for (const { view, marker } of EXCLUDED) {
        // Each marker is in the PWA's build, or its absence here proves nothing.
        if (pwaJs !== null) expect(pwaJs, `the PWA's build holds ${view}'s marker ${marker}`).toContain(marker);
        expect(all, `the embed holds the ${view} view`).not.toContain(marker);
      }
    });

    it("the bundle calls only CORE_FNS", () => {
      // The getter minifies to a short name; the call to matrix, which the
      // Contrast view makes, names it, and every call through it is read.
      const getter = /([\w$]+)\(\)\.matrix\(/.exec(all)?.[1];
      expect(getter, "the call getCore().matrix(files)").toBeDefined();
      const called = new Set([...all.matchAll(new RegExp(`(?<![\\w$.])${getter?.replace("$", "\\$")}\\(\\)\\.([\\w$]+)\\(`, "g"))].map((m) => m[1]));
      expect([...called].sort()).toEqual(expect.arrayContaining(["find", "matrix", "show", "tokenSet", "values"]));
      const outside = [...called].filter((fn) => !(CORE_FNS as readonly string[]).includes(fn as string));
      expect(outside, "core calls the extension's guard refuses").toEqual([]);
    });

    it("state.ts, which is handed the core, calls only CORE_FNS", () => {
      // The one module that holds the core as a parameter, so no getCore() names it.
      const called = new Set([...readFileSync(`${appRoot}src/state.ts`, "utf8").matchAll(/\bcore\.(\w+)\(/g)].map((m) => m[1]));
      expect(called.size).toBeGreaterThan(0);
      expect([...called].filter((fn) => !(CORE_FNS as readonly string[]).includes(fn as string))).toEqual([]);
    });

    it("the stylesheet follows the editor's theme", () => {
      const css = text("embed.css");
      // The minifier drops the attribute value's quotes.
      expect(css).toMatch(/data-theme="?dark"?\]/);
      expect(css).toMatch(/data-theme="?light"?\]/);
    });
  });
}
