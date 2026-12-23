// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// A stand-in for the desktop app's Rust side, for the e2e tests alone (the
// e2e hook's chunk), ported from Gantry's e2e-tauri.ts: it answers the
// commands the desktop host sends, as web/desktop/src-tauri/src/main.rs
// does, over files held in memory, and lets a test change a file as an
// outside editor would, which sends files-changed as Rust's watcher does
// (in scope only). So the PWA runs its desktop path in a plain browser: the
// real DesktopHost, its guards and the follow-changes path, with only the
// file I/O stood in for. Its git is a map of refs to files.

import type { Bridge } from "./host/desktop.ts";

/** StubDesktop is one opened root (id 0) of files in memory, and the events sent to the page. */
export class StubDesktop {
  private files = new Map<string, { text: string; mtime: number }>();
  private listeners = new Map<string, Set<(e: { payload: unknown }) => void>>();
  private clock = 1;
  private scope: { dirs: string[]; files: string[] } | null = null;
  private readonly name: string;
  /** The repository's branches and tags, by full name, and each one's files. */
  private readonly refs: Record<string, Record<string, string>>;
  private readonly commits = new Map<string, string>();
  /** Every command the page sent, in order, with its arguments. */
  readonly calls: [string, Record<string, unknown>][] = [];

  constructor(files: Record<string, string>, name: string, refs: Record<string, Record<string, string>> = {}) {
    this.name = name;
    this.refs = refs;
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
      case "initialize_project": {
        // Rust's dialog picks an empty folder: the stand-in starts with no files.
        if (this.files.size > 0) return Promise.reject({ name: "ProjectCreationError", message: "The folder is not empty. Choose an empty folder and retry New Project." });
        for (const [p, text] of Object.entries(a["files"] as Record<string, string>)) this.put(p, text);
        return Promise.resolve({ rootId: 0, name: this.name });
      }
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
        const changes = a["changes"] as Record<string, string | null>;
        for (const [p, text] of Object.entries(changes)) {
          if (text === null) this.files.delete(p);
          else this.put(p, text);
        }
        return Promise.resolve(Object.keys(changes).sort());
      }
      case "refresh":
        this.emit("files-changed", { rootId: 0, paths: [], truncated: false });
        return Promise.resolve(null);
      case "set_scope":
        this.scope = { dirs: a["dirs"] as string[], files: a["files"] as string[] };
        return Promise.resolve(null);
      case "git_refs": {
        const list = (kind: string) =>
          Object.keys(this.refs)
            .filter((n) => n.startsWith(`refs/${kind}/`))
            .sort()
            .map((name) => ({ name, short: name.slice(`refs/${kind}/`.length) }));
        return Promise.resolve({ branches: list("heads"), tags: list("tags"), current: "refs/heads/main" in this.refs ? "refs/heads/main" : null });
      }
      case "git_list": {
        const name = String(a["name"]);
        const files = this.refs[name];
        if (!files) return Promise.reject({ name: "RefError", message: `ref ${JSON.stringify(name)}: is not one of this repository's branches or tags` });
        const commit = (Object.keys(this.refs).indexOf(name) + 1).toString(16).padStart(40, "0");
        this.commits.set(commit, name);
        return Promise.resolve({ commit, files: Object.entries(files).map(([p, t]) => ({ path: p, size: new TextEncoder().encode(t).length })) });
      }
      case "git_read": {
        const files = this.refs[this.commits.get(String(a["commit"])) ?? ""];
        if (!files) return Promise.reject({ name: "RefError", message: "not a commit this project resolved" });
        const paths = a["paths"] as string[];
        return Promise.resolve({
          files: Object.fromEntries(paths.filter((p) => p in files).map((p) => [p, files[p]])),
          missing: paths.filter((p) => !(p in files)),
        });
      }
      case "git_access_state":
      case "git_access_set":
        return Promise.resolve({ denied: a["denied"] === true, locked: null, problem: null });
      case "cli_run": {
        // Rust's confirmation, then the CLI: status passes, update fails, and vendor is declined.
        const ran = (code: number, stdout: string, stderr = "") => ({ command: `airframe ${String(a["action"]).replace("-", " ")}`, code, stdout, stderr, truncated: false, timedOut: false });
        if (a["action"] === "extends-vendor") return Promise.resolve(null);
        if (a["action"] === "extends-update") return Promise.resolve(ran(1, "", "airframe extends update: could not fetch the base\n"));
        return Promise.resolve(ran(0, "base: pinned, vendored copy matches the lock\n"));
      }
      default:
        return Promise.reject({ name: "UnknownCommand", message: `the stand-in has no command ${cmd}` });
    }
  }
}
