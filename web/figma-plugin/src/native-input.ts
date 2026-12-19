// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { fail, validateName } from "./planning-error.ts";

const maxFiles = 1024;
const maxFileBytes = 16 * 1024 * 1024;
const maxSourceBytes = 64 * 1024 * 1024;
const maxRecords = 100_000;
const maxGroupDepth = 64;

type JSONObject = Readonly<Record<string, unknown>>;

/** One selected native Figma collection/mode file, in its relative folder. */
export interface NativeModeFile {
  readonly path: string;
  readonly text: string;
}

/** A flattened native token, prior to type, value and alias projection. */
export interface NativeVariableRecord {
  readonly name: string;
  readonly type: string;
  readonly value: unknown;
  readonly description: string;
  readonly metadata: JSONObject;
}

/** Source collection and mode identity from the folder and file metadata. */
export interface NativeModeRecord {
  readonly collection: string;
  readonly mode: string;
  readonly path: string;
  readonly variables: readonly NativeVariableRecord[];
}

interface Budget {
  records: number;
  pathBytes: number;
}

function sourceError(path: string, reason: string): never {
  fail("invalid-source", `${path}: ${reason}`, "Correct the native mode export");
}

function utf8Bytes(value: string): number {
  let bytes = 0;
  for (const character of value) {
    const code = character.charCodeAt(0);
    bytes += character.length === 2 ? 4 : code < 0x80 ? 1 : code < 0x800 ? 2 : 3;
  }
  return bytes;
}

function record(value: unknown, path: string, reason: string): JSONObject {
  if (typeof value !== "object" || value === null || Array.isArray(value)) sourceError(path, reason);
  return value as JSONObject;
}

// JSON.parse checks syntax, but silently keeps the last duplicate key and
// accepts overflowing numbers. Inspect its valid lexical input before using
// the parsed object, with an independent nesting bound.
function parseJSON(text: string, path: string): unknown {
  let parsed: unknown;
  try {
    parsed = JSON.parse(text) as unknown;
  } catch {
    sourceError(path, "invalid JSON");
  }
  const stack: Array<Set<string> | null> = [];
  for (let cursor = 0; cursor < text.length; cursor++) {
    const character = text.charAt(cursor);
    if (character === "{" || character === "[") {
      stack.push(character === "{" ? new Set() : null);
      if (stack.length > 128) sourceError(path, "JSON nesting exceeds 128");
    } else if (character === "}" || character === "]") {
      stack.pop();
    } else if (character === '"') {
      const start = cursor;
      for (cursor++; text[cursor] !== '"'; cursor++) {
        if (text[cursor] === "\\") cursor++;
      }
      let following = cursor + 1;
      while (/\s/.test(text.charAt(following))) following++;
      if (text[following] === ":") {
        const key = JSON.parse(text.slice(start, cursor + 1)) as string;
        // A colon following a string in a syntactically valid document
        // means it is an object key, so the innermost stack entry is a set.
        const keys = stack.at(-1) as Set<string>;
        if (keys.has(key)) sourceError(path, "duplicate JSON key");
        keys.add(key);
      }
    } else if (/[-0-9]/.test(character)) {
      const start = cursor;
      while (cursor + 1 < text.length && /[0-9.eE+-]/.test(text.charAt(cursor + 1))) cursor++;
      if (!Number.isFinite(Number(text.slice(start, cursor + 1)))) sourceError(path, "JSON number must be finite");
    }
  }
  return parsed;
}

