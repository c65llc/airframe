// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Airframe's ShellHost (shell-host.ts): what the shared shell
// (components/AppShell.tsx, views/Open.tsx, shell.ts) knows of Airframe.
// This file is Airframe's own; the shell files are the same in Starboard
// and Gantry, whose adapters say the same things of them.

import { signal } from "@preact/signals";

import { ExternalLink } from "./components/ExternalLink.tsx";
import { getCore } from "./core.ts";
import { ReadonlyHost } from "./host/readonly.ts";
import type { Route } from "./router.ts";
import type { MenuCommand } from "./menu-commands.ts";
import { built, formatted } from "./project-commands.ts";
import type { ShellHost } from "./shell-host.ts";
import { subtitle } from "./shell.ts";
import { app, cliSetup, desktop, desktopRecents, exportForFigma, nativeMenu, openDesktopFolder, openDesktopRecent } from "./store.ts";

/**
 * subtitleFor is what the toolbar says under the project's name: whether
 * the edits are on disk (Saved, Saving…, or View only), then the
 * selection as the current view says it (shell.ts subtitle).
 */
export function subtitleFor(r: Route, readonly: boolean): string {
  const state = readonly ? "View only" : app.dirty.value.size > 0 ? "Saving…" : "Saved";
  const what = r.name === "tokens" && r.token ? r.token : subtitle.value;
  return what ? `${state} · ${what}` : state;
}

/**
 * airframeCommands is Airframe's own commands for both menus: in Project,
 * the CLI's project commands (`airframe fmt`, `airframe build`) on the open
 * project, each writing only the files it changes, and Export for Figma. The editor's panel in
 * VS Code leaves them to the extension's own core.
 */
export function airframeCommands(): MenuCommand[] {
  const host = app.host.value;
  if (!host || host.kind === "vscode") return [];
  return [
    { id: "format", label: "Format Files", menu: "project", run: () => void app.applyTidy("formatted", (f) => formatted(getCore(), f)) },
    { id: "build", label: "Build Outputs", menu: "project", run: () => void app.applyTidy("built", (f) => built(getCore(), f)) },
    // Export for Figma writes the folder Figma's variables import reads (store.ts exportForFigma).
    { id: "export-figma", label: "Export for Figma", menu: "project", separator: true, run: () => void exportForFigma() },
  ];
}

/**
 * Counts each open the desktop app's own ways made, or tried: opening moves
 * a checkout to the top of its recent list, and one that has moved or gone
 * leaves it, so the start screen reads the list again after each.
 */
const recentsChanged = signal(0);
const afterOpen = (open: Promise<void>) =>
  open.finally(() => {
    recentsChanged.value++;
  });

/** The desktop app's recents, from Rust; one object, so the start screen reads them once per change. */
const desktopList = { recents: () => desktopRecents() };

export const shellHost: ShellHost = {
  name: "Airframe",
  tagline: "Design tokens, as typed source files.",
  docs: "https://airframe.uijig.com/guides/app/",
  source: "https://github.com/c65llc/airframe",
  iconUrl: `${import.meta.env.BASE_URL}icons/icon-192.png`,
  projectFile: "airframe.yaml",

  views: [
    { label: "Tokens", to: { name: "tokens" }, match: ["tokens", "tokenEdit", "usages"] },
    { label: "Modes", to: { name: "modes" }, match: ["modes"] },
    { label: "Contrast", to: { name: "contrast" }, match: ["contrast"] },
    { label: "Components", to: { name: "components" }, match: ["components", "componentEdit"] },
    { label: "Diff", to: { name: "diff" }, match: ["diff"] },
    { label: "Specimen", to: { name: "specimen" }, match: ["specimen"] },
  ],
  subtitle: subtitleFor,
  problems: { to: { name: "lint" }, isView: true },
  commands: airframeCommands,
  nativeMenu,

  // ExternalLink knows the desktop app itself (plain text there), so the shell's externalLinks is not needed.
  ExternalLink: ({ href, children }) => ExternalLink({ href, children }),

  desktop: () => (desktop ? desktopList : null),
  desktopRecentsChanged: () => recentsChanged.value,
  // Arrows, not the functions themselves: the shell and the store import each other, so read them when called.
  openDesktopFolder: () => afterOpen(openDesktopFolder()),
  openDesktopRecent: (path) => afterOpen(openDesktopRecent(path)),
  // The desktop app's File menu opens a folder with ⌘O (src-tauri/src/menu.rs).
  openFolderKbd: "⌘O",
  cliSetup: () => cliSetup,

  // A recent folder's row says only how it lints.
  recentCounts: () => null,
  notice: () => null,

  pendingChanges: () => {
    const host = app.host.value;
    if (!(host instanceof ReadonlyHost)) return 0;
    return host.downloadSummary().length;
  },
};
