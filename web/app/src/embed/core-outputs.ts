// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The VS Code panel's stand-in for src/core-outputs.ts: undo there is the
// editor's own, so nothing asks, and the extension's core refuses scope and
// build (CORE_FNS).

import type { StateOptions } from "../state.ts";

export const coreOutputs: Pick<StateOptions, "outputs" | "rebuild"> = {};
