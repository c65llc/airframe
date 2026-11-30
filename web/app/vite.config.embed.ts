// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The embed build: src/embed.tsx, the Tokens, Contrast and token-edit
// views for VS Code's webview, into dist-embed/ as embed.js and embed.css
// (fixed names, which the extension's panel page links) with the fonts
// under assets/. It is a build of its own, so the PWA's bundle is
// untouched. Two modules are swapped in: src/core.ts becomes
// src/embed/core.ts (core is the extension's, over postMessage, so no wasm
// ships here) and virtual:pwa-register a stub (a webview has no service
// worker). A third change is to the stylesheet: the app follows
// prefers-color-scheme, which in a webview is the operating system's, not
// the editor's theme, so each theme is also written under a data-theme
// attribute that src/embed.tsx sets from the editor's. web/vscode's
// esbuild.mjs runs this build and copies dist-embed/ into the extension.

import { fileURLToPath } from "node:url";

import { defineConfig, normalizePath } from "vite";
import type { Plugin } from "vite";

const src = (path: string) => fileURLToPath(new URL(`src/${path}`, import.meta.url));

/** embedModules swaps the PWA's core and service-worker modules for the embed's. */
function embedModules(): Plugin {
  // Compared as Vite ids: on Windows a resolved id has forward slashes
  // (D:/…/core.ts) where fileURLToPath gives backslashes.
  const core = normalizePath(src("core.ts"));
  return {
    name: "airframe-embed-modules",
    enforce: "pre",
    async resolveId(source, importer, options) {
      if (source === "virtual:pwa-register") return src("embed/pwa-register.ts");
      const resolved = await this.resolve(source, importer, { ...options, skipSelf: true });
      return resolved && normalizePath(resolved.id) === core ? src("embed/core.ts") : null;
    },
  };
}

/** The text between the braces that open at index open of css. */
function blockBody(css: string, open: number): string {
  let depth = 0;
  for (let i = open; i < css.length; i++) {
    if (css[i] === "{") depth++;
    else if (css[i] === "}" && --depth === 0) return css.slice(open + 1, i);
  }
  throw new Error("a block in tokens.css is not closed");
}

/** declarations is the `--name: value;` declarations in body, by name. */
function declarations(body: string): Map<string, string> {
  return new Map([...body.matchAll(/(--[\w-]+)\s*:\s*([^;]+);/g)].map((m) => [m[1] as string, (m[2] as string).trim()]));
}

/**
 * themeAttribute appends, to tokens.css, the colours of its dark theme (the
 * prefers-color-scheme block) under :root[data-theme="dark"] and the
 * light ones under :root[data-theme="light"], so the two themes stay
 * written once, in tokens.css. The attribute's selector is the more
 * specific, so it wins over the media query either way.
 */
export function themeAttribute(css: string): string {
  const media = css.indexOf("@media (prefers-color-scheme: dark)");
  if (media < 0) throw new Error("tokens.css has no dark theme to follow");
  const dark = declarations(blockBody(css, css.indexOf("{", css.indexOf(":root", media))));
  const light = declarations(blockBody(css, css.indexOf("{", css.indexOf(":root"))));
  const rule = (theme: string, values: Map<string, string>) => {
    const lines = [...dark.keys()].map((k) => {
      const v = values.get(k);
      // A role the dark theme redefines must have a light value to return to.
      if (v === undefined) throw new Error(`tokens.css gives ${k} no ${theme} value`);
      return `  ${k}: ${v};`;
    });
    return `:root[data-theme="${theme}"] {\n  color-scheme: ${theme};\n${lines.join("\n")}\n}\n`;
  };
  return `${css}\n${rule("dark", dark)}${rule("light", light)}`;
}

/** embedTheme applies themeAttribute to tokens.css in this build only. */
function embedTheme(): Plugin {
  const tokens = normalizePath(src("tokens.css"));
  return {
    name: "airframe-embed-theme",
    enforce: "pre",
    transform(code, id) {
      return normalizePath(id.split("?")[0] ?? "") === tokens ? themeAttribute(code) : null;
    },
  };
}

export default defineConfig({
  base: "./",
  define: { __APP_VERSION__: JSON.stringify("embed"), __E2E_HOOK__: JSON.stringify(false) },
  publicDir: false,
  plugins: [embedModules(), embedTheme()],
  build: {
    target: "es2022",
    outDir: "dist-embed",
    emptyOutDir: true,
    // No data: URLs (the panel's CSP refuses them for fonts) and no
    // modulepreload polyfill, which would fetch.
    assetsInlineLimit: 0,
    modulePreload: false,
    rollupOptions: {
      input: src("embed.tsx"),
      output: {
        entryFileNames: "embed.js",
        // One script: the panel's CSP allows only the nonced one, so a lazy chunk would never load.
        inlineDynamicImports: true,
        assetFileNames: (info) => (info.names.some((n) => n.endsWith(".css")) ? "embed.css" : "assets/[name]-[hash][extname]"),
      },
    },
  },
});
