// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import assert from "node:assert/strict";
import test from "node:test";
import { FigmaPlanningError, planVariableIdentities } from "../src/index.ts";
import type { DesiredVariable, ExistingVariable, VariableCollectionIdentity } from "../src/index.ts";

const collections = [
  { collectionName: "Tokens", collectionId: "collection:1" },
  { collectionName: "Primitives", collectionId: "collection:2" },
  { collectionName: "New collection", collectionId: null },
] as const satisfies readonly VariableCollectionIdentity[];
const desired = [
  { collection: "Tokens", name: "accent", type: "COLOR", id: "variable:1" },
  { collection: "Primitives", name: "accent", type: "COLOR" },
  { collection: "Tokens", name: "space", type: "FLOAT" },
  { collection: "New collection", name: "duration", type: "TIMING" },
] as const satisfies readonly DesiredVariable[];
const existing = [
  { collectionId: "collection:1", name: "old-accent", type: "COLOR", id: "variable:1" },
  { collectionId: "collection:2", name: "accent", type: "COLOR", id: "variable:2" },
  { collectionId: "collection:1", name: "legacy", type: "BOOLEAN", id: "variable:3" },
  { collectionId: "outside", name: "accent", type: "COLOR", id: "variable:4" },
] as const satisfies readonly ExistingVariable[];

function rejects(code: string, action: () => unknown): void {
  assert.throws(action, (error: unknown) => error instanceof FigmaPlanningError && error.code === code && /preview again/i.test(error.message));
}

test("plans identity-first renames, scoped name matches and creates; retains owned orphans", () => {
  const before = structuredClone({ collections, desired, existing });
  const plan = planVariableIdentities(collections, desired, existing);
  assert.deepEqual(plan.variables, [
    { collection: "Tokens", name: "accent", type: "COLOR", existingId: "variable:1", match: "identity", previousName: "old-accent" },
    { collection: "Primitives", name: "accent", type: "COLOR", existingId: "variable:2", match: "name", previousName: "accent" },
    { collection: "Tokens", name: "space", type: "FLOAT", existingId: null, match: "create", previousName: null },
    { collection: "New collection", name: "duration", type: "TIMING", existingId: null, match: "create", previousName: null },
  ]);
  assert.deepEqual(plan.orphans, [existing[2]]);
  assert.deepEqual({ collections, desired, existing }, before);
  assert.deepEqual(planVariableIdentities(collections, desired, existing), plan);
});

test("refuses unknown collections, stale and wrong-collection IDs", () => {
  rejects("invalid-source", () => planVariableIdentities(collections, [{ collection: "missing", name: "accent", type: "COLOR" }], existing));
  for (const id of ["variable:missing", "variable:2", "variable:4"]) {
    rejects("stale-identity", () => planVariableIdentities(collections, [{ ...desired[0], id }], existing));
  }
  rejects("stale-identity", () => planVariableIdentities(collections, [{ ...desired[3], id: "variable:1" }], existing));
});

test("refuses variable type transitions, duplicate names and claimed identities", () => {
  rejects("variable-type", () => planVariableIdentities(collections, [{ ...desired[0], type: "FLOAT" }], existing));
  rejects("variable-type", () => planVariableIdentities(collections, [{ ...desired[1], type: "STRING" }], existing));
  rejects("invalid-source", () => planVariableIdentities(collections, [desired[0], desired[0]], existing));
  rejects("ambiguous-variable", () => planVariableIdentities(collections, [desired[0], { ...desired[0], name: "other" }], existing));
});

test("requires an ID for duplicate native names and refuses colliding renames", () => {
  const duplicated = [...existing, { ...existing[1], id: "variable:duplicate" }];
  rejects("ambiguous-variable", () => planVariableIdentities(collections, [desired[1]], duplicated));
  const byId = planVariableIdentities(collections, [{ ...desired[1], id: "variable:2" }], duplicated);
  assert.equal(byId.variables[0]?.existingId, "variable:2");
  assert.ok(byId.orphans.some((orphan) => orphan.id === "variable:duplicate"));
  rejects("name-conflict", () => planVariableIdentities(collections, [{ ...desired[0], name: "legacy" }], existing));
});

test("refuses invalid names and inconsistent snapshot identities", () => {
  rejects("invalid-source", () => planVariableIdentities([...collections, collections[0]], desired, existing));
  rejects("invalid-source", () => planVariableIdentities([...collections, { collectionName: "Another", collectionId: "collection:1" }], desired, existing));
  rejects("invalid-source", () => planVariableIdentities(collections, desired, [...existing, { ...existing[0], collectionId: "collection:2" }]));
  for (const name of ["", " ", "é".repeat(2049), "\ud800"]) {
    rejects("invalid-source", () => planVariableIdentities(collections, [{ ...desired[0], name }], existing));
  }
  rejects("invalid-source", () => planVariableIdentities(collections, [{ ...desired[0], id: "" }], existing));
  rejects("invalid-source", () => planVariableIdentities(collections, desired, [{ ...existing[0], id: "" }]));
  rejects("invalid-source", () => planVariableIdentities(collections, [{ ...desired[0], type: "BOOLEAN" } as unknown as DesiredVariable], existing));
  rejects("invalid-source", () => planVariableIdentities(collections, desired, [{ ...existing[0], type: "UNKNOWN" } as unknown as ExistingVariable]));
});

test("handles an empty native collection and validates inventory ceilings", () => {
  const plan = planVariableIdentities(collections, [desired[0]].map(({ collection, name, type }) => ({ collection, name, type })), []);
  assert.equal(plan.variables[0]?.match, "create");
  assert.deepEqual(planVariableIdentities([], [], []), { variables: [], orphans: [] });
  rejects("invalid-source", () => planVariableIdentities(collections, Array(100_001).fill(desired[0]), []));
  rejects("invalid-source", () => planVariableIdentities(collections, [], Array(100_001).fill(existing[0])));
});
