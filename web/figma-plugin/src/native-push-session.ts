// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { planNativePush } from "./native-push-plan.ts";
import type { NativePushInput, NativePushPlan, NativePushSnapshot } from "./native-push-plan.ts";
import type { ProjectedVariableValue } from "./native-values.ts";
import type { NativeVariableMetadata, NativeVariablePlan } from "./native-metadata.ts";
import { fail } from "./planning-error.ts";

type Literal = Extract<ProjectedVariableValue, {kind: "literal"}>["value"];

/** A complete native observation. Revision includes mutable values and metadata. */
export interface NativePushObservation extends NativePushSnapshot {
  readonly revision: string;
}

/** Native API operations. These are synchronous once a snapshot is observed. */
export interface NativePushPort {
  observe(): Promise<NativePushObservation>;
  createCollection(name: string): {readonly id: string; readonly defaultModeId: string};
  renameCollection(id: string, name: string): void;
  renameMode(collectionId: string, modeId: string, name: string): void;
  createMode(collectionId: string, name: string): string;
  createVariable(collectionId: string, name: string, type: NativeVariablePlan["type"]): string;
  renameVariable(id: string, name: string): void;
  writeMetadata(id: string, metadata: NativeVariableMetadata): void;
  writeValue(id: string, modeId: string, value: Literal): void;
  writeAlias(id: string, modeId: string, targetId: string): void;
}

/** The UI receives a copy of the private reviewed plan and its single-use ID. */
export interface NativePushReview {
  readonly id: number;
  readonly plan: NativePushPlan;
}

/** The exact completed operation prefix and the first operation that failed. */
export interface NativePushResult {
  readonly completed: readonly string[];
  readonly failure?: {readonly operation: string; readonly message: string};
}

function copy<T>(value: T): T {
  // All domain records are plain JSON. The Figma sandbox need not implement
  // structuredClone; the serialized copy protects approval from UI mutation.
  return JSON.parse(JSON.stringify(value)) as T;
}

function key(collection: string, item: string): string {
  return JSON.stringify([collection, item]);
}

function idOf(id: string | undefined, label: string): string {
  if (!id) throw new Error(`Native API did not provide an ID for ${label}; read the file and preview again.`);
  return id;
}

function execute(port: NativePushPort, observation: NativePushObservation, plan: NativePushPlan): NativePushResult {
  const completed: string[] = [];
  let operation = "prepare native push";
  const run = <T>(label: string, action: () => T): T => {
    operation = label;
    const result = action();
    completed.push(label);
    return result;
  };
  const collections = new Map<string, string>();
  const modes = new Map<string, string>();
  const variables = new Map<string, string>();
  try {
    for (const collection of plan.collections) {
      const name = collection.collectionName;
      let collectionId = collection.collectionId;
      let automaticBase: string | undefined;
      if (collectionId === null) {
        const created = run(`create collection ${name}`, () => port.createCollection(name));
        collectionId = idOf(created.id, name);
        automaticBase = idOf(created.defaultModeId, `${name} base mode`);
      } else {
        const existingId = collectionId;
        // The reviewed plan resolved this ID against the same observation.
        const existing = observation.collections.find(candidate => candidate.id === existingId) as NativePushSnapshot["collections"][number];
        if (existing.name !== name) run(`rename collection ${name}`, () => port.renameCollection(existingId, name));
      }
      collections.set(name, collectionId);
      // Figma automatically creates the new collection's first mode. Reuse
      // that ID for the desired base before allocating any other modes.
      for (const mode of collection.modes) {
        const modeLabel = `${name}/${mode.name}`;
        let modeId = mode.existingId;
        if (modeId === null && automaticBase !== undefined) {
          modeId = automaticBase;
          automaticBase = undefined;
          const baseId = modeId;
          run(`rename base mode ${modeLabel}`, () => port.renameMode(collectionId, baseId, mode.name));
        } else if (modeId === null) {
          modeId = run(`create mode ${modeLabel}`, () => port.createMode(collectionId, mode.name));
        } else if (collection.renames.some(rename => rename.id === modeId)) {
          const existingModeId = modeId;
          run(`rename mode ${modeLabel}`, () => port.renameMode(collectionId, existingModeId, mode.name));
        }
        modes.set(key(name, mode.name), idOf(modeId, modeLabel));
      }
    }
    // Allocate every native variable before setting values. Forward and
    // cross-collection aliases then resolve against the actual assigned IDs.
    for (const variable of plan.variables) {
      const label = `${variable.collection}/${variable.name}`;
      const collection = idOf(collections.get(variable.collection), variable.collection);
      let variableId = variable.identity.existingId;
      if (variableId === null) variableId = run(`create variable ${label}`, () => port.createVariable(collection, variable.name, variable.type));
      else if (variable.identity.previousName !== variable.name) {
        const existingId = variableId;
        run(`rename variable ${label}`, () => port.renameVariable(existingId, variable.name));
      }
      variables.set(key(variable.collection, variable.name), idOf(variableId, label));
    }
    for (const variable of plan.variables) {
      const label = `${variable.collection}/${variable.name}`;
      const id = idOf(variables.get(key(variable.collection, variable.name)), label);
      run(`write metadata ${label}`, () => port.writeMetadata(id, variable.metadata));
      for (const cell of variable.values) {
        const mode = idOf(modes.get(key(variable.collection, cell.mode)), `${variable.collection}/${cell.mode}`);
        const value = cell.value;
        if (value.kind === "alias") {
          const target = idOf(variables.get(key(value.collection, value.name)), `${value.collection}/${value.name}`);
          run(`bind ${label}/${cell.mode}`, () => port.writeAlias(id, mode, target));
        } else run(`write ${label}/${cell.mode}`, () => port.writeValue(id, mode, value.value));
      }
    }
    return {completed};
  } catch (cause: unknown) {
    return {completed, failure: {operation, message: cause instanceof Error ? cause.message : String(cause)}};
  }
}

/** Private, single-use approval state for one plugin instance. */
export class NativePushSession {
  private next = 0;
  private applying = false;
  private reviewed: {readonly id: number; readonly observation: NativePushObservation; readonly plan: NativePushPlan} | undefined;

  private readonly port: NativePushPort;

  constructor(port: NativePushPort) { this.port = port; }

  /** Inspect the file and return a write-free proposal; newer reviews win. */
  async preview(input: NativePushInput): Promise<NativePushReview> {
    if (this.applying) fail("invalid-source", "A native push is in progress", "Wait until it completes");
    this.reviewed = undefined;
    const id = ++this.next;
    const source = copy(input);
    const observation = copy(await this.port.observe());
    if (id !== this.next) fail("stale-identity", "A newer native preview superseded this review");
    const plan = planNativePush(source, observation);
    this.reviewed = {id, observation, plan};
    return {id, plan: copy(plan)};
  }

  /** Consume the current reviewed ID, re-observe, and apply only if unchanged. */
  async apply(id: number): Promise<NativePushResult> {
    const reviewed = this.reviewed;
    if (this.applying || !reviewed || reviewed.id !== id) fail("stale-identity", "A fresh review is required before applying");
    this.reviewed = undefined;
    this.applying = true;
    try {
      const observation = await this.port.observe();
      if (JSON.stringify(observation) !== JSON.stringify(reviewed.observation)) {
        fail("stale-identity", "The native file changed since preview", "Read the current file and review the changes");
      }
      return execute(this.port, observation, reviewed.plan);
    } finally {
      this.applying = false;
    }
  }
}
