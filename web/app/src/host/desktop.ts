// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The host inside the desktop app's window (web/desktop), ported from
// Gantry's tauri host: each read and write is a Rust command
// (desktop-messages.ts), on a root the user opened with the folder dialog
// or from the recent checkouts, named by its id. Core runs here in the
// page, in the PWA's own worker; the host reads the project as core.scope
// says (selectFiles), tells Rust that scope so its watcher sends only
// changes there, and writes what state gives it. Rust confines every path
// to the root and refuses a deletion again.
//
// Loaded only in the desktop app (store.ts imports it dynamically), so the
// PWA does not carry @tauri-apps/api.

import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";

import { checkFailedNotice } from "../state.ts";
import { checkChanges, checkPath, CONFIG_FILE, NoProjectError, selectFiles } from "./host.ts";
import type { Files, Host, SaveAbout, ScopeFn, Stamp } from "./host.ts";
import { noteSaved } from "./history-port.ts";
import type { NativeMenu } from "../menu-commands.ts";
import { checkArgs, checkFilesChanged, checkMenuCommand, checkMenuOpen, checkRefusal, checkResult, FILES_CHANGED, MENU_COMMAND, MENU_OPEN } from "./desktop-messages.ts";
import type { Args, CliAction, CliRan, Command, FilesChanged, GitRefs, Opened, RecentCheckout, Results } from "./desktop-messages.ts";

/** The two ends of Tauri the host needs: a command call, and an event to listen to. */
export interface Bridge {
  invoke(cmd: string, args?: Record<string, unknown>): Promise<unknown>;
  listen(event: string, handler: (e: { payload: unknown }) => void): Promise<() => void>;
}

/** tauriBridge is Tauri's own invoke and listen. */
export function tauriBridge(): Bridge {
  return {
    invoke: (cmd, args) => invoke(cmd, args),
    listen: (event, handler) => listen(event, handler),
  };
}

/** A command the desktop app refused, under the name of Rust's own refusal. */
export class DesktopError extends Error {
  override name = "DesktopError";
  constructor(name: string, message: string) {
    super(message);
    this.name = name;
  }
}

/**
 * call sends one command, its arguments checked first, and gives its
 * answer, checked against what was asked. A refusal rejects with a
 * DesktopError named as Rust named it.
 */
export async function call<C extends Command>(bridge: Bridge, cmd: C, args: Args[C]): Promise<Results[C]> {
  const sent = checkArgs(cmd, args);
  if (!sent.ok) throw new DesktopError("InvalidArgument", `Airframe did not send ${cmd}: ${sent.error}`);
  let value: unknown;
  try {
    value = await bridge.invoke(cmd, sent.value as Record<string, unknown>);
  } catch (err) {
    const r = checkRefusal(err);
    throw new DesktopError(r.name, r.message);
  }
  const got = checkResult(cmd, value);
  if (!got.ok) throw new DesktopError("InvalidAnswer", `The desktop app's answer was refused: ${got.error}`);
  return got.value;
}

export interface DesktopHostOptions {
  scope: ScopeFn;
}

/** DesktopHost is a Host whose files the desktop app's Rust side reads and writes, under one opened root. */
export class DesktopHost implements Host {
  readonly kind = "desktop";
  readonly name: string;
  readonly canWrite = true;
  readonly rootId: number;
  readonly bridge: Bridge;
  private readonly scope: ScopeFn;
  private listed: ReadonlySet<string> = new Set();
  /** What the page wrote: Rust checks that it created a file before it deletes it. */
  private readonly own = new Set<string>();

  constructor(bridge: Bridge, opened: Opened, options: DesktopHostOptions) {
    this.bridge = bridge;
    this.rootId = opened.rootId;
    this.name = opened.name;
    this.scope = options.scope;
  }

  private call<C extends Command>(cmd: C, args: Omit<Args[C], "rootId">): Promise<Results[C]> {
    return call(this.bridge, cmd, { ...args, rootId: this.rootId } as unknown as Args[C]);
  }

  /**
   * readAll reads what core.scope says the project reaches (selectFiles),
   * through Rust, then gives Rust that scope, so its watcher sends changes
   * there alone.
   */
  async readAll(): Promise<Files> {
    const sel = await selectFiles(
      {
        walk: (dir) => this.call("walk", { dir }),
        // A named file that cannot be stated (refused, say) is left out, so
        // lint reports it missing instead of the reload failing.
        isFile: async (path) => (await this.call("stat", { path }).catch(() => null)) !== null,
        size: async (path) => (await this.call("stat", { path }))?.size ?? 0,
        read: async (path) => {
          const text = await this.call("read_text", { path });
          if (text !== null) return text;
          if (path === CONFIG_FILE) throw new NoProjectError(this.name);
          throw new DesktopError("NotFoundError", `${path} disappeared while Airframe read the project; reload it.`);
        },
      },
      this.scope,
    );
    this.listed = sel.listedOnly;
    await this.call("set_scope", sel.watched);
    return sel.files;
  }

