// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The calls between the page and the desktop app's Rust side
// (web/desktop/src-tauri/src/main.rs), and the guards each crosses, ported
// from Gantry's tauri-messages.ts: the arguments the page sends, checked
// before invoke, so a bad path is refused here as well as in Rust; each
// command's answer, checked against what was asked; a refusal's name and
// message; and the event Rust sends, files-changed. Every file is named by
// root_id (rootId here: Tauri maps the case) and a project-relative slash
// path. The page never sends an absolute path, but to reopen a recent
// checkout by the path Rust itself listed (open_recent).

import { checkPath } from "./host.ts";
import type { SaveAbout } from "./host.ts";
import { STUDIO_CATALOG_COMMANDS } from "./suite-catalog.ts";

/** inDesktop reports whether the page runs in the desktop app's window (Tauri's own global, feature detection). */
export function inDesktop(win: object = globalThis): boolean {
  return "__TAURI_INTERNALS__" in win;
}

/** The event the page checks the files on disk on: a change in scope, or the answer to refresh. */
export const FILES_CHANGED = "files-changed";

/** A folder Rust opened: the id the page names it by, and its name. */
export interface Opened {
  rootId: number;
  name: string;
}

/** One recent checkout, newest first: its path (Rust's own), its folder name, and when it was opened (ms). */
export interface RecentCheckout {
  path: string;
  name: string;
  openedAt: number;
}

export interface StampValue {
  mtime: number;
  size: number;
}

/** A branch or tag: its full name (refs/heads/…, refs/tags/…), which the page sends back, and its short name, shown. */
export interface GitRef {
  name: string;
  short: string;
}

/** The repository's branches and tags, and the branch checked out (null on a detached HEAD). */
export interface GitRefs {
  branches: GitRef[];
  tags: GitRef[];
  current: string | null;
}

/** A ref's tree under the project: the commit it resolved to, and each file's path and size. */
export interface GitTree {
  commit: string;
  files: { path: string; size: number }[];
}

/** Some files at a commit: each one's text, and which of those asked for the commit does not have. */
export interface GitBlobs {
  files: Record<string, string>;
  missing: string[];
}

/** files-changed's payload: the root, the paths in scope that changed (none for refresh), and whether there were more. */
export interface FilesChanged {
  rootId: number;
  paths: string[];
  truncated: boolean;
}

/** The CLI commands the desktop app runs for the page (src-tauri/src/cli_run.rs): `airframe extends` status, update --dry-run, vendor, update. */
export const CLI_ACTIONS = ["extends-status", "extends-check", "extends-vendor", "extends-update"] as const;
export type CliAction = (typeof CLI_ACTIONS)[number];

/** What a CLI run printed and how it ended: code is null when it was stopped (timedOut) or ended by a signal. */
export interface CliRan {
  command: string;
  code: number | null;
  stdout: string;
  stderr: string;
  truncated: boolean;
  timedOut: boolean;
}

/** Each command's arguments, as the page sends them. */
export interface Args {
  open_dialog: Record<string, never>;
  open_recent: { path: string };
  /** New Project: core.init's files, which Rust writes into the empty folder its own dialog picks. The page names no folder. */
  initialize_project: { files: Record<string, string> };
  recents: Record<string, never>;
  /** dir: "." for the whole root, or a folder in it. */
  walk: { rootId: number; dir: string };
  read_text: { rootId: number; path: string };
  stat: { rootId: number; path: string };
  /** Text for each path, or null to delete a file the app created; what the change is called and the files History keeps. */
  write: { rootId: number; changes: Record<string, string | null>; about: SaveAbout };
  refresh: { rootId: number };
  /** What of the root the page reads (host.ts Watched): the watcher sends changes to these alone. */
  set_scope: { rootId: number; dirs: string[]; files: string[] };
  git_refs: { rootId: number };
  /** name: a branch or tag git_refs listed, by its full name. */
  git_list: { rootId: number; name: string };
  /** commit: one git_list resolved for this root. */
  git_read: { rootId: number; commit: string; paths: string[] };
  /** Runs one fixed CLI command in the project, after Rust asks the user in its own dialog. The page names the action only. */
  cli_run: { rootId: number; action: CliAction };
}

