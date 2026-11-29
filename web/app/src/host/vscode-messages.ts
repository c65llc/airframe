// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The messages between the VS Code extension and the token panel's webview,
// and the guards each side reads them through (ported from Gantry's
// vscode-messages.ts). Both sides import this file, so the two agree on one
// shape. A message that is not one of these, or that names a path other
// than a clean project-relative one, is refused before anything acts on it.
//
// The webview asks; the extension answers with a reply of the same id. A
// core call carries only the arguments after the files: the extension
// passes core its own read of the project, so a page can never have core
// speak of files the extension did not read. A write is checked here for
// shape and size alone; the extension still takes it only when it is an
// edit result its own core produced. The extension also tells the webview
// when the project changed (reload) and what it is called (project).

import { checkPath } from "./host.ts";

/**
 * The core calls the webview may make: those the token views use (show is
 * the inspector's resolved chains, find the token search). Never scope,
 * diff or componentSet.
 */
export const CORE_FNS = ["values", "matrix", "lint", "tokenSet", "gamut", "show", "find"] as const;
export type CoreFn = (typeof CORE_FNS)[number];

/** The most text one write may carry, all its files together, in UTF-16 code units (counted without encoding). */
export const MAX_WRITE_BYTES = 16 * 1024 * 1024;

/** What the panel's page sets on window.__AIRFRAME_EMBED__ before the bundle loads. */
export interface EmbedConfig {
  /** The project folder's name, shown in the header. */
  project: string;
  /** The view the panel opens: one of the embed routes. */
  route: string;
}

// ---------------------------------------------------------------------
// Webview → extension.

export type ToExtension =
  | { type: "readAll"; id: number }
  | { type: "stat"; id: number; path: string }
  /** args follow the project's files, which the extension supplies. */
  | { type: "core"; id: number; fn: CoreFn; args: unknown[] }
  /** The new text of each file; Airframe never deletes, so no null. */
  | { type: "write"; id: number; changes: Record<string, string> }
  /** Reveal where a token is used, in the editor. */
  | { type: "usages"; token: string }
  /** The webview's bundle is running and listening. */
  | { type: "ready" };

// ---------------------------------------------------------------------
// Extension → webview.

export type FromExtension =
  | { type: "reply"; id: number; ok: true; value: unknown }
  | { type: "reply"; id: number; ok: false; error: string; name: string }
  /** The project changed (a file, or a buffer typed in): check it again. */
  | { type: "reload" }
  /** The project folder's name. */
  | { type: "project"; name: string };

// ---------------------------------------------------------------------
// The guards.

/** A guard's verdict: the message, typed, or why it was refused. */
export type Checked<T> = { ok: true; value: T } | { ok: false; error: string };

const refuse = (error: string): { ok: false; error: string } => ({ ok: false, error });

function isObject(v: unknown): v is Record<string, unknown> {
  return typeof v === "object" && v !== null && !Array.isArray(v) && !ArrayBuffer.isView(v);
}

function isId(v: unknown): v is number {
  return typeof v === "number" && Number.isSafeInteger(v) && v >= 0;
}

/** isPath reports whether v is a clean project-relative slash path (host.ts's checkPath). */
function isPath(v: unknown): v is string {
  if (typeof v !== "string") return false;
  try {
    checkPath(v);
    return true;
  } catch {
    return false;
  }
}

/** checkWrite checks a write's changes: clean paths, text only (never null), within MAX_WRITE_BYTES. */
function checkWrite(changes: unknown): string | undefined {
  if (!isObject(changes)) return "a write carries changes";
  const paths = Object.keys(changes);
  if (paths.length === 0) return "a write changes at least one file";
  let size = 0;
  for (const path of paths) {
    if (!isPath(path)) return `${JSON.stringify(path)} is not a path inside the project`;
    const text = changes[path];
    if (text === null) return `${path}: Airframe never deletes a file`;
    if (typeof text !== "string") return `${path}: a change is text`;
    size += path.length + text.length;
    if (size > MAX_WRITE_BYTES) return `the write is over ${MAX_WRITE_BYTES} characters`;
  }
  return undefined;
}

/** The keys core's payload takes from the extension: an argument object must never carry them, or it would override what the extension read. */
const RESERVED = ["files", "base", "head"] as const;

/** The options values takes (ValuesOptions in core's types.ts). */
const VALUES_OPTIONS = ["contexts", "file"];

/** The options find takes (FindOptions in core's types.ts). */
const FIND_OPTIONS = ["file", "type", "limit", "retired"];

function isPlain(v: unknown): v is Record<string, unknown> {
  return isObject(v) && (Object.getPrototypeOf(v) === Object.prototype || Object.getPrototypeOf(v) === null);
}

/** reserved names the first of files, base or head that o owns, if any. */
function reserved(o: Record<string, unknown>): string | undefined {
  return RESERVED.find((k) => Object.hasOwn(o, k));
}

/**
 * checkCoreArgs checks a core call's arguments, which follow the files the
 * extension supplies. core's client spreads an argument object into the
 * payload after files, so an object carrying files would replace the
 * extension's read of the project; each call's shape is held exactly.
 */
