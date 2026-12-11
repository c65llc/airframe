// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Ported from Gantry's web/vscode. What the integration suites share: the
// running extension's API, waiting on what the editor shows, and the
// providers as VS Code's own commands call them.

import { createHash } from "node:crypto";
import { readdirSync, readFileSync } from "node:fs";
import { join, relative } from "node:path";

import * as vscode from "vscode";

import type { AirframeApi } from "../../../src/extension.ts";

/** The longest a suite waits for the editor to show something, on a loaded machine. */
export const WAIT_MS = 30_000;

/** api activates the extension, if it is not yet, and waits for its first lint of every project. */
export async function api(): Promise<AirframeApi> {
  const ext = vscode.extensions.getExtension<AirframeApi>("c65llc.airframe-vscode");
  if (!ext) throw new Error("the extension is not installed in the test host");
  const airframe = await ext.activate();
  await airframe.diagnostics.settled();
  return airframe;
}

/** fileIn is the file at the slash path rel under the folder root. */
export function fileIn(root: string, rel: string): vscode.Uri {
  return vscode.Uri.joinPath(vscode.Uri.file(root), ...rel.split("/"));
}

/** airframe is the airframe findings on uri, as the Problems panel shows them. */
export function airframe(uri: vscode.Uri): vscode.Diagnostic[] {
  return vscode.languages.getDiagnostics(uri).filter((d) => d.source === "airframe");
}

/** rule is d's rule ID: the value of its code. */
export function rule(d: vscode.Diagnostic): string {
  return typeof d.code === "object" ? String(d.code.value) : String(d.code);
}

/**
 * waitFor polls ok every 25 ms until it holds and resolves with how long
 * that took, or rejects after timeoutMs with what.
 */
export async function waitFor(what: string, ok: () => boolean, timeoutMs = WAIT_MS): Promise<number> {
  const start = Date.now();
  for (;;) {
    if (ok()) return Date.now() - start;
    if (Date.now() - start > timeoutMs) throw new Error(`timed out after ${timeoutMs} ms waiting for ${what}`);
    await new Promise((r) => setTimeout(r, 25));
  }
}

/**
 * settles polls ok every 25 ms, as waitFor does, and resolves with whether
 * it held within timeoutMs, for a caller that has something to do when it
 * does not.
 */
export async function settles(ok: () => boolean, timeoutMs: number): Promise<boolean> {
  try {
    await waitFor("", ok, timeoutMs);
    return true;
  } catch {
    return false;
  }
}

/** open opens the file at uri in an editor and returns its document. */
export async function open(uri: vscode.Uri): Promise<vscode.TextDocument> {
  const doc = await vscode.workspace.openTextDocument(uri);
  await vscode.window.showTextDocument(doc);
  return doc;
}

/** inside is the position `delta` characters after the first `text` in doc. */
export function inside(doc: vscode.TextDocument, text: string, delta = 1): vscode.Position {
  const at = doc.getText().indexOf(text);
  if (at < 0) throw new Error(`${text} is not in ${doc.uri.toString()}`);
  return doc.positionAt(at + delta);
}

/** hoverMarkdown is the Markdown strings every hover provider returns at pos. */
export async function hoverMarkdown(uri: vscode.Uri, pos: vscode.Position): Promise<vscode.MarkdownString[]> {
  const hovers = await vscode.commands.executeCommand<vscode.Hover[]>("vscode.executeHoverProvider", uri, pos);
  return hovers
    .flatMap((h) => h.contents)
    .filter((c): c is vscode.MarkdownString => typeof c !== "string" && "value" in c);
}

/** airframeHover is Airframe's hover card at pos, or undefined when there is none. */
export async function airframeHover(uri: vscode.Uri, pos: vscode.Position): Promise<vscode.MarkdownString | undefined> {
  return (await hoverMarkdown(uri, pos)).find((m) => m.value.includes("Airframe"));
}

/** completions is the completion items at pos that Airframe offers (they carry its tier detail). */
export async function completions(uri: vscode.Uri, pos: vscode.Position, trigger?: string): Promise<vscode.CompletionItem[]> {
  const list = await vscode.commands.executeCommand<vscode.CompletionList>(
    "vscode.executeCompletionItemProvider",
    uri,
    pos,
    trigger,
  );
  return list.items.filter((i) => i.kind === vscode.CompletionItemKind.Color || i.kind === vscode.CompletionItemKind.Constant);
}

/** label is an item's label as a string. */
export function label(i: vscode.CompletionItem): string {
  return typeof i.label === "string" ? i.label : i.label.label;
}

/** snapshot is every file under dir with its SHA-256, to show that nothing was written. */
export function snapshot(dir: string): Record<string, string> {
  const out: Record<string, string> = {};
  const walk = (d: string) => {
    for (const e of readdirSync(d, { withFileTypes: true })) {
      const p = join(d, e.name);
      if (e.isDirectory()) walk(p);
      else out[relative(dir, p)] = createHash("sha256").update(readFileSync(p)).digest("hex");
    }
  };
  walk(dir);
  return out;
}
