// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// An in-memory host, ported from Starboard's: the tests' project, and
// "Explore the example", which opens testdata/consumers as bundled at
// build time. Each write
// advances a counter that stands in for the modified time, so the app's
// changed-on-disk check works here as on a real folder; put and remove are
// how a test plays an editor changing a file underneath the app.

import { byteLength, checkChanges, checkPath, CONFIG_FILE, NoProjectError } from "./host.ts";
import { OwnFiles } from "../undo-steps.ts";
import type { Files, Host, Stamp } from "./host.ts";

export interface MemoryOptions {
  name: string;
  /** false makes write collect nothing and change nothing, as a view-only host's would (default true). */
  canWrite?: boolean;
}

interface Entry {
  text: string;
  mtime: number;
}

export class MemoryHost implements Host {
  readonly kind = "memory";
  readonly name: string;
  readonly canWrite: boolean;
  private readonly files = new Map<string, Entry>();
  private clock = 0;
  private readonly own = new OwnFiles();

  constructor(files: Files, opts: MemoryOptions) {
    this.name = opts.name;
    this.canWrite = opts.canWrite ?? true;
    for (const [path, text] of Object.entries(files)) this.put(path, text);
  }

  /** readAll is every file; like the folder hosts, it refuses a project without airframe.yaml (NoProjectError). */
  readAll(): Promise<Files> {
    if (!this.files.has(CONFIG_FILE)) return Promise.reject(new NoProjectError(this.name));
    const out: Files = {};
    for (const [path, entry] of this.files) out[path] = entry.text;
    return Promise.resolve(out);
  }

  read(path: string): Promise<string | null> {
    return Promise.resolve(this.files.get(path)?.text ?? null);
  }

  stat(path: string): Promise<Stamp | null> {
    const entry = this.files.get(path);
    return Promise.resolve(entry ? { mtime: entry.mtime, size: byteLength(entry.text) } : null);
  }

  write(changes: Record<string, string | null>): Promise<void> {
    const was = Object.fromEntries(Object.keys(changes).map((path) => [path, this.files.get(path)?.text ?? null]));
    try {
      checkChanges(changes, (path) => this.own.made(path, was[path] ?? null));
    } catch (err) {
      return Promise.reject(err as Error);
    }
    if (!this.canWrite) return Promise.resolve();
    this.own.wrote(was, changes);
    for (const [path, text] of Object.entries(changes)) {
      if (text === null) this.remove(path);
      else this.put(path, text);
    }
    return Promise.resolve();
  }

  /** put sets a file, as a write or an outside editor would. */
  put(path: string, text: string): void {
    checkPath(path);
    this.files.set(path, { text, mtime: ++this.clock });
  }

  /** remove deletes a file, as an outside editor would. */
  remove(path: string): void {
    this.files.delete(path);
  }
}

/** createMemoryHost holds files in memory. */
export function createMemoryHost(files: Files, opts: MemoryOptions): MemoryHost {
  return new MemoryHost(files, opts);
}
