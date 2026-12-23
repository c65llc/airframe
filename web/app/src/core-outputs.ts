// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// What the core says of a project's content root, which History needs, and
// of its outputs, which undo and restore need too:
// they put sources back and make the outputs again. The VS Code panel's
// build swaps this for embed/core-outputs.ts.

import { getCore } from "./core.ts";
import type { StateOptions } from "./state.ts";

export const coreOutputs: Pick<StateOptions, "scope" | "rebuild"> = {
  scope: (files) => getCore().scope(files),
  // Both the outputs that differ, and nothing for sources that do not build: lint then says they are stale.
  rebuild: async (files) => {
    const built = await getCore().build(files);
    return built.diagnostics.errors.length === 0 ? built.files : null;
  },
};
