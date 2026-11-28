// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Ported from Gantry's web/vscode. A WorkspaceHost reads one Airframe
// project through vscode.workspace.fs, with the editor's unsaved buffers
// laid over the files on disk, so lint sees what the user sees. It reads
// as the PWA's hosts do: web/app's selectFiles, asking core.scope which of
// the folder's files the project reaches, skipping .git and node_modules.
// It never writes.

import * as vscode from "vscode";

import type { Files, ScopeResult } from "@c65llc/airframe-core";

import { checkPath, selectFiles, SKIPPED_DIRS } from "../../app/src/host/host.ts";
import type { Tree } from "../../app/src/host/host.ts";

const decoder = new TextDecoder();

/** Asks core which of a folder's files the project reaches. */
export type ScopeFn = (files: Files) => Promise<ScopeResult>;

export class WorkspaceHost {
  /** The unsaved text of each open, dirty buffer, by project-relative path. */
  private readonly buffers = new Map<string, string>();

  /** The folder holding airframe.yaml. */
  readonly root: vscode.Uri;
  private readonly scope: ScopeFn;

  /** root is the folder holding airframe.yaml; scope is its core's scope. */
  constructor(root: vscode.Uri, scope: ScopeFn) {
    this.root = root;
    this.scope = scope;
  }

  /**
   * overlay sets the unsaved text of the buffer at path, project-relative,
   * which readAll then reads instead of the file; null clears it, so the
   * file on disk is read again. It reports whether that changed anything.
   */
  overlay(path: string, text: string | null): boolean {
    const before = this.buffers.get(path) ?? null;
    if (text === null) this.buffers.delete(path);
    else this.buffers.set(path, text);
    return before !== text;
  }

  /** The paths with an unsaved buffer laid over them. */
  overlaid(): string[] {
    return [...this.buffers.keys()].sort();
  }

  /**
   * readAll reads the project: each file core.scope reaches, in full (a
   * buffer's text where one is laid over it), and those it only checks
   * exist as "".
   */
  async readAll(): Promise<Files> {
    return (await selectFiles(this.tree(), this.scope)).files;
  }

  private uri(path: string): vscode.Uri {
    return vscode.Uri.joinPath(this.root, ...path.split("/"));
  }

  /**
   * The tree core.scope's answers are read through. Every path it is given
   * comes from the project's own config, which an untrusted repository
   * writes, so each must be a clean path inside the root (web/app's
   * checkPath): one that is not (absolute, with "..", "." or a backslash)
   * is listed as empty, is no file and reads as nothing, and nothing
   * outside the root is ever listed or read.
   */
  private tree(): Tree {
    const stat = async (path: string): Promise<vscode.FileStat | undefined> => {
      try {
        return await vscode.workspace.fs.stat(this.uri(path));
      } catch {
        return undefined;
      }
    };
    return {
      walk: async (dir) => {
        if (dir !== "." && !clean(dir)) return [];
        const out = new Set<string>();
        const prefix = dir === "." ? "" : `${dir}/`;
        await walk(dir === "." ? this.root : this.uri(dir), prefix, out);
        // A buffer whose file is not on disk (deleted under it) is still the project's.
        for (const path of this.buffers.keys()) if (path.startsWith(prefix)) out.add(path);
        return [...out].sort();
      },
      isFile: async (path) => clean(path) && (this.buffers.has(path) || (((await stat(path))?.type ?? 0) & vscode.FileType.File) !== 0),
      size: async (path) => {
        if (!clean(path)) return 0;
        const text = this.buffers.get(path);
        return text !== undefined ? new TextEncoder().encode(text).length : ((await stat(path))?.size ?? 0);
      },
      read: async (path) => {
        if (!clean(path)) return "";
        return this.buffers.get(path) ?? decoder.decode(await vscode.workspace.fs.readFile(this.uri(path)));
      },
    };
  }
}

/** clean reports whether path is a clean project-relative slash path, by web/app's checkPath. */
function clean(path: string): boolean {
  try {
    checkPath(path);
    return true;
  } catch {
    return false;
  }
}

/**
 * walk adds every file under dir to out as a slash path after prefix. It
 * does not descend into SKIPPED_DIRS, and skips every symbolic link, to a
 * folder or a file. A dir that is missing or a file adds nothing.
 */
export async function walk(dir: vscode.Uri, prefix: string, out: Set<string>): Promise<void> {
  let entries: [string, vscode.FileType][];
  try {
    entries = await vscode.workspace.fs.readDirectory(dir);
  } catch {
    return;
  }
  await Promise.all(
    entries.map(async ([name, type]) => {
      const path = prefix + name;
      // A link, to a folder or a file, is never followed: it could lead out
      // of the project (or loop), and a project's files are its own.
      if (type & vscode.FileType.SymbolicLink) return;
      if (type & vscode.FileType.Directory) {
        if (!SKIPPED_DIRS.has(name)) await walk(vscode.Uri.joinPath(dir, name), `${path}/`, out);
      } else if (type & vscode.FileType.File) {
        out.add(path);
      }
    }),
  );
}