function flatten(
  node: JSONObject, parts: readonly string[], inheritedType: string, path: string,
  budget: Budget, names: Set<string>, variables: NativeVariableRecord[],
): void {
  if (parts.length > maxGroupDepth) sourceError(path, "group depth exceeds 64");
  const name = parts.join("/");
  const location = name ? `${path}:${parts.at(-1)}` : path;
  if (name) validateName(name, location);
  const ownType = node["$type"];
  if (ownType !== undefined && typeof ownType !== "string") sourceError(location, "token type must be a string");
  const type = ownType ?? inheritedType;
  if (Object.hasOwn(node, "$value")) {
    if (!name || !type.trim()) sourceError(location, "token must have a name and type");
    if (names.has(name)) sourceError(location, "repeated variable path");
    names.add(name);
    budget.records++;
    budget.pathBytes += utf8Bytes(name);
    if (budget.records > maxRecords) sourceError(location, "export exceeds 100,000 variable/mode records");
    if (budget.pathBytes > maxSourceBytes) sourceError(location, "expanded variable paths exceed 64 MiB");
    const description = node["$description"];
    if (description !== undefined && typeof description !== "string") sourceError(location, "description must be a string");
    const metadata = node["$extensions"];
    variables.push({
      name, type, value: node["$value"], description: description ?? "",
      metadata: metadata === undefined ? {} : record(metadata, location, "metadata must be an object"),
    });
  }
  for (const [key, value] of Object.entries(node)) {
    if (key === "$root") {
      const root = record(value, location, "$root must be a token with $value");
      if (!Object.hasOwn(root, "$value")) sourceError(location, "$root must be a token with $value");
      flatten(root, parts, type, path, budget, names, variables);
    } else if (!key.startsWith("$")) {
      validateName(key, `${path} variable path segment`);
      flatten(record(value, location, "token or group must be an object"), [...parts, key], type, path, budget, names, variables);
    }
  }
}

/**
 * Read selected native mode documents without Figma access or filesystem writes.
 * Folder names determine collections. Root mode metadata determines named modes.
 * Types, raw values and native extensions remain available for the separate
 * value, alias, scope and style projection.
 * @param files The selected JSON files with their collection-relative paths.
 * @returns A source-order list of bounded flattened mode documents.
 * @throws {FigmaPlanningError} Malformed, ambiguous or oversized input.
 */
export function readNativeModes(files: readonly NativeModeFile[]): readonly NativeModeRecord[] {
  if (files.length === 0) fail("invalid-source", "Export contains no mode files");
  if (files.length > maxFiles) fail("invalid-source", "Export exceeds 1,024 mode files");
  let totalBytes = 0;
  for (const file of files) {
    // Check UTF-16 length first to avoid scanning a source already too long.
    const size = file.text.length > maxFileBytes ? file.text.length : utf8Bytes(file.text);
    if (size > maxFileBytes) fail("invalid-source", "Native input file exceeds 16 MiB");
    totalBytes += size;
    if (totalBytes > maxSourceBytes) fail("invalid-source", "Native input exceeds 64 MiB");
  }
  const budget = { records: 0, pathBytes: 0 };
  const seen = new Map<string, Set<string>>();
  const modes: NativeModeRecord[] = [];
  for (const file of files) {
    validateName(file.path, "Native file path");
    const parts = file.path.split("/");
    if (parts.some((part) => !part || part === "." || part === "..") || file.path.includes("\\") || !file.path.endsWith(".json")) {
      sourceError(file.path, "select a relative JSON path within the collection folder");
    }
    const collection = parts.at(-2);
    if (collection === undefined) sourceError(file.path, "select the named collection folder");
    validateName(collection, `${file.path} collection`);
    const document = record(parseJSON(file.text, file.path), file.path, "mode must be a JSON object");
    const extensions = record(document["$extensions"], file.path, "missing com.figma.modeName object");
    const mode = extensions["com.figma.modeName"];
    if (typeof mode !== "string" || !mode.trim()) sourceError(file.path, "com.figma.modeName must be a non-empty string");
    validateName(mode, `${file.path} mode name`);
    let collectionModes = seen.get(collection);
    if (!collectionModes) {
      collectionModes = new Set();
      seen.set(collection, collectionModes);
    }
    if (collectionModes.has(mode)) sourceError(file.path, "repeated collection/mode");
    collectionModes.add(mode);
    const variables: NativeVariableRecord[] = [];
    flatten(document, [], "", file.path, budget, new Set(), variables);
    modes.push({ collection, mode, path: file.path, variables });
  }
  return modes;
}