/** What each command answers. */
export interface Results {
  open_dialog: Opened | null;
  open_recent: Opened;
  initialize_project: Opened | null;
  recents: RecentCheckout[];
  walk: string[];
  read_text: string | null;
  stat: StampValue | null;
  write: string[];
  refresh: null;
  set_scope: null;
  git_refs: GitRefs;
  git_list: GitTree;
  git_read: GitBlobs;
  /** null: the user said no in Rust's dialog, and nothing ran. */
  cli_run: CliRan | null;
}

export type Command = keyof Args;

export const COMMANDS: readonly Command[] = [
  "open_dialog",
  "open_recent",
  "initialize_project",
  "recents",
  "walk",
  "read_text",
  "stat",
  "write",
  "refresh",
  "set_scope",
  "git_refs",
  "git_list",
  "git_read",
  "cli_run",
];

/**
 * The Agent panel's commands. Its own modules send and check them
 * (agent/keys.ts, agent/local.ts), so they are not in COMMANDS.
 */
export const AGENT_COMMANDS: readonly string[] = [
  "agent_request",
  "agent_audit",
  "agent_key_status",
  "agent_key_set",
  "agent_key_delete",
  "acp_agents",
  "acp_set_custom",
  "acp_start",
  "acp_prompt",
  "acp_permission",
  "acp_cancel",
  "acp_stop",
];

/**
 * The start screen's offer of the command line tool (components/CliPrompt.tsx,
 * through store.ts's cliSetup), so they are not in COMMANDS either.
 */
export const CLI_COMMANDS: readonly string[] = ["cli_offer", "cli_install"];

/**
 * The menu bar's list of the page's own commands (menu-commands.ts,
 * through store.ts's nativeMenu) and what its Undo and Redo would take
 * (file-history.ts), so they are not in COMMANDS either.
 */
export const MENU_COMMANDS: readonly string[] = ["menu_commands", "menu_undo"];

/** History and git. The shared host/history-port.ts sends and checks them, so they are not in COMMANDS. */
export const HISTORY_COMMANDS: readonly string[] = [
  "history_sync",
  "history_list",
  "history_texts",
  "history_clear",
  "git_look",
  "git_versions",
  "git_version_text",
];

/**
 * Settings…'s Git access switch. The shared host/git-access.ts sends and
 * checks them, so they are not in COMMANDS.
 */
export const GIT_ACCESS_COMMANDS: readonly string[] = ["git_access_state", "git_access_set"];

/** Workspace metadata and optional same-project link commands. */
export const STUDIO_COMMANDS = ["studio_branch", "studio_path", ...STUDIO_CATALOG_COMMANDS] as const;

/** The event the menu sends for File → Open Folder… and a checkout chosen in Open Recent. */
export const MENU_OPEN = "menu-open";

/** The event the menu sends for one of the page's own commands (menu-commands.ts), with its id. */
export const MENU_COMMAND = "menu-command";

/** menu-open's payload: the folder dialog, or a recent checkout by the path Rust listed. */
export type MenuOpen = { kind: "folder" } | { kind: "recent"; path: string };

