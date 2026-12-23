// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import assert from "node:assert/strict";
import test from "node:test";
import { planNativePush, readNativeModes } from "../src/index.ts";
import type { NativePushInput, NativePushSnapshot, PushCollection } from "../src/index.ts";

const modes = readNativeModes([
  {path: "Theme/day.tokens.json", text: JSON.stringify({$extensions: {"com.figma.modeName": "day"}, ink: {$type: "number", $value: 1}, accent: {$type: "number", $value: "{ink}"}})},
  {path: "Theme/night.tokens.json", text: JSON.stringify({$extensions: {"com.figma.modeName": "night"}, ink: {$type: "number", $value: 2}, accent: {$type: "number", $value: "{ink}"}})},
]);
const desiredCollection: PushCollection = {name: "Theme", base: "day", modes: [{name: "day"}, {name: "night"}]};
const input: NativePushInput = {modes, collections: [desiredCollection], variableIds: [], modeCapacity: 4};
const empty: NativePushSnapshot = {fileKey: null, collections: [], variables: []};

test("plans all collection, variable and alias cells before writes", () => {
  const original = structuredClone(input);
  const plan = planNativePush(input, empty);
  assert.deepEqual(input, original);
  assert.deepEqual(plan.collections[0]?.modes, [{name: "day", existingId: null}, {name: "night", existingId: null}]);
  assert.deepEqual(plan.variables.map(variable => [variable.name, variable.identity.match, variable.values.length]), [["ink", "create", 2], ["accent", "create", 2]]);
  assert.ok(plan.variables[1]?.values.every(cell => cell.value.kind === "alias"));
  assert.deepEqual(plan.orphans, []);
  assert.deepEqual(planNativePush(input, empty), plan);
});

test("uses file-scoped collection, mode and variable IDs for in-place renames", () => {
  const snapshot: NativePushSnapshot = {fileKey: "abc", collections: [{id: "c1", name: "Former", defaultModeId: "d1", modes: [{id: "d1", name: "light"}, {id: "d2", name: "night"}, {id: "d3", name: "legacy"}]}], variables: [{collectionId: "c1", id: "v1", type: "FLOAT", name: "old-ink"}, {collectionId: "c1", id: "orphan", type: "FLOAT", name: "unused"}]};
  const selected: NativePushInput = {...input, identityFileKey: "abc", collections: [{name: "Theme", id: "c1", base: "day", modes: [{name: "day", id: "d1"}, {name: "night"}]}], variableIds: [{collection: "Theme", name: "ink", id: "v1"}]};
  const plan = planNativePush(selected, snapshot);
  assert.equal(plan.collections[0]?.collectionId, "c1");
  assert.deepEqual(plan.collections[0]?.renames, [{id: "d1", from: "light", to: "day"}]);
  assert.deepEqual(plan.collections[0]?.orphans, [{id: "d3", name: "legacy"}]);
  assert.equal(plan.variables.find(variable => variable.name === "ink")?.identity.existingId, "v1");
  assert.equal(plan.variables.find(variable => variable.name === "ink")?.identity.previousName, "old-ink");
  assert.deepEqual(plan.orphans.map(variable => variable.id), ["orphan"]);
  assert.throws(() => planNativePush(selected, {...snapshot, fileKey: "other"}), /selected file/);
});

test("refuses missing or ambiguous source and native collection matches", () => {
  const c = {id: "c1", name: "Theme", defaultModeId: "d1", modes: [{id: "d1", name: "day"}]};
  assert.throws(() => planNativePush({...input, collections: []}, empty), /collection/);
  assert.throws(() => planNativePush({...input, collections: [{name: "Theme", base: "day", modes: [{name: "day"}]}]}, empty), /mode/);
  assert.throws(() => planNativePush(input, {...empty, collections: [c, {...c, id: "c2"}]}), /multiple/);
  assert.throws(() => planNativePush({...input, modeCapacity: 1}, empty), /capacity/);
  assert.equal(planNativePush(input, {...empty, collections: [c]}).collections[0]?.collectionId, "c1");
});

test("rejects stale and colliding collection identities before variable planning", () => {
  const collection = {id: "c1", name: "Theme", defaultModeId: "d1", modes: [{id: "d1", name: "day"}]};
  const snapshot = {...empty, fileKey: "abc", collections: [collection]};
  const selected = {...input, identityFileKey: "abc", collections: [{...desiredCollection, id: "absent"}]};
  assert.throws(() => planNativePush(selected, snapshot), /stored ID absent/);
  assert.throws(() => planNativePush({...selected, collections: [{...desiredCollection, id: "c1"}]}, {...snapshot, collections: [{...collection, name: "Former"}, {...collection, id: "c2"}]}), /rename into another/);
  assert.throws(() => planNativePush(input, {...snapshot, collections: [collection, collection]}), /repeated/);
  assert.throws(() => planNativePush({...input, collections: [desiredCollection, desiredCollection]}, snapshot), /missing or repeated/);
  assert.throws(() => planNativePush({...input, collections: [{...desiredCollection, name: "Different"}]}, snapshot), /missing or repeated/);
  assert.throws(() => planNativePush({...input, collections: [{...desiredCollection, modes: [{name: "day"}, {name: "wrong"}]}]}, snapshot), /mode choices/);
  assert.throws(() => planNativePush({...input, collections: [{...desiredCollection, modes: [{name: "day", id: "d1"}, {name: "night"}]}]}, snapshot), /selected file/);
  assert.throws(() => planNativePush({...input, identityFileKey: "abc", variableIds: [{collection: "Theme", name: "ink", id: "v1"}, {collection: "Theme", name: "ink", id: "v2"}]}, snapshot), /multiple stored IDs/);
});
