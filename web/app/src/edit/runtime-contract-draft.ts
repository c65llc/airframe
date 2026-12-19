// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { jsonLanguage } from "@codemirror/lang-json";
import { runtimeNumberRoundTrips } from "./runtime-number.ts";

type Node = ReturnType<typeof jsonLanguage.parser.parse>["topNode"];
interface Member { name: string; node: Node; key: Node; value: Node }
type Edit = {kind: "set"; literal: string} | {kind: "rename"; name: string} | {kind: "remove"};
function members(text: string, object: Node): Member[] {
  const entries: Member[] = [];
  for (let node = object.firstChild; node; node = node.nextSibling) {
    const key = node.name === "Property" ? node.getChild("PropertyName") : null;
    const value = node.lastChild;
    if (key && value) entries.push({name:JSON.parse(text.slice(key.from,key.to)) as string,node,key,value});
  }
  return entries;
}
function parse(source: string) {
  const text = source.trim() ? source : "{}";
  try { JSON.parse(text); } catch { return; }
  const root = jsonLanguage.parser.parse(text).topNode.getChild("Object");
  return root ? {text,root} : undefined;
}
function duplicated(text: string, root: Node): boolean {
  const pending = [root];
  while (pending.length) {
    const node = pending.pop(); if (!node) break;
    if (node.name === "Object") {
      const names = members(text,node).map(member=>member.name);
      if (new Set(names).size !== names.length) return true;
    }
    for (let child = node.firstChild; child; child = child.nextSibling) pending.push(child);
  }
  return false;
}
function at(source: string, path: string[]) {
  const parsed = parse(source);
  if (!parsed || duplicated(parsed.text,parsed.root)) return;
  let object = parsed.root;
  for (const name of path) {
    const member = members(parsed.text,object).find(member=>member.name===name);
    if (!member || member.value.name !== "Object") return;
    object = member.value;
  }
  return {text:parsed.text,object,entries:members(parsed.text,object)};
}

/** Detect ambiguous object keys at every depth before serialization loses members.
 * @param text Current contract field JSON; malformed JSON is left to its parser.
 * @returns Whether any object contains duplicate decoded names.
 */
export function duplicateContractNames(text: string): boolean {
  const parsed = parse(text);
  return parsed ? duplicated(parsed.text,parsed.root) : false;
}

/** Read names and exact literals without normalizing numbers or unknown values.
 * @param source Current contract-map draft; absent text represents an empty map.
 * @param path Nested object member names; empty selects the top-level map.
 * @returns Ordered literal snapshots, or null for malformed/ambiguous/nonobject paths.
 */
export function contractMembers(source: string, path: string[] = []): {name:string;literal:string}[] | null {
  const parsed = at(source,path);
  return parsed?.entries.map(member=>({name:member.name,literal:parsed.text.slice(member.value.from,member.value.to)})) ?? null;
}

/** Edit one JSON member while preserving every unrelated byte and literal.
 * Canonical Preview, rather than this draft helper, validates contract semantics.
 * @param source Current field draft, including incomplete source that must be retained.
 * @param path Object path containing the selected member.
 * @param name Exact current member name; set also permits a new member.
 * @param edit Set a JSON literal, rename the key or remove the member.
 * @returns New source, or undefined for malformed/ambiguous/unavailable operations.
 */
export function editContractMember(source: string, path: string[], name: string, edit: Edit): string | undefined {
  const parsed = at(source,path); if (!parsed) return;
  const {text,object,entries} = parsed;
  const splice = (from:number,to:number,literal:string)=>text.slice(0,from)+literal+text.slice(to);
  const index = entries.findIndex(member=>member.name===name);
  const member = entries[index];
  if (edit.kind === "set") {
    try { JSON.parse(edit.literal); } catch { return; }
    return member ? splice(member.value.from,member.value.to,edit.literal)
      : splice(object.to-1,object.to-1,`${entries.length ? ", " : ""}${JSON.stringify(name)}: ${edit.literal}`);
  }
  if (!member) return;
  if (edit.kind === "rename") return splice(member.key.from,member.key.to,JSON.stringify(edit.name));
  const next = entries[index+1]; const previous = entries[index-1];
  return next ? splice(member.node.from,next.node.from,"") : splice(previous?.node.to ?? member.node.from,member.node.to,"");
}

/** Find numeric precision loss before JSON.parse erases a contract's source digits.
 * @param text Current raw JSON contract draft; malformed JSON retains its existing parser error.
 * @returns First nonfinite or rounded number literal, or undefined; numbers inside strings are ignored.
 */
export function roundedContractNumber(text: string): string | undefined {
  try { JSON.parse(text); } catch { return; }
  let rounded: string | undefined;
  jsonLanguage.parser.parse(text).iterate({ enter(node) {
    if (rounded !== undefined) return false;
    if (node.name === "Number") {
      const original = text.slice(node.from, node.to);
      if (!runtimeNumberRoundTrips(original)) rounded = original;
    }
  } });
  return rounded;
}