/** isRefName reports whether v is a branch's or tag's full name, as git_refs lists one: never an option, a tree-ish or a revision expression. */
export function isRefName(v: unknown): v is string {
  return (
    typeof v === "string" &&
    /^refs\/(heads|tags)\/[^\0\s:^~?*[\\]+$/.test(v) &&
    !v.includes("..") &&
    !v.includes("@{") &&
    !v.endsWith("/") &&
    !v.endsWith(".lock")
  );
}

/** isCommit reports whether v is a full SHA-1 or SHA-256 commit name. */
export function isCommit(v: unknown): v is string {
  return typeof v === "string" && /^(?:[0-9a-f]{40}|[0-9a-f]{64})$/.test(v);
}

/** The most folders and files one set_scope names: Rust's MAX_SCOPE. */
export const MAX_SCOPE = 100_000;

/** A refusal from Rust: its error's name and its sentence. */
export interface Refusal {
  name: string;
  message: string;
}

/** A guard's verdict: the value, typed, or why it was refused. */
export type Checked<T> = { ok: true; value: T } | { ok: false; error: string };

const refuse = (error: string): { ok: false; error: string } => ({ ok: false, error });

function isObject(v: unknown): v is Record<string, unknown> {
  return typeof v === "object" && v !== null && !Array.isArray(v) && !ArrayBuffer.isView(v) && !(v instanceof ArrayBuffer);
}

function isRootId(v: unknown): v is number {
  return typeof v === "number" && Number.isSafeInteger(v) && v >= 0 && v <= 0xffff_ffff;
}

/** isPath reports whether v is a clean project-relative slash path (host.ts's checkPath). */
export function isPath(v: unknown): v is string {
  if (typeof v !== "string") return false;
  try {
    checkPath(v);
    return true;
  } catch {
    return false;
  }
}

/** isDir reports whether v is a folder walk takes: "." or a path inside the project. */
function isDir(v: unknown): v is string {
  return v === "." || isPath(v);
}

/** keysAre reports whether v has exactly the keys named. */
function keysAre(v: Record<string, unknown>, keys: string[]): boolean {
  const have = Object.keys(v);
  return have.length === keys.length && keys.every((k) => Object.hasOwn(v, k));
}

function isCliRan(v: unknown): v is CliRan {
  if (!isObject(v) || !keysAre(v, ["command", "code", "stdout", "stderr", "truncated", "timedOut"])) return false;
  const code = v["code"];
  return (
    typeof v["command"] === "string" &&
    (code === null || (typeof code === "number" && Number.isSafeInteger(code))) &&
    typeof v["stdout"] === "string" &&
    typeof v["stderr"] === "string" &&
    typeof v["truncated"] === "boolean" &&
    typeof v["timedOut"] === "boolean"
  );
}

function checkWriteArgs(a: Record<string, unknown>): string | undefined {
  const changes = a["changes"];
  if (!isObject(changes)) return "a write carries changes";
  if (Object.keys(changes).length === 0) return "a write changes at least one file";
  for (const [path, text] of Object.entries(changes)) {
    if (!isPath(path)) return `${JSON.stringify(path)} is not a path inside the project`;
    if (typeof text !== "string" && text !== null) return `${path}: a change is text, or null to delete a file the app made`;
  }
  const about = a["about"];
  if (!isObject(about) || !keysAre(about, ["label", "kept"]) || typeof about["label"] !== "string") return "a write says what it is called";
  if (!Array.isArray(about["kept"]) || !about["kept"].every(isPath)) return "a write names the files History keeps";
  return undefined;
}

function checkScopeArgs(a: Record<string, unknown>): string | undefined {
  const { dirs, files } = a;
  if (!Array.isArray(dirs) || !dirs.every(isDir)) return "dirs are folders inside the project";
  if (!Array.isArray(files) || !files.every(isPath)) return "files are paths inside the project";
  if (dirs.length + files.length > MAX_SCOPE) return `a scope names at most ${MAX_SCOPE} folders and files`;
  return undefined;
}

/** checkArgs checks a command's arguments before the page sends them. */
export function checkArgs<C extends Command>(cmd: C, args: unknown): Checked<Args[C]> {
  if (!(COMMANDS as readonly unknown[]).includes(cmd)) return refuse(`no command ${JSON.stringify(cmd)}`);
  if (!isObject(args)) return refuse(`${cmd} takes an object of arguments`);
  const a = args;
  const shape = (keys: string[], bad?: string): Checked<Args[C]> => {
    if (!keysAre(a, keys)) return refuse(`${cmd} takes ${keys.length === 0 ? "no arguments" : keys.join(", ")}`);
    if (keys.includes("rootId") && !isRootId(a["rootId"])) return refuse(`${cmd}: rootId is not a root's id`);
    if (keys.includes("path") && cmd !== "open_recent" && !isPath(a["path"])) {
      return refuse(`${cmd}: ${JSON.stringify(a["path"])} is not a path inside the project`);
    }
    return bad === undefined ? { ok: true, value: a as Args[C] } : refuse(`${cmd}: ${bad}`);
  };
  switch (cmd) {
    case "open_dialog":
    case "recents":
      return shape([]);
    case "open_recent":
      return shape(["path"], typeof a["path"] === "string" && a["path"] !== "" ? undefined : "path is a recent checkout's path");
    case "initialize_project": {
      const files = a["files"];
      const good = isObject(files) && Object.entries(files).every(([path, text]) => isPath(path) && typeof text === "string");
      return shape(["files"], good ? undefined : "files maps paths inside the project to text");
    }
    case "refresh":
      return shape(["rootId"]);
    case "walk":
      return shape(["rootId", "dir"], isDir(a["dir"]) ? undefined : `${JSON.stringify(a["dir"])} is not a folder inside the project`);
    case "read_text":
    case "stat":
      return shape(["rootId", "path"]);
    case "write":
      return shape(["rootId", "changes", "about"], checkWriteArgs(a));
    case "set_scope":
      return shape(["rootId", "dirs", "files"], checkScopeArgs(a));
    case "git_refs":
      return shape(["rootId"]);
    case "cli_run":
      return shape(["rootId", "action"], (CLI_ACTIONS as readonly unknown[]).includes(a["action"]) ? undefined : `action is one of ${CLI_ACTIONS.join(", ")}`);
    case "git_list":
      return shape(["rootId", "name"], isRefName(a["name"]) ? undefined : `${JSON.stringify(a["name"])} is not a branch or tag`);
    case "git_read": {
      const paths = a["paths"];
      const bad = !isCommit(a["commit"])
        ? "commit is not a commit's full name"
        : !Array.isArray(paths) || !paths.every(isPath) || paths.length > MAX_SCOPE
          ? "paths are paths inside the project"
          : undefined;
      return shape(["rootId", "commit", "paths"], bad);
    }
  }
  return refuse(`no command ${JSON.stringify(cmd)}`);
}

function isOpened(v: unknown): v is Opened {
  return isObject(v) && isRootId(v["rootId"]) && typeof v["name"] === "string";
}

function isGitRef(v: unknown): v is GitRef {
  return isObject(v) && isRefName(v["name"]) && typeof v["short"] === "string";
}

function isRecent(v: unknown): v is RecentCheckout {
  return isObject(v) && typeof v["path"] === "string" && v["path"] !== "" && typeof v["name"] === "string" && typeof v["openedAt"] === "number";
}

/**
 * checkResult checks a command's answer against what it was asked for, so
 * a walk is paths inside the project and a stat is a stamp.
 */
export function checkResult<C extends Command>(cmd: C, value: unknown): Checked<Results[C]> {
  const ok = (good: boolean, what: string, v: unknown = value): Checked<Results[C]> =>
    good ? { ok: true, value: v as Results[C] } : refuse(`${cmd} did not answer ${what}`);
  switch (cmd) {
    case "open_dialog":
    case "initialize_project":
      return ok(value === null || isOpened(value), "a folder or nothing");
    case "open_recent":
      return ok(isOpened(value), "a folder");
    case "cli_run":
      return ok(value === null || isCliRan(value), "a run's output or nothing");
    case "recents":
      return ok(Array.isArray(value) && value.every(isRecent), "the recent checkouts");
    case "walk":
    case "write":
      return ok(Array.isArray(value) && value.every(isPath), "paths inside the project");
    case "read_text":
      return ok(value === null || typeof value === "string", "text");
    case "stat":
      return ok(
        value === null ||
          (isObject(value) &&
            typeof value["mtime"] === "number" &&
            Number.isFinite(value["mtime"]) &&
            typeof value["size"] === "number" &&
            Number.isSafeInteger(value["size"]) &&
            value["size"] >= 0),
        "a stamp",
      );
    case "refresh":
    case "set_scope":
      return ok(value === null || value === undefined, "nothing", null);
    case "git_refs":
      return ok(
        isObject(value) &&
          Array.isArray(value["branches"]) &&
          value["branches"].every(isGitRef) &&
          Array.isArray(value["tags"]) &&
          value["tags"].every(isGitRef) &&
          (value["current"] === null || isRefName(value["current"])),
        "the branches and tags",
      );
    case "git_list":
      return ok(
        isObject(value) &&
          isCommit(value["commit"]) &&
          Array.isArray(value["files"]) &&
          value["files"].every((f) => isObject(f) && isPath(f["path"]) && typeof f["size"] === "number" && Number.isSafeInteger(f["size"]) && f["size"] >= 0),
        "a commit's files",
      );
    case "git_read":
      return ok(
        isObject(value) &&
          isObject(value["files"]) &&
          Object.entries(value["files"]).every(([p, t]) => isPath(p) && typeof t === "string") &&
          Array.isArray(value["missing"]) &&
          value["missing"].every(isPath),
        "files at a commit",
      );
  }
  return refuse(`no command ${JSON.stringify(cmd)}`);
}

/** checkRefusal reads what a command rejected with; anything not a refusal is described, never trusted as one. */
export function checkRefusal(err: unknown): Refusal {
  if (isObject(err) && typeof err["name"] === "string" && /^[A-Za-z]{1,64}$/.test(err["name"]) && typeof err["message"] === "string") {
    return { name: err["name"], message: err["message"] };
  }
  return { name: "DesktopError", message: typeof err === "string" ? err : `the desktop app failed (${String(err)})` };
}

/** checkMenuOpen reads menu-open's payload: {kind: "folder"}, or {kind: "recent", path} naming a recent checkout. */
export function checkMenuOpen(payload: unknown): Checked<MenuOpen> {
  if (isObject(payload) && keysAre(payload, ["kind"]) && payload["kind"] === "folder") return { ok: true, value: { kind: "folder" } };
  return isObject(payload) && keysAre(payload, ["kind", "path"]) && payload["kind"] === "recent" && typeof payload["path"] === "string" && payload["path"] !== ""
    ? { ok: true, value: { kind: "recent", path: payload["path"] } }
    : refuse("menu-open asks for the folder dialog or names a recent checkout");
}

/** checkMenuCommand reads menu-command's payload: the id of one of the page's commands. */
export function checkMenuCommand(payload: unknown): Checked<{ id: string }> {
  return isObject(payload) && keysAre(payload, ["id"]) && typeof payload["id"] === "string" && payload["id"] !== ""
    ? { ok: true, value: { id: payload["id"] } }
    : refuse("menu-command names a command");
}

/** checkFilesChanged reads the files-changed event's payload: the root that changed, the paths, and whether there were more. */
export function checkFilesChanged(payload: unknown): Checked<FilesChanged> {
  if (
    !isObject(payload) ||
    !keysAre(payload, ["rootId", "paths", "truncated"]) ||
    !isRootId(payload["rootId"]) ||
    !Array.isArray(payload["paths"]) ||
    !payload["paths"].every(isPath) ||
    typeof payload["truncated"] !== "boolean"
  ) {
    return refuse("files-changed names a root, the paths that changed, and whether there were more");
  }
  return { ok: true, value: { rootId: payload["rootId"], paths: [...(payload["paths"] as string[])], truncated: payload["truncated"] } };
}
