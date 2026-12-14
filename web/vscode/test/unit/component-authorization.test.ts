// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { expect, it } from "vitest";
import type { EditResult } from "@c65llc/airframe-core";
import { HeldEdit, PanelRefusal } from "../../src/panel.ts";
import type { Project } from "../../src/projects.ts";

const project = { name: "component project" } as unknown as Project;
const result: EditResult = {
  files: { "design-system/components/row.yaml": "id: row\nnoun: Updated row\n" },
  generated: {}, diffs: {}, lint: { version: 1, errors: [], warnings: [] }, lintDelta: { added: [], removed: [] },
};
const base = { "design-system/components/row.yaml": "id: row\n" };
const component = () => ({ method: "componentSet" as const, args: { id: "row", set: { noun: "Updated row" }, create: true } });

it("retains the component operation and arguments that produced the exact owned preview", () => {
  const held = new HeldEdit();
  const operation = component();
  held.hold(project, base, result, operation);
  expect(held.take(project, result.files)).toEqual({ base, result, operation });
  expect(() => held.take({ ...project }, result.files)).toThrow(PanelRefusal);
  expect(() => held.take(project, { ...result.files, "extra.yaml": "forged" })).toThrow(PanelRefusal);
});

it("keeps token operation identity distinct from component requests", () => {
  const held = new HeldEdit();
  const operation = { method: "tokenSet" as const, args: { name: "row", set: { $value: 12 } } };
  held.hold(project, base, result, operation);
  expect(held.take(project, result.files).operation).toEqual(operation);
});

it("uses the newest operation even when two previews produce identical bytes", () => {
  const held = new HeldEdit();
  held.hold(project, base, result, { method: "tokenSet", args: { name: "row", set: { $value: 12 } } });
  const operation = component();
  held.hold(project, base, result, operation);
  expect(held.take(project, result.files).operation).toEqual(operation);
});

it("preserves the authorized request if the caller later mutates its original arguments", () => {
  const held = new HeldEdit();
  const operation = component();
  held.hold(project, base, result, operation);
  operation.args.set.noun = "Changed after preview";
  expect(held.take(project, result.files).operation).toEqual(component());
});

it("does not expose a live handle into the held operation", () => {
  const held = new HeldEdit();
  held.hold(project, base, result, component());
  const copy = held.take(project, result.files).operation;
  if (copy.method === "componentSet") copy.args.set["noun"] = "Changed through readback";
  expect(held.take(project, result.files).operation).toEqual(component());
  held.clear();
  expect(() => held.take(project, result.files)).toThrow(PanelRefusal);
});
