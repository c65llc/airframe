// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The e2e tests' way into the app, ported from Starboard's, installed only
// when navigator.webdriver is true (browser automation), and its own chunk
// otherwise never loaded.
// It opens files in a memory host, reads the open memory host's files (and
// no other host's), changes one of them underneath the app as an outside
// editor would (put, again only on a memory host), and runs core.format, so
// a test can compare what the app wrote with core's canonical form. It
// also opens files on the desktop app's path, over a stand-in for its Rust
// side (e2e-desktop.ts), and changes a file there as an outside editor
// would. It reaches no file a page script could not already have handed
// the app.

import type { Files } from "@c65llc/airframe-core";

import { getCore } from "./core.ts";
import { StubDesktop } from "./e2e-desktop.ts";
import { DesktopHost } from "./host/desktop.ts";
import { MemoryHost } from "./host/memory.ts";
import { enableStudio } from "./shell-adapter.ts";
import { app, createProject, openDesktopOn, openMemory } from "./store.ts";

export interface E2EHook {
  open(files: Files, name: string): Promise<void>;
  files(): Promise<Files | null>;
  format(files: Files): Promise<Files>;
  put(path: string, text: string): Promise<void>;
  /**
   * Opens files in the desktop app's host, over a stand-in for Rust whose git
   * holds refs (each ref's files, by its full name); studio also turns on the
   * desktop app's workspace chrome, as main.tsx does inside the desktop app.
   */
  desktopOpen(files: Files, name: string, refs?: Record<string, Files>, studio?: boolean): Promise<void>;
  /** Changes a file under the desktop stand-in, as an outside editor would. */
  desktopChange(path: string, text: string): void;
  /** A file's text under the desktop stand-in. */
  desktopText(path: string): string | null;
  /** The commands the page sent the desktop stand-in. */
  desktopCalls(): string[];
  /** Runs New Project in the desktop app's host, over a stand-in for Rust whose dialog picks an empty folder called name. */
  newDesktopProject(profile: string, name: string): Promise<void>;
}

let desktop: StubDesktop | null = null;

export function install(): void {
  const hook: E2EHook = {
    open: (files, name) => openMemory(files, name),
    files: async () => {
      const host = app.host.value;
      return host instanceof MemoryHost ? host.readAll() : null;
    },
    format: async (files) => (await getCore().format(files)).files,
    put: (path, text) => {
      const host = app.host.value;
      if (!(host instanceof MemoryHost)) return Promise.reject(new Error("put changes only a memory host's files"));
      host.put(path, text);
      return Promise.resolve();
    },
    desktopOpen: (files, name, refs, studio = false) => {
      desktop = new StubDesktop(files, name, refs);
      const bridge = desktop.bridge();
      if (studio) enableStudio(bridge, host => host instanceof DesktopHost ? host.rootId : undefined);
      return openDesktopOn(bridge);
    },
    desktopChange: (path, text) => desktop?.change(path, text),
    desktopText: (path) => desktop?.text(path) ?? null,
    desktopCalls: () => desktop?.calls.map(([c]) => c) ?? [],
    newDesktopProject: (profile, name) => {
      desktop = new StubDesktop({}, name);
      return createProject(profile, desktop.bridge());
    },
  };
  (globalThis as unknown as { __airframeE2E: E2EHook }).__airframeE2E = hook;
}
