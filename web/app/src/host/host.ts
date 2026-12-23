// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// A Host is where a project's files live, ported from Starboard's.
// Everything in the app that reads or writes a file goes through one, so
// other shells can supply their own. Four ship here: fsaccess (a folder
// opened with the File System Access API, read and write), readonly (a
// folder picked or dropped where that API is missing; edits collect as
// downloads), memory (tests and the bundled example) and desktop (the
// desktop app's window, web/desktop: read and write through its Rust side).

import type { Files, ScopeResult } from "@c65llc/airframe-core";

export type { Files };

/** A file's modified time (ms since the epoch, or a host's own counter) and size in bytes. */
export interface Stamp {
  mtime: number;
  size: number;
}

/** What a write is called and which of its files a History keeps: all but the outputs. */
export interface SaveAbout {
  label: string;
  kept: string[];
}

export interface Host {
  kind: "fsaccess" | "readonly" | "memory" | "desktop" | "vscode";
  /** The project folder's name, shown in the header. */
  name: string;
  /** Whether write changes the files themselves; false collects them for download. */
  canWrite: boolean;
  /**
   * The project's files, as core.scope says it reaches them: airframe.yaml,
   * the content root, the consumer files, gantry.yaml and its rulings, the
   * build outputs (one over MAX_OUTPUT_BYTES left out), and by name, as "",
   * the component implementations lint only checks exist.
   */
  readAll(): Promise<Files>;
  /**
   * One file's text now, or null when it does not exist; absent when the
   * host can only read the whole project (readAll).
   */
  read?(path: string): Promise<string | null>;
  /** The file's stamp now, or null when it does not exist. */
  stat(path: string): Promise<Stamp | null>;
  /**
   * Writes each file: edited sources and the outputs build regenerates.
   * Airframe never deletes a file a person or another program made, so a
   * null value is refused with DeletionRefusedError unless this host created
   * the file and it still holds what it wrote there (undoing its creation).
   * It never writes the vendored base copy, so a path under VENDOR_DIR is
   * refused with VendoredBaseError; either way nothing of that call is
   * written. about is for a host that keeps a History.
   */
  write(changes: Record<string, string | null>, about?: SaveAbout): Promise<void>;
  /**
   * The paths the last readAll gave by name only (as ""), which the app
   * never writes and so need no stamp; absent when every file is read in full.
   */
  listedOnly?(): ReadonlySet<string>;
  /**
   * Asks the host to have the app check the files on disk (the desktop
   * app's Rust side answers with files-changed); absent where the app
   * checks them itself, on focus.
   */
  refresh?(): Promise<void>;
  /** What the app says when it reloads after the files changed; absent, RELOADED_NOTICE. */
  reloadedNotice?: string;
  /** Shows where a token is used in the host's own editor; present where the usages page is not. */
  showUsages?(token: string): void;
}

/**
 * What of a folder the project reaches, as scope last said: the folders
 * it walks ("." for all of it) and every file it names or lists, there or
 * not. A host that watches the folder (desktop) watches these alone.
 */
export interface Watched {
  dirs: string[];
  files: string[];
}

/** Asks core which of a folder's files the project reaches (AirframeCore.scope). */
export type ScopeFn = (files: Files) => Promise<ScopeResult>;

export const CONFIG_FILE = "airframe.yaml";

/**
 * The largest build output a host reads: a bigger one (a generated file
 * no one reviews by hand) is left out, so opening stays quick; lint then
 * reports it stale, as for a missing output.
 */
export const MAX_OUTPUT_BYTES = 1024 * 1024;

/** A write tried to delete a file Airframe did not make. */
export class DeletionRefusedError extends Error {
  override name = "DeletionRefusedError";
  readonly path: string;
  constructor(path: string) {
    super(`Airframe deletes only files it made; ${path} was not deleted. Delete it yourself if you meant to.`);
    this.path = path;
  }
}

/** A path from a host's caller is not a project-relative slash path. */
export class InvalidPathError extends Error {
  override name = "InvalidPathError";
  readonly path: string;
  constructor(path: string) {
    super(`${JSON.stringify(path)} is not a path inside the project; use a relative path written with /.`);
    this.path = path;
  }
}

/** The folder holds no airframe.yaml. */
export class NoProjectError extends Error {
  override name = "NoProjectError";
  constructor(folder: string) {
    super(
      `${folder} has no airframe.yaml, so it is not an Airframe project. ` +
        `Choose the folder that holds airframe.yaml, or run \`airframe init\` in it first.`,
    );
  }
}

/** checkPath throws InvalidPathError unless path is a clean project-relative slash path. */
export function checkPath(path: string): void {
  const parts = path.split("/");
  if (path === "" || path.includes("\\") || parts.some((p) => p === "" || p === "." || p === "..")) {
    throw new InvalidPathError(path);
  }
}

/**
 * The folder of a project's vendored base copies (`airframe extends vendor`
 * writes .airframe/base/<name>/), which the core reads the base from. It
 * is generated, so the app never writes there.
 */
export const VENDOR_DIR = ".airframe/base";

