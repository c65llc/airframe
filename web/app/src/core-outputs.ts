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
  rebuild: async (files) => {
    const built = await getCore().build(files);
    const [first] = built.diagnostics.errors;
    if (first) throw new Error(`${first.file}: ${first.message}`);
    return built.files;
  },
};
