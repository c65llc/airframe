// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Text typed into a form on a page and not saved yet, kept while the reader
// looks at something else: a form that lived only in its component would
// lose it on the way to another view. Drafts are held by key, for the open
// project only (another project starts with none), and the toolbar and the
// sidebar say which records have one.

import { signal } from "@preact/signals";

import type { Host } from "./host/host.ts";
import { app } from "./store.ts";

interface Held {
  owner: Host | null;
  entries: ReadonlyMap<string, unknown>;
}

const NONE: ReadonlyMap<string, unknown> = new Map();
const held = signal<Held>({ owner: null, entries: NONE });

/** entries is the open project's drafts by key. */
function entries(): ReadonlyMap<string, unknown> {
  const { owner, entries: kept } = held.value;
  return owner === app.host.value ? kept : NONE;
}

/** draftOf is the draft kept under key, or undefined. The caller that wrote it knows its type. */
export function draftOf<T>(key: string): T | undefined {
  return entries().get(key) as T | undefined;
}

/** keepDraft keeps value under key for the open project; undefined forgets it. */
export function keepDraft(key: string, value: unknown): void {
  const next = new Map(entries());
  if (value === undefined) {
    if (!next.delete(key)) return;
  } else next.set(key, value);
  held.value = { owner: app.host.value, entries: next };
}

/** draftField keeps text typed into one field of the record what names, as its edit page does: text put back as it was, initial, is no change to keep. */
export function draftField(what: string, field: string, text: string, initial: string): void {
  const key = editDraftKey(what);
  const others = Object.entries(draftOf<Readonly<Record<string, string>>>(key) ?? {}).filter(([name]) => name !== field);
  const next = Object.fromEntries(text === initial ? others : [...others, [field, text]]);
  keepDraft(key, Object.keys(next).length > 0 ? next : undefined);
}

/** forgetDrafts drops every draft. */
export function forgetDrafts(): void {
  held.value = { owner: null, entries: NONE };
}

/** countDrafts is how many things typed in the open project are not saved. */
export function countDrafts(): number {
  return entries().size;
}

/** hasDrafts reports whether anything typed in the open project is not saved. */
export function hasDrafts(): boolean {
  return entries().size > 0;
}

/** editDraftKey is the key what is typed on a record's edit page is kept under; what is EditPage's, such as "token surface". */
export function editDraftKey(what: string): string {
  return `edit:${what}`;
}

/** colourDraftKey is the key a colour adjusted in a token's inspector is kept under. */
export function colourDraftKey(token: string): string {
  return `colour:${token}`;
}

/** A token before and after a rename: its name, and its dotted path, which an alias to it is written as. */
export interface RenamedToken {
  old: string;
  new: string;
  oldPath?: string | undefined;
  newPath?: string | undefined;
}

/**
 * renameIn is a draft's text in field with the token from called to, where
 * the field names tokens: a colour's target, a contrast rule's colours, a
 * component's tokens and those of its variants. Text elsewhere is prose or
 * another kind of name.
 */
function renameIn(field: string, text: string, from: string, to: string): string {
  switch (field) {
    case "target":
    case "fg":
      return text === from ? to : text;
    case "bg":
      // JSON: one name, or a list of them.
      return text.replaceAll(JSON.stringify(from), JSON.stringify(to));
    case "tokens":
      return text.replace(/[^,\s]+/g, (name) => name === from ? to : name);
    case "variants": {
      let hasChanged = false;
      const rename = (key: string, value: unknown): unknown => {
        if (key !== "tokens" || !Array.isArray(value) || !value.includes(from)) return value;
        hasChanged = true;
        return value.map((name: unknown) => name === from ? to : name);
      };
      try {
        const renamed = JSON.stringify(JSON.parse(text, rename), null, 2);
        return hasChanged ? renamed : text;
      } catch {
        return text; // half-typed JSON stays as typed
      }
    }
    default:
      return text;
  }
}

/** moveTokenDrafts takes what is typed and not saved on a renamed token to its new name, and points every draft that leads to the token at it. */
export function moveTokenDrafts({ old: from, new: to, oldPath, newPath }: RenamedToken): void {
  for (const key of [(name: string) => editDraftKey(`token ${name}`), colourDraftKey]) {
    const typed = draftOf(key(from));
    if (typed === undefined) continue;
    keepDraft(key(from), undefined);
    keepDraft(key(to), typed);
  }
  const follow = (value: unknown, field = ""): unknown =>
    typeof value === "string" ? renameIn(field, oldPath && newPath ? value.replaceAll(`{${oldPath}}`, `{${newPath}}`) : value, from, to)
    : Array.isArray(value) ? value.map((each) => follow(each))
    : typeof value === "object" && value !== null ? Object.fromEntries(Object.entries(value).map(([name, each]) => [name, follow(each, name)]))
    : value;
  held.value = { owner: app.host.value, entries: new Map([...entries()].map(([key, value]) => [key, follow(value)])) };
}

/** isUnsaved reports whether the record what names has something typed and not saved. */
export function isUnsaved(what: string): boolean {
  return draftOf(editDraftKey(what)) !== undefined || (what.startsWith("token ") && draftOf(colourDraftKey(what.slice("token ".length))) !== undefined);
}
