// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The view-only host, ported from Starboard's, for browsers without the
// File System Access API (Safari, Firefox): a folder picked with <input
// webkitdirectory> or dropped on the page. The browser hands over a
// snapshot it cannot write back, so write collects changes in pending, and
// downloadPending gives them as one file or as a zip of project-relative
// paths to copy into the project. Airframe never deletes a file, so a
// download only ever adds or replaces.

import { strToU8, zipSync } from "fflate";

import { checkChanges, CONFIG_FILE, NoProjectError, selectFiles, SKIPPED_DIRS } from "./host.ts";
import type { Files, Host, ScopeFn, Stamp } from "./host.ts";

/** Every zip entry's modified time: 1980-01-01, the earliest a zip can hold. */
const ZIP_MTIME = new Date(1980, 0, 1);

export interface ReadonlyOptions {
  scope: ScopeFn;
}

export class ReadonlyHost implements Host {
  readonly kind = "readonly";
  readonly canWrite = false;
  /** Changes not yet downloaded: each file's new text. */
  pending: Record<string, string> = {};
  readonly name: string;
  private listed: ReadonlySet<string> = new Set();
  private readonly files: Map<string, File>;
  private readonly scope: ScopeFn;
  // Changes already downloaded: the user copies them into the project, so
  // the app goes on showing them rather than the folder as first picked.
  private downloaded: Record<string, string> = {};
  // The change set downloaded last, kept until the next edit so it can be
  // downloaded again: the browser may have blocked or lost the download.
  private lastDownload: Record<string, string> = {};

  constructor(name: string, files: ReadonlyMap<string, File>, scope: ScopeFn) {
    this.name = name;
    this.files = new Map(files);
    this.scope = scope;
  }

  async readAll(): Promise<Files> {
    // Picked files are all handed over already, so a walk here costs no
    // reads; it still keeps to what core.scope says the project reaches.
    const { files, listedOnly } = await selectFiles(
      {
        walk: (dir) => {
          const paths = [...this.files.keys()];
          return Promise.resolve(dir === "." ? paths : paths.filter((p) => p.startsWith(`${dir}/`)));
        },
        isFile: (path) => Promise.resolve(this.files.has(path)),
        size: (path) => Promise.resolve(this.files.get(path)?.size ?? 0),
        read: (path) => (this.files.get(path) as File).text(),
      },
      this.scope,
    );
    this.listed = listedOnly;
    return { ...files, ...this.downloaded, ...this.pending };
  }

  /**
   * read is one file as the app sees it: a change not yet downloaded or
   * already downloaded, else the file as picked. Every picked file can be
   * read, not only what core.scope reaches: Declare Starboard Widget reads
   * the Starboard project beside Airframe's, which readAll leaves out.
   */
  async read(path: string): Promise<string | null> {
    const changed = this.pending[path] ?? this.downloaded[path];
    if (changed !== undefined) return changed;
    const file = this.files.get(path);
    return file ? file.text() : null;
  }

  /** The stamp of the file as picked: pending changes are not on disk. */
  stat(path: string): Promise<Stamp | null> {
    const file = this.files.get(path);
    return Promise.resolve(file ? { mtime: file.lastModified, size: file.size } : null);
  }

  listedOnly(): ReadonlySet<string> {
    return this.listed;
  }

  write(changes: Record<string, string | null>): Promise<void> {
    try {
      checkChanges(changes, (path) => !this.files.has(path));
    } catch (err) {
      return Promise.reject(err as Error);
    }
    if (Object.keys(changes).length > 0) this.lastDownload = {};
    for (const [path, text] of Object.entries(changes)) {
      if (text !== null) {
        this.pending[path] = text;
        continue;
      }
      // A file the app made, undone: it is in no folder the app can reach, so it is only no longer kept.
      Reflect.deleteProperty(this.pending, path);
      Reflect.deleteProperty(this.downloaded, path);
    }
    return Promise.resolve();
  }

  /** The pending changed paths, sorted. */
  summary(): string[] {
    return Object.keys(this.pending).sort();
  }

  /**
   * Whether nothing is pending but the last download can be had again: it
   * stays so until the next edit (and the host is gone with its project).
   */
  isDownloaded(): boolean {
    return Object.keys(this.pending).length === 0 && Object.keys(this.lastDownload).length > 0;
  }

  /** What a download gives: the pending changes, or, when none, the last download again. */
  private toDownload(): Record<string, string> {
    return Object.keys(this.pending).length > 0 ? this.pending : this.lastDownload;
  }

  /** The paths a download gives now, sorted. */
  downloadSummary(): string[] {
    return Object.keys(this.toDownload()).sort();
  }

  /**
   * The project-relative path of the one changed file, when the download is
   * that file alone; null when it is a zip. The browser saves the download
   * by its base name, so the UI shows this.
   */
  downloadPath(): string | null {
    const changed = this.downloadSummary();
    return changed.length === 1 ? (changed[0] as string) : null;
  }

