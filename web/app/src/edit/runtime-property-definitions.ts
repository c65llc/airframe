// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { jsonLanguage } from "@codemirror/lang-json";
import { RUNTIME_PROPERTY_TYPES } from "./runtime-property-defaults.ts";

type SyntaxNode = ReturnType<typeof jsonLanguage.parser.parse>["topNode"];
type PropertyType = typeof RUNTIME_PROPERTY_TYPES[number];
interface Definition { name: string; type: PropertyType; values: string[] }
interface Entry { name: string; node: SyntaxNode; key: SyntaxNode; object: SyntaxNode; definition: Definition }
function members(object: SyntaxNode) {
  const result: { node: SyntaxNode; key: SyntaxNode; value: SyntaxNode }[] = [];
  for (let node = object.firstChild; node; node = node.nextSibling) {
    const key = node.name === "Property" ? node.getChild("PropertyName") : null;
    const value = node.lastChild;
    if (key && value) result.push({node, key, value});
  }
  return result;
}
function read(source: string) {
  const text = source.trim() ? source : "{}";
  try {
    const parsed: unknown = JSON.parse(text);
    if (parsed === null || typeof parsed !== "object" || Array.isArray(parsed)) return;
    const root = jsonLanguage.parser.parse(text).topNode.getChild("Object");
    if (!root) return;
    const entries: Entry[] = [];
    const names = new Set<string>();
    for (const {node, key, value} of members(root)) {
      const name = JSON.parse(text.slice(key.from, key.to)) as string;
      if (names.has(name) || value.name !== "Object") return;
      names.add(name);
      const property = JSON.parse(text.slice(value.from, value.to)) as Record<string, unknown>;
      if (!RUNTIME_PROPERTY_TYPES.some(type => type === property.type)) return;
      if (property.values !== undefined && (!Array.isArray(property.values) || property.values.some(item => typeof item !== "string"))) return;
      entries.push({name, node, key, object:value, definition:{name, type:property.type as PropertyType, values:property.values as string[] ?? []}});
    }
    return {text, root, entries};
  } catch { return; }
}

/** Detect duplicate root names before JSON.parse could discard an earlier definition. */
export function duplicatePropertyNames(text: string): boolean {
  try { JSON.parse(text); } catch { return false; }
  const root = jsonLanguage.parser.parse(text).topNode.getChild("Object");
  if (!root) return false;
  const names = members(root).map(member => JSON.parse(text.slice(member.key.from, member.key.to)) as string);
  return new Set(names).size !== names.length;
}

/** Read editable definitions; null leaves malformed or ambiguous JSON to its raw editor. */
export function propertyDefinitions(text: string): Definition[] | null {
  return read(text)?.entries.map(entry => entry.definition) ?? null;
}

/** Change one definition without rounding numeric literals or rewriting unrelated bytes.
 * Names/types do not migrate defaults or state/event references; canonical Preview
 * validates the complete proposal. Enum text preserves empty/invalid draft members.
 * @param source Current properties JSON draft, including absent/empty initial text.
 * @param index Source-order property position (ignored for add).
 * @param action Native control operation.
 * @param input Name, supported type or newline-separated enum members.
 * @returns Updated draft; undefined when unavailable or malformed.
 */
export function editPropertyDefinition(source: string, index: number, action: "name" | "type" | "values" | "add" | "remove", input?: string): string | undefined {
  const parsed = read(source);
  if (!parsed) return;
  const {text, root, entries} = parsed;
  const splice = (from: number, to: number, literal: string) => text.slice(0, from) + literal + text.slice(to);
  if (action === "add") {
    let name = "property";
    for (let number = 2; entries.some(entry => entry.name === name); number++) name = `property${number}`;
    return splice(root.to - 1, root.to - 1, `${entries.length ? ", " : ""}${JSON.stringify(name)}: {"type":"string","default":""}`);
  }
  const entry = entries[index];
  if (!entry) return;
  if (action === "remove") {
    const next = entries[index + 1];
    const previous = entries[index - 1];
    return next ? splice(entry.node.from, next.node.from, "") : splice(previous?.node.to ?? entry.node.from, entry.node.to, "");
  }
  if (input === undefined) return;
  if (action === "name") return splice(entry.key.from, entry.key.to, JSON.stringify(input));
  if (action === "type" && !RUNTIME_PROPERTY_TYPES.some(type => type === input)) return;
  const member = members(entry.object).findLast(member => JSON.parse(text.slice(member.key.from, member.key.to)) === action);
  const literal = JSON.stringify(action === "values" ? input.split("\n") : input);
  return member ? splice(member.value.from, member.value.to, literal)
    : splice(entry.object.to - 1, entry.object.to - 1, `, "${action}": ${literal}`);
}
