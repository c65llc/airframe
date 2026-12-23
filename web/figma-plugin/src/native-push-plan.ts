// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { planCollectionModes } from "./collection-modes.ts";
import type { CollectionModePlan, DesiredCollection, ExistingCollection } from "./collection-modes.ts";
import type { NativeModeRecord } from "./native-input.ts";
import { planNativeVariables } from "./native-metadata.ts";
import type { NativeVariablePlan } from "./native-metadata.ts";
import { fail, validateName } from "./planning-error.ts";
import { planVariableIdentities } from "./variable-identities.ts";
import type { ExistingVariable, VariableIdentityPlan } from "./variable-identities.ts";

/** The user's explicit base and any previously observed collection ID. */
export interface PushCollection extends DesiredCollection {
  readonly id?: string;
}

/** Previously observed variable identity, scoped to the selected Figma file. */
export interface PushVariableId {
  readonly collection: string;
  readonly name: string;
  readonly id: string;
}

/** Validated mode documents and explicit file-scope/capacity choices. */
export interface NativePushInput {
  readonly modes: readonly NativeModeRecord[];
  readonly collections: readonly PushCollection[];
  readonly variableIds: readonly PushVariableId[];
  readonly identityFileKey?: string;
  readonly modeCapacity: number;
  readonly remBase?: number;
}

/** A read-only native file inventory; null when Figma does not expose the key. */
export interface NativePushSnapshot {
  readonly fileKey: string | null;
  readonly collections: readonly ExistingCollection[];
  readonly variables: readonly ExistingVariable[];
}

/** Every collection mode and variable decision, including retained orphans. */
export interface NativePushPlan {
  readonly collections: readonly CollectionModePlan[];
  readonly variables: readonly (NativeVariablePlan & { readonly identity: VariableIdentityPlan["variables"][number] })[];
  readonly orphans: readonly ExistingVariable[];
}

function variableKey(collection: string, variable: string): string {
  return JSON.stringify([collection, variable]);
}

function matchCollection(desired: PushCollection, snapshot: NativePushSnapshot): ExistingCollection | null {
  const names = snapshot.collections.filter(current => current.name === desired.name);
  if (desired.id !== undefined) {
    validateName(desired.id, `Collection ${desired.name} stored ID`);
    const match = snapshot.collections.find(current => current.id === desired.id);
    if (!match) fail("stale-identity", `Collection ${desired.name} stored ID ${desired.id} is missing`);
    if (names.some(current => current.id !== match.id)) fail("name-conflict", `Collection ${desired.name} would rename into another collection's name`);
    return match;
  }
  if (names.length > 1) fail("name-conflict", `Collection ${desired.name} matches multiple native collections`, "Choose the intended collection ID");
  return names[0] ?? null;
}

/**
 * Compute the complete write-free native token push plan. Existing objects
 * are matched first by file-scoped identity, then by unambiguous name. Every
 * imported collection requires an explicit base and exact mode inventory.
 * @param input Native documents, choices and supported mode capacity.
 * @param snapshot Observed local Figma collection and variable identities.
 * @returns Reviewed collection, mode, variable and value operations.
 * @throws {FigmaPlanningError} Invalid or ambiguous mapping, capacity or input.
 */
export function planNativePush(input: NativePushInput, snapshot: NativePushSnapshot): NativePushPlan {
  const hasIds = input.variableIds.length > 0 || input.collections.some(collection => collection.id !== undefined || collection.modes.some(mode => mode.id !== undefined));
  if (hasIds && (!input.identityFileKey || input.identityFileKey !== snapshot.fileKey)) {
    fail("stale-identity", "Stored native identities do not belong to the selected file", "Choose the matching file or remove the stored identities");
  }
  const availableModes = new Map<string, Set<string>>();
  for (const mode of input.modes) {
    let names = availableModes.get(mode.collection);
    if (!names) availableModes.set(mode.collection, names = new Set());
    names.add(mode.mode);
  }
  const collectionIds = new Set<string>();
  for (const collection of snapshot.collections) {
    validateName(collection.id, "Observed collection ID");
    validateName(collection.name, "Observed collection name");
    if (collectionIds.has(collection.id)) fail("invalid-source", `Observed collection ID ${collection.id} is repeated`);
    collectionIds.add(collection.id);
  }
  const claimed = new Set<string>();
  const collections: CollectionModePlan[] = [];
  for (const desired of input.collections) {
    const names = availableModes.get(desired.name);
    if (!names || claimed.has(desired.name)) fail("invalid-source", `Source collection ${desired.name} is missing or repeated`);
    claimed.add(desired.name);
    if (desired.modes.length !== names.size || desired.modes.some(mode => !names.has(mode.name))) fail("invalid-source", `Collection ${desired.name} mode choices do not match its source documents`);
    collections.push(planCollectionModes(desired, matchCollection(desired, snapshot), input.modeCapacity));
  }
  if (claimed.size !== availableModes.size) fail("invalid-source", "Every source collection needs an explicit mode/base choice");
  const values = planNativeVariables(input.modes, input.remBase);
  const storedIds = new Map<string, string>();
  for (const entry of input.variableIds) {
    validateName(entry.id, "Stored variable ID");
    const key = variableKey(entry.collection, entry.name);
    if (storedIds.has(key)) fail("invalid-source", `Variable ${entry.collection}/${entry.name} has multiple stored IDs`);
    storedIds.set(key, entry.id);
  }
  const desired = values.map(value => {
    const id = storedIds.get(variableKey(value.collection, value.name));
    return {collection: value.collection, name: value.name, type: value.type, ...(id === undefined ? {} : {id})};
  });
  const identities = planVariableIdentities(collections, desired, snapshot.variables);
  // The variable identity planner preserves input order; both arrays share
  // the validated source inventory, including cross-collection alias cells.
  const variables = values.map((value, index) => ({...value, identity: identities.variables[index] as VariableIdentityPlan["variables"][number]}));
  return {collections, variables, orphans: identities.orphans};
}