function checkCoreArgs(fn: CoreFn, args: unknown[]): string | undefined {
  for (const a of args) {
    if (isObject(a)) {
      const k = reserved(a);
      if (k !== undefined) return `core's arguments may not carry ${k}: the extension supplies the project's files`;
    }
  }
  switch (fn) {
    case "matrix":
      return args.length === 0 ? undefined : "matrix takes no arguments";
    case "lint":
      return args.length === 0 || (args.length === 1 && typeof args[0] === "boolean") ? undefined : "lint takes no arguments or strict, true or false";
    case "values": {
      if (args.length === 0) return undefined;
      const o = args[0];
      if (args.length !== 1 || !isPlain(o)) return "values takes no arguments or one object of options";
      const bad = Object.keys(o).find((k) => !VALUES_OPTIONS.includes(k));
      return bad === undefined ? undefined : `values has no option ${JSON.stringify(bad)}`;
    }
    case "tokenSet": {
      const o = args[0];
      if (args.length !== 1 || !isPlain(o)) return "tokenSet takes one object, name and set";
      const extra = Object.keys(o).find((k) => k !== "name" && k !== "set");
      if (extra !== undefined) return `tokenSet takes only name and set, not ${JSON.stringify(extra)}`;
      if (typeof o["name"] !== "string" || o["name"] === "") return "tokenSet's name is a non-empty string";
      return isPlain(o["set"]) ? undefined : "tokenSet's set is an object";
    }
    case "show":
      return args.length === 1 && typeof args[0] === "string" && args[0] !== "" ? undefined : "show takes one token name";
    case "find": {
      if (args.length < 1 || args.length > 2 || typeof args[0] !== "string") return "find takes a query and, optionally, an object of options";
      const o = args[1];
      if (o === undefined) return undefined;
      if (!isPlain(o)) return "find takes a query and, optionally, an object of options";
      const bad = Object.keys(o).find((k) => !FIND_OPTIONS.includes(k));
      if (bad !== undefined) return `find has no option ${JSON.stringify(bad)}`;
      if (o["limit"] !== undefined && !(typeof o["limit"] === "number" && Number.isSafeInteger(o["limit"]) && o["limit"] >= 0)) return "find's limit is a count";
      if (o["retired"] !== undefined && typeof o["retired"] !== "boolean") return "find's retired is true or false";
      if (o["type"] !== undefined && typeof o["type"] !== "string") return "find's type is a string";
      if (o["file"] !== undefined && !isPath(o["file"])) return "find's file is a path inside the project";
      return undefined;
    }
    case "gamut":
      return args.length === 1 && isPlain(args[0]) ? undefined : "gamut takes one colour object";
  }
}

/** checkToExtension reads a message from the webview; the extension acts on nothing else. */
export function checkToExtension(msg: unknown): Checked<ToExtension> {
  if (!isObject(msg) || typeof msg["type"] !== "string") return refuse("not a message");
  const m = msg;
  const withId = (check?: string): Checked<ToExtension> => {
    if (!isId(m["id"])) return refuse(`${String(m["type"])} has no id`);
    return check === undefined ? { ok: true, value: m as unknown as ToExtension } : refuse(check);
  };
  switch (m["type"]) {
    case "readAll":
      return withId();
    case "stat":
      return withId(isPath(m["path"]) ? undefined : `${JSON.stringify(m["path"])} is not a path inside the project`);
    case "write":
      return withId(checkWrite(m["changes"]));
    case "core": {
      const fn = m["fn"];
      if (!(CORE_FNS as readonly unknown[]).includes(fn)) return withId(`core has no call ${JSON.stringify(fn)} here`);
      const args = m["args"];
      return withId(Array.isArray(args) ? checkCoreArgs(fn as CoreFn, args) : "core's args are a list");
    }
    case "usages":
      return typeof m["token"] === "string" && m["token"] !== ""
        ? { ok: true, value: m as unknown as ToExtension }
        : refuse("usages names a token");
    case "ready":
      return { ok: true, value: { type: "ready" } };
    default:
      return refuse(`unknown message type ${JSON.stringify(m["type"])}`);
  }
}

/** checkFromExtension reads a message from the extension; the webview acts on nothing else. */
export function checkFromExtension(msg: unknown): Checked<FromExtension> {
  if (!isObject(msg) || typeof msg["type"] !== "string") return refuse("not a message");
  switch (msg["type"]) {
    case "reply": {
      if (!isId(msg["id"]) || typeof msg["ok"] !== "boolean") return refuse("a reply has an id and ok");
      if (!msg["ok"] && !(typeof msg["error"] === "string" && typeof msg["name"] === "string")) return refuse("a failed reply has an error");
      return { ok: true, value: msg as unknown as FromExtension };
    }
    case "reload":
      return { ok: true, value: { type: "reload" } };
    case "project":
      return typeof msg["name"] === "string" ? { ok: true, value: msg as unknown as FromExtension } : refuse("project carries a name");
    default:
      return refuse(`unknown message type ${JSON.stringify(msg["type"])}`);
  }
}