  /** The changes: one changed file as itself; otherwise a zip of the files at their project-relative paths. */
  downloadPending(): Blob {
    const changes = this.toDownload();
    const only = this.downloadPath();
    if (only !== null) return new Blob([changes[only] as string], { type: "text/plain" });
    const entries: Record<string, Uint8Array> = {};
    for (const path of this.downloadSummary()) entries[path] = strToU8(changes[path] as string);
    // A fixed time on every entry (fflate stamps the current one), so the
    // same changes always make the same bytes.
    const zip = zipSync(entries, { mtime: ZIP_MTIME });
    return new Blob([zip as Uint8Array<ArrayBuffer>], { type: "application/zip" });
  }

  /** The file name downloadPending's blob should be saved as. */
  downloadName(): string {
    const only = this.downloadPath();
    return only !== null ? (only.split("/").pop() as string) : `${this.name}-changes.zip`;
  }

  /**
   * Forgets the pending changes, once they are downloaded; the app goes on
   * showing them, and they stay downloadable again until the next edit.
   */
  clearPending(): void {
    if (Object.keys(this.pending).length === 0) return;
    Object.assign(this.downloaded, this.pending);
    this.lastDownload = this.pending;
    this.pending = {};
  }
}

/**
 * locate finds the project among the paths below what the user chose: the
 * folder of the shallowest airframe.yaml. Its files are keyed by
 * project-relative path, and the host is named after that folder.
 */
function locate(chosen: string, all: Map<string, File>, scope: ScopeFn): ReadonlyHost {
  const configs = [...all.keys()]
    .filter((p) => p === CONFIG_FILE || p.endsWith(`/${CONFIG_FILE}`))
    .sort((a, b) => a.split("/").length - b.split("/").length);
  const config = configs[0];
  if (config === undefined) throw new NoProjectError(chosen);
  const dir = config.slice(0, -CONFIG_FILE.length); // "" or "sub/"
  const files = new Map<string, File>();
  for (const [path, file] of all) {
    if (!path.startsWith(dir)) continue;
    const rel = path.slice(dir.length);
    if (!rel.split("/").some((part) => SKIPPED_DIRS.has(part))) files.set(rel, file);
  }
  const name = dir === "" ? chosen : (dir.slice(0, -1).split("/").pop() as string);
  return new ReadonlyHost(name, files, scope);
}

/**
 * fromDirectoryInput opens the files an <input type="file" webkitdirectory>
 * gave. Each File's webkitRelativePath starts with the chosen folder's name.
 */
export function fromDirectoryInput(list: FileList | File[], opts: ReadonlyOptions): Promise<ReadonlyHost> {
  const all = new Map<string, File>();
  let chosen = "";
  for (const file of Array.from(list)) {
    const [top = "", ...rest] = file.webkitRelativePath.split("/");
    chosen ||= top;
    all.set(rest.join("/"), file);
  }
  return Promise.resolve().then(() => locate(chosen || "The folder", all, opts.scope));
}

/** A FileSystemEntry as webkitGetAsEntry gives it, as far as fromDrop uses it. */
export interface DropEntry {
  isFile: boolean;
  isDirectory: boolean;
  name: string;
  file?: (ok: (file: File) => void, fail?: (err: unknown) => void) => void;
  createReader?: () => {
    readEntries(ok: (entries: DropEntry[]) => void, fail?: (err: unknown) => void): void;
  };
}

/** NotAFolderError: what was dropped is not one folder. */
export class NotAFolderError extends Error {
  override name = "NotAFolderError";
  constructor() {
    super("Drop the project folder itself (the one that holds airframe.yaml), not files from inside it.");
  }
}

/** walk reads entry's files into out, as paths starting with prefix, skipping SKIPPED_DIRS. */
async function walk(entry: DropEntry, prefix: string, out: Map<string, File>): Promise<void> {
  const reader = entry.createReader?.();
  if (!reader) return;
  for (;;) {
    // readEntries answers in batches until it answers with none.
    const batch = await new Promise<DropEntry[]>((ok, fail) => reader.readEntries(ok, fail));
    if (batch.length === 0) return;
    for (const child of batch) {
      const path = prefix + child.name;
      if (child.isFile && child.file) {
        const get = child.file;
        out.set(path, await new Promise<File>((ok, fail) => get(ok, fail)));
      } else if (child.isDirectory && !SKIPPED_DIRS.has(child.name)) {
        await walk(child, `${path}/`, out);
      }
    }
  }
}

/** fromDrop opens a folder dropped on the page. */
export async function fromDrop(items: DataTransferItemList, opts: ReadonlyOptions): Promise<ReadonlyHost> {
  const entries: DropEntry[] = [];
  for (const item of Array.from(items)) {
    const entry = item.kind === "file" ? (item.webkitGetAsEntry() as DropEntry | null) : null;
    if (entry) entries.push(entry);
  }
  const [root] = entries;
  if (entries.length !== 1 || !root?.isDirectory) throw new NotAFolderError();
  const all = new Map<string, File>();
  await walk(root, "", all);
  return locate(root.name, all, opts.scope);
}
