// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// FakeDesktop answers the desktop app's commands as main.rs does, for one
// root (id 0) of files in memory, for the desktop host's tests (ported
// from Gantry's host-tauri test).

import type { Bridge } from "../../src/host/desktop.ts";

export class FakeDesktop {
  files = new Map<string, { text: string; mtime: number }>();
  calls: [string, Record<string, unknown>][] = [];
  listeners = new Map<string, ((e: { payload: unknown }) => void)[]>();
  clock = 1;
  picked = true;
  recents = [{ path: "/home/someone/proj", name: "proj", openedAt: 5 }];
  /** A refusal the next write answers with, as Rust would. */
  refuseWrite: { name: string; message: string } | undefined;

  constructor(files: Record<string, string>) {
    for (const [p, v] of Object.entries(files)) this.put(p, v);
  }

  put(path: string, text: string): void {
    this.files.set(path, { text, mtime: this.clock++ });
  }

  emit(event: string, payload: unknown): void {
    for (const h of this.listeners.get(event) ?? []) h({ payload });
  }

  called(cmd: string): Record<string, unknown>[] {
    return this.calls.filter(([c]) => c === cmd).map(([, a]) => a);
  }

  bridge(): Bridge {
    return {
      invoke: (cmd, args = {}) => this.invoke(cmd, args),
      listen: (event, handler) => {
        const list = this.listeners.get(event) ?? [];
        list.push(handler);
        this.listeners.set(event, list);
        return Promise.resolve(() => {
          this.listeners.set(event, (this.listeners.get(event) ?? []).filter((h) => h !== handler));
        });
      },
    };
  }

  invoke(cmd: string, args: Record<string, unknown>): Promise<unknown> {
    this.calls.push([cmd, args]);
    const path = args["path"] as string;
    const refuse = (name: string, message = name) => Promise.reject({ name, message });
    if ("rootId" in args && args["rootId"] !== 0) return refuse("UnknownRootError");
    switch (cmd) {
      case "open_dialog":
        return Promise.resolve(this.picked ? { rootId: 0, name: "proj" } : null);
      case "open_recent":
        return this.recents.some((r) => r.path === path) ? Promise.resolve({ rootId: 0, name: "proj" }) : refuse("NotRecentError");
      case "recents":
        return Promise.resolve(this.recents);
      case "walk": {
        const dir = args["dir"] as string;
        return Promise.resolve([...this.files.keys()].filter((p) => dir === "." || p.startsWith(`${dir}/`)).sort());
      }
      case "read_text":
        return Promise.resolve(this.files.get(path)?.text ?? null);
      case "stat": {
        const e = this.files.get(path);
        return Promise.resolve(e ? { mtime: e.mtime, size: new TextEncoder().encode(e.text).length } : null);
      }
      case "write": {
        if (this.refuseWrite) {
          const r = this.refuseWrite;
          this.refuseWrite = undefined;
          return Promise.reject(r);
        }
        const changes = args["changes"] as Record<string, string>;
        for (const [p, t] of Object.entries(changes)) this.put(p, t);
        return Promise.resolve(Object.keys(changes).sort());
      }
      case "refresh":
        this.emit("files-changed", { rootId: 0, paths: [], truncated: false });
        return Promise.resolve(null);
      case "set_scope":
        return Promise.resolve(null);
    }
    return refuse("UnknownCommand", `no command ${cmd}`);
  }
}
