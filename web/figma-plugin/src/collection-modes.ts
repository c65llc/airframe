// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

/** A source mode may carry an identity from the selected file's lock entry. */
export interface DesiredMode { readonly name: string; readonly id?: string }
/** Modes and the base requested by a validated source collection. */
export interface DesiredCollection { readonly name: string; readonly base: string; readonly modes: readonly DesiredMode[] }
/** An observed native mode; its identity must survive renames. */
export interface ExistingMode { readonly id: string; readonly name: string }
/** A local collection snapshot, captured before review. */
export interface ExistingCollection { readonly id: string; readonly name: string; readonly defaultModeId: string; readonly modes: readonly ExistingMode[] }
/** A nondestructive mode proposal. New collections reuse Figma's automatic first mode for the base. */
export interface CollectionModePlan {
  readonly collectionName: string;
  readonly collectionId: string | null;
  readonly requiredCapacity: number;
  readonly modes: readonly { readonly name: string; readonly existingId: string | null }[];
  readonly newModeNames: readonly string[];
  readonly renames: readonly { readonly id: string; readonly from: string; readonly to: string }[];
  readonly orphans: readonly ExistingMode[];
}

/** A located planning refusal with an actionable recovery message. */
export class FigmaPlanningError extends Error {
  readonly code: "invalid-source" | "invalid-capacity" | "ambiguous-mode" | "stale-identity" | "name-conflict" | "default-mode" | "mode-limit";
  /** @param code Stable refusal category. @param message What failed and how to recover. */
  constructor(code: FigmaPlanningError["code"], message: string) {
    super(message);
    this.name = "FigmaPlanningError";
    this.code = code;
  }
}

function fail(code: FigmaPlanningError["code"], problem: string, recovery = "Correct the named source, identities or capacity") : never {
  throw new FigmaPlanningError(code, `${problem}; ${recovery}, then preview again.`);
}

function validateName(value: string, location: string): void {
  if (!value.trim()) fail("invalid-source", `${location} must not be empty`);
  // The plugin sandbox need not provide TextEncoder. Count Unicode scalars
  // without accepting lone surrogates that would change when serialized.
  let byteCount = 0;
  for (const character of value) {
    if (character.length === 2) byteCount += 4;
    else {
      const code = character.charCodeAt(0);
      if (code >= 0xd800 && code <= 0xdfff) fail("invalid-source", `${location} contains malformed Unicode`);
      byteCount += code < 0x80 ? 1 : code < 0x800 ? 2 : 3;
    }
    if (byteCount > 4096) fail("invalid-source", `${location} exceeds 4096 UTF-8 bytes`);
  }
}

/**
 * Plan collection modes without writing or changing the input snapshots.
 * @param desired Validated source names, optional file-scoped IDs and base.
 * @param existing Observed local collection, or null when creating one.
 * @param modeCapacity Declared maximum modes in a collection for this file.
 * @returns Stable ID reuse/rename/create decisions and retained orphan modes.
 * @throws {FigmaPlanningError} Invalid, ambiguous, stale or over-capacity input;
 * a changed native default or a rename collision is refused before any write.
 * @example planCollectionModes({name: "Theme", base: "day", modes: [{name: "day"}]}, null, 1)
 */
