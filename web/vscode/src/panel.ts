// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The token panel's core, ported in part from Gantry's panel.ts: the page,
// its policy, and the one edit the extension holds. These parts import
// nothing from VS Code at runtime (Project is a type only), so the unit
// tests run them directly; the panel class that wires them to a webview is
// added on top of this file.

import type { EditResult } from "@c65llc/airframe-core";

import type { EmbedConfig } from "../../app/src/host/vscode-messages.ts";

import type { Project } from "./projects.ts";

/** The page asked for a write the extension will not make. */
export class PanelRefusal extends Error {
  override name = "PanelRefusal";
}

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

/**
 * HeldEdit is the one edit result the extension's own core produced and
 * still holds. A write from the page is taken only when it is exactly that
 * result for the same project, so the page can never write text the core
 * did not make. A new hold replaces the old, and the caller clears it
 * once the edit is written.
 */
export class HeldEdit {
  private held: { project: Project; base: Record<string, string | null>; result: EditResult } | undefined;

  hold(project: Project, base: Record<string, string | null>, result: EditResult): void {
    this.held = { project, base, result };
  }

  /** take returns the held edit when changes is exactly its files and generated outputs, else refuses. */
  take(project: Project, changes: Record<string, string>): { base: Record<string, string | null>; result: EditResult } {
    const h = this.held;
    if (!h || h.project !== project) throw new PanelRefusal("The panel holds no such edit.");
    const want: Record<string, string> = { ...h.result.files, ...h.result.generated };
    const keys = Object.keys(changes);
    if (keys.length !== Object.keys(want).length) throw new PanelRefusal("The write is not the edit the panel holds.");
    for (const k of keys) {
      if (!Object.hasOwn(want, k) || want[k] !== changes[k]) {
        throw new PanelRefusal(`The write is not the edit the panel holds: ${k}.`);
      }
    }
    return { base: h.base, result: h.result };
  }

  clear(): void {
    this.held = undefined;
  }
}

/** inScope refuses the first path that is not one of the project's scoped files. */
export function inScope(paths: string[], scoped: ReadonlySet<string>): void {
  for (const p of paths) {
    if (!scoped.has(p)) throw new PanelRefusal(`${p} is outside the project's scope.`);
  }
}