/** A write named a file of the vendored base copy, which only `airframe extends vendor` writes. */
export class VendoredBaseError extends Error {
  override name = "VendoredBaseError";
  readonly path: string;
  constructor(path: string) {
    super(
      `${path} is in the vendored copy of the base (${VENDOR_DIR}/), which \`airframe extends vendor\` writes; ` +
        `Airframe does not edit it. Change the base in its own repository instead.`,
    );
    this.path = path;
  }
}

/** inVendorDir reports whether path is in the vendored base copy (VENDOR_DIR), compared as the file systems the apps run on would: case aside. */
export function inVendorDir(path: string): boolean {
  return path.toLowerCase().startsWith(`${VENDOR_DIR}/`);
}

/**
 * checkChanges validates a write before any of it happens: every path is
 * clean, none is in the vendored base copy, and nothing is deleted but a
 * file the host made itself (isOwn).
 */
export function checkChanges(changes: Record<string, string | null>, isOwn: (path: string) => boolean = () => false): void {
  for (const [path, value] of Object.entries(changes)) {
    checkPath(path);
    if (inVendorDir(path)) throw new VendoredBaseError(path);
    if (value === null && !isOwn(path)) throw new DeletionRefusedError(path);
  }
}

/** byteLength is the UTF-8 size of text, as a file holding it would have. */
export function byteLength(text: string): number {
  return new TextEncoder().encode(text).length;
}

/**
 * A project folder as selectFiles reads it: the files under a directory,
 * whether one path is a file, one file's size, and its text.
 */
export interface Tree {
  /**
   * Every file under dir ("." for the whole folder) as a project-relative
   * slash path, skipping SKIPPED_DIRS; none when dir is missing or a file.
   */
  walk(dir: string): Promise<string[]>;
  /** Whether path is a file. */
  isFile(path: string): Promise<boolean>;
  /** The size in bytes of a file walk or isFile found. */
  size(path: string): Promise<number>;
  /** The text of a file walk or isFile found. */
  read(path: string): Promise<string>;
}

/**
 * Folders a walk skips anywhere: version control and installed packages,
 * never a design system's files.
 */
export const SKIPPED_DIRS: ReadonlySet<string> = new Set([".git", "node_modules"]);

/** How many times selectFiles asks scope before taking what it has: each answer can name more, rarely more than twice. */
const MAX_ROUNDS = 8;

/**
 * selectFiles reads the project out of a folder, listing no more of it than
 * core.scope says the project can reach. It starts from airframe.yaml and
 * asks scope with what it has so far, every listed path given (read, or as
 * ""): it walks the directories scope names, looks for the files it names,
 * and reads what it says to read, an output over MAX_OUTPUT_BYTES aside;
 * then asks again, as each answer can name more (the rulings once
 * gantry.yaml is read, the outputs once the tokens load), until nothing new
 * comes. Files scope says are only checked to exist are given as "". It
 * returns the files, those names (listedOnly), and what it walked and was
 * named (watched), for a host that watches the folder.
 */
export async function selectFiles(
  tree: Tree,
  scope: ScopeFn,
): Promise<{ files: Files; listedOnly: ReadonlySet<string>; watched: Watched }> {
  const files: Files = { [CONFIG_FILE]: await tree.read(CONFIG_FILE) };
  const listed = new Set<string>();
  const walked = new Set<string>();
  const skipped = new Set<string>();
  const view = (): Files => ({ ...Object.fromEntries([...listed].map((p) => [p, ""])), ...files });
  let answer = await scope(view());
  for (let round = 0; round < MAX_ROUNDS; round++) {
    let fresh = false;
    const dirs = answer.walk.filter((d) => !walked.has(d));
    dirs.forEach((d) => walked.add(d));
    for (const paths of await Promise.all(dirs.map((d) => tree.walk(d)))) {
      for (const p of paths) {
        if (!listed.has(p) && p !== CONFIG_FILE) {
          listed.add(p);
          fresh = true;
        }
      }
    }
    const named = answer.named.filter((p) => !listed.has(p) && p !== CONFIG_FILE);
    const found = await Promise.all(named.map((p) => tree.isFile(p)));
    named.forEach((p, i) => {
      if (found[i]) {
        listed.add(p);
        fresh = true;
      }
    });
    const outputs = new Set(answer.outputs);
    const toRead = answer.read.filter((p) => listed.has(p) && !(p in files) && !skipped.has(p));
    const big = await Promise.all(toRead.map(async (p) => outputs.has(p) && (await tree.size(p)) > MAX_OUTPUT_BYTES));
    const reading = toRead.filter((p, i) => {
      if (big[i]) skipped.add(p);
      return !big[i];
    });
    const texts = await Promise.all(reading.map((p) => tree.read(p)));
    reading.forEach((p, i) => {
      files[p] = texts[i] ?? "";
      fresh = true;
    });
    if (!fresh) break;
    answer = await scope(view());
  }
  const present = answer.present.filter((p) => listed.has(p) && !(p in files));
  for (const p of present) files[p] = "";
  const named = new Set([CONFIG_FILE, ...answer.named, ...answer.read, ...answer.present, ...answer.outputs]);
  return { files, listedOnly: new Set(present), watched: { dirs: [...walked].sort(), files: [...named].sort() } };
}
