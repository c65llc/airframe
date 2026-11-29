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

/** The core calls the webview may make: those the token views use. Never scope, diff or componentSet. */
export const CORE_FNS = ["values", "matrix", "lint", "tokenSet", "gamut"] as const;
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
    if (typeof text !== "string") return `${path}: Airframe never deletes a file; a change is text`;
    size += path.length + text.length;
    if (size > MAX_WRITE_BYTES) return `the write is over ${MAX_WRITE_BYTES} characters`;
  }
  return undefined;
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
      return withId(Array.isArray(m["args"]) ? undefined : "core's args are a list");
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
