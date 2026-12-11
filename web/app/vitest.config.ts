// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { defineConfig } from "vitest/config";

export default defineConfig({
  // What vite.config.ts defines for the build (About shows the version).
  define: { __APP_VERSION__: JSON.stringify("test"), __E2E_HOOK__: JSON.stringify(false) },
  test: {
    include: ["test/unit/**/*.test.ts"],
    // lint-parity.test.ts instantiates the 11 MB core, which takes a moment on a cold runner.
    testTimeout: 30_000,
  },
});
