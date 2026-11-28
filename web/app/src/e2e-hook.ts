// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The e2e tests' way into the app, ported from Starboard's, installed only
// when navigator.webdriver is true (browser automation), and its own chunk
// otherwise never loaded.
// It opens files in a memory host, reads the open memory host's files (and
// no other host's), changes one of them underneath the app as an outside
// editor would (put, again only on a memory host), and runs core.format, so
// a test can compare what the app wrote with core's canonical form. It
// reaches no file a page script could not already have handed the app.

import type { Files } from "@c65llc/airframe-core";

import { getCore } from "./core.ts";
import { MemoryHost } from "./host/memory.ts";
import { app, openMemory } from "./store.ts";

export interface E2EHook {
  open(files: Files, name: string): Promise<void>;
  files(): Promise<Files | null>;
  format(files: Files): Promise<Files>;
  put(path: string, text: string): Promise<void>;
}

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
  };
  (globalThis as unknown as { __airframeE2E: E2EHook }).__airframeE2E = hook;
}
