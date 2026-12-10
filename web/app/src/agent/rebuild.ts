// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// What applying an agent's proposal writes: its sources, and the outputs
// rebuilt from the project as it stands when the write runs.

import type { AirframeCore, Files } from "@c65llc/airframe-core";

/**
 * rebuilt is make for applyRecordEdit: given the files as they stand when
 * the write runs, it gives the proposal's source changes and the outputs
 * build makes from those files with the changes laid over, where they
 * differ from what the files hold. An output the proposal carried is not
 * written as it was cached, so an edit the user made meanwhile to another
 * source is not lost from it, as EditPage's save rebuilds too; and a
 * proposal that changed no output is rebuilt as well, since such an edit
 * can make it change one now.
 */
export function rebuilt(
  core: Pick<AirframeCore, "build">,
  changes: Record<string, string | null>,
  generated: string[],
): (f: Files) => Promise<Record<string, string | null>> {
  return async (f) => {
    const sources = Object.fromEntries(Object.entries(changes).filter(([p]) => !generated.includes(p)));
    const laid: Record<string, string | null> = { ...f, ...sources };
    const next: Files = Object.fromEntries(Object.entries(laid).filter((e): e is [string, string] => e[1] !== null));
    const built = await core.build(next);
    if (built.diagnostics.errors.length > 0) {
      throw new Error(`build fails on the project as it is now (${built.diagnostics.errors.map((d) => d.rule).join(", ")}).`);
    }
    const outputs = Object.entries(built.files).filter(([p, text]) => !Object.hasOwn(f, p) || f[p] !== text);
    return { ...sources, ...Object.fromEntries(outputs) };
  };
}