  async read(path: string): Promise<string | null> {
    checkPath(path);
    return this.call("read_text", { path });
  }

  async stat(path: string): Promise<Stamp | null> {
    checkPath(path);
    return this.call("stat", { path });
  }

  listedOnly(): ReadonlySet<string> {
    return this.listed;
  }

  /**
   * write writes each file's text. A deletion is refused here of a file that
   * is there and the page never wrote (checkChanges), and in Rust of one it did not create or
   * that no longer holds the app's text. Rust keeps the texts of about.kept
   * in History.
   */
  async write(changes: Record<string, string | null>, about: SaveAbout = { label: "Edit", kept: [] }): Promise<void> {
    const gone = await this.gone(changes);
    checkChanges(changes, (path) => this.own.has(path) || gone.has(path));
    if (Object.keys(changes).length === 0) return;
    // Counted before the write, so one that lands part way is the app's too.
    for (const path of Object.keys(changes)) this.own.add(path);
    await this.call("write", { changes, about });
    noteSaved();
  }

  /**
   * gone is the files changes deletes that this host never wrote and that
   * are not there: one whose creation failed before its write, which undo
   * takes back. There is nothing to refuse, and Rust checks again.
   */
  private async gone(changes: Record<string, string | null>): Promise<ReadonlySet<string>> {
    const paths = Object.keys(changes).filter((path) => changes[path] === null && !this.own.has(path));
    const stamps = await Promise.all(paths.map((path) => this.stat(path)));
    return new Set(paths.filter((_, i) => stamps[i] === null));
  }

  /** gitRefs is the branches and tags of the project's repository. */
  gitRefs(): Promise<GitRefs> {
    return this.call("git_refs", {});
  }

  /**
   * readRef reads the project as it is at name, a branch or tag gitRefs
   * listed, as readAll reads it from the folder: what core.scope reaches,
   * through selectFiles, over the ref's tree. Rust resolves the ref and
   * reads the blobs with git's read-only plumbing; each round of reads is
   * one git_read. Nothing is checked out. A ref from before the project
   * had airframe.yaml gives no files, which core.diff takes as an empty
   * token set.
   */
  async readRef(name: string): Promise<Files> {
    const tree = await this.call("git_list", { name });
    const sizes = new Map(tree.files.map((f) => [f.path, f.size]));
    if (!sizes.has(CONFIG_FILE)) return {};
    const paths = [...sizes.keys()];
    // The reads selectFiles makes together go to Rust as one git_read.
    let batch: { paths: string[]; done: Promise<Record<string, string>> } | null = null;
    const read = (path: string): Promise<string> => {
      if (!batch) {
        const b: { paths: string[]; done: Promise<Record<string, string>> } = { paths: [], done: Promise.resolve({}) };
        b.done = Promise.resolve().then(async () => {
          batch = null;
          return (await this.call("git_read", { commit: tree.commit, paths: b.paths })).files;
        });
        batch = b;
      }
      batch.paths.push(path);
      return batch.done.then((files) => {
        return files[path] ?? "";
      });
    };
    const { files } = await selectFiles(
      {
        walk: (dir) => Promise.resolve(paths.filter((p) => dir === "." || p.startsWith(`${dir}/`))),
        isFile: (path) => Promise.resolve(sizes.has(path)),
        size: (path) => Promise.resolve(sizes.get(path) ?? 0),
        read,
      },
      this.scope,
    );
    return files;
  }

  /** refresh asks Rust for files-changed, which runs the app's check of the files on disk. */
  /**
   * runCli runs one of the `airframe extends` commands the app carries in
   * this project; Rust asks the user first, and null is their no.
   */
  runCli(action: CliAction): Promise<CliRan | null> {
    return this.call("cli_run", { action });
  }

  async refresh(): Promise<void> {
    await this.call("refresh", {});
  }

  /** onFilesChanged calls handle with each files-changed event for this root; it gives the way to stop. */
  onFilesChanged(handle: (e: FilesChanged) => void, warn: (message: string) => void = console.warn): Promise<() => void> {
    return this.bridge.listen(FILES_CHANGED, (e) => {
      const got = checkFilesChanged(e.payload);
      if (!got.ok) {
        warn(`Airframe ignored an event from the desktop app: ${got.error}`);
        return;
      }
      if (got.value.rootId === this.rootId) handle(got.value);
    });
  }
}

