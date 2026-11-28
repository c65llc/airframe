// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The PWA, served from /app/ (ported from Starboard's). Preact's JSX is
// compiled by Vite itself (tsconfig's jsxImportSource), so no Preact
// plugin is needed. The build adds the Content-Security-Policy the
// deployment will send as a meta tag, and `vite preview` also sends it as a
// header, as the deployment will: a meta tag does not reach workers, so
// only the header puts the core's worker under it in the e2e tests.

import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

import { defineConfig } from "vite";
import type { Plugin } from "vite";
import { VitePWA } from "vite-plugin-pwa";

const base = "/app/";

// The version the header shows: AIRFRAME_VERSION, which a release build
// sets to the release tag; else the newest stable release tag reachable
// from HEAD; else "dev". Never package.json's version, which no release
// bumps.
const RELEASE = /^v\d+\.\d+\.\d+$/;
function appVersion(): string {
  const env = process.env.AIRFRAME_VERSION?.trim();
  if (env) {
    if (!RELEASE.test(env) && env !== "dev") throw new Error(`AIRFRAME_VERSION must be vX.Y.Z or dev, got ${env}`);
    return env;
  }
  try {
    const tag = execFileSync("git", ["describe", "--tags", "--abbrev=0", "--match", "v[0-9]*.[0-9]*.[0-9]*", "--exclude", "*-*"], {
      cwd: fileURLToPath(new URL(".", import.meta.url)),
      encoding: "utf8",
      stdio: ["ignore", "pipe", "ignore"],
    }).trim();
    if (RELEASE.test(tag)) return tag;
  } catch {
    // No tag reachable (a shallow clone, or a fork without tags).
  }
  return "dev";
}

export const CSP = [
  "default-src 'self'",
  "script-src 'self' 'wasm-unsafe-eval'",
  "style-src 'self'",
  "img-src 'self' data:",
  "font-src 'self'",
  "connect-src 'self'",
  "worker-src 'self'",
].join("; ");

/** cspMeta puts the CSP first in <head> of the built page. */
function cspMeta(): Plugin {
  return {
    name: "airframe-csp-meta",
    apply: "build",
    transformIndexHtml: {
      order: "post",
      handler: (html) =>
        html.replace("<head>", `<head>\n    <meta http-equiv="Content-Security-Policy" content="${CSP}" />`),
    },
  };
}

/**
 * coreAssets serves and emits airframe.wasm and wasm_exec.js as
 * <base>core/…, side by side as @c65llc/airframe-core expects: wasm_exec.js
 * must sit beside the module, so neither is content-hashed (the service
 * worker's precache revisions version them instead).
 */
function coreAssets(): Plugin {
  const files: Record<string, string> = {
    "airframe.wasm": "application/wasm",
    "wasm_exec.js": "text/javascript",
  };
  const source = (name: string) => fileURLToPath(import.meta.resolve(`@c65llc/airframe-core/${name}`));
  return {
    name: "airframe-core-assets",
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        const name = req.url?.startsWith(`${base}core/`) ? req.url.slice(`${base}core/`.length).split("?")[0] : undefined;
        const type = name ? files[name] : undefined;
        if (!name || !type) return next();
        res.setHeader("Content-Type", type);
        res.end(readFileSync(source(name)));
      });
    },
    generateBundle() {
      for (const name of Object.keys(files)) {
        this.emitFile({ type: "asset", fileName: `core/${name}`, source: readFileSync(source(name)) });
      }
    },
  };
}

export default defineConfig({
  base,
  define: { __APP_VERSION__: JSON.stringify(appVersion()) },
  // testdata/consumers (the example) and site/assets (the fonts) are bundled from outside web/app.
  server: { fs: { allow: [fileURLToPath(new URL("../..", import.meta.url))] } },
  preview: { headers: { "Content-Security-Policy": CSP } },
  worker: { format: "es" },
  // assetsInlineLimit 0: no asset becomes a data: URL, which the CSP's
  // font-src 'self' would refuse.
  build: { target: "es2022", sourcemap: true, assetsInlineLimit: 0 },
  plugins: [
    cspMeta(),
    coreAssets(),
    VitePWA({
      registerType: "prompt",
      injectRegister: false,
      includeAssets: ["favicon.svg", "airframe-mark.svg", "icons/*.png"],
      manifest: {
        name: "Airframe",
        short_name: "Airframe",
        description: "Browse, check and edit a design system's tokens and components, kept as plain text in its repository.",
        start_url: base,
        scope: base,
        display: "standalone",
        background_color: "#101E30",
        theme_color: "#101E30",
        icons: [
          { src: "favicon.svg", sizes: "any", type: "image/svg+xml" },
          { src: "icons/icon-192.png", sizes: "192x192", type: "image/png" },
          { src: "icons/icon-512.png", sizes: "512x512", type: "image/png" },
          { src: "icons/icon-maskable-512.png", sizes: "512x512", type: "image/png", purpose: "maskable" },
        ],
      },
      workbox: {
        // The app, the WebAssembly core, the example and the fonts.
        globPatterns: ["**/*.{js,css,html,svg,png,webmanifest,wasm,woff2}"],
        maximumFileSizeToCacheInBytes: 12 * 1024 * 1024,
        cleanupOutdatedCaches: true,
        // The page is precached as the URL the server answers, ./ (that is
        // /app/), not index.html: the site redirects /app/index.html to
        // /app/, and a redirect drops the precache's cache-busting
        // __WB_REVISION__ query, so the entry could hold another build's
        // page (Starboard issue #18).
        manifestTransforms: [
          (entries) => ({ manifest: entries.map((e) => (e.url === "index.html" ? { ...e, url: "./" } : e)), warnings: [] }),
        ],
        navigateFallback: base,
      },
    }),
  ],
});
