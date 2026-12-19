// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { fail, validateName } from "./planning-error.ts";

const sourceTypes = ["COLOR", "FLOAT", "STRING", "TIMING", "EASING"] as const;
type SourceVariableType = typeof sourceTypes[number];
type NativeVariableType = SourceVariableType | "BOOLEAN";
const maxVariables = 100_000;

/** Collection identity selected by the preceding collection-mode plan. */
export interface VariableCollectionIdentity {
  readonly collectionName: string;
  readonly collectionId: string | null;
}

/** Validated source variable with an optional ID scoped to the selected file. */
export interface DesiredVariable {
  readonly collection: string;
  readonly name: string;
  readonly type: SourceVariableType;
  readonly id?: string;
}

/** Local variables observed in the selected file, including unsupported orphans. */
export interface ExistingVariable {
  readonly collectionId: string;
  readonly name: string;
  readonly type: NativeVariableType;
  readonly id: string;
}

/** Identity decisions for subsequent value and metadata planning. */
export interface VariableIdentityPlan {
  readonly variables: readonly {
    readonly collection: string;
    readonly name: string;
    readonly type: SourceVariableType;
    readonly existingId: string | null;
    readonly match: "identity" | "name" | "create";
    readonly previousName: string | null;
  }[];
  readonly orphans: readonly ExistingVariable[];
}

function appendNamed<T>(names: Map<string, T[]>, name: string, value: T): void {
  const prior = names.get(name);
  if (prior) prior.push(value);
  else names.set(name, [value]);
}

/**
 * Resolve variable identities without mutating Figma or either input snapshot.
 * @param collections Collection identity decisions (existing or to be created).
 * @param desired Source variables with already file-scoped stored identities.
 * @param existing Local native variable inventory in the selected file.
 * @returns Source-order identity decisions and orphans in owned collections.
 * @throws {FigmaPlanningError} Stale, ambiguous, conflicting or invalid input.
 * @example planVariableIdentities([{collectionName: "Tokens", collectionId: null}], [{collection: "Tokens", name: "ink", type: "COLOR"}], [])
 */
export function planVariableIdentities(collections: readonly VariableCollectionIdentity[], desired: readonly DesiredVariable[], existing: readonly ExistingVariable[]): VariableIdentityPlan {
  if (desired.length > maxVariables || existing.length > maxVariables) fail("invalid-source", `Variable inventory exceeds ${maxVariables} entries`);
  const byCollection = new Map<string, VariableCollectionIdentity>();
  const ownedIds = new Set<string>();
  for (const collection of collections) {
    validateName(collection.collectionName, "Source collection name");
    if (byCollection.has(collection.collectionName)) fail("invalid-source", `Collection ${collection.collectionName} is repeated`);
    byCollection.set(collection.collectionName, collection);
    if (collection.collectionId !== null) {
      validateName(collection.collectionId, "Existing collection ID");
      if (ownedIds.has(collection.collectionId)) fail("invalid-source", `Collection ID ${collection.collectionId} is claimed more than once`);
      ownedIds.add(collection.collectionId);
    }
  }
  const byId = new Map<string, ExistingVariable>();
  const byNativeName = new Map<string, Map<string, ExistingVariable[]>>();
  for (const variable of existing) {
    validateName(variable.id, "Existing variable ID");
    validateName(variable.collectionId, `Variable ${variable.id} collection ID`);
    validateName(variable.name, `Variable ${variable.id} name`);
    if (variable.type !== "BOOLEAN" && !sourceTypes.includes(variable.type)) fail("invalid-source", `Variable ${variable.id} has an unsupported native type`);
    if (byId.has(variable.id)) fail("invalid-source", `Existing variable ID ${variable.id} is repeated`);
    byId.set(variable.id, variable);
    let names = byNativeName.get(variable.collectionId);
    if (!names) {
      names = new Map();
      byNativeName.set(variable.collectionId, names);
    }
    appendNamed(names, variable.name, variable);
  }
  const claimed = new Set<string>();
  const sourceNames = new Map<string, Set<string>>();
  const variables: VariableIdentityPlan["variables"][number][] = [];
  for (const variable of desired) {
    const collection = byCollection.get(variable.collection);
    if (!collection) fail("invalid-source", `Variable ${variable.name} refers to an unknown collection ${variable.collection}`);
    validateName(variable.name, `Variable in ${variable.collection}`);
    if (!sourceTypes.includes(variable.type)) fail("invalid-source", `Variable ${variable.name} has an unsupported source type`);
    let names = sourceNames.get(variable.collection);
    if (!names) {
      names = new Set();
      sourceNames.set(variable.collection, names);
    }
    if (names.has(variable.name)) fail("invalid-source", `Collection ${variable.collection} repeats variable ${variable.name}`);
    names.add(variable.name);
    const matches = collection.collectionId === null ? [] : byNativeName.get(collection.collectionId)?.get(variable.name) ?? [];
    let match: ExistingVariable | undefined;
    if (variable.id !== undefined) {
      validateName(variable.id, `Variable ${variable.name} stored ID`);
      match = byId.get(variable.id);
      if (!match || match.collectionId !== collection.collectionId) fail("stale-identity", `Variable ${variable.name} stored ID ${variable.id} does not belong to collection ${variable.collection}`);
    } else {
      if (matches.length > 1) fail("ambiguous-variable", `Collection ${variable.collection} variable ${variable.name} matches multiple native variables`, "Select the intended variable ID in the identity map");
      match = matches[0];
    }
    if (!match) {
      variables.push({ collection: variable.collection, name: variable.name, type: variable.type, existingId: null, match: "create", previousName: null });
      continue;
    }
    if (claimed.has(match.id)) fail("ambiguous-variable", `Variable ID ${match.id} is claimed by multiple source variables`);
    if (match.type !== variable.type) fail("variable-type", `Variable ${variable.collection}/${variable.name} changes type from ${match.type} to ${variable.type}`, "Keep the existing type or choose a separate variable");
    if (match.name !== variable.name && matches.length > 0) fail("name-conflict", `Variable ${variable.collection}/${variable.name} would rename into another variable's name`, "Choose an unused name or reconcile existing names");
    claimed.add(match.id);
    variables.push({ collection: variable.collection, name: variable.name, type: variable.type, existingId: match.id, match: variable.id === undefined ? "name" : "identity", previousName: match.name });
  }
  return { variables, orphans: existing.filter((variable) => ownedIds.has(variable.collectionId) && !claimed.has(variable.id)).map((variable) => ({ ...variable })) };
}
