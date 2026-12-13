// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The Project menu's commands, the CLI's own on the open project: Format
// Files (`airframe fmt`) and Build Outputs (`airframe build`). Each gives
// the texts its command would write, for state.ts's applyTidy to write
// where they differ. They call the core directly, not through state.ts,
// since the VS Code panel's core (CORE_FNS) has neither.

import type { AirframeCore, Files } from "@c65llc/airframe-core";

const plural = (n: number, one: string, many: string): string => `${n} ${n === 1 ? one : many}`;

/** formatted is f's sources in canonical form; it refuses, naming them, when any does not parse. */
export async function formatted(core: Pick<AirframeCore, "format">, f: Files): Promise<Files> {
  const got = await core.format(f);
  const failed = Object.keys(got.errors ?? {}).sort();
  if (failed.length > 0) throw new Error(`${failed.join(", ")} did not parse; fix ${failed.length === 1 ? "it" : "them"}, then format again.`);
  return got.files;
}

/** built is the outputs f's tokens make; it refuses, naming the rules, when the build has errors. */
export async function built(core: Pick<AirframeCore, "build">, f: Files): Promise<Files> {
  const got = await core.build(f);
  const errors = got.diagnostics.errors;
  if (errors.length > 0) {
    const rules = [...new Set(errors.map((d) => d.rule))].join(", ");
    throw new Error(`the build has ${plural(errors.length, "error", "errors")} (${rules}); fix the problems, then build again.`);
  }
  return got.files;
}
