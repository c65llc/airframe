// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import assert from "node:assert/strict";
import test from "node:test";
import { FigmaPlanningError, planCollectionModes } from "../src/index.ts";
import type { ExistingCollection, DesiredCollection, ExistingMode, DesiredMode } from "../src/index.ts";

const source = () => ({ name: "Appearance", base: "light", modes: [{ name: "light" }, { name: "dark" }] as DesiredMode[] } satisfies DesiredCollection);
const current = () => ({ id: "collection:1", name: "Appearance", defaultModeId: "mode:1", modes: [{ id: "mode:1", name: "light" }, { id: "mode:2", name: "dark" }] as ExistingMode[] } satisfies ExistingCollection);
function rejects(code: string, action: () => unknown): void {
  assert.throws(action, (error: unknown) => error instanceof FigmaPlanningError && error.code === code && /preview again/i.test(error.message));
}

test("plans a new collection with its base first without changing source input", () => {
  const desired = source(); desired.modes.reverse();
  const before = structuredClone(desired);
  const plan = planCollectionModes(desired, null, 2);
  assert.deepEqual(plan.modes, [{ name: "light", existingId: null }, { name: "dark", existingId: null }]);
  assert.equal(plan.collectionId, null);
  assert.equal(plan.requiredCapacity, 2);
  assert.deepEqual(plan.newModeNames, ["light", "dark"]);
  assert.deepEqual(plan.renames, []);
  assert.deepEqual(plan.orphans, []);
  assert.deepEqual(desired, before);
});

test("uses stored IDs for a rename and preserves the existing default mode", () => {
  const desired = source(); desired.modes[0] = { name: "light", id: "mode:1" };
  const existing = current(); existing.modes[0] = { id: "mode:1", name: "Old light" };
  const before = structuredClone(existing);
  const plan = planCollectionModes(desired, existing, 2);
  assert.equal(plan.collectionId, existing.id);
  assert.deepEqual(plan.modes, [{ name: "light", existingId: "mode:1" }, { name: "dark", existingId: "mode:2" }]);
  assert.deepEqual(plan.renames, [{ id: "mode:1", from: "Old light", to: "light" }]);
  assert.deepEqual(plan.newModeNames, []);
  assert.deepEqual(existing, before);
});

test("counts retained orphan modes before allowing a new mode", () => {
  const desired = source(); desired.modes.push({ name: "touch" });
  const existing = current(); existing.modes.push({ id: "mode:orphan", name: "Old mode" });
  const plan = planCollectionModes(desired, existing, 4);
  assert.equal(plan.requiredCapacity, 4);
  assert.deepEqual(plan.newModeNames, ["touch"]);
  assert.deepEqual(plan.orphans, [{ id: "mode:orphan", name: "Old mode" }]);
  assert.throws(() => planCollectionModes(desired, existing, 3), (error: unknown) => error instanceof FigmaPlanningError && error.code === "mode-limit" && /Appearance.*4.*3/.test(error.message));
});

test("requires a positive integral declared mode capacity", () => {
  for (const capacity of [0, -1, 1.5, NaN, Infinity]) rejects("invalid-capacity", () => planCollectionModes(source(), null, capacity));
});

test("rejects duplicate desired mode names and an absent source base", () => {
  const desired = source(); desired.modes.push({ name: "light" });
  rejects("invalid-source", () => planCollectionModes(desired, null, 10));
  rejects("invalid-source", () => planCollectionModes({ ...source(), base: "missing" }, null, 10));
});

test("requires IDs to disambiguate existing duplicate names", () => {
  const existing = current(); existing.modes.push({ id: "mode:other", name: "light" });
  rejects("ambiguous-mode", () => planCollectionModes(source(), existing, 3));
  const desired = source(); desired.modes[0] = { name: "light", id: "mode:1" };
  const plan = planCollectionModes(desired, existing, 3);
  assert.equal(plan.modes[0]?.existingId, "mode:1");
  assert.deepEqual(plan.orphans, [{ id: "mode:other", name: "light" }]);
});

test("rejects missing mode identities and two source modes claiming one ID", () => {
  const desired = source(); desired.modes[0] = { name: "light", id: "mode:foreign" };
  rejects("stale-identity", () => planCollectionModes(desired, current(), 3));
  rejects("stale-identity", () => planCollectionModes(desired, null, 3));
  desired.modes = [{ name: "light", id: "mode:1" }, { name: "other", id: "mode:1" }];
  rejects("ambiguous-mode", () => planCollectionModes(desired, current(), 3));
});

test("refuses a changed default instead of recreating a bound collection", () => {
  rejects("default-mode", () => planCollectionModes({ ...source(), base: "dark" }, current(), 3));
  const desired = source(); desired.base = "new"; desired.modes.push({ name: "new" });
  rejects("default-mode", () => planCollectionModes(desired, current(), 3));
});

test("rejects a rename into another mode's existing name", () => {
  const desired = source(); desired.base = "dark";
  desired.modes = [{ name: "dark", id: "mode:1" }, { name: "light", id: "mode:2" }];
  rejects("name-conflict", () => planCollectionModes(desired, current(), 2));
});

test("rejects invalid current default and repeated mode IDs", () => {
  rejects("invalid-source", () => planCollectionModes(source(), { ...current(), defaultModeId: "missing" }, 2));
  const existing = current(); existing.modes.push({ id: "mode:1", name: "another" });
  rejects("invalid-source", () => planCollectionModes(source(), existing, 3));
});

test("bounds names by UTF-8 bytes and rejects malformed Unicode and empty modes", () => {
  for (const name of ["", "  ", "é".repeat(2049), "\ud800"]) rejects("invalid-source", () => planCollectionModes({ ...source(), name }, null, 2));
  rejects("invalid-source", () => planCollectionModes({ ...source(), modes: [] }, null, 2));
  rejects("invalid-source", () => planCollectionModes({ ...source(), modes: Array.from({ length: 1025 }, (_, index) => ({ name: `mode-${index}` })) }, null, 2000));
});


test("accepts international names within the UTF-8 budget", () => {
  const desired = { name: "Theme 🌈 \ue000", base: "夜", modes: [{ name: "día" }, { name: "夜" }, { name: "🌈" }] };
  const plan = planCollectionModes(desired, null, 3);
  assert.equal(plan.modes[0]?.name, "夜");
  assert.equal(plan.requiredCapacity, 3);
});

test("rejects empty or oversized native mode inventories", () => {
  rejects("invalid-source", () => planCollectionModes(source(), { ...current(), modes: [] }, 3));
  const modes = Array.from({ length: 1025 }, (_, index) => ({ id: `mode-${index}`, name: `name-${index}` }));
  rejects("invalid-source", () => planCollectionModes(source(), { ...current(), modes }, 2000));
});