/** The part of the app's state the external-change path drives. */
export interface Followed {
  host: { readonly value: Host | null };
  files: { readonly value: Files };
  notice: { value: string | null };
  checkDisk(): Promise<boolean>;
  reload(): Promise<void>;
}

/**
 * followChanges re-reads what changed on each files-changed event for
 * host, while host is the project open. A change to a file the app has
 * read runs state's check of the files on disk (checkDisk: the stamp
 * check, which reloads, and so lints again, when one moved). A file the
 * app has not read that is there now (a new token file, say), or more
 * changes than the event could name, reloads the project. It gives the way
 * to stop.
 */
export function followChanges(host: DesktopHost, state: Followed, warn?: (message: string) => void): Promise<() => void> {
  return host.onFilesChanged((e) => {
    if (state.host.value !== host) return;
    void (async () => {
      const known = state.files.value;
      const fresh = e.paths.filter((p) => !Object.hasOwn(known, p));
      let appeared = e.truncated;
      for (const p of fresh) {
        if (appeared) break;
        // A folder, or a file already gone again (an editor's temporary
        // file), is no new file: stat gives null for both.
        appeared = (await host.stat(p).catch(() => null)) !== null;
      }
      if (state.host.value !== host) return;
      // checkDisk turns its own failures into a notice; a reload's are made one here.
      if (appeared) await state.reload().catch((err: unknown) => void (state.notice.value = checkFailedNotice(err)));
      else await state.checkDisk();
    })();
  }, warn);
}

/** openDialog asks the user for a folder (the native dialog) and gives its host, or null when they cancel. */
export async function openDialog(bridge: Bridge, options: DesktopHostOptions): Promise<DesktopHost | null> {
  const opened = await call(bridge, "open_dialog", {});
  return opened === null ? null : new DesktopHost(bridge, opened, options);
}

/**
 * createProject has Rust ask for an empty folder (its own dialog), write
 * files (core.init's) into it and open it; null when the user cancels.
 * Rust refuses a folder that holds anything and any file outside a new
 * project's layout.
 */
export async function createProject(bridge: Bridge, files: Record<string, string>, options: DesktopHostOptions): Promise<DesktopHost | null> {
  const opened = await call(bridge, "initialize_project", { files });
  return opened === null ? null : new DesktopHost(bridge, opened, options);
}

/** openRecentCheckout reopens a recent checkout by the path recentCheckouts gave. */
export async function openRecentCheckout(bridge: Bridge, path: string, options: DesktopHostOptions): Promise<DesktopHost> {
  return new DesktopHost(bridge, await call(bridge, "open_recent", { path }), options);
}

/** recentCheckouts is the recent checkouts, newest first. */
export function recentCheckouts(bridge: Bridge): Promise<RecentCheckout[]> {
  return call(bridge, "recents", {});
}

/** The event File → Close Project (⇧⌘W) sends (menu.rs): back to the start screen. */
export const MENU_CLOSE = "menu-close";

/** onMenuClose runs close for each menu-close (shell.ts closeProject); it resolves to the stop. */
export function onMenuClose(bridge: Bridge, close: () => unknown): Promise<() => void> {
  return bridge.listen(MENU_CLOSE, () => {
    close();
  });
}

/** What File → Open Folder… and Open Recent do: open the folder dialog, or a recent checkout by its path. */
export interface MenuActions {
  folder: () => unknown;
  recent: (path: string) => unknown;
}

/**
 * onMenuOpen runs the open action each menu-open names: File → Open
 * Folder… opens the folder dialog, and a checkout chosen in Open Recent
 * opens with openRecentCheckout (Rust opens nothing a recent list does not
 * name). It resolves to the stop.
 */
export function onMenuOpen(bridge: Bridge, actions: MenuActions, warn: (message: string) => void = console.warn): Promise<() => void> {
  return bridge.listen(MENU_OPEN, (e) => {
    const got = checkMenuOpen(e.payload);
    if (!got.ok) warn(`Airframe ignored an event from the desktop app: ${got.error}`);
    else if (got.value.kind === "folder") actions.folder();
    else actions.recent(got.value.path);
  });
}

/**
 * desktopNativeMenu is the menu bar as the page's commands reach it
 * (menu-commands.ts): menu_commands gives Rust the list to show, and
 * menu-command says which one was chosen.
 */
export function desktopNativeMenu(bridge: Bridge, warn: (message: string) => void = console.warn): NativeMenu {
  return {
    setCommands: (commands) => bridge.invoke("menu_commands", { commands }),
    onCommand: (handler) =>
      bridge.listen(MENU_COMMAND, (e) => {
        const got = checkMenuCommand(e.payload);
        if (got.ok) handler(got.value.id);
        else warn(`Airframe ignored an event from the desktop app: ${got.error}`);
      }),
  };
}
