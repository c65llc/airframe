// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The embed build: src/embed.tsx, the Tokens, Contrast and token-edit
// views for VS Code's webview, into dist-embed/ as embed.js and embed.css
// (fixed names, which the extension's panel page links). It is a build of its own, so the PWA's bundle is
// untouched. Three modules are swapped in: src/core.ts becomes
// src/embed/core.ts (core is the extension's, over postMessage, so no wasm
// ships here), src/core-outputs.ts becomes src/embed/core-outputs.ts (that
// core has no scope or build) and virtual:pwa-register a stub (a webview has no service
// worker). The stylesheet needs no change: the app follows
// prefers-color-scheme, which in a webview is the operating system's, not
// the editor's theme, but src/generated/chrome.css also writes each theme
// under the data-theme attribute that src/embed.tsx sets from the
// editor's (web/app/airframe.yaml's appearance mode). web/vscode's
// esbuild.mjs runs this build and copies dist-embed/ into the extension.

import { fileURLToPath } from "node:url";

import { defineConfig, normalizePath } from "vite";
import type { Plugin } from "vite";

const src = (path: string) => fileURLToPath(new URL(`src/${path}`, import.meta.url));

/** embedModules swaps the PWA's core and service-worker modules for the embed's. */
function embedModules(): Plugin {
  // Compared as Vite ids: on Windows a resolved id has forward slashes
  // (D:/…/core.ts) where fileURLToPath gives backslashes.
  const swapped = new Map(["core.ts", "core-outputs.ts"].map((file) => [normalizePath(src(file)), src(`embed/${file}`)]));
  return {
    name: "airframe-embed-modules",
    enforce: "pre",
    async resolveId(source, importer, options) {
      if (source === "virtual:pwa-register") return src("embed/pwa-register.ts");
      const resolved = await this.resolve(source, importer, { ...options, skipSelf: true });
      return (resolved && swapped.get(normalizePath(resolved.id))) ?? null;
    },
  };
}

export default defineConfig({
  base: "./",
  define: { __APP_VERSION__: JSON.stringify("embed"), __E2E_HOOK__: JSON.stringify(false) },
  publicDir: false,
  plugins: [embedModules()],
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
