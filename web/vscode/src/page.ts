// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The token panel's page and its Content-Security-Policy. They need nothing
// from the editor, so they live apart from panel.ts (which imports vscode):
// the browser tests build the very page the panel serves, under the very
// policy, from here.

import type { EmbedConfig } from "../../app/src/host/vscode-messages.ts";

/** The page's parts, as webview URIs, and what it shows. */
export interface PageParts {
  cspSource: string;
  nonce: string;
  script: string;
  style: string;
  config: EmbedConfig;
}

/**
 * csp is the page's Content-Security-Policy: only the nonce'd bundle runs,
 * and styles, fonts and images come from the extension's own files (or
 * blob:/data: images). There is no wasm and no network: the core runs in
 * the extension, never in the page.
 */
export function csp(cspSource: string, nonce: string): string {
  return [
    "default-src 'none'",
    `script-src 'nonce-${nonce}'`,
    `style-src ${cspSource}`,
    `font-src ${cspSource}`,
    `img-src ${cspSource} blob: data:`,
  ].join("; ");
}

function escapeHtml(s: string): string {
  return s.replace(/[&<>"']/g, (c) => `&#${c.charCodeAt(0)};`);
}

/**
 * pageHtml is the panel's page. The config rides in an inert JSON script
 * (the bundle reads its text) with every "<" escaped, so no project name
 * can close the script.
 */
export function pageHtml(p: PageParts): string {
  const config = JSON.stringify(p.config).replace(/</g, "\\u003c");
  return [
    "<!doctype html>",
    '<html lang="en">',
    "<head>",
    '<meta charset="utf-8" />',
    `<meta http-equiv="Content-Security-Policy" content="${escapeHtml(csp(p.cspSource, p.nonce))}" />`,
    '<meta name="viewport" content="width=device-width, initial-scale=1" />',
    `<link rel="stylesheet" href="${escapeHtml(p.style)}" />`,
    "<title>Airframe Tokens</title>",
    "</head>",
    "<body>",
    '<div id="app"></div>',
    `<script type="application/json" id="airframe-embed">${config}</script>`,
    `<script type="module" nonce="${escapeHtml(p.nonce)}" src="${escapeHtml(p.script)}"></script>`,
    "</body>",
    "</html>",
  ].join("\n");
}