export function planCollectionModes(desired: DesiredCollection, existing: ExistingCollection | null, modeCapacity: number): CollectionModePlan {
  if (!Number.isSafeInteger(modeCapacity) || modeCapacity < 1) fail("invalid-capacity", "Maximum modes per collection must be a positive safe integer");
  validateName(desired.name, "Collection name");
  validateName(desired.base, `Collection ${desired.name} base`);
  if (!desired.modes.length || desired.modes.length > 1024) fail("invalid-source", `Collection ${desired.name} needs between 1 and 1024 source modes`);
  const names = new Set<string>();
  for (const mode of desired.modes) {
    validateName(mode.name, `Collection ${desired.name} mode name`);
    if (names.has(mode.name)) fail("invalid-source", `Collection ${desired.name} repeats source mode ${mode.name}`);
    names.add(mode.name);
  }
  const base = desired.modes.find((mode) => mode.name === desired.base);
  if (!base) fail("invalid-source", `Collection ${desired.name} base ${desired.base} is not a source mode`);
  const byId = new Map<string, ExistingMode>();
  if (existing) {
    validateName(existing.id, "Existing collection ID");
    validateName(existing.name, "Existing collection name");
    if (!existing.modes.length || existing.modes.length > 1024) fail("invalid-source", `Collection ${desired.name} has an invalid existing mode count`);
    for (const mode of existing.modes) {
      validateName(mode.id, `Collection ${desired.name} mode ID`);
      validateName(mode.name, `Collection ${desired.name} existing mode name`);
      if (byId.has(mode.id)) fail("invalid-source", `Collection ${desired.name} repeats existing mode ID ${mode.id}`);
      byId.set(mode.id, mode);
    }
    if (!byId.has(existing.defaultModeId)) fail("invalid-source", `Collection ${desired.name} default mode ID is missing`);
  }
  const claimed = new Set<string>();
  const modes: { name: string; existingId: string | null }[] = [];
  const renames: { id: string; from: string; to: string }[] = [];
  let baseId: string | null = null;
  for (const mode of [base, ...desired.modes.filter((candidate) => candidate.name !== desired.base)]) {
    let match: ExistingMode | undefined;
    if (mode.id !== undefined) {
      validateName(mode.id, `Collection ${desired.name} source mode ID`);
      match = byId.get(mode.id);
      if (!match) fail("stale-identity", `Collection ${desired.name} stored mode ID ${mode.id} does not exist in this collection`);
    } else {
      const matches = existing?.modes.filter((candidate) => candidate.name === mode.name) ?? [];
      if (matches.length > 1) fail("ambiguous-mode", `Collection ${desired.name} mode ${mode.name} matches multiple existing modes`, "Select the intended mode ID in the identity map");
      match = matches[0];
    }
    if (match) {
      if (claimed.has(match.id)) fail("ambiguous-mode", `Collection ${desired.name} mode ID ${match.id} is claimed by multiple source modes`);
      claimed.add(match.id);
      if (match.name !== mode.name) {
        if (existing?.modes.some((candidate) => candidate.id !== match.id && candidate.name === mode.name)) fail("name-conflict", `Collection ${desired.name} mode name ${mode.name} belongs to another mode`, "Choose unused mode names or reconcile the existing names");
        renames.push({ id: match.id, from: match.name, to: mode.name });
      }
      if (mode.name === desired.base) baseId = match.id;
    }
    modes.push({ name: mode.name, existingId: match?.id ?? null });
  }
  const newModeNames = modes.filter((mode) => mode.existingId === null).map((mode) => mode.name);
  const requiredCapacity = existing ? existing.modes.length + newModeNames.length : desired.modes.length;
  if (requiredCapacity > modeCapacity) fail("mode-limit", `Collection ${desired.name} needs ${requiredCapacity} modes including retained modes, exceeding declared capacity ${modeCapacity}`, "Increase the declared capacity only if this file supports it, or reduce the source modes");
  // The public API cannot select a different defaultModeId. Recreating a
  // collection would destroy bindings, and changing page modes is a design edit.
  if (existing && baseId !== existing.defaultModeId) fail("default-mode", `Collection ${desired.name} source base would change the existing default mode`, "Restore the existing base mapping or choose a separate collection");
  return { collectionName: desired.name, collectionId: existing?.id ?? null, requiredCapacity, modes, newModeNames, renames, orphans: existing?.modes.filter((mode) => !claimed.has(mode.id)).map((mode) => ({ id: mode.id, name: mode.name })) ?? [] };
}
