// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// A stand-in for the desktop app's Rust side, for the e2e tests alone (the
// e2e hook's chunk), ported from Gantry's e2e-tauri.ts: it answers the
// commands the desktop host sends, as web/desktop/src-tauri/src/main.rs
// does, over files held in memory, and lets a test change a file as an
// outside editor would, which sends files-changed as Rust's watcher does
// (in scope only). So the PWA runs its desktop path in a plain browser: the
// real DesktopHost, its guards and the follow-changes path, with only the
// file I/O stood in for.

import type { Bridge } from "./host/desktop.ts";

/** StubDesktop is one opened root (id 0) of files in memory, and the events sent to the page. */
export class StubDesktop {
  private files = new Map<string, { text: string; mtime: number }>();
  private listeners = new Map<string, Set<(e: { payload: unknown }) => void>>();
  private clock = 1;
  private scope: { dirs: string[]; files: string[] } | null = null;
  private readonly name: string;
  /** Every command the page sent, in order, with its arguments. */
  readonly calls: [string, Record<string, unknown>][] = [];

  constructor(files: Record<string, string>, name: string) {
    this.name = name;
    for (const [path, text] of Object.entries(files)) this.put(path, text);
  }

  private put(path: string, text: string): void {
    this.files.set(path, { text, mtime: this.clock++ });
  }

  /** emit sends event to the page, as Rust's emit does. */
  emit(event: string, payload: unknown): void {
    for (const h of this.listeners.get(event) ?? []) h({ payload });
  }

  /** inScope is the watcher's filter: the folders and files the page last said it reads. */
  private inScope(path: string): boolean {
    const s = this.scope;
    return s === null || s.files.includes(path) || s.dirs.some((d) => d === "." || path.startsWith(`${d}/`));
  }

  /** change writes path as an outside editor would, and sends files-changed when the watcher would. */
  change(path: string, text: string): void {
    this.put(path, text);
    if (this.inScope(path)) this.emit("files-changed", { rootId: 0, paths: [path], truncated: false });
  }

  /** text is a file's text now. */
  text(path: string): string | null {
    return this.files.get(path)?.text ?? null;
  }

  bridge(): Bridge {
    return {
      invoke: (cmd, args = {}) => this.invoke(cmd, args),
      listen: (event, handler) => {
        const set = this.listeners.get(event) ?? new Set();
        set.add(handler);
        this.listeners.set(event, set);
        return Promise.resolve(() => void set.delete(handler));
      },
    };
  }

  private invoke(cmd: string, a: Record<string, unknown>): Promise<unknown> {
    this.calls.push([cmd, a]);
    const path = String(a["path"] ?? "");
    const entry = this.files.get(path);
    switch (cmd) {
      case "open_dialog":
        return Promise.resolve({ rootId: 0, name: this.name });
      case "recents":
        return Promise.resolve([]);
      case "walk": {
        const dir = String(a["dir"]);
        const skipped = (p: string) => p.split("/").some((s) => s === ".git" || s === "node_modules");
        return Promise.resolve([...this.files.keys()].filter((p) => !skipped(p) && (dir === "." || p.startsWith(`${dir}/`))).sort());
      }
      case "read_text":
        return Promise.resolve(entry ? entry.text : null);
      case "stat":
        return Promise.resolve(entry ? { mtime: entry.mtime, size: new TextEncoder().encode(entry.text).length } : null);
      case "write": {
        const changes = a["changes"] as Record<string, string>;
        for (const [p, text] of Object.entries(changes)) this.put(p, text);
        return Promise.resolve(Object.keys(changes).sort());
      }
      case "refresh":
        this.emit("files-changed", { rootId: 0, paths: [], truncated: false });
        return Promise.resolve(null);
      case "set_scope":
        this.scope = { dirs: a["dirs"] as string[], files: a["files"] as string[] };
        return Promise.resolve(null);
      default:
        return Promise.reject({ name: "UnknownCommand", message: `the stand-in has no command ${cmd}` });
    }
  }
}
